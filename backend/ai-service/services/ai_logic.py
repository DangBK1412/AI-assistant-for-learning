import logging
import os
import io
import json
import re
import unicodedata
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
from services.api_ai import call_ai_agent

MODEL_LOCAL_PATH = os.getenv("MODEL_LOCAL_PATH", "/app/AI_Models/vietnamese-sbert")
OLLAMA_HOST = os.getenv("OLLAMA_HOST", "http://ollama:11434")
VECTOR_DB_URL = os.getenv("VECTOR_DB_URL")
log = logging.getLogger(__name__)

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


async def preload_llm():
    client = ollama.AsyncClient(host="http://ollama:11434")
    await client.chat(
        model="qwen2.5:3b",
        messages=[{"role": "user", "content": "ping"}],
    )
    
async def preload_embedded_models():
    client = ollama.AsyncClient(host="http://ollama:11434")
    await client.embeddings(model="nomic-embed-text", prompt="test")
    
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
    
    result = re.sub(r'([a-zA-ZÀ-ỹ\d])([.,:;!?])([a-zA-ZÀ-ỹ])', r'\1\2 \3', result)
    result = re.sub(r'([.!?])([A-ZÀÁÂÃÈÉÊÌÍÒÓÔÕÙÚÝĂĐƠƯ])', r'\1 \2', result)
    
    return result.strip()

def _detect_output_issues(text: str) -> list[str]:
    """
    Rule-based: phát hiện lỗi nhanh, không tốn LLM call.
    Trả về list mô tả lỗi cụ thể để LLM biết cần sửa gì.
    """
    issues = []

    # Tách LaTeX block ra trước để không check nhầm ký tự trong công thức
    text_no_latex = re.sub(r'\$\$[\s\S]*?\$\$|\$[^$\n]*?\$', '', text)

    # 1. Ký tự Hán / Cyrillic lọt vào ngoài LaTeX block
    if re.search(r'[\u4e00-\u9fff\u0400-\u04ff]', text_no_latex):
        issues.append("chứa ký tự Hán hoặc Cyrillic ngoài công thức toán")

    # 2. Tiếng Anh chiếm quá nhiều (> 35% số từ ngoài LaTeX)
    english_words = re.findall(r'\b[a-zA-Z]{4,}\b', text_no_latex)
    total_words   = len(text_no_latex.split())
    if total_words > 8 and len(english_words) / total_words > 0.35:
        issues.append(
            f"quá nhiều tiếng Anh ({', '.join(english_words[:4])}...) — "
            "phải viết hoàn toàn bằng Tiếng Việt"
        )

    # 3. Dùng sai delimiter LaTeX: \( \) thay vì $ $
    if re.search(r'\\\(|\\\)', text):
        issues.append(r"dùng \( \) cho công thức — phải đổi thành $...$")

    # 4. Từ viết dính (thiếu dấu cách giữa các từ tiếng Việt)
    # Pattern: chữ thường liền ngay chữ hoa không phải viết tắt
    stuck = re.findall(
        r'[a-zắằẳẵặăâấầẩẫậđèéêếềểễệìíòóôốồổỗộơớờởỡợùúưứừửữựỳý]{2,}'
        r'[A-ZẮẰẲẴẶĂÂẤẦẨẪẬ]',
        text_no_latex
    )
    if stuck:
        issues.append(f"viết dính từ (ví dụ: {stuck[:2]}) — thêm dấu cách")

    # 5. Output quá ngắn (bị truncate hoặc model lỗi)
    if len(text.strip()) < 15:
        issues.append("nội dung quá ngắn, có thể bị cắt — cần viết đầy đủ hơn")

    return issues

