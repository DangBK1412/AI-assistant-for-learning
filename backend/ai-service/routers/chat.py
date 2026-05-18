from __future__ import annotations

import asyncio
from collections import defaultdict
from datetime import datetime
import io
import json
import logging
import os
import re
from typing import List, Optional

import numpy as np
import ollama
from fastapi import APIRouter, HTTPException, UploadFile, File
from fastapi.responses import StreamingResponse
from PIL import Image
from pydantic import BaseModel

from services.ai_logic import (
    BASE_OPTIONS,
    call_ai_to_solve_with_vision,
    call_llm_base,
    extract_main_keyword,
    get_relevant_context,
    get_embed_model,
    VECTOR_DB_URL,
)
from services.api_ai import call_ai_agent
from services.math_agent import MathAgent

_rate_limit: dict = defaultdict(list)
_RATE_WINDOW = 60
_RATE_MAX    = 10

log = logging.getLogger(__name__)


def _check_rate_limit(session_id: str) -> bool:
    now = datetime.now().timestamp()
    hits = [t for t in _rate_limit[session_id] if now - t < _RATE_WINDOW]
    _rate_limit[session_id] = hits
    if len(hits) >= _RATE_MAX:
        return False
    _rate_limit[session_id].append(now)
    return True


DEFAULT_SYSTEM_PROMPT = (
    "Bạn là trợ lý học tập EduAI. "
    "Hãy giải bài tập toán THCS chi tiết bằng LaTeX. "
    "QUAN TRỌNG: Luôn viết đầy đủ dấu cách giữa các từ tiếng Việt. "
    "Không được viết dính các từ lại với nhau."
)

router = APIRouter(prefix="/v1/chat", tags=["Chat"])


# ---------------------------------------------------------------------------
# Schemas
# ---------------------------------------------------------------------------

class Message(BaseModel):
    role: str
    content: str


class ChatRequest(BaseModel):
    model: str = "qwen2.5:3b"
    messages: List[Message]
    stream: bool = True
    session_id: Optional[int] = None
    class_id: Optional[int] = None
    provider: str = "local"

class ClassifyRequest(BaseModel):
    prompt: str
    model: str = "qwen2.5:3b"


class TopicClassifyRequest(BaseModel):
    user_content: str
    topics: list  # [{"id": 1, "name": "Ước và bội"}, ...]


# ---------------------------------------------------------------------------
# Helpers
# ---------------------------------------------------------------------------

def _build_ollama_messages(
    system_prompt: str,
    user_messages: List[Message],
) -> list:
    result = [{"role": "system", "content": system_prompt}]
    result += [{"role": m.role, "content": m.content} for m in user_messages]
    return result


def _split_messages(req: ChatRequest) -> tuple[Optional[str], List[Message]]:
    go_system: Optional[str] = None
    others: List[Message] = []
    for m in req.messages:
        if m.role == "system":
            go_system = m.content
        else:
            others.append(m)
    return go_system, others


def _get_last_user_query(messages: List[Message]) -> str:
    for m in reversed(messages):
        if m.role == "user":
            return m.content
    return ""


async def _ollama_stream_generator(
    model: str,
    messages: list,
    temperature: float = 0.7,
):
    local_client = ollama.AsyncClient(
        host=os.getenv("OLLAMA_HOST", "http://ollama:11434")
    )
    stream = await local_client.chat(
        model=model,
        messages=messages,
        stream=True,
        options={**BASE_OPTIONS, "temperature": temperature, "top_p": 0.9},
    )

    buffer = ""

    async for chunk in stream:
        chunk_content = chunk["message"]["content"]
        if not chunk_content:
            continue

        buffer += chunk_content

        while True:
            cut = -1
            for i in range(len(buffer) - 1, -1, -1):
                if buffer[i] in (' ', '\n', '\t'):
                    cut = i + 1
                    break

            if cut <= 0:
                break

            to_send = buffer[:cut]
            buffer = buffer[cut:]

            yield f"data: {json.dumps({'content': to_send, 'status': 'streaming', 'role': 'assistant'})}\n\n"

    if buffer.strip():
        yield f"data: {json.dumps({'content': buffer, 'status': 'streaming', 'role': 'assistant'})}\n\n"

    yield "data: [DONE]\n\n"


