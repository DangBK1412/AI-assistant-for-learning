import asyncio
import os
import re
import httpx
from asgiref.sync import async_to_sync
import numpy as np
import redis
import torch
import fitz  # PyMuPDF
import psycopg
import easyocr
from PIL import Image
from pathlib import Path
from dotenv import load_dotenv
from celery import Celery
from pgvector.psycopg import register_vector
from sentence_transformers import SentenceTransformer
from langchain_text_splitters import RecursiveCharacterTextSplitter
from services.ai_logic import call_ai_service_to_analyze
import cv2
import json

# --- [BƯỚC 1: NẠP ENV TRƯỚC KHI LÀM BẤT CỨ VIỆC GÌ] ---
current_dir = Path(__file__).resolve().parent
root_dir = current_dir.parent.parent
env_path = root_dir / '.env'

if env_path.exists():
    load_dotenv(dotenv_path=env_path, override=True)
    os.environ['TRANSFORMERS_OFFLINE'] = '1'
    os.environ['HF_DATASETS_OFFLINE'] = '1'
    print(f"--- [OK] Environment loaded from: {env_path} ---")

# --- [BƯỚC 2: LẤY CẤU HÌNH] ---
# Đảm bảo các biến này nằm sau load_dotenv
GO_API_URL = os.getenv("GO_API_URL", "http://backend:8080/api/v1/ai")
DB_URL = os.getenv("VECTOR_DB_URL")
CELERY_BROKER = os.getenv("CELERY_BROKER_URL", "redis://redis:6379/0")
MODEL_LOCAL_PATH = os.getenv("MODEL_LOCAL_PATH", "/app/AI_Models/vietnamese-sbert")

redis_client = redis.from_url(CELERY_BROKER, decode_responses=True)

# Debug nhanh (Không in mật khẩu)
if DB_URL:
    print(f"--- [DEBUG] DB URL Host: {DB_URL.split('@')[-1]} ---")
else:
    print("--- [CRITICAL] VECTOR_DB_URL is MISSING! ---")

easyocr_instance = None
  
def get_easyocr_reader():
    global easyocr_instance
    if easyocr_instance is None:
        print("--- [START] Initializing EasyOCR (vi + en) ---")
        # gpu=True nếu bạn đã fix được lỗi driver, nếu không hãy để False
        use_gpu = torch.cuda.is_available() and os.getenv("FORCE_CPU") != "true"
        easyocr_instance = easyocr.Reader(['vi', 'en'], gpu=use_gpu)
        print(f"--- [SUCCESS] EasyOCR initialized on {'GPU' if use_gpu else 'CPU'} ---")
    return easyocr_instance

app = Celery("ai_tasks", broker=CELERY_BROKER)
app.conf.update(
    broker_connection_retry_on_startup=True,
    worker_prefetch_multiplier=1,
    task_track_started=True
)

model_instance = None

def get_model():
    global model_instance
    if model_instance is None:
        # Ưu tiên kiểm tra thư mục trong Docker trước
        path = MODEL_LOCAL_PATH
        if not os.path.exists(path):
            print(f"--- [WARNING] Local path {path} not found. Attempting online download... ---")
            path = "keepitreal/vietnamese-sbert"
        
        device = "cuda" if torch.cuda.is_available() and os.getenv("FORCE_CPU") != "true" else "cpu"
        
        print(f"--- [START] Initializing Model: {path} on {device.upper()} ---")
        try:
            # THÊM: cấu hình để tránh việc tự động kiểm tra update online
            model_instance = SentenceTransformer(path, device=device)
            if device == "cuda":
                model_instance.half()
            print(f"--- [SUCCESS] AI Model loaded from {path} ---")
        except Exception as e:
            print(f"!!! [CRITICAL] Failed to load model: {e}")
            raise e
    return model_instance

def preprocess_image(pil_img):
    # Chuyển từ PIL sang OpenCV format
    open_cv_image = np.array(pil_img)
    # Chuyển màu sang xám
    gray = cv2.cvtColor(open_cv_image, cv2.COLOR_RGB2GRAY)
    # Tăng độ tương phản và khử nhiễu (Adaptive Thresholding)
    processed_img = cv2.adaptiveThreshold(
        gray, 255, cv2.ADAPTIVE_THRESH_GAUSSIAN_C, cv2.THRESH_BINARY, 11, 2
    )
    return processed_img

