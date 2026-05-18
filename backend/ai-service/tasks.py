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
from semantic_chunker import MathBookChunker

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

def _extract_retry_delay(exc_str: str, default: float = 60.0) -> float:
    """Trích retryDelay từ message lỗi Gemini."""
    m = re.search(r"retryDelay['\"]?\s*[:\s]+['\"]?(\d+)", exc_str)
    return float(m.group(1)) + 5 if m else default  # +5s buffer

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
                    # Validate topic_id: use analysis result if valid, otherwise fallback to first topic or default
                    topic_id = analysis.get("topic_id")
                    if not topic_id or topic_id <= 0:
                        topic_id = topics_rows[0][0] if topics_rows else 1
                    
                    cur.execute("""
                        INSERT INTO mistake_logs (student_id, class_id, topic_id, mistake_type, message_id, metadata)
                        VALUES (%s, %s, %s, %s, %s, %s)
                    """, (student_id, class_id, topic_id, analysis.get('mistake_type', 'Logic'), message_id, json.dumps({"reason": analysis.get("reason")})))
        return f"Done for Student {student_id}"
    except Exception as e:
        raise self.retry(exc=e, countdown=60)

@app.task(name="tasks.process_pdf", bind=True, max_retries=2)
def process_pdf(self, doc_id, file_path):
    model  = get_model()
    reader = get_easyocr_reader()
 
    # ── Resolve đường dẫn (giữ nguyên logic cũ) ──────────────────────────────
    if not os.path.exists(file_path):
        file_name        = os.path.basename(file_path)
        docker_file_path = os.path.join("/app/uploads", file_name)
        if os.path.exists(docker_file_path):
            file_path = docker_file_path
 
    try:
        # ── Bước 1: Trích text từng trang — OCR fallback giữ nguyên ─────────
        page_texts = []   # list[dict]: {page, text}
        with fitz.open(file_path) as pdf_doc:
            for i, page in enumerate(pdf_doc):
                page_text = page.get_text("text").strip()
 
                if len(page_text) < 30:
                    # Trang scan → OCR bằng EasyOCR (giữ nguyên logic cũ)
                    pix       = page.get_pixmap(matrix=fitz.Matrix(2, 2))
                    img_array = np.frombuffer(
                        pix.samples, dtype=np.uint8
                    ).reshape(pix.h, pix.w, pix.n)
                    if pix.n == 4:
                        img_array = cv2.cvtColor(img_array, cv2.COLOR_RGBA2RGB)
                    results   = reader.readtext(img_array, detail=0)
                    page_text = " ".join(results)
 
                if page_text.strip():
                    page_texts.append({"page": i + 1, "text": page_text})
 
        if not page_texts:
            return "No Content"
 
        # ── Bước 2: Semantic chunking theo chương / mục / chủ đề ─────────────
        chunker      = MathBookChunker(
            min_chars    = 150,   # chunk nhỏ hơn → gộp vào chunk liền trước
            max_chars    = 1200,  # chunk lớn hơn → tách mềm theo đoạn văn
            overlap_chars= 120,   # overlap khi tách mềm (chỉ áp dụng nội bộ section)
        )
        chunk_results = chunker._split_and_build(page_texts)
 
        if not chunk_results:
            return "No Content"
 
        # ── Bước 3: Embed + lưu DB ───────────────────────────────────────────
        # to_plain_text() = "[Chương 1 > §2 > Ví dụ]\n<nội dung>"
        # → embedding nhận được ngữ cảnh đầy đủ, tăng độ chính xác RAG
        texts      = [c.to_plain_text() for c in chunk_results]
        embeddings = model.encode(texts, batch_size=16, normalize_embeddings=True)
 
        with psycopg.connect(DB_URL) as conn:
            register_vector(conn)
            with conn.cursor() as cur:
                cur.execute(
                    "UPDATE documents SET processing_status = 'processing' WHERE id = %s",
                    (doc_id,),
                )
 
                data = [
                    (
                        doc_id,
                        clean_text(chunk.content),  # lưu content gốc (không header)
                        json.dumps(emb.tolist()),
                        chunk.chapter,
                        chunk.section,
                        chunk.topic,
                        chunk.page_start,
                        chunk.page_end,
                        chunk.chunk_index,
                    )
                    for chunk, emb in zip(chunk_results, embeddings)
                    if len(chunk.content.strip()) >= 50  # bỏ chunk quá ngắn
                ]
 
                with cur.copy(
                    "COPY document_chunks "
                    "(document_id, content, embedding, "
                    " chapter, section, topic, "
                    " page_start, page_end, chunk_index) "
                    "FROM STDIN"
                ) as copy:
                    for row in data:
                        copy.write_row(row)
 
                cur.execute(
                    "UPDATE documents SET processing_status = 'completed' WHERE id = %s",
                    (doc_id,),
                )
 
        return True
 
    except Exception as e:
        with psycopg.connect(DB_URL) as conn:
            with conn.cursor() as cur:
                cur.execute(
                    "UPDATE documents SET processing_status = 'failed' WHERE id = %s",
                    (doc_id,),
                )
        raise self.retry(exc=e, countdown=30)
        