async def _llm_self_correct(
    original: str,
    issues: list[str],
    model: str = "qwen2.5:3b",
) -> str:
    """
    Gọi LLM để sửa output với prompt chỉ rõ từng lỗi cụ thể.
    Không yêu cầu LLM giải thích — chỉ trả về văn bản đã sửa.
    """
    issue_lines = "\n".join(f"  • {i}" for i in issues)

    fix_prompt = (
        "Bạn là editor chuyên nghiệp. Sửa đoạn văn bên dưới theo đúng các lỗi được liệt kê.\n\n"
        f"LỖI CẦN SỬA:\n{issue_lines}\n\n"
        "QUY TẮC BẮT BUỘC:\n"
        "  • Chỉ dùng Tiếng Việt chuẩn — tuyệt đối không dùng tiếng Anh, Hán, Cyrillic\n"
        "  • Công thức toán dùng $...$ hoặc $$...$$ — không dùng \\( \\)\n"
        "  • Viết đủ dấu cách giữa các từ\n"
        "  • Giữ nguyên toàn bộ nội dung toán học, chỉ sửa ngôn ngữ và format\n"
        "  • Trả về văn bản đã sửa, không giải thích, không thêm tiêu đề\n\n"
        f"VĂN BẢN GỐC:\n{original}\n\n"
        "VĂN BẢN ĐÃ SỬA:"
    )

    local_client = ollama.AsyncClient(host=OLLAMA_HOST)
    response = await local_client.chat(
        model=model,
        messages=[{"role": "user", "content": fix_prompt}],
        stream=False,
        options={**BASE_OPTIONS, "temperature": 0.1, "num_predict": 1024},
    )
    result = response["message"]["content"].strip()
    return result if len(result) > 10 else original  # safety: không trả về rỗng

async def validate_and_self_correct(
    text: str,
    model: str = "qwen2.5:3b",
    max_rounds: int = 2,
    query: str = ""
) -> str:
    """
    Pipeline:
      Round 1: rule-based fix nhanh (không tốn LLM)
      Round 2: nếu vẫn còn lỗi → LLM tự sửa với targeted prompt
      Round 3+: dừng, trả về kết quả tốt nhất có được
    """
    for round_num in range(max_rounds):
        issues = _detect_output_issues(text)
        if not issues:
            return text  # Sạch → trả về ngay

        log.warning(
            "[SelfCorrect] Round %d — %d issue(s): %s",
            round_num + 1, len(issues), issues
        )

        # --- Rule-based fixes (instant, không tốn token) ---
        # Fix delimiter sai
        text = re.sub(r'\\\(', '$', text)
        text = re.sub(r'\\\)', '$', text)
        # Xóa ký tự Hán/Cyrillic ngoài LaTeX (hàm đã có sẵn)
        text = clean_latex_chunk(text)

        # Re-check sau rule fix
        remaining = _detect_output_issues(text)
        if not remaining:
            log.info("[SelfCorrect] Fixed by rules in round %d", round_num + 1)
            return text

        # --- LLM fix với prompt chỉ rõ lỗi còn lại ---
        try:
            corrected = await _llm_self_correct(text, remaining, model=model)
            text = corrected
        except Exception as e:
            log.error("[SelfCorrect] LLM fix error: %s", e)
            break  # Dừng, giữ nguyên text tốt nhất hiện tại
    
    if query:
        is_correct, correct_val = await _verify_math_answer(text, query)
        if not is_correct and correct_val:
            log.warning("[MathVerify] Wrong answer detected, correct = %s", correct_val)
            fix_prompt = (
                f"Câu trả lời sau có kết quả sai. Kết quả đúng là {correct_val}.\n"
                f"Hãy sửa lại câu trả lời, chỉ thay đổi phần kết quả:\n\n{text}"
            )
            text = await _llm_self_correct(text, [f"kết quả sai, đúng phải là {correct_val}"], model=model)
    
    return text

async def _llm_fix_output(
    original_output: str,
    issues: list[str],
    model: str = "qwen2.5:3b",
) -> str:
    """Gọi LLM để sửa output với prompt chỉ rõ từng lỗi."""
    issue_desc = "\n".join(f"- {i}" for i in issues)
    fix_prompt = (
        "Bạn là editor tiếng Việt chuyên nghiệp. Sửa đoạn văn sau theo đúng các yêu cầu:\n\n"
        f"LỖI CẦN SỬA:\n{issue_desc}\n\n"
        "QUY TẮC BẮT BUỘC:\n"
        "- Chỉ dùng Tiếng Việt chuẩn, KHÔNG dùng tiếng Anh/Trung/Nga\n"
        "- Công thức toán dùng $...$ hoặc $$...$$, KHÔNG dùng \\( \\)\n"
        "- Viết đầy đủ dấu cách giữa các từ\n"
        "- Giữ nguyên nội dung toán học, chỉ sửa ngôn ngữ và format\n\n"
        f"ĐOẠN VĂN GỐC:\n{original_output}\n\n"
        "ĐOẠN VĂN ĐÃ SỬA (chỉ trả về văn bản, không giải thích):"
    )
    local_client = ollama.AsyncClient(host=OLLAMA_HOST)
    response = await local_client.chat(
        model=model,
        messages=[{"role": "user", "content": fix_prompt}],
        stream=False,
        options={**BASE_OPTIONS, "temperature": 0.1, "num_predict": 1024},
    )
    return response["message"]["content"].strip()

