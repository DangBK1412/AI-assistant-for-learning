import os
import io
import json
import re
import ollama
import psycopg
import numpy as np
import torch
import easyocr
import cv2
from PIL import Image, ImageFilter, ImageEnhance
from sentence_transformers import SentenceTransformer
from pgvector.psycopg import register_vector
from typing import Any, List, Dict, Optional

MODEL_LOCAL_PATH = os.getenv("MODEL_LOCAL_PATH", "/app/AI_Models/vietnamese-sbert")
OLLAMA_HOST = os.getenv("OLLAMA_HOST", "http://ollama:11434")
VECTOR_DB_URL = os.getenv("VECTOR_DB_URL")

_embed_model: Optional[SentenceTransformer] = None
# --- OPTIONS DÙNG CHUNG ---
BASE_OPTIONS = {
    "repeat_penalty": 1.3,
    "repeat_last_n": 128,
    "presence_penalty": 0.1,
}

def merge_options(extra: dict) -> dict:
    return {**BASE_OPTIONS, **extra}


# --- EASYOCR SINGLETON ---
# Dùng singleton để không load model mỗi lần gọi (tốn ~3-5s mỗi lần init)
_ocr_reader: Optional[easyocr.Reader] = None

def get_ocr_reader():
    global _ocr_reader
    if _ocr_reader is None:
        use_gpu = torch.cuda.is_available() and os.getenv("FORCE_CPU") != "true"

        print("USE GPU:", use_gpu)

        _ocr_reader = easyocr.Reader(
            ['vi', 'en'],
            gpu=use_gpu
        )

    return _ocr_reader

import re


async def preload_llm():
    client = ollama.AsyncClient(host="http://ollama:11434")
    await client.chat(
        model="qwen2.5:3b",
        messages=[{"role": "user", "content": "ping"}],
    )
    
async def preload_embedded_models():
    client = ollama.AsyncClient(host="http://ollama:11434")
    await client.embeddings(model="nomic-embed-text", prompt="test")
    
# ai_logic.py
def clean_latex_chunk(chunk: str) -> str:
    # Chỉ xóa Cyrillic/Hán nằm NGOÀI LaTeX block
    # Tách phần LaTeX ($...$, $$...$$) ra trước, chỉ xử lý phần text thuần
    parts = re.split(r'(\$\$[\s\S]*?\$\$|\$[^$\n]*?\$)', chunk)
    
    cleaned_parts = []
    for i, part in enumerate(parts):
        if i % 2 == 1:
            # Đây là LaTeX block → giữ nguyên, KHÔNG sanitize
            cleaned_parts.append(part)
        else:
            # Đây là text thuần → mới được phép sanitize
            part = re.sub(r'[\u4e00-\u9fff\u0400-\u04ff]+', ' ', part)
            part = re.sub(r' {2,}', ' ', part)
            cleaned_parts.append(part)
    
    result = ''.join(cleaned_parts)
    
    # Fix √{}^{14} → $\sqrt{14}$ (chỉ ngoài block nên an toàn)
    result = re.sub(r'√\{\}\^\{(\d+)\}', r'$\\sqrt{\1}$', result)
    result = re.sub(r'căn\s*\{(\d+)\}', r'$\\sqrt{\1}$', result)
    
    # Regex số lặp: chỉ áp dụng cho số <= 3 chữ số để tránh xóa năm học
    result = re.sub(r'\b(\d{1,3})\1\b', r'\1', result)
    
    return result.strip()