def _is_quota_error(exc_str: str) -> bool:
    return any(kw in exc_str for kw in [
        "429", "RESOURCE_EXHAUSTED", "insufficient_quota",
        "RateLimitError", "quota", "Too Many Requests"
    ])

def _fix_latex_escapes(raw: str) -> str:
    # Fix LaTeX backslash sequences ben trong JSON string truoc khi json.loads.
    # JSON valid escapes: \\ \" \/ \n \r \t \b
    # KHONG bao gom \f vi \f = form feed nhung cung la prefix cua \frac
    # => xu ly \f rieng: neu la \frac \fbox etc thi double-escape
    result = []
    in_string = False
    i = 0
 
    while i < len(raw):
        ch = raw[i]
 
        if ch == '"' and (i == 0 or raw[i - 1] != '\\'):
            in_string = not in_string
            result.append(ch)
            i += 1
            continue
 
        if in_string and ch == '\\':
            next_ch = raw[i + 1] if i + 1 < len(raw) else ''
 
            # \f la dac biet: co the la \frac \fbox (LaTeX) hoac \f (form feed JSON)
            # Phan biet bang cach nhin ky tu tiep theo sau \fX
            if next_ch == 'f':
                # Lay them 3 ky tu de check: \fra \fbo ...
                lookahead = raw[i+2:i+5] if i+2 < len(raw) else ''
                # Neu la \frac \fbox \forall ... thi day la LaTeX -> double escape
                latex_f_commands = ('rac', 'box', 'ora', 'loa', 'lac')
                if any(lookahead.startswith(x) for x in latex_f_commands):
                    result.append('\\\\')
                    result.append(next_ch)
                    i += 2
                    continue
                # Neu khong -> giu nguyen \f (JSON form feed)
                result.append(ch)
                result.append(next_ch)
                i += 2
                continue
 
            # Cac JSON escape hop le khac: \\ \" \/ \n \r \t \b \u
            valid = set('"\\/nrtbu')
            if next_ch in valid:
                result.append(ch)
                result.append(next_ch)
                i += 2
            else:
                # LaTeX: \( \) \times \sqrt \left \right ... -> double backslash
                result.append('\\\\')
                result.append(next_ch)
                i += 2
            continue
 
        result.append(ch)
        i += 1
 
    return ''.join(result)

