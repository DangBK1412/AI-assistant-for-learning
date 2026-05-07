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
from services.ai_logic import call_ai_service_to_analyze, call_ai_stream_to_generate, call_ai_to_judge_performance, clean_latex_chunk
import cv2
import json

current_dir = Path(__file__).resolve().parent
root_dir = current_dir.parent.parent
env_path = root_dir / '.env'

if env_path.exists():
    load_dotenv(dotenv_path=env_path, override=True)
    os.environ['TRANSFORMERS_OFFLINE'] = '1'
    os.environ['HF_DATASETS_OFFLINE'] = '1'
    print(f"--- [OK] Environment loaded from: {env_path} ---")

GO_API_URL = os.getenv("GO_API_URL", "http://go-core:8080/api/v1/ai")
DB_URL = os.getenv("VECTOR_DB_URL")
CELERY_BROKER = os.getenv("CELERY_BROKER_URL", "redis://redis:6379/0")
MODEL_LOCAL_PATH = os.getenv("MODEL_LOCAL_PATH", "/app/AI_Models/vietnamese-sbert")

redis_client = redis.from_url(CELERY_BROKER, decode_responses=True)

easyocr_instance = None
model_instance = None

def get_easyocr_reader():
    global easyocr_instance
    if easyocr_instance is None:
        use_gpu = torch.cuda.is_available() and os.getenv("FORCE_CPU") != "true"
        easyocr_instance = easyocr.Reader(['vi', 'en'], gpu=use_gpu)
    return easyocr_instance

def get_model():
    global model_instance
    if model_instance is None:
        path = MODEL_LOCAL_PATH
        device = "cuda" if torch.cuda.is_available() and os.getenv("FORCE_CPU") != "true" else "cpu"
        model_instance = SentenceTransformer(path, device=device)
        if device == "cuda":
            model_instance.half()
    return model_instance

app = Celery("ai_tasks", broker=CELERY_BROKER)
app.conf.update(
    broker_connection_retry_on_startup=True,
    worker_prefetch_multiplier=1,
    task_acks_late=True,
    worker_concurrency=1
)

def clean_text(text):
    if not text: return ""
    text = re.sub(r'www\.\S+|http\S+', '', text)
    text = re.sub(r'Trang\s+\d+', '', text)
    text = re.sub(r'\s+', ' ', text).strip()
    return text

# --- [TASKS] ---

@app.task(name="analyze_mistakes", bind=True, max_retries=3)
def analyze_mistakes(self, session_id: int, message_id: int, student_id: int, trigger_type: str):
    try:
        with psycopg.connect(DB_URL) as conn:
            with conn.cursor() as cur:
                cur.execute("""
                    SELECT m.sender_role, m.content, cs.class_id, c.grade_level 
                    FROM messages m
                    JOIN chat_sessions cs ON m.session_id = cs.id
                    LEFT JOIN classes c ON cs.class_id = c.id
                    WHERE m.session_id = %s ORDER BY m.created_at DESC LIMIT 10
                """, (session_id,))
                rows = cur.fetchall()
                if not rows: return "No history"

                history = rows[::-1] 
                context_text = "\n".join([f"{r[0].upper()}: {r[1]}" for r in history])
                class_id, grade_level = rows[0][2], rows[0][3] or 6

                cur.execute("SELECT id, topic_name FROM topics WHERE grade_level = %s", (grade_level,))
                topics_rows = cur.fetchall()
                topics_list_str = "\n".join([f"ID: {t[0]} - {t[1]}" for t in topics_rows])
                
                analysis = async_to_sync(call_ai_service_to_analyze)(
                    context_text, f"{trigger_type} (Lớp {grade_level})", topics_list_str
                )

                if analysis and analysis.get("has_mistake"):
                    topic_id = analysis.get("topic_id", topics_rows[0][0] if topics_rows else 1)
                    cur.execute("""
                        INSERT INTO mistake_logs (student_id, class_id, topic_id, mistake_type, message_id, metadata)
                        VALUES (%s, %s, %s, %s, %s, %s)
                    """, (student_id, class_id, topic_id, analysis.get('mistake_type', 'Logic'), message_id, json.dumps({"reason": analysis.get("reason")})))
        return f"Done for Student {student_id}"
    except Exception as e:
        raise self.retry(exc=e, countdown=60)