async def validate_and_fix_output(
    text: str,
    model: str = "qwen2.5:3b",
    max_attempts: int = 2,
) -> str:
    """
    Pipeline: rule-based detect → LLM fix nếu có lỗi → re-check.
    Trả về text đã sửa (hoặc original nếu không sửa được).
    """
    for attempt in range(max_attempts):
        issues = _detect_output_issues(text)
        if not issues:
            return text  # Không có lỗi → trả về ngay

        log.warning("[OutputFix] Attempt %d, issues: %s", attempt + 1, issues)

        # Rule-based fixes nhanh trước (không tốn LLM call)
        # Fix \( \) → $ $
        text = re.sub(r'\\\(', '$', text)
        text = re.sub(r'\\\)', '$', text)
        # Fix Cyrillic/Hán ngoài LaTeX (tái dùng hàm đã có)
        text = clean_latex_chunk(text)

        # Re-check sau rule fix
        remaining = _detect_output_issues(text)
        if not remaining:
            return text

        # Vẫn còn lỗi → LLM fix với targeted prompt
        try:
            fixed = await _llm_fix_output(text, remaining, model=model)
            if fixed and len(fixed) > 10:
                text = fixed
        except Exception as e:
            log.error("[OutputFix] LLM fix error: %s", e)
            break

    return text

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

def normalize_text(text: str) -> str:
    if not text:
        return ""
    # Chuyển về dạng NFC để đồng nhất dấu (tránh lỗi cùng một chữ nhưng 2 mã unicode khác nhau)
    text = unicodedata.normalize('NFC', text.lower())
    # Chuẩn hóa i/y và các cặp từ hay gây lỗi tìm kiếm trong toán học
    replacements = {
        "luỹ": "lũy",
        "lí": "lý",
        "vi-ét": "viét",
        "viete": "viét",
        "pi-ta-go": "pythagore",
        "pitago": "pythagore"
    }
    for old, new in replacements.items():
        text = text.replace(old, new)
    return text

def extract_main_keyword(query: str) -> str:
    # 1. Chuẩn hóa query trước khi trích xuất
    norm_query = normalize_text(query)
    
    # 2. Danh sách ưu tiên (Manual Mapping)
    # Thêm các biến thể để bắt được cả khi query gõ sai
    math_map = {
        "viét": "viét", "viete": "viét",
        "lũy thừa": "lũy thừa", "luỹ thừa": "lũy thừa",
        "pythagore": "pythagore", "pitago": "pythagore",
        "ucln": "ucln", "bcnn": "bcnn",
        "hằng đẳng thức": "hằng đẳng thức",
        "số mũ": "số mũ",
        "hệ số góc": "hệ số góc",
        "tỉ lệ thức": "tỉ lệ thức"
    }
    
    for key, val in math_map.items():
        if key in norm_query:
            return val
            
    # 3. Loại bỏ stop words để tìm keyword tự động
    stop_phrases = ["cho hỏi", "là gì", "tính", "cách", "làm sao", "định nghĩa", "thế nào", "phát biểu"]
    clean_query = norm_query
    for p in stop_phrases:
        clean_query = clean_query.replace(p, "")
    
    words = re.findall(r'\w+', clean_query)
    if not words: 
        return ""
        
    # Lấy từ dài nhất (thường là danh từ riêng hoặc thuật ngữ chính)
    return max(words, key=len)