def _validate_and_fix_question(data: dict) -> dict:
    """
    Kiem tra va fix output sau khi parse JSON.
    Dat flag _needs_regen = True neu can viet lai.
    """
    issues = []

    # --- Fix steps format ---
    steps = data.get("steps", [])
    if steps and isinstance(steps[0], str):
        fixed_steps = []
        for i, s in enumerate(steps):
            parts = s.split(':', 1)
            title   = parts[0].strip() if len(parts) > 1 else f"Buoc {i+1}"
            content = parts[1].strip() if len(parts) > 1 else s.strip()
            fixed_steps.append({"title": title, "content": content, "latex": ""})
        data["steps"] = fixed_steps

    # --- Detect ngon ngu la trong question va solution ---
    def strip_latex(text: str) -> str:
        text = re.sub(r'\$\$[\s\S]*?\$\$', '', text)
        text = re.sub(r'\$[^$\n]*?\$', '', text)
        return text

    question = strip_latex(data.get("question", ""))
    solution = strip_latex(data.get("solution", ""))
    full_text = question + " " + solution

    # Vietnamese stopwords không dấu — tránh false positive
    _VI_STOPWORDS_NO_ACCENT = {
        'theo', 'trong', 'tren', 'duoi', 'giua', 'toan', 'tinh',
        'hinh', 'phep', 'cong', 'tru', 'nhan', 'chia', 'bang',
        'cach', 'viet', 'biet', 'dieu', 'kien', 'giai', 'bai',
        'tap', 'hop', 'phan', 'luon', 'dung', 'sach', 'thay',
        'hieu', 'nhom', 'loai', 'xuat', 'toan', 'tinh', 'soan',
    }

    # Tieng Anh: >= 2 tu dai >= 4 ky tu (bỏ qua stopwords tiếng Việt không dấu)
    english_words = [
        w for w in re.findall(r'\b[a-zA-Z]{4,}\b', full_text)
        if w.lower() not in _VI_STOPWORDS_NO_ACCENT
    ]
    if len(english_words) >= 2:
        issues.append(f"tieng_anh: {english_words[:5]}")

    # Tieng nuoc ngoai khac
    foreign_markers = [
        'dari', 'dengan', 'untuk', 'yang', 'dan',
        'de', 'la', 'les', 'des', 'une',
        'die', 'der', 'das', 'ein', 'und',
        'con', 'del', 'los', 'las', 'una',
    ]
    text_lower = full_text.lower()
    found_foreign = [w for w in foreign_markers if f' {w} ' in f' {text_lower} ']
    if found_foreign:
        issues.append(f"tieng_nuoc_ngoai: {found_foreign}")

    # Off-topic (trò chơi, xúc xắc...)
    off_topic_markers = [
        'tro choi', 'trò chơi', 'xuc xac', 'xúc xắc', 'ban co', 'bàn cờ',
        'roll', 'game', 'board', 'dice', 'spin', 'wheel',
        'qua bong', 'quả bóng', 'nham vao', 'nhắm vào',
    ]
    text_nospace = re.sub(r'\s+', ' ', full_text.lower())
    found_off = [m for m in off_topic_markers if m in text_nospace]
    if found_off:
        issues.append(f"off_topic: {found_off}")

    # FIX: số âm trong bài toán thực tế (số lượng vật không thể âm)
    question_text = data.get("question", "")
    real_world_keywords = [
        "quyển", "cuốn", "cái", "chiếc", "người", "học sinh",
        "kg", "km", " m ", "cm", "lít", "giờ", "phút",
        "đồng", "nghìn", "triệu", "điểm", "tuổi", "con",
        "quả", "hộp", "túi", "gói", "tờ", "viên",
    ]
    has_real_world = any(kw in question_text.lower() for kw in real_world_keywords)

    # Bỏ LaTeX trước khi tìm số âm để không bắt nhầm tham số trong công thức
    question_no_latex = re.sub(r'\$\$[^$]*\$\$|\$[^$\n]*\$', '', question_text)
    # Normalize unicode minus
    question_no_latex = question_no_latex.replace('\u2212', '-')
    has_negative = bool(re.search(r'[-]\s*\d+', question_no_latex))

    if has_real_world and has_negative:
        issues.append(
            "so_am_thuc_te: bài toán thực tế không nên dùng số âm cho số lượng vật/người"
        )

    data["_issues"]      = issues
    data["_needs_regen"] = len(issues) > 0

    if issues:
        print(f"[validate] Issues found: {issues}")

    return data

def _trim_context_for_small_model(context: str, max_chars: int = 600) -> str:
    """
    Nén RAG context xuống còn max_chars ký tự.
    Ưu tiên giữ câu chứa số / công thức toán.
    """
    if not context or len(context) <= max_chars:
        return context

    sentences = re.split(r'(?<=[.!?])\s+', context)
    priority = [s for s in sentences if re.search(r'\d|\\|\$|=', s)]
    normal   = [s for s in sentences if s not in priority]

    result, total = [], 0
    for s in priority + normal:
        if total + len(s) > max_chars:
            break
        result.append(s)
        total += len(s)

    return ' '.join(result) if result else context[:max_chars]