def preprocess_image_for_ocr(image_bytes: bytes) -> np.ndarray:
    """
    Tiền xử lý ảnh trước khi đưa vào EasyOCR:
    - Chuyển grayscale → tăng độ tương phản → sharpen → threshold
    Giúp EasyOCR đọc chính xác hơn với ảnh chụp tay, ảnh mờ.
    """
    # Đọc ảnh từ bytes
    img_array = np.frombuffer(image_bytes, dtype=np.uint8)
    img = cv2.imdecode(img_array, cv2.IMREAD_COLOR)

    if img is None:
        # Fallback dùng PIL nếu cv2 không đọc được (ảnh webp, heic...)
        pil_img = Image.open(io.BytesIO(image_bytes)).convert("RGB")
        img = cv2.cvtColor(np.array(pil_img), cv2.COLOR_RGB2BGR)

    # 1. Scale up nếu ảnh nhỏ hơn 1000px (OCR chính xác hơn với ảnh lớn)
    h, w = img.shape[:2]
    if max(h, w) > 1200:
        scale = 1200 / max(h, w)
        img = cv2.resize(img, (int(w * scale), int(h * scale)), interpolation=cv2.INTER_CUBIC)

    # 2. Chuyển grayscale
    gray = cv2.cvtColor(img, cv2.COLOR_BGR2GRAY)

    # 3. Tăng độ tương phản bằng CLAHE (tốt hơn equalizeHist cho ảnh có ánh sáng không đều)
    clahe = cv2.createCLAHE(clipLimit=2.0, tileGridSize=(8, 8))
    gray = clahe.apply(gray)

    # 4. Sharpen nhẹ để nét chữ
    kernel = np.array([[0, -1, 0], [-1, 5, -1], [0, -1, 0]])
    gray = cv2.filter2D(gray, -1, kernel)

    # 5. Adaptive threshold: xử lý tốt ảnh chụp tay với nền không đều
    binary = cv2.adaptiveThreshold(
        gray, 255,
        cv2.ADAPTIVE_THRESH_GAUSSIAN_C,
        cv2.THRESH_BINARY,
        blockSize=11, C=2
    )

    return binary


def extract_text_with_easyocr(image_bytes):
    reader = get_ocr_reader()

    img_array = np.frombuffer(image_bytes, dtype=np.uint8)
    img = cv2.imdecode(img_array, cv2.IMREAD_COLOR)

    results = reader.readtext(
        img,
        detail=1,
        paragraph=False,
        decoder='greedy'
    )

    return "\n".join([text for (_, text, conf) in results if conf >= 0.3])


def get_embed_model() -> SentenceTransformer:
    global _embed_model
    if _embed_model is None:
        device = "cuda" if torch.cuda.is_available() and os.getenv("FORCE_CPU") != "true" else "cpu"
        _embed_model = SentenceTransformer(MODEL_LOCAL_PATH, device=device)
        if device == "cuda":
            _embed_model.half()
    return _embed_model

# --- HÀM TRUY XUẤT VECTOR ---

async def get_relevant_context(user_query: str, doc_id: Optional[int] = None, limit: int = 3) -> str:
    """
    RAG: dùng cùng SentenceTransformer với process_pdf để embed query.
    Tránh lỗi embedding mismatch khi dùng 2 model khác nhau.
    """
    try:
        # Chạy encode trong thread pool để không block event loop
        import asyncio
        loop = asyncio.get_event_loop()
        model = get_embed_model()
        query_embedding = await loop.run_in_executor(
            None,
            lambda: model.encode(user_query, normalize_embeddings=True)
        )
        query_embedding = np.array(query_embedding, dtype=np.float32)

        with psycopg.connect(VECTOR_DB_URL) as conn:
            register_vector(conn)
            with conn.cursor() as cur:
                sql = "SELECT content FROM document_chunks WHERE 1=1"
                params = []
                if doc_id:
                    sql += " AND document_id = %s"
                    params.append(doc_id)
                sql += " ORDER BY embedding <=> %s::vector LIMIT %s"
                params.extend([query_embedding, limit])
                cur.execute(sql, params)
                rows = cur.fetchall()
                if not rows:
                    return ""
                return "\n".join([row[0] for row in rows])
    except Exception as e:
        print(f"!!! RAG Search Error: {e}")
        return ""

# --- HÀM GỌI LLM CƠ BẢN ---