def clean_text(text):
    if not text: return ""
    text = re.sub(r'www\.\S+|http\S+', '', text)
    text = re.sub(r'Trang\s+\d+', '', text)
    text = re.sub(r'\s+', ' ', text).strip()
    return text

# --- TASKS ---

@app.task(name="tasks.process_pdf", bind=True, max_retries=2)
def process_pdf(self, doc_id, file_path):
    model = get_model()
    reader = get_easyocr_reader()
    
    # Xử lý Path Mismatch linh hoạt hơn
    if not os.path.exists(file_path):
        file_name = os.path.basename(file_path)
        docker_file_path = os.path.join("/app/uploads", file_name) 
        if os.path.exists(docker_file_path):
            file_path = docker_file_path
            print(f"--- [INFO] Found file at docker path: {file_path} ---")

    try:
        full_text = ""
        with fitz.open(file_path) as pdf_doc:
            for page in pdf_doc:
                page_text = page.get_text("text").strip()
                
                # Nếu trang ít text (nghi là ảnh scan)
                if len(page_text) < 30: 
                    # Tăng DPI lên 2 (300 DPI tương đương Matrix(2,2)) để chữ rõ nét hơn
                    pix = page.get_pixmap(matrix=fitz.Matrix(2, 2))
                    
                    # Chuyển đổi sang mảng numpy trực tiếp cho EasyOCR
                    img_array = np.frombuffer(pix.samples, dtype=np.uint8).reshape(pix.h, pix.w, pix.n)
                    
                    # Nếu là ảnh RGBA, chuyển về RGB để EasyOCR không lỗi
                    if pix.n == 4:
                        img_array = cv2.cvtColor(img_array, cv2.COLOR_RGBA2RGB)
                    
                    # OCR trực tiếp từ mảng numpy
                    results = reader.readtext(img_array, detail=0)
                    page_text = " ".join(results)
                
                full_text += page_text + "\n"

        if len(full_text.strip()) < 5: 
            return "No Content"

        text_splitter = RecursiveCharacterTextSplitter(chunk_size=500, chunk_overlap=80)
        cleaned_chunks = [clean_text(c) for c in text_splitter.split_text(full_text) if len(c.strip()) > 5]

        # Sử dụng context manager cho connection
        with psycopg.connect(DB_URL) as conn:
            register_vector(conn)
            with conn.cursor() as cur:
                cur.execute("UPDATE documents SET processing_status = 'processing' WHERE id = %s", (doc_id,))
                conn.commit()

                embeddings = model.encode(cleaned_chunks, batch_size=16)
                data_to_insert = [
                    (doc_id, chunk, json.dumps(emb.tolist())) # Chuyển list thành chuỗi "[...]"
                    for chunk, emb in zip(cleaned_chunks, embeddings)
                ]
                
                with cur.copy("COPY document_chunks (document_id, content, embedding) FROM STDIN") as copy:
                    for row in data_to_insert:
                        copy.write_row(row)

                cur.execute("UPDATE documents SET processing_status = 'completed' WHERE id = %s", (doc_id,))
                conn.commit()
        return True
    except Exception as e:
        with psycopg.connect(DB_URL) as conn:
            with conn.cursor() as cur:
                cur.execute("UPDATE documents SET processing_status = 'failed' WHERE id = %s", (doc_id,))
                conn.commit()
        raise self.retry(exc=e, countdown=30)

def run_async_task(coro):
    try:
        import asyncio
        return asyncio.run(coro)
    except Exception as e:
        print(f"Loop error: {e}")
        # Fallback cho trường hợp loop cũ vẫn đang chạy
        loop = asyncio.new_event_loop()
        return loop.run_until_complete(coro)