def _fetch_session_history(session_id: int, limit: int = 4) -> list[dict]:
    """
    Lấy lịch sử chat trực tiếp từ DB (không cần gọi Go API).
    Trả về list[{"role": ..., "content": ...}] theo thứ tự cũ → mới.
    """
    try:
        with psycopg.connect(DB_URL) as conn:
            with conn.cursor() as cur:
                cur.execute(
                    """
                    SELECT sender_role, content
                    FROM   messages
                    WHERE  session_id = %s
                    ORDER  BY created_at DESC
                    LIMIT  %s
                    """,
                    (session_id, limit),
                )
                rows = cur.fetchall()

        # fetchall() trả về mới → cũ, đảo lại để đúng thứ tự hội thoại
        return [
            {"role": role, "content": content}
            for role, content in reversed(rows)
        ]
    except Exception as e:
        print(f"[_fetch_session_history] DB error: {e}")
        return []

def _safe_json_loads(raw: str) -> dict:
    # Buoc 1: boc markdown fence neu co
    clean = re.sub(r'^```json\s*|\s*```$', '', raw.strip(), flags=re.MULTILINE)
 
    # Buoc 2: thu parse thang
    try:
        return json.loads(clean)
    except json.JSONDecodeError:
        pass
 
    # Buoc 3: fix LaTeX backslash roi parse lai
    try:
        fixed = _fix_latex_escapes(clean)
        return json.loads(fixed)
    except json.JSONDecodeError:
        pass
 
    # Buoc 4: fix trailing comma
    try:
        fixed2 = re.sub(r',(\s*[}\]])', r'\1', clean)
        return json.loads(fixed2)
    except json.JSONDecodeError:
        pass
 
    # Buoc 5: ket hop fix escape + trailing comma
    try:
        fixed3 = re.sub(r',(\s*[}\]])', r'\1', _fix_latex_escapes(clean))
        return json.loads(fixed3)
    except json.JSONDecodeError:
        pass
 
    return {}

async def _regenerate_with_ollama_vi(
    topic_context: dict,
    difficulty: str,
    engine_topic: str,
    bad_question: str,
    issues: list,
) -> str:
    """
    Khi phat hien loi trong output, yeu cau Ollama viet lai bai tap.
    Tra ve question text thuan tieng Viet (khong phai JSON).
    """
    import ollama as ollama_lib
 
    OLLAMA_HOST = os.getenv("OLLAMA_HOST", "http://ollama:11434")
    local_client = ollama_lib.AsyncClient(host=OLLAMA_HOST)
 
    diff_desc = {"easy": "co ban", "medium": "trung binh", "hard": "nang cao"}.get(difficulty, "trung binh")
 
    issue_desc = ", ".join(issues) if issues else "co loi khong xac dinh"
 
    system_prompt = (
        "Ban la giao vien toan THCS Viet Nam. Nhiem vu: Viet 1 bai tap toan THCS.\n"
        "YEU CAU BAT BUOC:\n"
        "- Chi dung Tieng Viet thuan tuy, KHONG co bat ky tu tieng Anh, tieng nuoc ngoai nao\n"
        "- Bai tap phai la toan hoc thuc su (so hoc, dai so, hinh hoc)\n"
        "- KHONG dung tinh huong tro choi, xuc xac, ban co, qua bong\n"
        "- Cong thuc toan dung $...$\n"
        "- Chi tra ve de bai, khong giai thich"
    )
 
    user_prompt = (
        f"Bai tap cu bi loi ({issue_desc}):\n{bad_question}\n\n"
        f"Hay viet lai 1 bai tap toan chu de '{topic_context.get('name')}' "
        f"lop {topic_context.get('grade')}, muc {diff_desc}.\n"
        f"Topic key: {engine_topic}"
    )
 
    response = await local_client.chat(
        model="qwen2.5:3b",
        messages=[
            {"role": "system", "content": system_prompt},
            {"role": "user",   "content": user_prompt},
        ],
        stream=False,
        options={"temperature": 0.1, "num_predict": 256},
    )
    return response["message"]["content"].strip()
 