async def _cloud_chunked_stream(answer_text: str):
    words = answer_text.split(' ')
    buffer = ""

    for word in words:
        buffer += word + ' '
        if len(buffer) >= 40 or '\n' in buffer:
            yield f"data: {json.dumps({'content': buffer, 'status': 'streaming'})}\n\n"
            buffer = ""
            await asyncio.sleep(0.01)

    if buffer.strip():
        yield f"data: {json.dumps({'content': buffer, 'status': 'streaming'})}\n\n"

    yield "data: [DONE]\n\n"


# ---------------------------------------------------------------------------
# Keyword map cho classify topic
# ---------------------------------------------------------------------------

_TOPIC_KEYWORD_MAP = {
    "ước và bội":              ["ước", "bội"],
    "ước chung lớn nhất":      ["ước chung", "ucln", "gcd"],
    "bội chung nhỏ nhất":      ["bội chung", "bcnn", "lcm"],
    "số nguyên tố":            ["nguyên tố", "hợp số"],
    "chia hết":                ["chia hết", "tính chia hết"],
    "lũy thừa":                ["lũy thừa", "mũ"],
    "phân số":                 ["phân số", "tử số", "mẫu số"],
    "phần trăm":               ["phần trăm", "tỉ lệ"],
    "phương trình bậc nhất":   ["phương trình bậc nhất", "phương trình"],
    "phương trình bậc hai":    ["phương trình bậc hai", "nghiệm"],
    "bất phương trình":        ["bất phương trình"],
    "hàm số":                  ["hàm số", "đồ thị"],
    "hằng đẳng thức":          ["hằng đẳng thức"],
    "đa thức":                 ["đa thức", "đơn thức"],
    "căn bậc hai":             ["căn bậc hai", "căn thức"],
    "hệ phương trình":         ["hệ phương trình"],
    "tam giác":                ["tam giác"],
    "hình học":                ["diện tích", "chu vi", "hình chữ nhật", "hình tròn", "hình vuông"],
    "định lý pythagore":       ["pytago", "pythagore", "pythagorean"],
    "đường tròn":              ["đường tròn", "bán kính", "đường kính"],
    "thể tích":                ["thể tích", "hình trụ", "hình nón", "hình cầu"],
    "xác suất":                ["xác suất"],
    "thống kê":                ["thống kê", "trung bình cộng"],
    "lượng giác":              ["sin", "cos", "tan", "lượng giác"],
    "tỉ lệ thức":              ["tỉ lệ thức", "tỉ số"],
    "số nguyên":               ["số nguyên âm", "số nguyên dương", "tập hợp số nguyên"],
    "tập hợp":                 ["tập hợp", "phần tử", "tập con"],
}

_STOPWORDS = {
    'và', 'của', 'trong', 'các', 'một', 'là', 'bài', 'tập',
    'về', 'cho', 'tôi', 'em', 'hãy', 'tạo', 'giải', 'bài',
    'toán', 'lớp', 'mức', 'độ', 'có', 'thể', 'được', 'với',
}


# ---------------------------------------------------------------------------
# POST /completions
# ---------------------------------------------------------------------------

@router.post("/completions")
async def chat_completions(req: ChatRequest):
    go_system, user_messages = _split_messages(req)
    base_system = go_system or DEFAULT_SYSTEM_PROMPT

    last_user = _get_last_user_query(user_messages)
    session_key = last_user[:50]
    if not _check_rate_limit(session_key):
        async def _throttle():
            msg = json.dumps({
                "content": "Bạn đang gửi quá nhiều tin nhắn. Vui lòng đợi 1 phút.",
                "status": "error"
            })
            yield f"data: {msg}\n\n"
            yield "data: [DONE]\n\n"
        return StreamingResponse(_throttle(), media_type="text/event-stream")

    user_query = _get_last_user_query(user_messages)
    from services.ai_logic import _is_context_relevant
    search_query = extract_main_keyword(user_query) or user_query
    rag_context  = await get_relevant_context(search_query, limit=3)

    if rag_context and _is_context_relevant(rag_context, user_query):
        # Cắt context nếu quá dài (tránh làm loãng system prompt)
        trimmed = rag_context[:1200]
        final_system = (
            f"{base_system}\\n\\n"
            f"KIẾN THỨC LIÊN QUAN:\\n{trimmed}\\n"
            "Dùng kiến thức trên nếu phù hợp. KHÔNG bịa thêm thông tin."
        )
    else:
        final_system = base_system

    ollama_messages = _build_ollama_messages(final_system, user_messages)

    if req.stream:
        return StreamingResponse(
            _ollama_stream_generator(req.model, ollama_messages),
            media_type="text/event-stream",
        )

    result = await call_llm_base(ollama_messages, model=req.model, provider="local")
    return {"choices": [{"message": {"role": "assistant", "content": result}}]}


