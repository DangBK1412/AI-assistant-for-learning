import io
import os
import re
import logging

from fastapi import APIRouter, HTTPException, UploadFile, File
from fastapi.responses import StreamingResponse
import ollama
from pydantic import BaseModel
from typing import List, Optional
import json

from services.ai_logic import call_ai_to_solve_with_vision, call_llm_base, get_relevant_context, BASE_OPTIONS
from PIL import Image

log = logging.getLogger(__name__)

# Prompt mặc định — chỉ dùng khi Go KHÔNG gửi system message
DEFAULT_SYSTEM_PROMPT = "Bạn là trợ lý học tập EduAI. Hãy giải bài tập toán THCS chi tiết bằng LaTeX."

router = APIRouter(prefix="/v1/chat", tags=["Chat"])


class Message(BaseModel):
    role: str
    content: str


class ChatRequest(BaseModel):
    model: str = "qwen2.5:3b"
    messages: List[Message]
    stream: bool = True


class ClassifyRequest(BaseModel):
    prompt: str
    model: str = "qwen2.5:3b"


async def ollama_stream_generator(model: str, messages: list, temperature: float = 0.7):
    local_client = ollama.AsyncClient(host=os.getenv("OLLAMA_HOST", "http://ollama:11434"))
    stream = await local_client.chat(
        model=model,
        messages=messages,
        stream=True,
        options={**BASE_OPTIONS, "temperature": temperature, "top_p": 0.9},
    )
    async for chunk in stream:
        content = chunk['message']['content']
        if content:
            yield f"data: {json.dumps({'content': content})}\n\n"
    yield "data: [DONE]\n\n"


@router.post("/completions")
async def chat_completions(req: ChatRequest):
    # --- Tách system message do Go gửi lên (chứa config giáo viên) ---
    go_system_prompt: Optional[str] = None
    user_messages = []
    for m in req.messages:
        if m.role == "system":
            go_system_prompt = m.content  # Giữ nguyên system prompt từ Go
        else:
            user_messages.append(m)

    # Lấy query của user để RAG
    user_query = ""
    for m in reversed(user_messages):
        if m.role == "user":
            user_query = m.content
            break

    # --- RAG: bổ sung kiến thức tài liệu vào system prompt ---
    rag_context = ""
    if user_query:
        rag_context = await get_relevant_context(user_query, limit=3)

    # Ưu tiên system prompt từ Go (có config giáo viên),
    # fallback về DEFAULT nếu Go không gửi
    base_system = go_system_prompt if go_system_prompt else DEFAULT_SYSTEM_PROMPT

    if rag_context:
        final_system_prompt = (
            f"{base_system}\n\n"
            f"NGỮ CẢNH THAM KHẢO TỪ TÀI LIỆU CHUẨN:\n{rag_context}\n"
            "Lưu ý: Ưu tiên sử dụng kiến thức trong ngữ cảnh trên để giải đáp."
        )
    else:
        final_system_prompt = base_system

    # Build messages gửi sang Ollama
    ollama_messages = [{"role": "system", "content": final_system_prompt}]
    for m in user_messages:
        ollama_messages.append({"role": m.role, "content": m.content})

    if req.stream:
        return StreamingResponse(
            ollama_stream_generator(req.model, ollama_messages),
            media_type="text/event-stream"
        )

    result = await call_llm_base(ollama_messages, model=req.model)
    return {"choices": [{"message": {"role": "assistant", "content": result}}]}


@router.post("/classify")
async def classify_topic(req: ClassifyRequest):
    local_client = ollama.AsyncClient(host=os.getenv("OLLAMA_HOST", "http://ollama:11434"))
    try:
        response = await local_client.chat(
            model=req.model,
            messages=[{"role": "user", "content": req.prompt}],
            stream=False,
            options={
                "temperature": 0,
                "num_predict": 6,
                "stop": ["\n", " ", ".", ","]
            }
        )

        content = response['message']['content'].strip()
        log.info(f"[Classify] Model raw output: {repr(content)}")

        numbers = re.findall(r'\d+', content)
        final_id = numbers[0] if numbers else "0"

        return {"choices": [{"message": {"role": "assistant", "content": final_id}}]}
    except Exception as e:
        log.error(f"[Classify] Error: {e}")
        raise HTTPException(status_code=500, detail=str(e))


@router.post("/solve-image")
async def solve_math_image(image: UploadFile = File(...)):
    try:
        image_content = await image.read()
        try:
            img = Image.open(io.BytesIO(image_content))
            img.verify()
        except Exception:
            raise HTTPException(status_code=400, detail="File ảnh không hợp lệ")

        result = await call_ai_to_solve_with_vision(image_content)

        if not result:
            raise HTTPException(status_code=500, detail="AI không thể phân tích hình ảnh")

        return {
            "detected_text": result.get("detected_text", "Không thể trích xuất nội dung"),
            "solution": result.get("solution", "Không có lời giải cụ thể"),
            "steps": result.get("steps", [])
        }

    except Exception as e:
        log.error(f"[OCR] Endpoint error: {e}")
        raise HTTPException(status_code=500, detail=str(e))