async def _generate_with_ollama(
    topic_context: dict,
    difficulty: str,
    detail_level: int,
    conversation_history: list | None = None,
    rag_context: str = "",               # FIX 2: nhận RAG context từ ngoài
) -> str:
    import ollama as ollama_lib
    from services.ai_logic import get_relevant_context

    OLLAMA_HOST = os.getenv("OLLAMA_HOST", "http://ollama:11434")
    local_client = ollama_lib.AsyncClient(host=OLLAMA_HOST)

    diff_desc = {
        "easy":   "cơ bản",
        "medium": "trung bình",
        "hard":   "nâng cao",
    }.get(difficulty, "trung bình")

    topic_name  = topic_context.get("name", "toán THCS")
    topic_grade = topic_context.get("grade", 6)

    # FIX 2: nếu không có RAG context từ ngoài, tự fetch
    if not rag_context:
        try:
            rag_context = await get_relevant_context(
                f"bài tập {topic_name} lớp {topic_grade}",
                limit=3,
                min_score=0.35,          # ngưỡng thấp hơn cho fallback
            )
        except Exception as e:
            print(f"[_generate_with_ollama] RAG fetch error: {e}")
            rag_context = ""

    # FIX 4: trim RAG context trước khi inject
    trimmed_rag = _trim_context_for_small_model(rag_context, max_chars=500)

    # FIX 1 + 3: prompt chặt hơn, có few-shot, chỉ dùng số cụ thể THCS
    system_prompt = (
        "Bạn là giáo viên toán THCS Việt Nam. "
        "Tạo đúng 1 bài tập theo chủ đề được yêu cầu.\n\n"
        "QUY TẮC BẮT BUỘC:\n"
        "- Chỉ dùng Tiếng Việt thuần túy\n"
        "- Số trong bài phải là số tự nhiên hoặc nguyên nhỏ (THCS)\n"
        "- KHÔNG dùng trục số thực, tọa độ, lượng giác nếu không được yêu cầu\n"
        "- Trả về CHỈ JSON hợp lệ, không có text khác, không markdown\n\n"
        "FORMAT JSON (bắt buộc đúng schema này):\n"
        '{"topic": "<topic_key>", "question": "<đề bài, dùng $...$ cho công thức>", '
        '"params": {<số cụ thể>}, "solution": "<đáp án ngắn>", '
        '"steps": [{"title": "<tên bước>", "content": "<nội dung>", "latex": ""}]}\n\n'
        "VÍ DỤ đúng (chủ đề tập hợp):\n"
        '{"topic": "is_prime", "question": "Cho tập hợp $A = \\\\{1; 2; 3; 4; 5\\\\}$. '
        'Hãy liệt kê các phần tử của $A$ là số nguyên tố.", '
        '"params": {"n": 5}, "solution": "2, 3, 5", '
        '"steps": [{"title": "Xác định số nguyên tố", '
        '"content": "Các số nguyên tố trong A là: 2, 3, 5", "latex": ""}]}\n\n'
        + (f"TÀI LIỆU THAM KHẢO:\n{trimmed_rag}\n\n" if trimmed_rag else "")
    )

    user_prompt = (
        f"Tạo 1 bài tập chủ đề '{topic_name}' lớp {topic_grade}, "
        f"mức độ {diff_desc}. Trả về JSON hợp lệ."
    )

    # Build messages với history
    messages: list[dict] = [{"role": "system", "content": system_prompt}]

    if conversation_history:
        for m in conversation_history:
            role    = m.get("role", "")
            content = m.get("content", "").strip()
            if role in ("user", "assistant") and content:
                messages.append({
                    "role":    role,
                    "content": content[:300] + "…" if len(content) > 300 else content,
                })

    messages.append({"role": "user", "content": user_prompt})

    full_content = ""
    try:
        # FIX 1: thêm format="json" để Ollama buộc model trả về JSON
        response = await local_client.chat(
            model="qwen2.5:3b",
            messages=messages,
            stream=False,                # không cần stream cho fallback
            format="json",               # ← KEY FIX: buộc JSON output
            options={
                "temperature":    0.15,  # thấp hơn để ít hallucinate
                "num_predict":    768,
                "repeat_penalty": 1.6,
                "repeat_last_n":  256,
                "stop":           ["```", "\\documentclass"],
            },
        )
        full_content = response["message"]["content"].strip()
    except Exception as e:
        print(f"[_generate_with_ollama] Ollama error: {e}")

    return full_content