async def call_llm_base(messages: List[Dict[str, str]], model: str = "qwen2.5:3b", is_json: bool = False) -> Any:
    local_client = ollama.AsyncClient(host=OLLAMA_HOST)
    options = merge_options({
        "temperature": 0.1 if is_json else 0.7,
        "top_p": 0.8,
        "num_predict": 1024,
    })

    try:
        response = await local_client.chat(
            model=model,
            messages=messages,
            format="json" if is_json else None,
            options=options
        )
        content = response['message']['content']
        if is_json:
            clean_content = content.replace("```json", "").replace("```", "").strip()
            return json.loads(clean_content)
        return content
    except Exception as e:
        print(f"!!! LLM Base Error: {e}")
        return None if is_json else f"Lỗi hệ thống AI: {str(e)}"


# --- CÁC HÀM NGHIỆP VỤ EDU-AI ---

async def call_ai_service_to_analyze(context_text: str, trigger_type: str, topics_context: str) -> Dict[str, Any]:
    rag_context = await get_relevant_context(context_text)

    system_prompt = (
        "Bạn là chuyên gia giáo dục Toán THCS Việt Nam.\n"
        "NGÔN NGỮ (BẮT BUỘC): Chỉ dùng Tiếng Việt. "
        "TUYỆT ĐỐI không dùng tiếng Anh, tiếng Nga, tiếng Trung.\n\n"
        f"KIẾN THỨC THAM KHẢO:\n{rag_context}\n\n"
        f"DANH SÁCH CHỦ ĐỀ HỢP LỆ:\n{topics_context}\n\n"
        "NHIỆM VỤ: Phân tích hội thoại, phát hiện lỗi sai. Trả về JSON:\n"
        "- has_mistake (bool), mistake_type (string), topic_id (int), is_solved (bool), reason (string)."
    )

    messages = [
        {"role": "system", "content": system_prompt},
        {"role": "user", "content": f"TRIGGER: {trigger_type}\nCONTEXT: {context_text}"}
    ]

    result = await call_llm_base(messages, is_json=True)

    if result:
        tid = result.get("topic_id") or result.get("topicID")
        result["topic_id"] = int(tid) if tid else 0
    return result or {"has_mistake": False, "topic_id": 0, "reason": "AI Error"}

def _clean_chunk(text: str) -> str:
    text = re.sub(r'\\(documentclass|usepackage|begin\{document\}|end\{document\})[^\n]*', '', text)
    text = re.sub(r'\\text\{([^}]*?)\)', r'\\text{\1}', text)
    text = re.sub(r'\\text\{-\}', '-', text)
    text = re.sub(r'\\text\{\s*\}', '', text)          # THÊM: xóa \text{} rỗng
    text = re.sub(r'```\w*', '', text)
    text = re.sub(r'([^\n])(##)', r'\1\n\2', text)
    text = re.sub(r'\\textcolor\{[^}]*\}\{([^}]*)\}', r'\1', text)
    text = re.sub(r'\\textbf\{([^}]*)\}', r'**\1**', text)
    text = re.sub(r'\\underline\{([^}]*)\}', r'__\1__', text)
    text = re.sub(r'\\begincase[sx]?\*?', r'\\begin{cases}', text)
    text = re.sub(r'\\endcase[sx]?\*?', r'\\end{cases}', text)
    text = re.sub(r'\\beginalign\*?', r'\\begin{align*}', text)
    text = re.sub(r'\\endalign\*?', r'\\end{align*}', text)
    text = re.sub(r'(\*\*[^*]+\*\*)([^\s\n])', r'\1 \2', text)

    # THÊM: xóa --- thừa model hay thêm vào
    text = re.sub(r'^---+\s*$', '', text)

    # THÊM: xóa \begin{cases} nội dung vô nghĩa (chỉ có số và \)
    # Nếu cases chứa ít hơn 1 \\ thì là sai
    def fix_bad_cases(m):
        content = m.group(0)
        if content.count('\\\\') < 1:
            return ''  # bỏ luôn
        return content
    text = re.sub(r'\$\$\\begin\{cases\}.*?\\end\{cases\}\$\$', fix_bad_cases, text, flags=re.DOTALL)

    return text