@app.task(name="tasks.process_pdf", bind=True, max_retries=2)
def process_pdf(self, doc_id, file_path):
    model = get_model()
    reader = get_easyocr_reader()
    
    if not os.path.exists(file_path):
        file_name = os.path.basename(file_path)
        docker_file_path = os.path.join("/app/uploads", file_name) 
        if os.path.exists(docker_file_path):
            file_path = docker_file_path

    try:
        full_text = ""
        with fitz.open(file_path) as pdf_doc:
            for page in pdf_doc:
                page_text = page.get_text("text").strip()
                if len(page_text) < 30: 
                    pix = page.get_pixmap(matrix=fitz.Matrix(2, 2))
                    img_array = np.frombuffer(pix.samples, dtype=np.uint8).reshape(pix.h, pix.w, pix.n)
                    if pix.n == 4:
                        img_array = cv2.cvtColor(img_array, cv2.COLOR_RGBA2RGB)
                    results = reader.readtext(img_array, detail=0)
                    page_text = " ".join(results)
                full_text += page_text + "\n"

        if len(full_text.strip()) < 5: return "No Content"

        text_splitter = RecursiveCharacterTextSplitter(chunk_size=500, chunk_overlap=80)
        chunks = [clean_text(c) for c in text_splitter.split_text(full_text) if len(c.strip()) >= 50]

        with psycopg.connect(DB_URL) as conn:
            register_vector(conn)
            with conn.cursor() as cur:
                cur.execute("UPDATE documents SET processing_status = 'processing' WHERE id = %s", (doc_id,))
                embeddings = model.encode(chunks, batch_size=16)
                data = [(doc_id, c, json.dumps(e.tolist())) for c, e in zip(chunks, embeddings)]
                with cur.copy("COPY document_chunks (document_id, content, embedding) FROM STDIN") as copy:
                    for row in data: copy.write_row(row)
                cur.execute("UPDATE documents SET processing_status = 'completed' WHERE id = %s", (doc_id,))
        return True
    except Exception as e:
        with psycopg.connect(DB_URL) as conn:
            with conn.cursor() as cur:
                cur.execute("UPDATE documents SET processing_status = 'failed' WHERE id = %s", (doc_id,))
        raise self.retry(exc=e, countdown=30)