async def get_relevant_context(
    user_query: str,
    doc_id: Optional[int] = None,
    limit: int = 5,
    # THÊM: ngưỡng relevance — chunk có score thấp hơn này bị loại
    # 0.55 nghĩa là: cosine similarity phải đạt ít nhất 55% mới dùng
    min_score: float = 0.55,
) -> str:
    """
    RAG nâng cấp: Hybrid Search + Relevance Filtering.
 
    Thay đổi so với version cũ:
    - Thêm min_score threshold: loại chunk không đủ liên quan
    - Log rõ hybrid_score từng chunk để debug
    - Trả về "" nếu không có chunk nào đạt ngưỡng
      (thay vì trả về chunk tệ nhất như cũ)
    """
    try:
        import asyncio
        import numpy as np
        import psycopg
        from pgvector.psycopg import register_vector
 
        norm_query  = normalize_text(user_query)
        keyword     = extract_main_keyword(user_query)
        fts_query   = " | ".join(keyword.split()) if keyword else ""
 
        loop  = asyncio.get_event_loop()
        model = get_embed_model()
        query_embedding = await loop.run_in_executor(
            None,
            lambda: model.encode(norm_query, normalize_embeddings=True),
        )
        query_embedding = np.array(query_embedding, dtype=np.float32)
 
        with psycopg.connect(VECTOR_DB_URL) as conn:
            register_vector(conn)
            with conn.cursor() as cur:
                sql = """
                    SELECT content,
                        (1 - (embedding <=> %s::vector)) * 0.8
                        + COALESCE(
                            ts_rank_cd(
                                to_tsvector('simple', content),
                                to_tsquery('simple', %s)
                            ), 0
                          ) * 0.2
                        AS hybrid_score
                    FROM document_chunks
                    WHERE 1=1
                """
                params = [query_embedding, fts_query]
 
                if doc_id:
                    sql += " AND document_id = %s"
                    params.append(doc_id)
 
                if keyword:
                    sql += " AND ((embedding <=> %s::vector < 0.85) OR content ILIKE %s)"
                    params.extend([query_embedding, f"%{keyword}%"])
                else:
                    sql += " AND (embedding <=> %s::vector < 0.85)"
                    params.append(query_embedding)
 
                sql += " ORDER BY hybrid_score DESC LIMIT %s"
                params.append(limit)
 
                cur.execute(sql, params)
                rows = cur.fetchall()
 
        if not rows:
            return ""
 
        # ── FIX CHÍNH: lọc theo relevance score ──────────────────────────────
        relevant_chunks = []
        for content, score in rows:
            log.debug("[RAG] score=%.3f query=%r chunk=%r", score, user_query[:40], content[:60])
            if score >= min_score:
                relevant_chunks.append(content)
 
        if not relevant_chunks:
            log.info(
                "[RAG] Không có chunk nào đạt ngưỡng %.2f cho query: %r — trả về rỗng",
                min_score, user_query[:60],
            )
            return ""
 
        log.info("[RAG] %d/%d chunks đạt ngưỡng %.2f", len(relevant_chunks), len(rows), min_score)
        return "\n\n".join(relevant_chunks)
 
    except Exception as e:
        log.error("!!! RAG Search Error: %s", e)
        return ""
# --- HÀM GỌI LLM CƠ BẢN ---

async def call_llm_base(
    messages,
    model: str = "qwen2.5:3b",
    is_json: bool = False,
    provider: str = "local",
    verify: bool = False,
    query: str = "",
    # THÊM: giới hạn số token output
    # 512 đủ cho hầu hết câu trả lời toán THCS, tránh lan man
    max_tokens: int = 512,
) -> any:
    local_client = ollama.AsyncClient(host=OLLAMA_HOST)
    options = merge_options({
        "temperature":  0.1 if is_json else 0.6,   # giảm 0.7→0.6 để ít sáng tạo hơn
        "top_p":        0.8,
        "num_predict":  max_tokens,                 # ← GIỚI HẠN OUTPUT
        "stop":         ["\n\n\n", "---", "==="],   # stop sớm khi thấy separator dài
    })
 
    if provider in ["gemini", "openai"]:
        async def _ollama_fallback(msgs, js):
            resp = await local_client.chat(
                model=model, messages=msgs,
                format="json" if js else None,
                options=options,
            )
            return resp["message"]["content"]
 
        content = await call_ai_agent(
            messages, is_json=is_json,
            get_context_fn=get_relevant_context,
            ollama_fn=_ollama_fallback,
        )
    else:
        response = await local_client.chat(
            model=model, messages=messages,
            format="json" if is_json else None,
            options=options,
        )
        content = response["message"]["content"]
 
    if verify and content and isinstance(content, str):
        content = await validate_and_fix_output(content, model=model)
 
    if is_json and isinstance(content, str):
        try:
            return json.loads(content.replace("```json", "").replace("```", "").strip())
        except Exception:
            return None
    return content