async def call_ai_stream_to_generate(
    topic_context: Dict[str, Any],
    difficulty: str = "medium",
    detail_level: int = 3
):
    """
    Sinh câu hỏi có cấu trúc khớp SolverResult của MathEngine:
    {
      "topic": str,          # khớp MathEngine.TOPIC_MAP key
      "question": str,       # đề bài hiển thị cho học sinh
      "params": dict,        # params để gọi MathEngine.solve(topic, **params)
      "solution": str,       # lời giải tổng quát
      "steps": [             # list[{title, content, latex}]
        {"title": str, "content": str, "latex": str}
      ]
    }
    """
    search_query = f"Bài tập {topic_context.get('name')} lớp {topic_context.get('grade')}"
    rag_context = await get_relevant_context(search_query)

    # Map topic_context sang MathEngine topic key
    TOPIC_KEY_MAP = {
        # Lớp 6
        "lũy thừa": "power", "ước bội": "divisibility", "ucln bcnn": "gcd_lcm",
        "phân số": "fraction", "phần trăm": "percentage", "hình học phẳng": "geometry_2d",
        # Lớp 7
        "căn bậc hai": "square_root", "tỉ lệ thức": "proportion",
        "đa thức": "polynomial_ops", "tam giác": "triangle_check",
        # Lớp 8
        "hằng đẳng thức": "identity", "phân thức": "rational_expr",
        "phương trình bậc nhất": "linear_eq", "hàm số bậc nhất": "linear_fn",
        "pythagore": "pythagorean",
        # Lớp 9
        "hệ phương trình": "system_linear", "bất phương trình": "linear_ineq",
        "phương trình bậc hai": "quadratic_eq", "viét": "viet",
        "lượng giác": "trig", "đường tròn": "circle", "hình không gian": "solid",
    }

    topic_name_lower = topic_context.get("name", "").lower()
    engine_topic = next(
        (v for k, v in TOPIC_KEY_MAP.items() if k in topic_name_lower),
        "evaluate"  # fallback an toàn
    )

    diff_desc = {"easy": "cơ bản", "medium": "trung bình", "hard": "nâng cao"}.get(difficulty, "trung bình")

    system_prompt = (
        "Bạn là giáo viên toán THCS. Tạo 1 bài tập và trả về JSON hợp lệ theo schema sau:\n\n"
        '{\n'
        '  "topic": "<math_engine_topic_key>",\n'
        '  "question": "<đề bài dạng markdown, công thức dùng $...$ hoặc $$...$$>",\n'
        '  "params": {<tham số cụ thể để tính, ví dụ a:2, b:-5, c:3>},\n'
        '  "solution": "<lời giải tổng quát một dòng>",\n'
        '  "steps": [\n'
        '    {"title": "<tên bước ngắn>", "content": "<nội dung bước>", "latex": "<LaTeX tương ứng hoặc rỗng>"}\n'
        '  ]\n'
        '}\n\n'
        f'TOPIC KEY BẮT BUỘC: "{engine_topic}"\n'
        f'PARAMS SCHEMA cho topic này:\n{_get_params_schema(engine_topic)}\n\n'
        f'TÀI LIỆU THAM KHẢO:\n{rag_context}\n\n'
        "QUY TẮC:\n"
        "- Chỉ dùng Tiếng Việt\n"
        "- params phải là số cụ thể, KHÔNG dùng biến\n"
        '- "latex" trong steps dùng cú pháp LaTeX thuần, không bọc $\n'
        "- Trả về JSON thuần, không markdown, không backtick"
    )

    user_prompt = (
        f"Tạo bài tập chủ đề '{topic_context.get('name')}' "
        f"lớp {topic_context.get('grade')}, mức {diff_desc}."
    )

    local_client = ollama.AsyncClient(host=OLLAMA_HOST)
    buffer = ""
    FLUSH_SIZE = 80

    stream = await local_client.chat(
        model="qwen2.5:3b",
        messages=[
            {"role": "system", "content": system_prompt},
            {"role": "user", "content": user_prompt},
        ],
        options=merge_options({
            "temperature": 0.2,      # thấp hơn để JSON ổn định
            "top_p": 0.85,
            "num_predict": 1024,
            "stop": ["```", "\\documentclass"],
        }),
        stream=True,
    )

    async for part in stream:
        if not part or 'message' not in part:
            continue
        chunk = part['message']['content']
        buffer += chunk

        while '\n' in buffer:
            line, buffer = buffer.split('\n', 1)
            cleaned = _clean_chunk(line)
            if cleaned:
                yield cleaned + '\n'
            else:
                yield '\n'

        if len(buffer) >= FLUSH_SIZE:
            last_space = buffer.rfind(' ')
            if last_space > 0 and not re.search(r'\\[a-zA-Z{]*$', buffer[:last_space]):
                yield _clean_chunk(buffer[:last_space]) + ' '
                buffer = buffer[last_space + 1:]

    if buffer.strip():
        yield _clean_chunk(buffer) + '\n'
    elif buffer:
        yield '\n'