async def _handle_generation(topic_id, session_id, user_content, class_id):
    from services.ai_logic import get_relevant_context
    from services.ai_logic import clean_latex_chunk, _remove_repetitions

    async with httpx.AsyncClient(timeout=120.0) as client:

        # ── Config ────────────────────────────────────────────────────────────
        try:
            config_res = await client.get(
                f"{GO_API_URL}/config", params={"class_id": class_id}
            )
            config_res.raise_for_status()
            ai_config = config_res.json()
        except Exception as e:
            print(f"[generate] Không lấy được config: {e}")
            ai_config = {"detail_level": 3, "difficulty_level": 3}

        def map_diff(lvl):
            if lvl <= 2: return "easy"
            if lvl >= 4: return "hard"
            return "medium"

        difficulty   = map_diff(ai_config.get("difficulty_level", 3))
        detail_level = ai_config.get("detail_level", 3)

        # ── Topic context ─────────────────────────────────────────────────────
        res = await client.get(f"{GO_API_URL}/topic-context/{topic_id}")
        res.raise_for_status()
        topic_context = res.json()

        channel_name = f"chat_stream_{session_id}"

        # Fetch RAG context sớm — dùng được ở cả cloud lẫn fallback
        topic_name  = topic_context.get("name", "")
        topic_grade = topic_context.get("grade", 6)
        rag_search_query = (
            user_content.strip()
            if user_content.strip()
            else f"bài tập {topic_name} lớp {topic_grade}"
        )
        try:
            pre_fetched_rag = await get_relevant_context(
                rag_search_query,
                limit=3,
                min_score=0.40,
            )
        except Exception as e:
            print(f"[generate] Pre-fetch RAG error: {e}")
            pre_fetched_rag = ""

        # Lấy history từ DB
        conversation_history = _fetch_session_history(int(session_id), limit=4)

        # ── Gọi cloud AI ──────────────────────────────────────────────────────
        full_raw = ""
        try:
            async for chunk in call_ai_stream_to_generate(
                topic_context=topic_context,
                difficulty=difficulty,
                detail_level=detail_level,
                provider=os.getenv("AI_PROVIDER", "gemini"),
                user_content=user_content,
            ):
                full_raw += chunk

        except Exception as stream_err:
            if _is_quota_error(str(stream_err)):
                print("[Task] Cloud quota hit → fallback Ollama local")
                full_raw = await _generate_with_ollama(
                    topic_context,
                    difficulty,
                    detail_level,
                    conversation_history=conversation_history,
                    rag_context=pre_fetched_rag,
                )
            else:
                raise stream_err

        # ── Parse + validate ──────────────────────────────────────────────────
        content_to_save  = full_raw
        solution_to_save = ""
        steps_to_save    = []
        engine_topic     = ""
        engine_params    = {}

        data = _safe_json_loads(full_raw)

        if data:
            data = _validate_and_fix_question(data)

            content_to_save  = data.get("question", full_raw)
            solution_to_save = data.get("solution", "")
            steps_to_save    = data.get("steps", [])
            engine_topic     = data.get("topic", "")
            engine_params    = data.get("params", {})

            if data.get("_needs_regen"):
                print("[generate] Self-check failed → regenerating...")
                fixed = await _regenerate_with_ollama_vi(
                    topic_context=topic_context,
                    difficulty=difficulty,
                    engine_topic=engine_topic,
                    bad_question=content_to_save,
                    issues=data.get("_issues", []),
                )
                if fixed:
                    content_to_save = fixed

            if engine_topic and engine_params:
                try:
                    from math_engine import MathEngine
                    verify_result = MathEngine.solve(engine_topic, **engine_params)
                    if verify_result.success:
                        if len(steps_to_save) < 2:
                            steps_to_save = verify_result.steps
                        solution_to_save = (
                            f"{solution_to_save}\n\n"
                            f"**Kết quả:** ${verify_result.result_latex}$"
                        ).strip()
                except Exception as e:
                    print(f"[MathEngine] verify error: {e}")
        else:
            print(f"[generate] JSON parse failed | raw[:300]: {full_raw[:300]}")
            print("[generate] Retrying with strict Ollama prompt...")
            full_raw = await _generate_with_ollama(
                topic_context,
                difficulty,
                detail_level,
                rag_context=pre_fetched_rag,
            )
            data = _safe_json_loads(full_raw)
            if data:
                content_to_save  = data.get("question", "")
                solution_to_save = data.get("solution", "")
                steps_to_save    = data.get("steps", [])
                engine_topic     = data.get("topic", "")
                engine_params    = data.get("params", {})
            else:
                print("[generate] WARN: second JSON parse also failed, using raw text")
                content_to_save  = full_raw or "Không thể tạo bài tập, vui lòng thử lại."
                solution_to_save = ""

        # ── Early set Redis — ngay sau khi có content, trước khi stream ───────
        # Mục đích: học sinh có thể trả lời trước khi callback-save hoàn tất
        if content_to_save and content_to_save.strip():
            redis_client.setex(
                f"active_exercise:{session_id}",
                3600,
                json.dumps({
                    "question":      content_to_save.strip(),
                    "topic_id":      int(topic_id),
                    "engine_topic":  engine_topic,
                    "engine_params": engine_params,
                    "message_id":    None,  # chưa có, update sau callback-save
                }, ensure_ascii=False)
            )
            print(f"[generate] Early set active_exercise for session {session_id}")

        # ── Stream về client ──────────────────────────────────────────────────
        stream_text = _remove_repetitions((content_to_save or full_raw).strip())
        buffer = ""

        for word in stream_text.split(' '):
            buffer += word + ' '
            if len(buffer) >= 40 or '\n' in buffer:
                redis_client.publish(channel_name, json.dumps({
                    "content": clean_latex_chunk(buffer),
                    "status":  "streaming",
                    "role":    "assistant",
                }, ensure_ascii=False))
                buffer = ""
                await asyncio.sleep(0.01)

        if buffer.strip():
            redis_client.publish(channel_name, json.dumps({
                "content": clean_latex_chunk(buffer),
                "status":  "streaming",
                "role":    "assistant",
            }, ensure_ascii=False))

        # ── Callback save ─────────────────────────────────────────────────────
        save_payload = {
            "session_id":    int(session_id),
            "topic_id":      int(topic_id),
            "user_content":  user_content,
            "content":       (content_to_save or full_raw).strip(),
            "solution":      solution_to_save.strip(),
            "steps":         steps_to_save,
            "engine_topic":  engine_topic,
            "engine_params": engine_params,
            "difficulty":    difficulty,
            "is_final_gen":  True,
        }
        callback_res = await client.post(
            f"{GO_API_URL}/callback-save", json=save_payload
        )
        callback_res.raise_for_status()

        new_message_id = callback_res.json().get("id")

        # Update message_id vào Redis key đã set sớm ở trên
        # Giữ nguyên engine_params và các field khác
        if new_message_id:
            existing = redis_client.get(f"active_exercise:{session_id}")
            if existing:
                try:
                    ex_data = json.loads(existing)
                    ex_data["message_id"] = new_message_id
                    redis_client.setex(
                        f"active_exercise:{session_id}",
                        3600,
                        json.dumps(ex_data, ensure_ascii=False)
                    )
                except Exception as e:
                    print(f"[generate] Update message_id error: {e}")

        # ── Publish done ───────────────────────────────────────────────────────
        redis_client.publish(channel_name, json.dumps({
            "status":        "completed",
            "message_id":    new_message_id,
            "content":       "",
            "engine_topic":  engine_topic,
            "engine_params": engine_params,
        }))
        redis_client.publish(channel_name, "[DONE]")
        
@app.task(name="tasks.generate_math_question", bind=True, max_retries=1)
def generate_math_question(self, topic_id, session_id, user_content, class_id=None):
    try:
        return async_to_sync(_handle_generation)(
            topic_id, session_id, user_content, class_id
        )
    except Exception as e:
        err_str = str(e)
        print(f"[Task] Error: {err_str[:200]}")
        redis_client.publish(f"chat_stream_{session_id}", json.dumps({
            "status":  "error",
            "content": "Lỗi tạo đề, đang thử lại...",
        }))
        redis_client.publish(f"chat_stream_{session_id}", "[DONE]")
        if _is_quota_error(err_str):
            return
        raise self.retry(exc=e, countdown=30)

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