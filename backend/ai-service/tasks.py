import asyncio
import os
import re
import numpy as np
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
DB_URL = os.getenv("VECTOR_DB_URL")
CELERY_BROKER = os.getenv("CELERY_BROKER_URL", "redis://redis:6379/0")
MODEL_LOCAL_PATH = os.getenv("MODEL_LOCAL_PATH", "/app/AI_Models/vietnamese-sbert")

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
    """Helper để chạy coroutine trong môi trường synchronous của Celery"""
    loop = asyncio.new_event_loop()
    asyncio.set_event_loop(loop)
    try:
        return loop.run_until_complete(coro)
    finally:
        loop.close()

@app.task(name="analyze_mistakes", bind=True, max_retries=3)
def analyze_mistakes(self, session_id: int, message_id: int, student_id: int, trigger_type: str):
    if not DB_URL:
        print("!!! [ERROR] DB_URL is None. Check environment variables.")
        return "Internal Error: DB Connection string missing"

    try:
        with psycopg.connect(DB_URL) as conn:
            with conn.cursor() as cur:
                # 1. Lấy lịch sử 10 tin nhắn gần nhất
                cur.execute("""
                    SELECT sender_role, content FROM messages 
                    WHERE session_id = %s ORDER BY created_at DESC LIMIT 10
                """, (session_id,))
                rows = cur.fetchall()
                if not rows:
                    return f"No history found for session {session_id}"
                
                history = rows[::-1] # Đảo ngược lại để đúng thứ tự thời gian
                
                # 2. Lấy class_id từ session
                cur.execute("SELECT class_id FROM chat_sessions WHERE id = %s", (session_id,))
                class_row = cur.fetchone()
                class_id = class_row[0] if class_row else None

                # 3. Chuẩn bị context và gọi AI (Sửa lỗi Event Loop tại đây)
                context_text = "\n".join([f"{r[0].upper()}: {r[1]}" for r in history])
                
                try:
                    # Gọi Service AI bằng helper mới
                    analysis = run_async_task(call_ai_service_to_analyze(context_text, trigger_type))
                except Exception as ai_err:
                    print(f"!!! [LLM Error]: {ai_err}")
                    raise self.retry(exc=ai_err, countdown=30)

                if not analysis:
                    return "Analysis failed: No output from AI service"

                # 4. Xử lý kết quả phân tích
                topic_id = analysis.get("topic_id", 1)
                has_mistake = analysis.get("has_mistake", False)
                is_solved = analysis.get("is_solved", False)

                # Lưu log lỗi nếu có
                if has_mistake:
                    cur.execute("""
                        INSERT INTO mistake_logs (student_id, class_id, topic_id, mistake_type, message_id)
                        VALUES (%s, %s, %s, %s, %s)
                    """, (student_id, class_id, topic_id, analysis.get('mistake_type', 'unknown'), message_id))

                # 5. Tính toán score_delta (logic của bạn)
                score_delta = 0.05 if is_solved and not has_mistake else -0.02
                if trigger_type == "repetition": 
                    score_delta -= 0.01

                # 6. Cập nhật tiến độ học tập (Upsert)
                cur.execute("""
                    INSERT INTO student_progress (
                        student_id, topic_id, mastery_score, total_problems_solved, last_interaction_at
                    )
                    VALUES (%s, %s, %s, 1, NOW())
                    ON CONFLICT (student_id, topic_id) DO UPDATE SET
                        total_problems_solved = student_progress.total_problems_solved + 1,
                        mastery_score = GREATEST(0, LEAST(1.0, student_progress.mastery_score + %s)),
                        last_interaction_at = NOW(),
                        updated_at = NOW()
                """, (student_id, topic_id, score_delta, score_delta))

                # Xác nhận thay đổi
                conn.commit()
                
        return f"Analysis complete for student {student_id}, session {session_id}"

    except Exception as e:
        print(f"!!! [TASK ERROR] analyze_mistakes: {e}")
        # Tự động retry nếu có lỗi kết nối DB hoặc lỗi logic
        raise self.retry(exc=e, countdown=60)