def _get_params_schema(topic: str) -> str:
    """Trả về schema params cho từng topic để LLM biết cần điền gì."""
    schemas = {
        "power":         '{"base": int, "exponent": int}',
        "evaluate":      '{"expr_str": "biểu thức string, ví dụ: 2+3*4"}',
        "divisibility":  '{"n": int}',
        "is_prime":      '{"n": int}',
        "gcd_lcm":       '{"a": int, "b": int}',
        "fraction":      '{"a": int, "b": int, "op": "+|-|*|/", "c": int, "d": int}',
        "percentage":    '{"part": float, "whole": float}',
        "geometry_2d":   '{"shape": "rectangle|square|circle|trapezoid", "a": num, "b": num}',
        "square_root":   '{"n": "số hoặc biểu thức string"}',
        "proportion":    '{"a": num, "b": num, "c": num, "unknown_pos": 4}',
        "polynomial_ops":'{"p_str": "đa thức 1", "q_str": "đa thức 2", "op": "+|-|*"}',
        "triangle_check":'{"a": num, "b": num, "c": num}',
        "identity":      '{"identity_key": "(a+b)^2|(a-b)^2|a^2-b^2|(a+b)^3|(a-b)^3|a^3+b^3|a^3-b^3", "a_expr": str, "b_expr": str}',
        "rational_expr": '{"num_str": str, "den_str": str, "op": "simplify|+|-|*|/"}',
        "linear_eq":     '{"lhs_str": "vế trái", "rhs_str": "vế phải"}',
        "linear_fn":     '{"a": num, "b": num, "x_val": num_hoặc_null}',
        "pythagorean":   '{"a": num_hoặc_null, "b": num_hoặc_null, "c": num_hoặc_null}  # đúng 1 cái null',
        "system_linear": '{"a1":num,"b1":num,"c1":num,"a2":num,"b2":num,"c2":num}',
        "linear_ineq":   '{"lhs_str": str, "op": "<|<=|>|>=", "rhs_str": str}',
        "radical":       '{"expr_str": str}',
        "trig":          '{"angle_deg": float, "ratio": "sin|cos|tan|cot"}',
        "quadratic_eq":  '{"a": num, "b": num, "c": num}',
        "viet":          '{"a": num, "b": num, "c": num}',
        "quadratic_fn":  '{"a": num, "x_val": num_hoặc_null}',
        "circle":        '{"r": num, "chord_distance": num_hoặc_null}',
        "solid":         '{"shape": "cylinder|cone|sphere", "r": num, "h": num}',
    }
    return schemas.get(topic, '{"params": "xem MathEngine docs"}')