# ---------------------------------------------------------------------------
# POST /classify (legacy - giu lai de khong break API cu)
# ---------------------------------------------------------------------------

@router.post("/classify")
async def classify_topic(req: ClassifyRequest):
    local_client = ollama.AsyncClient(
        host=os.getenv("OLLAMA_HOST", "http://ollama:11434")
    )
    try:
        response = await local_client.chat(
            model=req.model,
            messages=[{"role": "user", "content": req.prompt}],
            stream=False,
            options={
                "temperature": 0,
                "num_predict": 10,
                "stop": ["\n", "."],
            },
        )
        raw_content = response["message"]["content"].strip()
        log.info("[Classify] raw output: %r", raw_content)

        numbers = re.findall(r"\d+", raw_content)
        final_id = numbers[0] if numbers else "0"

        return {"choices": [{"message": {"role": "assistant", "content": final_id}}]}

    except Exception as e:
        log.error("[Classify] Error: %s", e)
        raise HTTPException(status_code=500, detail=str(e))


# ---------------------------------------------------------------------------
# POST /classify-topic-rag (moi - thay the /classify)
# ---------------------------------------------------------------------------

@router.post("/classify-topic-rag")
async def classify_topic_rag(req: TopicClassifyRequest):
    """
    Classify topic bang 2 tang:
    1. Keyword match nhanh (khong can LLM, khong can embed)
    2. RAG vector search tren document_chunks neu keyword khong du ro
    """
    import psycopg
    from pgvector.psycopg import register_vector

    user_content = req.user_content.strip()
    topics = req.topics  # [{"id": int, "name": str}, ...]

    if not user_content or not topics:
        fallback_id = topics[0]["id"] if topics else 1
        return {"topic_id": fallback_id, "method": "fallback_empty"}

    content_lower = user_content.lower()

    # --- Tang 1: Keyword match ---
    best_topic_id = None
    best_score = 0

    for topic in topics:
        topic_name_lower = topic["name"].lower()
        score = 0

        # Direct match: ten topic xuat hien nguyen trong user content
        if topic_name_lower in content_lower:
            score += 10

        # Keyword map match
        for kw_group, fragments in _TOPIC_KEYWORD_MAP.items():
            if kw_group in content_lower:
                for frag in fragments:
                    if frag in topic_name_lower:
                        score += 5
                        break

        # Partial word overlap (bo stopwords)
        topic_words = set(topic_name_lower.split()) - _STOPWORDS
        content_words = set(content_lower.split()) - _STOPWORDS
        meaningful_overlap = topic_words & content_words
        score += len(meaningful_overlap) * 2

        if score > best_score:
            best_score = score
            best_topic_id = topic["id"]

    # Keyword match du tot -> tra ve ngay
    if best_score >= 5 and best_topic_id:
        log.info(
            "[classify-topic-rag] Keyword match: topic_id=%d score=%d",
            best_topic_id, best_score
        )
        return {"topic_id": best_topic_id, "method": "keyword_match", "score": best_score}

    # --- Tang 2: RAG vector search ---
    try:
        loop = asyncio.get_event_loop()
        model = get_embed_model()

        query_embedding = await loop.run_in_executor(
            None,
            lambda: model.encode(user_content, normalize_embeddings=True)
        )
        query_embedding = np.array(query_embedding, dtype=np.float32)

        db_url = VECTOR_DB_URL or os.getenv("VECTOR_DB_URL")

        with psycopg.connect(db_url) as conn:
            register_vector(conn)
            with conn.cursor() as cur:
                cur.execute(
                    "SELECT content FROM document_chunks "
                    "ORDER BY embedding <=> %s::vector LIMIT 5",
                    (query_embedding,)
                )
                rows = cur.fetchall()

        if not rows:
            log.warning("[classify-topic-rag] No RAG chunks found")
            return {
                "topic_id": best_topic_id or topics[0]["id"],
                "method": "fallback_no_chunks"
            }

        rag_text = " ".join(r[0] for r in rows).lower()

        # So sanh RAG context voi tung topic
        rag_best_id = None
        rag_best_score = 0

        for topic in topics:
            topic_name_lower = topic["name"].lower()
            topic_words = [w for w in topic_name_lower.split() if len(w) > 2 and w not in _STOPWORDS]

            score = sum(1 for w in topic_words if w in rag_text)

            if topic_name_lower in rag_text:
                score += 5

            if score > rag_best_score:
                rag_best_score = score
                rag_best_id = topic["id"]

        # Ket hop: keyword co ket qua thi uu tien keyword, RAG la fallback
        final_id = best_topic_id if best_score > 0 else (rag_best_id or topics[0]["id"])
        method = "keyword+rag" if best_score > 0 else "rag_only"

        log.info(
            "[classify-topic-rag] Result: topic_id=%d method=%s kw=%d rag=%d",
            final_id, method, best_score, rag_best_score
        )
        return {"topic_id": final_id, "method": method}

    except Exception as e:
        log.error("[classify-topic-rag] RAG error: %s", e)
        return {
            "topic_id": best_topic_id or topics[0]["id"],
            "method": "fallback_rag_error"
        }