def _is_context_relevant(context: str, query: str, threshold: float = 0.3) -> bool:
    """
    Kiểm tra nhanh bằng keyword overlap xem context có liên quan đến query không.
    Chạy TRƯỚC khi inject context vào system prompt.
 
    Tại sao cần:
      get_relevant_context đã lọc theo vector score, nhưng đôi khi
      chunk có score vừa đủ ngưỡng nhưng nội dung lại không khớp
      (ví dụ: cả hai đều là "toán" nhưng khác chủ đề hoàn toàn).
 
    Returns:
      True  → dùng context
      False → bỏ qua context, để LLM tự trả lời từ kiến thức sẵn có
    """
    if not context or not query:
        return False
 
    def _words(text: str) -> set:
        # Chuẩn hóa, bỏ stopword ngắn
        text = unicodedata.normalize("NFC", text.lower())
        return {w for w in re.findall(r'\w+', text) if len(w) > 2}
 
    query_words   = _words(query)
    context_words = _words(context[:800])  # chỉ check 800 char đầu cho nhanh
 
    if not query_words:
        return False
 
    overlap  = query_words & context_words
    score    = len(overlap) / len(query_words)
 
    log.debug(
        "[ContextRelevance] score=%.2f overlap=%s query=%r",
        score, list(overlap)[:5], query[:50],
    )
    return score >= threshold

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

    # Mặc định gọi qua provider="local"
    result = await call_llm_base(messages, is_json=True, verify=True, query=context_text)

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
    detail_level: int = 3,
    provider: str = "gemini",  # Tuỳ chọn API cho stream: "gemini", "openai", "local"
    user_content: str = ""  # Thêm user_content để detect topic
):
    # Nếu có user_content, dùng nó để RAG detect topic thay vì topic_context
    if user_content:
        search_query = user_content
    else:
        search_query = f"Bài tập {topic_context.get('name')} lớp {topic_context.get('grade')}"
    rag_context = await get_relevant_context(search_query)

    # Kiểm chứng và viết lại RAG context cho hợp lý
    if rag_context.strip():
        summarize_prompt = (
            "Bạn là chuyên gia toán học THCS Việt Nam. Tóm tắt và viết lại nội dung sau cho ngắn gọn, chính xác, loại bỏ hoàn toàn thông tin sai, không liên quan, hoặc hallucination. "
            "Chỉ giữ lại kiến thức toán học chuẩn THCS Việt Nam, định nghĩa đúng, ví dụ thực tế. "
            "Loại bỏ: lịch sử, văn hóa, ví dụ không thực tế, phép tính sai, thông tin không liên quan đến toán. "
            "Ngôn ngữ: Tiếng Việt.\n\n"
            f"Nội dung gốc:\n{rag_context}\n\n"
            "Tóm tắt hợp lý:"
        )
        rag_context = await call_llm_base([{"role": "user", "content": summarize_prompt}], is_json=False, verify=True)
        rag_context = rag_context.strip() if rag_context else ""

    # Detect topic từ RAG context thay vì map cứng
    async def extract_topic_from_user_input(user_query: str) -> Optional[str]:
        """Thử trích topic trực tiếp từ user input trước"""
        from math_engine import MathEngine
        available_topics = MathEngine.list_topics()
        
        # Chuẩn hóa query
        query_lower = user_query.lower()
        
        # Check xem query có chứa tên topic nào không (direct substring match)
        for topic in available_topics:
            if topic.lower() in query_lower or topic.replace("_", " ").lower() in query_lower:
                return topic
        
        return None

    async def classify_topic_from_rag(context: str, user_input: str) -> str:
        from math_engine import MathEngine
        available_topics = MathEngine.list_topics()
        
        # Cố gắng extract trực tiếp từ user input trước
        direct_topic = await extract_topic_from_user_input(user_input)
        if direct_topic:
            return direct_topic
        
        # Fallback: sử dụng RAG + LLM
        if not context:
            return "evaluate"
        
        prompt = (
            f"Dựa vào context sau, suggest topic key phù hợp nhất từ list: {', '.join(available_topics)}\n"
            f"Context: {context[:1000]}\n"
            "Trả về chỉ key, không giải thích."
        )
        result = await call_llm_base([{"role": "user", "content": prompt}], is_json=False, verify=True)
        result = result.strip()
        if result in available_topics:
            return result
        return "evaluate"

    engine_topic = await classify_topic_from_rag(rag_context, user_content)

    diff_desc = {"easy": "cơ bản", "medium": "trung bình", "hard": "nâng cao"}.get(difficulty, "trung bình")

    system_prompt = (
        "Bạn là giáo viên toán THCS Việt Nam. Tạo 1 bài tập toán học chuẩn THCS và trả về JSON hợp lệ theo schema sau:\n\n"
        '{\n'
        '  "topic": "<math_engine_topic_key>",\n'
        '  "question": "<đề bài dạng markdown, công thức dùng $...$ hoặc $$...$$>",\n'
        '  "params": {<tham số cụ thể để tính, ví dụ a:2, b:-5, c:3>},\n'
        '  "solution": "<lời giải tổng quát một dòng>",\n'
        '  "steps": [\n'
        '    {"title": "<tên bước ngắn>", "content": "<nội dung bước>", "latex": "<LaTeX hoặc rỗng tương ứng>"}\n'
        '  ]\n'
        '}\n\n'
        '- Công thức LaTeX PHẢI dùng $...$ hoặc $$...$$, TUYỆT ĐỐI KHÔNG dùng \\( \\) hay \\[ \\]\n'
        f'TOPIC KEY BẮT BUỘC: "{engine_topic}"\n'
        f'PARAMS SCHEMA cho topic này:\n{_get_params_schema(engine_topic)}\n\n'
        f'TÀI LIỆU THAM KHẢO:\n{rag_context}\n\n'
        "QUY TẮC:\n"
        "- Chỉ dùng Tiếng Việt\n"
        "- params phải là số cụ thể, KHÔNG dùng biến\n"
        '- "latex" trong steps dùng cú pháp LaTeX thuần, không bọc $\n'
        "- Quan trọng: Trả về CHỈ JSON hợp lệ, không có text khác, không markdown, không backtick\n"
        "- KHÔNG hallucinate: Chỉ tạo bài tập toán học thực tế THCS, không dùng ví dụ trò chơi, lịch sử, văn hóa, hoặc phép tính sai\n"
        "- Bài tập phải liên quan trực tiếp đến chủ đề được chỉ định"
    )

    user_prompt = (
        f"Tạo bài tập chủ đề '{topic_context.get('name')}' "
        f"lớp {topic_context.get('grade')}, mức {diff_desc}."
    )

    # --- HÀM GENERATOR QUẢN LÝ LUỒNG TỪ API ---
    async def stream_generator():
        if provider == "gemini":
            from google import genai as google_genai
            from google.genai import types

            client = google_genai.Client(api_key=os.getenv("GEMINI_API_KEY"))
            gemini_prompt = f"{system_prompt}\n\nNhiệm vụ: {user_prompt}"

            try:
                async for chunk in await client.aio.models.generate_content_stream(
                    model="gemini-2.0-flash",
                    contents=gemini_prompt,
                    config=types.GenerateContentConfig(
                        temperature=0.2,
                        response_mime_type="text/plain",
                    ),
                ):
                    if chunk.text:
                        yield chunk.text

            except Exception as e:
                if "429" in str(e) or "RESOURCE_EXHAUSTED" in str(e):
                    raise  # bubble up để task fallback Ollama
                raise

        elif provider == "openai":
            # Xử lý gọi OpenAI API
            from openai import AsyncOpenAI
            client = AsyncOpenAI(api_key=os.getenv("OPENAI_API_KEY"))
            response = await client.chat.completions.create(
                model="gpt-4o-mini",
                messages=[
                    {"role": "system", "content": system_prompt},
                    {"role": "user", "content": user_prompt},
                ],
                temperature=0.2,
                top_p=0.85,
                stream=True
            )
            async for chunk in response:
                content = chunk.choices[0].delta.content
                if content:
                    yield content

        else:
            # Fallback về local Ollama (Giữ nguyên logic cũ của bạn)
            local_client = ollama.AsyncClient(host=OLLAMA_HOST)
            stream = await local_client.chat(
                model="qwen2.5:3b",
                messages=[
                    {"role": "system", "content": system_prompt},
                    {"role": "user", "content": user_prompt},
                ],
                options=merge_options({
                    "temperature": 0.2,
                    "top_p": 0.85,
                    "num_predict": 1024,
                    "stop": ["```", "\\documentclass"],
                }),
                stream=True,
            )
            async for part in stream:
                if part and 'message' in part and part['message']['content']:
                    yield part['message']['content']

    full_response = ""
    async for chunk in stream_generator():
        full_response += chunk

    if full_response.strip():
        # Tự kiểm chứng output trước khi gửi
        try:
            exercise_data = json.loads(full_response.strip())
            if await verify_exercise_output(exercise_data):
                yield full_response
            else:
                # Nếu không pass verify, regenerate hoặc yield error
                yield json.dumps({"error": "Bài tập không chính xác, vui lòng thử lại."})
        except json.JSONDecodeError:
            yield json.dumps({"error": "Output không phải JSON hợp lệ."})