async def call_ai_to_judge_performance(user_content: str, ai_response: str) -> int:
    rag_context = await get_relevant_context(user_content)

    system_prompt = (
        "Bạn là giáo viên chấm bài toán THCS. Chấm điểm theo thang 0-100.\n"
        "Tiêu chí:\n"
        "- 90-100: Đúng hoàn toàn, trình bày rõ\n"
        "- 70-89: Đúng phần lớn, có thể thiếu bước\n"
        "- 50-69: Đúng một phần, có lỗi nhỏ\n"
        "- 30-49: Sai nhiều nhưng có hướng đúng\n"
        "- 0-29: Sai hoàn toàn hoặc không làm\n"
        f"ĐÁP ÁN THAM KHẢO:\n{rag_context}\n\n"
        "Chỉ trả về đúng 1 con số nguyên từ 0 đến 100, không giải thích."
    )

    messages = [
        {"role": "system", "content": system_prompt},
        {
            "role": "user",
            "content": (
                f"Bài làm của học sinh:\n{user_content}\n\n"
                f"Đáp án AI:\n{ai_response}\n\n"
                "Điểm số (0-100):"  # ← gợi ý format để model nhỏ dễ follow
            )
        }
    ]

    result = await call_llm_base(messages)
    try:
        score_match = re.search(r'\b(\d{1,3})\b', str(result))
        score = int(score_match.group(1)) if score_match else 50
        return max(0, min(100, score))
    except:
        return 50  # Điểm trung bình nếu parsing lỗi


async def call_ai_to_solve_with_vision(image_content: bytes, model: str = "qwen2.5:3b") -> Dict[str, Any]:
    """
    Pipeline 2 bước:
      1. EasyOCR ['vi', 'en'] trích xuất text từ ảnh (hỗ trợ tiếng Việt đầy đủ dấu)
      2. qwen2.5:3b nhận text đã OCR + RAG context để giải toán và trả JSON
    """
    # Bước 1: OCR bằng EasyOCR
    try:
        detected_text = extract_text_with_easyocr(image_content)
    except Exception as e:
        print(f"!!! EasyOCR Error: {e}")
        detected_text = ""

    if not detected_text.strip():
        return {
            "detected_text": "Không thể trích xuất nội dung từ ảnh",
            "solution": "",
            "steps": []
        }

    # Bước 2: RAG + LLM giải toán từ text đã OCR
    rag_context = await get_relevant_context(detected_text)

    system_prompt = (
        "Bạn là chuyên gia toán học EduAI. Học sinh gửi ảnh bài toán, hệ thống đã OCR ra text.\n"
        f"QUY CHUẨN TRÌNH BÀY:\n{rag_context}\n\n"
        "NHIỆM VỤ: Giải bài toán từ text OCR bên dưới. Trả về JSON hợp lệ:\n"
        '{"detected_text": "<text gốc từ OCR>", "solution": "<lời giải tổng quát>", '
        '"steps": [{"title": "<tên bước>", "content": "<nội dung bước, dùng LaTeX $...$>"}]}\n'
        "Ngôn ngữ: Tiếng Việt. Công thức toán bọc trong $...$."
    )

    messages = [
        {"role": "system", "content": system_prompt},
        {"role": "user", "content": f"TEXT TỪ ẢNH:\n{detected_text}"}
    ]

    result = await call_llm_base(messages, model=model, is_json=True)

    if not result:
        # Fallback: trả về ít nhất text OCR đã đọc được
        return {
            "detected_text": detected_text,
            "solution": "AI không thể phân tích bài toán này.",
            "steps": []
        }

    # Đảm bảo detected_text luôn là text từ OCR thực tế (không để model tự bịa)
    result["detected_text"] = detected_text
    return result