@app.task(name="tasks.generate_math_question", bind=True, max_retries=3)
def generate_math_question(
    self,
    topic_id: int,
    session_id: int,
    user_content: str,
    class_id: int = None
):
    async def _handle_generation():
        async with httpx.AsyncClient(timeout=120.0) as client:
            try:
                config_res = await client.get(f"{GO_API_URL}/config", params={"class_id": class_id})
                config_res.raise_for_status()
                ai_config = config_res.json()
            except Exception as e:
                print(f"Không lấy được config, dùng default: {e}")
                ai_config = {"detail_level": 3, "difficulty_level": 3}

            def map_diff(lvl):
                if lvl <= 2: return "easy"
                if lvl >= 4: return "hard"
                return "medium"

            difficulty = map_diff(ai_config.get("difficulty_level", 3))
            detail_level = ai_config.get("detail_level", 3)

            res = await client.get(f"{GO_API_URL}/topic-context/{topic_id}")
            res.raise_for_status()
            topic_context = res.json()

            full_content = ""
            channel_name = f"chat_stream_{session_id}"

            async for chunk in call_ai_stream_to_generate(
                topic_context=topic_context,
                difficulty=difficulty,
                detail_level=detail_level
            ):
                if chunk:
                    cleaned_chunk = clean_latex_chunk(chunk)
                    full_content += cleaned_chunk
                    redis_client.publish(channel_name, json.dumps({
                        "content": cleaned_chunk,
                        "status": "streaming",
                        "role": "assistant"
                    }, ensure_ascii=False))

            # --- Parse JSON có cấu trúc MathEngine ---
            content_to_save = full_content
            solution_to_save = ""
            steps_to_save = []
            engine_topic = ""
            engine_params = {}

            try:
                clean_json = re.sub(
                    r'^```json\s*|\s*```$', '',
                    full_content.strip(),
                    flags=re.MULTILINE
                )
                data = json.loads(clean_json)

                content_to_save = data.get("question", full_content)
                solution_to_save = data.get("solution", "")
                steps_to_save = data.get("steps", [])
                engine_topic = data.get("topic", "")
                engine_params = data.get("params", {})

                # Verify bằng MathEngine — nếu params hợp lệ thì có kết quả chính xác
                if engine_topic and engine_params:
                    from math_engine import MathEngine
                    verify_result = MathEngine.solve(engine_topic, **engine_params)
                    if verify_result.success:
                        # Bổ sung steps từ SymPy nếu LLM không đủ chi tiết
                        if len(steps_to_save) < 2:
                            steps_to_save = verify_result.steps
                        # Đính kèm kết quả SymPy vào solution để client dùng
                        solution_to_save = (
                            f"{solution_to_save}\n\n"
                            f"**Kết quả:** ${verify_result.result_latex}$"
                        ).strip()
                    else:
                        print(f"[MathEngine] Verify failed: {verify_result.error}")

            except (json.JSONDecodeError, TypeError) as e:
                print(f"[generate] JSON parse error: {e}, raw: {full_content[:200]}")
                # Fallback: giữ nguyên text tự do
                solution_to_save = "TBD"

            save_payload = {
                "session_id": int(session_id),
                "topic_id": int(topic_id),
                "user_content": user_content,
                "content": content_to_save.strip() or full_content,
                "solution": solution_to_save.strip(),
                "steps": steps_to_save,          # field mới — Go cần lưu
                "engine_topic": engine_topic,    # field mới — để client gọi lại /sympy/only
                "engine_params": engine_params,  # field mới
                "difficulty": difficulty,
                "is_final_gen": True
            }
            callback_res = await client.post(f"{GO_API_URL}/callback-save", json=save_payload)
            callback_res.raise_for_status()
            new_message_id = callback_res.json().get("id")

            redis_client.publish(channel_name, json.dumps({
                "status": "completed",
                "message_id": new_message_id,
                "content": "",
                "engine_topic": engine_topic,
                "engine_params": engine_params,
            }))
            redis_client.publish(channel_name, "[DONE]")

    try:
        return async_to_sync(_handle_generation)()
    except Exception as e:
        print(f"Error in generate_math_question: {str(e)}")
        redis_client.publish(f"chat_stream_{session_id}", json.dumps({"status": "error", "content": "Lỗi tạo đề."}))
        redis_client.publish(f"chat_stream_{session_id}", "[DONE]")
        raise self.retry(exc=e, countdown=10)

@app.task(name="tasks.update_mastery_score", bind=True, max_retries=3)
def update_mastery_score(self, student_id: int, session_id: int, user_content: str, ai_response: str, topic_id: int):
    try:
        acc_score = async_to_sync(call_ai_to_judge_performance)(user_content, ai_response)
        # Đảm bảo acc_score hợp lệ
        acc_score = max(0, min(100, int(acc_score)))

        with psycopg.connect(DB_URL) as conn:
            with conn.cursor() as cur:
                cur.execute("""
                    SELECT mastery_score FROM student_progress 
                    WHERE student_id=%s AND topic_id=%s
                    ORDER BY recorded_at DESC LIMIT 1
                """, (student_id, topic_id))
                row = cur.fetchone()
                old_mastery = float(row[0]) if row else 0.0

                # Clamp old_mastery về 0.0-1.0 phòng data cũ bị lỗi
                old_mastery = max(0.0, min(1.0, old_mastery))

                new_mastery = (old_mastery * 0.7) + (acc_score / 100.0 * 0.3)

                # Clamp kết quả cuối
                new_mastery = max(0.0, min(1.0, new_mastery))

                cur.execute("""
                    INSERT INTO student_progress (student_id, topic_id, mastery_score, recorded_at)
                    VALUES (%s, %s, %s, CURRENT_DATE)
                    ON CONFLICT (student_id, topic_id, recorded_at) 
                    DO UPDATE SET mastery_score = EXCLUDED.mastery_score
                """, (student_id, topic_id, new_mastery))
        return True
    except Exception as e:
        raise self.retry(exc=e, countdown=30)