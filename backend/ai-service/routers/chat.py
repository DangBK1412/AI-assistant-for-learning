import os

from fastapi import APIRouter, Depends, HTTPException, Request
from fastapi.responses import StreamingResponse
import ollama
from pydantic import BaseModel
from typing import List, Optional
import json
# Đảm bảo bạn đã cập nhật hàm call_llm_base hoặc dùng client trực tiếp
from services.ai_logic import call_llm_base, SYSTEM_PROMPT 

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

async def ollama_stream_generator(model: str, messages: list):
    """Generator cho Server-Sent Events (SSE)"""
    # Fix lỗi await client.chat (đã thảo luận ở các câu trước)
    local_client = ollama.AsyncClient(host=os.getenv("OLLAMA_HOST", "http://ollama:11434"))
    stream = await local_client.chat(model=model, messages=messages, stream=True)
    async for chunk in stream:
        content = chunk['message']['content']
        if content:
            yield f"data: {json.dumps({'content': content})}\n\n"
    yield "data: [DONE]\n\n"

@router.post("/completions")
async def chat_completions(req: ChatRequest):
    ollama_messages = [{"role": "system", "content": SYSTEM_PROMPT}]
    for m in req.messages:
        ollama_messages.append({"role": m.role, "content": m.content})

    if req.stream:
        return StreamingResponse(
            ollama_stream_generator(req.model, ollama_messages),
            media_type="text/event-stream"
        )
    
    result = await call_llm_base(ollama_messages, model=req.model)
    return {"choices": [{"message": {"role": "assistant", "content": result}}]}

# --- ENDPOINT MỚI CHO GO-CORE GỌI SANG ---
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
                "num_predict": 5 # Cắt ngắn hơn nữa cho chắc
            }
        )
        
        content = response['message']['content'].strip()
        
        # Dùng Regex bên Python để chỉ lấy số, phòng trường hợp AI "lắm lời"
        import re
        numbers = re.findall(r'\d+', content)
        final_id = numbers[0] if numbers else "0"

        return {
            "choices": [{
                "message": {
                    "role": "assistant",
                    "content": final_id 
                }
            }]
        }
    except Exception as e:
        print(f"!!! Classify Error: {e}")
        raise HTTPException(status_code=500, detail=str(e))