@app.task(name="analyze_mistakes", bind=True, max_retries=3)
def analyze_mistakes(self, session_id: int, message_id: int, student_id: int, trigger_type: str):
    if not DB_URL:
        return "Internal Error"

    try:
        with psycopg.connect(DB_URL) as conn:
            with conn.cursor() as cur:
                # 1. Lấy lịch sử và thông tin lớp học
                cur.execute("""
                    SELECT m.sender_role, m.content, cs.class_id, c.grade_level 
                    FROM messages m
                    JOIN chat_sessions cs ON m.session_id = cs.id
                    LEFT JOIN classes c ON cs.class_id = c.id
                    WHERE m.session_id = %s ORDER BY m.created_at DESC LIMIT 10
                """, (session_id,))
                rows = cur.fetchall()
                if not rows: return "No history"

                # Tách data từ kết quả query
                history = rows[::-1] 
                context_text = "\n".join([f"{r[0].upper()}: {r[1]}" for r in history])
                class_id = rows[0][2]
                student_grade_level = rows[0][3] if rows[0][3] else 6

                # 2. Lấy danh sách Topic để AI mapping ID
                cur.execute("SELECT id, topic_name FROM topics WHERE grade_level = %s", (student_grade_level,))
                topics_rows = cur.fetchall()
                topics_list_str = "\n".join([f"ID: {t[0]} - {t[1]}" for t in topics_rows])
                valid_ids = [t[0] for t in topics_rows]

                # 3. Gọi AI phân tích (Sử dụng hàm call_ai_service_to_analyze bạn đã viết ở dưới)
                detailed_trigger = f"{trigger_type} (Học sinh lớp {student_grade_level})"
                analysis = async_to_sync(call_ai_service_to_analyze)(
                    context_text, detailed_trigger, topics_list_str
                )

                if not analysis: return "AI Analysis failed"

                # 4. Xử lý Topic ID hợp lệ
                try:
                    topic_id = int(analysis.get("topic_id"))
                    if topic_id not in valid_ids and valid_ids:
                        topic_id = valid_ids[0]
                except:
                    topic_id = valid_ids[0] if valid_ids else 1

                # 5. CHỈ LƯU LOG LỖI SAI (Bỏ phần update mastery ở đây)
                if analysis.get("has_mistake"):
                    cur.execute("""
                        INSERT INTO mistake_logs (student_id, class_id, topic_id, mistake_type, message_id, metadata)
                        VALUES (%s, %s, %s, %s, %s, %s)
                    """, (
                        student_id, 
                        class_id, 
                        topic_id, 
                        analysis.get('mistake_type', 'Logic'), 
                        message_id,
                        json.dumps({"reason": analysis.get("reason")}) # Lưu thêm lý do để hiển thị cho giáo viên
                    ))
                
                conn.commit()
        return f"Mistake Analysis Done for Student {student_id}"

    except Exception as e:
        raise self.retry(exc=e, countdown=60)
    
