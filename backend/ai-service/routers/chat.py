from fastapi import APIRouter, Depends, HTTPException
from fastapi.responses import StreamingResponse
from pydantic import BaseModel
from typing import List, Optional
import json
from services.ai_logic import call_llm_base, client, SYSTEM_PROMPT

router = APIRouter(prefix="/v1/chat", tags=["Chat"])

class Message(BaseModel):
    role: str
    content: str

class ChatRequest(BaseModel):
    model: str = "qwen2.5:3b"
    messages: List[Message]
    stream: bool = True

async def ollama_stream_generator(model: str, messages: list):
    """Generator cho Server-Sent Events (SSE)"""
    async for chunk in await client.chat(model=model, messages=messages, stream=True):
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