import asyncio
import os
import re
import torch
import fitz  # PyMuPDF
import psycopg
import pytesseract
import io
from PIL import Image
from pathlib import Path
from dotenv import load_dotenv
from celery import Celery
from pgvector.psycopg import register_vector
from sentence_transformers import SentenceTransformer
from langchain_text_splitters import RecursiveCharacterTextSplitter
from services.ai_logic import call_ai_service_to_analyze

# --- [BƯỚC 1: NẠP ENV TRƯỚC KHI LÀM BẤT CỨ VIỆC GÌ] ---
current_dir = Path(__file__).resolve().parent
root_dir = current_dir.parent.parent
env_path = root_dir / '.env'

if env_path.exists():
    load_dotenv(dotenv_path=env_path, override=True)
    print(f"--- [OK] Environment loaded from: {env_path} ---")

# --- [BƯỚC 2: LẤY CẤU HÌNH] ---
# Đảm bảo các biến này nằm sau load_dotenv
DB_URL = os.getenv("VECTOR_DB_URL")
CELERY_BROKER = os.getenv("CELERY_BROKER_URL", "redis://redis:6379/0")
MODEL_LOCAL_PATH = os.getenv("MODEL_LOCAL_PATH", r"C:\AI_Models\vietnamese-sbert")

# Debug nhanh (Không in mật khẩu)
if DB_URL:
    print(f"--- [DEBUG] DB URL Host: {DB_URL.split('@')[-1]} ---")
else:
    print("--- [CRITICAL] VECTOR_DB_URL is MISSING! ---")

# Tesseract configuration (Cần kiểm tra OS)
if os.name == 'nt': # Windows
    pytesseract.pytesseract.tesseract_cmd = r'C:\Program Files\Tesseract-OCR\tesseract.exe'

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
        # Nếu chạy trong Docker Linux, đường dẫn Windows sẽ sai, cần handle hoặc dùng biến env
        path = MODEL_LOCAL_PATH if os.path.exists(MODEL_LOCAL_PATH) else "keepitreal/vietnamese-sbert"
        
        is_cuda = torch.cuda.is_available()
        device = "cuda" if is_cuda else "cpu"
        
        print(f"--- [START] Initializing Model: {path} on {device.upper()} ---")
        try:
            model_instance = SentenceTransformer(path, device=device)
            if device == "cuda":
                model_instance.half()
            print("--- [SUCCESS] AI Model is ready ---")
        except Exception as e:
            print(f"!!! [CRITICAL] Failed to load model: {e}")
            raise e
    return model_instance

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
    
    # Xử lý Path Mismatch linh hoạt hơn
    if not os.path.exists(file_path) and "/app/uploads/" in file_path:
        file_name = os.path.basename(file_path)
        # Thử tìm ở thư mục local nếu chạy bên ngoài Docker
        local_base = os.getenv("UPLOAD_DIR_LOCAL", r"D:\DACNTT\backend\core-backend\uploads")
        file_path = os.path.join(local_base, file_name)

    try:
        if not os.path.exists(file_path):
            raise FileNotFoundError(f"PDF file not found at: {file_path}")

        full_text = ""
        with fitz.open(file_path) as pdf_doc:
            for page in pdf_doc:
                page_text = page.get_text("text").strip()
                if len(page_text) < 20:
                    pix = page.get_pixmap(matrix=fitz.Matrix(2, 2))
                    img = Image.open(io.BytesIO(pix.tobytes("png")))
                    page_text = pytesseract.image_to_string(img, lang='vie+eng')
                full_text += page_text + "\n"

        if len(full_text.strip()) < 5: return "No Content"

        text_splitter = RecursiveCharacterTextSplitter(chunk_size=500, chunk_overlap=80)
        cleaned_chunks = [clean_text(c) for c in text_splitter.split_text(full_text) if len(c.strip()) > 5]

        # Sử dụng context manager cho connection
        with psycopg.connect(DB_URL) as conn:
            register_vector(conn)
            with conn.cursor() as cur:
                cur.execute("UPDATE documents SET processing_status = 'processing' WHERE id = %s", (doc_id,))
                conn.commit()

                embeddings = model.encode(cleaned_chunks, batch_size=16)
                data_to_insert = [(doc_id, chunk, emb.tolist()) for chunk, emb in zip(cleaned_chunks, embeddings)]
                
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

@app.task(name="analyze_mistakes", bind=True)
def analyze_mistakes(self, session_id: int, message_id: int, student_id: int, trigger_type: str):
    if not DB_URL:
        print("!!! [ERROR] DB_URL is None. Check environment variables.")
        return "Internal Error: DB Connection string missing"

    try:
        with psycopg.connect(DB_URL) as conn:
            with conn.cursor() as cur:
                cur.execute("""
                    SELECT sender_role, content FROM messages 
                    WHERE session_id = %s ORDER BY created_at DESC LIMIT 10
                """, (session_id,))
                history = cur.fetchall()[::-1]
                
                cur.execute("SELECT class_id FROM chat_sessions WHERE id = %s", (session_id,))
                class_row = cur.fetchone()
                class_id = class_row[0] if class_row else None

                context_text = "\n".join([f"{r[0].upper()}: {r[1]}" for r in history])
                analysis = asyncio.run(call_ai_service_to_analyze(context_text, trigger_type))
                topic_id = analysis.get("topic_id", 1)

                if analysis.get("has_mistake"):
                    cur.execute("""
                        INSERT INTO mistake_logs (student_id, class_id, topic_id, mistake_type, message_id)
                        VALUES (%s, %s, %s, %s, %s)
                    """, (student_id, class_id, topic_id, analysis['mistake_type'], message_id))

                score_delta = 0.05 if analysis.get("is_solved") and not analysis.get("has_mistake") else -0.02
                if trigger_type == "repetition": score_delta -= 0.01

                cur.execute("""
                    INSERT INTO student_progress (student_id, topic_id, mastery_score, total_problems_solved, last_interaction_at)
                    VALUES (%s, %s, %s, 1, NOW())
                    ON CONFLICT (student_id, topic_id) DO UPDATE SET
                        total_problems_solved = student_progress.total_problems_solved + 1,
                        mastery_score = GREATEST(0, LEAST(1.0, student_progress.mastery_score + %s)),
                        last_interaction_at = NOW(),
                        updated_at = NOW()
                """, (student_id, topic_id, score_delta, score_delta))
                conn.commit()
        return f"Analysis complete for student {student_id}"
    except Exception as e:
        print(f"!!! [TASK ERROR] analyze_mistakes: {e}")
        raise self.retry(exc=e, countdown=60)