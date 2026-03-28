import os
import re
import torch
import fitz  # PyMuPDF
import psycopg
from pathlib import Path
from dotenv import load_dotenv
from celery import Celery
from pgvector.psycopg import register_vector
from sentence_transformers import SentenceTransformer
from langchain_text_splitters import RecursiveCharacterTextSplitter

# --- 0. Tự động tìm và nạp File .env từ thư mục gốc ---
current_dir = Path(__file__).resolve().parent
# Đi ngược lên 2 cấp từ backend/ai-service để tới gốc D:/DACNTT/
root_dir = current_dir.parent.parent
env_path = root_dir / '.env'

def clean_text(text):
    # 1. Loại bỏ link website
    text = re.sub(r'www\.\S+|http\S+', '', text)
    # 2. Loại bỏ các dòng "Trang X"
    text = re.sub(r'Trang\s+\d+', '', text)
    # 3. Loại bỏ khoảng trắng thừa, xuống dòng liên tục
    text = re.sub(r'\s+', ' ', text).strip()
    return text

if env_path.exists():
    load_dotenv(dotenv_path=env_path)
    print(f"--- [OK] Environment loaded from: {env_path} ---")
else:
    print(f"--- [WARNING] .env not found at {env_path}. Using system variables. ---")

# --- 1. Cấu hình Celery ---
# Lấy URL từ .env (Docker: redis://redis:6379/0 | Local: redis://localhost:6379/0)
CELERY_BROKER = os.getenv("CELERY_BROKER_URL", "redis://localhost:6379/0")
MODEL_LOCAL_PATH = r"C:\AI_Models\vietnamese-sbert"

app = Celery("ai_tasks", broker=CELERY_BROKER)
app.conf.update(
    broker_connection_retry_on_startup=True,
    task_serializer='json',
    accept_content=['json'],
    result_serializer='json',
    timezone='Asia/Ho_Chi_Minh',
    enable_utc=True,
    # Chỉ lấy 1 task mỗi lần để tránh tràn VRAM RTX 2050
    worker_prefetch_multiplier=1 
)

# Biến global để giữ model trong RAM, tránh load lại mỗi lần chạy task
model_instance = None

def get_model():
    global model_instance
    if model_instance is None:
        # Ép buộc chạy Offline để tránh treo khi không có internet
        os.environ['TRANSFORMERS_OFFLINE'] = "1"
        os.environ['HF_DATASETS_OFFLINE'] = "1"
        
        # Kiểm tra phần cứng
        is_cuda = torch.cuda.is_available()
        force_cpu = os.getenv("FORCE_CPU", "false").lower() == "true"
        device = "cuda" if (is_cuda and not force_cpu) else "cpu"
        
        print(f"--- [START] Initializing Model: {MODEL_LOCAL_PATH} ---")
        print(f"--- [DEVICE] Using: {device.upper()} ---")
        
        try:
            # Load model (Torch 2.6 sẽ tự động xử lý an toàn file .bin)
            model_instance = SentenceTransformer(MODEL_LOCAL_PATH, device=device)
            
            if device == "cuda":
                print(f"--- [GPU] Active: {torch.cuda.get_device_name(0)} ---")
                # Tối ưu cho RTX 2050 (FP16 giúp tiết kiệm ~50% VRAM)
                model_instance.half() 
                
            print("--- [SUCCESS] AI Model is ready ---")
        except Exception as e:
            print(f"!!! [CRITICAL] Failed to load model: {e}")
            raise e
            
    return model_instance

@app.task(name="tasks.process_pdf", bind=True, max_retries=2)
def process_pdf(self, doc_id, file_path):
    model = get_model()
    db_url = os.getenv("VECTOR_DB_URL")
    
    # 1. Xử lý Path Mismatch (Docker vs Windows)
    if file_path.startswith("/app/uploads/"):
        file_name = os.path.basename(file_path)
        base_windows_path = r"D:\DACNTT\backend\core-backend\uploads"
        file_path = os.path.join(base_windows_path, file_name)

    if not db_url:
        print("!!! Error: VECTOR_DB_URL not found")
        return False

    try:
        if not os.path.exists(file_path):
            raise FileNotFoundError(f"PDF file not found at: {file_path}")

        with psycopg.connect(db_url) as conn:
            register_vector(conn)
            with conn.cursor() as cur:
                # --- [STEP 1] Cập nhật trạng thái ---
                cur.execute("UPDATE documents SET processing_status = 'processing' WHERE id = %s", (doc_id,))
                conn.commit()

                # --- [STEP 2] Đọc PDF ---
                text = ""
                with fitz.open(file_path) as pdf_doc:
                    for page in pdf_doc:
                        text += page.get_text("text") + "\n"

                # --- [STEP 3] Chia nhỏ & Làm sạch dữ liệu ngay lập tức ---
                text_splitter = RecursiveCharacterTextSplitter(
                    chunk_size=500, # Giảm xuống 500 để context cô đọng hơn
                    chunk_overlap=100,
                    separators=["\n\n", "\n", ".", " ", ""]
                )
                raw_chunks = text_splitter.split_text(text)
                del text 

                # Làm sạch toàn bộ các đoạn text trước khi đưa vào Embedding
                cleaned_chunks = [clean_text(c) for c in raw_chunks if len(clean_text(c)) > 10]
                
                if not cleaned_chunks:
                    print(f"--- [SKIP] Doc {doc_id} has no valid text ---")
                    return "No Content"

                # --- [STEP 4] Embedding (Chỉ chạy 1 lần duy nhất) ---
                print(f"--- [RUNNING] Embedding Doc {doc_id}: {len(cleaned_chunks)} chunks ---")
                # RTX 2050 4GB: batch_size=16 hoặc 32 là cực đẹp
                embeddings = model.encode(cleaned_chunks, batch_size=16, show_progress_bar=True)

                # --- [STEP 5] Batch Insert vào DB ---
                data_to_insert = [
                    (doc_id, chunk, emb.tolist()) 
                    for chunk, emb in zip(cleaned_chunks, embeddings)
                ]
                
                # Chia mẻ 200 để insert tránh treo connection
                for i in range(0, len(data_to_insert), 200):
                    batch = data_to_insert[i : i + 200]
                    cur.executemany(
                        "INSERT INTO document_chunks (document_id, content, embedding) VALUES (%s, %s, %s)",
                        batch
                    )

                # --- [STEP 6] Hoàn tất ---
                cur.execute("UPDATE documents SET processing_status = 'completed' WHERE id = %s", (doc_id,))
                conn.commit()
                
                del embeddings, data_to_insert
                
        print(f"--- [DONE] Doc {doc_id} processed successfully ---")
        return True

    except Exception as e:
        # ... (phần xử lý lỗi fail status giữ nguyên như cũ của bạn)
        raise self.retry(exc=e, countdown=30)