# ---------------------------------------------------------------------------
# POST /agent
# ---------------------------------------------------------------------------

@router.post("/agent")
async def chat_agent(req: ChatRequest):
    system_messages = [m for m in req.messages if m.role == "system"]
    user_messages   = [m for m in req.messages if m.role != "system"]

    last_user_msg = _get_last_user_query(user_messages)
    if not last_user_msg:
        return {"error": "No user query found"}

    if not _check_rate_limit(last_user_msg[:50]):
        return {"error": "Rate limit exceeded"}

    is_gen_mode = False
    if system_messages:
        sys_content = system_messages[0].content.lower()
        if any(kw in sys_content for kw in ["chấm bài", "cham bai", "nhận xét"]):
            is_gen_mode = True

    # Truyền list[dict] thẳng, KHÔNG join thành string
    conversation_history = [
        {"role": m.role, "content": m.content}
        for m in req.messages  # giữ cả system để MathAgent biết context
    ]

    agent = MathAgent()
    result = await agent.process_query(
        user_input=last_user_msg,
        conversation_history=conversation_history,
        is_grading_mode=is_gen_mode,
        session_id=req.session_id,
        class_id=req.class_id,
        provider=req.provider,
    )

    return {
        "response":     result["response"],
        "action_taken": result["action_taken"],
    }
    
# ---------------------------------------------------------------------------
# POST /solve-image
# ---------------------------------------------------------------------------

@router.post("/solve-image")
async def solve_image(image: UploadFile = File(...)):
    content_type = image.content_type or ""
    if not content_type.startswith("image/"):
        raise HTTPException(
            status_code=400,
            detail=f"Chỉ chấp nhận file ảnh, nhận được: {content_type}",
        )

    image_bytes = await image.read()

    try:
        img = Image.open(io.BytesIO(image_bytes))
        img.verify()
    except Exception:
        raise HTTPException(status_code=400, detail="File ảnh không hợp lệ hoặc bị hỏng.")

    try:
        result = await call_ai_to_solve_with_vision(image_bytes)
    except Exception as e:
        log.error("[/solve-image] Vision pipeline error: %s", e)
        raise HTTPException(status_code=500, detail="Lỗi xử lý ảnh, vui lòng thử lại.")

    if not result:
        raise HTTPException(status_code=500, detail="AI không thể phân tích hình ảnh.")

    return {
        "detected_text": result.get("detected_text", "Không thể trích xuất nội dung"),
        "solution":      result.get("solution", "Không có lời giải cụ thể"),
        "steps":         result.get("steps", []),
    }