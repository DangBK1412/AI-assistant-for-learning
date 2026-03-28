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

# --- 0. Cấu hình Đường dẫn & Môi trường ---
current_dir = Path(__file__).resolve().parent
root_dir = current_dir.parent.parent
env_path = root_dir / '.env'

# ĐƯỜNG DẪN TESSERACT (Đã cài ở bước trước)
pytesseract.pytesseract.tesseract_cmd = r'C:\Program Files\Tesseract-OCR\tesseract.exe'

if env_path.exists():
    load_dotenv(dotenv_path=env_path)
    print(f"--- [OK] Environment loaded from: {env_path} ---")

def clean_text(text):
    if not text: return ""
    # 1. Loại bỏ link website
    text = re.sub(r'www\.\S+|http\S+', '', text)
    # 2. Loại bỏ các dòng "Trang X"
    text = re.sub(r'Trang\s+\d+', '', text)
    # 3. Loại bỏ khoảng trắng thừa, xuống dòng liên tục
    text = re.sub(r'\s+', ' ', text).strip()
    return text

# --- 1. Cấu hình Celery ---
CELERY_BROKER = os.getenv("CELERY_BROKER_URL", "redis://localhost:6379/0")
MODEL_LOCAL_PATH = r"C:\AI_Models\vietnamese-sbert"

app = Celery("ai_tasks", broker=CELERY_BROKER)
app.conf.update(
    broker_connection_retry_on_startup=True,
    worker_prefetch_multiplier=1 # Quan trọng cho RTX 2050
)

model_instance = None

def get_model():
    global model_instance
    if model_instance is None:
        os.environ['TRANSFORMERS_OFFLINE'] = "1"
        is_cuda = torch.cuda.is_available()
        device = "cuda" if is_cuda else "cpu"
        
        print(f"--- [START] Initializing Model on {device.upper()} ---")
        try:
            model_instance = SentenceTransformer(MODEL_LOCAL_PATH, device=device)
            if device == "cuda":
                model_instance.half() # Tiết kiệm VRAM cho RTX 2050
            print("--- [SUCCESS] AI Model is ready ---")
        except Exception as e:
            print(f"!!! [CRITICAL] Failed to load model: {e}")
            raise e
    return model_instance

# --- 2. Task xử lý PDF chính ---
@app.task(name="tasks.process_pdf", bind=True, max_retries=2)
def process_pdf(self, doc_id, file_path):
    model = get_model()
    db_url = os.getenv("VECTOR_DB_URL")
    
    # Xử lý Path Mismatch (Windows/Docker)
    if file_path.startswith("/app/uploads/"):
        file_name = os.path.basename(file_path)
        file_path = os.path.join(r"D:\DACNTT\backend\core-backend\uploads", file_name)

    try:
        if not os.path.exists(file_path):
            raise FileNotFoundError(f"PDF file not found at: {file_path}")

        full_text = ""
        
        # --- [BƯỚC 1: ĐỌC PDF KÈM OCR] ---
        with fitz.open(file_path) as pdf_doc:
            for page in pdf_doc:
                # Thử lấy text có sẵn
                page_text = page.get_text("text").strip()
                
                # Nếu trang là ảnh (không có chữ) -> Kích hoạt OCR
                if len(page_text) < 20:
                    print(f"--- [OCR] Đang quét ảnh trang {page.number + 1} ---")
                    # Zoom 2x để tăng độ chính xác nhận diện chữ
                    pix = page.get_pixmap(matrix=fitz.Matrix(2, 2))
                    img = Image.open(io.BytesIO(pix.tobytes("png")))
                    
                    # 'vie+eng' để đọc cả tiếng Việt và ký hiệu toán học
                    page_text = pytesseract.image_to_string(img, lang='vie+eng')
                
                full_text += page_text + "\n"

        if len(full_text.strip()) < 5:
            print(f"--- [SKIP] Doc {doc_id} thực sự không có nội dung ---")
            return "No Content"

        # --- [BƯỚC 2: CHIA NHỎ DỮ LIỆU] ---
        text_splitter = RecursiveCharacterTextSplitter(
            chunk_size=500, # Nhỏ hơn để RAG tìm kiếm chính xác hơn
            chunk_overlap=80,
            separators=["\n\n", "\n", ".", "!", "?", " ", ""]
        )
        raw_chunks = text_splitter.split_text(full_text)
        cleaned_chunks = [clean_text(c) for c in raw_chunks if len(c.strip()) > 5]

        # --- [BƯỚC 3: EMBEDDING & LƯU DB] ---
        with psycopg.connect(db_url) as conn:
            register_vector(conn)
            with conn.cursor() as cur:
                # Cập nhật trạng thái 'processing'
                cur.execute("UPDATE documents SET processing_status = 'processing' WHERE id = %s", (doc_id,))
                conn.commit()

                print(f"--- [RUNNING] Embedding {len(cleaned_chunks)} chunks ---")
                embeddings = model.encode(cleaned_chunks, batch_size=16, show_progress_bar=True)

                # Batch Insert
                data_to_insert = [
                    (doc_id, chunk, emb.tolist()) 
                    for chunk, emb in zip(cleaned_chunks, embeddings)
                ]
                
                for i in range(0, len(data_to_insert), 100):
                    batch = data_to_insert[i : i + 100]
                    cur.executemany(
                        "INSERT INTO document_chunks (document_id, content, embedding) VALUES (%s, %s, %s)",
                        batch
                    )

                # Hoàn tất
                cur.execute("UPDATE documents SET processing_status = 'completed' WHERE id = %s", (doc_id,))
                conn.commit()

        print(f"--- [DONE] Doc {doc_id} processed with OCR! ---")
        return True

    except Exception as e:
        print(f"!!! [ERROR] Doc {doc_id}: {str(e)}")
        # Cập nhật status fail vào DB nếu lỗi
        try:
            with psycopg.connect(db_url) as conn:
                with conn.cursor() as cur:
                    cur.execute("UPDATE documents SET processing_status = 'failed' WHERE id = %s", (doc_id,))
                    conn.commit()
        except: pass
        raise self.retry(exc=e, countdown=30)