@app.task(name="tasks.generate_math_question", bind=True)
def generate_math_question(self, topic_id: int, difficulty: str, session_id: int, user_content: str):
    """Task tạo câu hỏi tự động, stream kết quả qua Redis và callback về Go."""
    
    async def _run():
        async with httpx.AsyncClient(timeout=120.0) as client:
            # 1. Lấy context từ Go Backend (Tên chủ đề, mô tả để AI sinh đề chuẩn)
            try:
                res = await client.get(f"{GO_API_URL}/topic-context/{topic_id}")
                res.raise_for_status()
                topic_context = res.json()
                msg_id = topic_context.get("message_id")
            except Exception as e:
                print(f"!!! [GET CONTEXT ERROR]: {e}")
                return None

            # 2. Khởi tạo Stream
            from services.ai_logic import call_ai_stream_to_generate 
            
            full_content = ""
            channel_name = f"chat_stream_{session_id}"
            
            try:
                async for chunk in call_ai_stream_to_generate(topic_context, difficulty):
                    if chunk:
                        # Lưu ý: Không nên trim() chunk ở đây vì sẽ làm mất dấu cách giữa các từ
                        full_content += chunk
                        
                        # Gửi payload JSON cho Go Handler
                        payload = json.dumps({
                            "content": chunk,
                            "status": "streaming",
                            "role": "assistant"
                        })
                        redis_client.publish(channel_name, payload)
                
                # 3. Callback lưu vào Database sau khi AI đã sinh xong toàn bộ text
                # Việc này giúp Go lưu 1 bản ghi Message hoàn chỉnh vào DB
                save_payload = {
                    "session_id": int(session_id),
                    "topic_id": int(topic_id),
                    "user_content": user_content,      # <--- MỚI: Nội dung học sinh yêu cầu
                    "content": full_content, # <--- MỚI: Nội dung AI sinh ra
                    "solution": "TBD", # placeholder
                    "difficulty": difficulty,
                    "is_final_gen": True 
                }
                
                # Gọi endpoint callback trên Go (Endpoint này bạn cần viết trong routes/ai.go)
                callback_res = await client.post(f"{GO_API_URL}/callback-save", json=save_payload)
                callback_res.raise_for_status()
                
                # 4. Gửi tín hiệu hoàn tất
                # Gửi payload status 'completed' để Frontend biết đã xong và có thể render nút bấm, v.v.
                final_status = json.dumps({
                    "status": "completed",
                    "message_id": callback_res.json().get("id"), # ID tin nhắn vừa lưu trong DB
                    "content": ""
                })
                redis_client.publish(channel_name, final_status)
                
                # Gửi tín hiệu kết thúc vòng lặp cho Go Handler
                redis_client.publish(channel_name, "[DONE]")
                
            except Exception as e:
                # Thông báo lỗi về cho người dùng qua Stream
                error_payload = json.dumps({
                    "status": "error", 
                    "content": "Có lỗi xảy ra khi tạo bài tập. Vui lòng thử lại."
                })
                redis_client.publish(channel_name, error_payload)
                redis_client.publish(channel_name, "[DONE]")
                print(f"!!! [STREAM ERROR]: {e}")

    try:
        # Chạy async trong môi trường Celery
        import asyncio
        loop = asyncio.new_event_loop()
        asyncio.set_event_loop(loop)
        loop.run_until_complete(_run())
        loop.close()
    except Exception as e:
        raise self.retry(exc=e, countdown=10)
    
@app.task(name="tasks.update_mastery_score", bind=True, max_retries=3)
def update_mastery_score(self, student_id: int, session_id: int, user_content: str, ai_response: str, topic_id: int):
    from services.ai_logic import call_ai_to_judge_performance
    from asgiref.sync import async_to_sync
    import psycopg

    # --- BƯỚC 1: GỌI AI ĐỂ CHẤM ĐIỂM (ASYNC) ---
    # Chỉ bọc phần thực sự cần async để tránh lỗi "Event loop is closed"
    try:
        acc_score = async_to_sync(call_ai_to_judge_performance)(user_content, ai_response)
    except Exception as e:
        print(f"!!! [AI ERROR]: {e}")
        raise self.retry(exc=e, countdown=60)

    # --- BƯỚC 2: XỬ LÝ DATABASE (SYNC) ---
    try:
        with psycopg.connect(DB_URL) as conn:
            with conn.cursor() as cur:
                # 1. Lấy điểm Mastery gần nhất của học sinh cho topic này (từ bất kỳ ngày nào)
                cur.execute("""
                    SELECT mastery_score 
                    FROM student_progress 
                    WHERE student_id=%s AND topic_id=%s
                    ORDER BY recorded_at DESC 
                    LIMIT 1
                """, (student_id, topic_id))
                
                row = cur.fetchone()
                old_mastery = float(row[0]) if row else 0.0

                # 2. Tính toán công thức Mastery mới
                # New = Old * 0.7 + (Accuracy/100) * 0.3
                current_perf = float(acc_score) / 100.0
                new_mastery = (old_mastery * 0.7) + (current_perf * 0.3)

                # 3. UPSERT: Khớp đúng với UNIQUE(student_id, topic_id, recorded_at)
                # Sử dụng CURRENT_DATE vì cột recorded_at trong DB của bạn là kiểu DATE
                cur.execute("""
                    INSERT INTO student_progress (student_id, topic_id, mastery_score, recorded_at)
                    VALUES (%s, %s, %s, CURRENT_DATE)
                    ON CONFLICT (student_id, topic_id, recorded_at) 
                    DO UPDATE SET
                        mastery_score = EXCLUDED.mastery_score
                """, (student_id, topic_id, new_mastery))
                
                conn.commit()
    except Exception as e:
        print(f"!!! [DATABASE ERROR]: {e}")
        raise self.retry(exc=e, countdown=30)

    return True