async def verify_exercise_output(exercise_data: dict) -> bool:
    """Kiểm chứng bài tập có chính xác không bằng cách so sánh với MathEngine."""
    from math_engine import MathEngine
    
    topic = exercise_data.get("topic")
    params = exercise_data.get("params", {})
    solution = exercise_data.get("solution", "").strip().lower()
    
    if not topic or not params:
        return False
    
    # Gọi MathEngine để solve
    solver_result = MathEngine.solve(topic, **params)
    if not solver_result.success:
        return False
    
    # So sánh result với solution (đơn giản: kiểm tra xem result có trong solution không)
    result_str = str(solver_result.result).lower()
    if result_str in solution or solution in result_str:
        return True
    
    # Cho phép một số topic không cần so sánh chính xác (như geometry)
    flexible_topics = ["geometry_2d", "triangle_check", "pythagorean", "circle", "solid"]
    if topic in flexible_topics:
        return True
    
    return False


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

    # Mặc định gọi qua provider="local"
    result = await call_llm_base(messages, verify=True, query=user_content + " " + ai_response)
    try:
        score_match = re.search(r'\b(\d{1,3})\b', str(result))
        score = int(score_match.group(1)) if score_match else 50
        return max(0, min(100, score))
    except:
        return 50  # Điểm trung bình nếu parsing lỗi

async def _verify_math_answer(text: str, query: str) -> tuple[bool, str]:
    """
    Dùng MathEngine để kiểm tra kết quả số trong câu trả lời.
    Trả về (is_correct, correct_value_or_empty).
    """
    from neural_symbolic import NeuralSymbolicSolver
    solver = NeuralSymbolicSolver()
    
    # Parse intent để biết topic và params
    intent = await solver._parse_intent(query)
    if not intent or not intent.get("sympy_topic"):
        return True, ""  # Không verify được → cho qua
    
    topic = intent["sympy_topic"]
    params = intent.get("sympy_params", {})
    
    from math_engine import MathEngine
    result = MathEngine.solve(topic, **params)
    if not result.success:
        return True, ""
    
    # Tìm số trong câu trả lời của LLM
    import re
    numbers_in_answer = re.findall(r'\b\d+(?:[.,]\d+)?\b', text)
    correct_str = str(result.result)
    
    # Kiểm tra kết quả đúng có xuất hiện trong câu trả lời không
    if any(n == correct_str or n.replace(',', '.') == correct_str 
           for n in numbers_in_answer):
        return True, ""
    
    return False, correct_str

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

    # Mặc định gọi qua provider="local"
    result = await call_llm_base(messages, model=model, is_json=True, verify=True, query="giải toán từ hình ảnh")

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