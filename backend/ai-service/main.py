from fastapi import FastAPI, Request, HTTPException, Depends
from fastapi.responses import StreamingResponse
import os
import json
from pydantic import BaseModel
import sympy as sp
from typing import List, Optional, AsyncGenerator
from auth import verify_internal_key
import ollama

app = FastAPI()

# --- Models ---
class MathRequest(BaseModel):
    expression: str

class Message(BaseModel):
    role: str
    content: str

class ChatRequest(BaseModel):
    model: str = "qwen2.5:3b"
    messages: List[Message]
    temperature: Optional[float] = 0.7
    max_tokens: Optional[int] = 512
    stream: Optional[bool] = True  # Mặc định bật stream

# --- Configuration ---
OLLAMA_HOST = os.getenv("OLLAMA_HOST", "http://ollama:11434")
client = ollama.AsyncClient(host=OLLAMA_HOST) # Sử dụng AsyncClient để không block thread

@app.get("/health")
def health_check():
    return {"status": "ok"}

# --- Streaming Generator ---
async def ollama_stream_generator(model: str, messages: list, options: dict) -> AsyncGenerator[str, None]:
    """Hàm tạo ra luồng dữ liệu theo chuẩn SSE"""
    try:
        async for chunk in await client.chat(
            model=model,
            messages=messages,
            stream=True,
            options=options
        ):
            content = chunk['message']['content']
            if content:
                # Format theo chuẩn OpenAI stream hoặc đơn giản hóa cho EduAI
                data = json.dumps({"content": content})
                yield f"data: {data}\n\n"
        
        yield "data: [DONE]\n\n"
    except Exception as e:
        yield f"data: {json.dumps({'error': str(e)})}\n\n"

# Endpoint chuẩn OpenAI format (v1/chat/completions) - Hỗ trợ cả Stream và Normal
@app.post("/v1/chat/completions")
async def chat_completions(req: ChatRequest):
    ollama_messages = [{"role": m.role, "content": m.content} for m in req.messages]
    options = {
        "temperature": req.temperature,
        "num_predict": req.max_tokens,
    }

    # 1. Xử lý chế độ STREAM
    if req.stream:
        return StreamingResponse(
            ollama_stream_generator(req.model, ollama_messages, options),
            media_type="text/event-stream"
        )

    # 2. Xử lý chế độ NORMAL (Giữ nguyên logic cũ nhưng dùng Async)
    try:
        response = await client.chat(
            model=req.model,
            messages=ollama_messages,
            stream=False,
            options=options
        )
        return {
            "id": "chatcmpl-ollama",
            "object": "chat.completion",
            "choices": [{
                "index": 0,
                "message": {"role": "assistant", "content": response['message']['content']},
                "finish_reason": "stop"
            }],
            "usage": {
                "prompt_tokens": response.get('prompt_eval_count', 0),
                "completion_tokens": response.get('eval_count', 0),
                "total_tokens": response.get('prompt_eval_count', 0) + response.get('eval_count', 0)
            }
        }
    except Exception as e:
        raise HTTPException(status_code=500, detail=f"Ollama Error: {str(e)}")

# Giữ nguyên các hàm solve_math và chat_simple (cần chuyển sang await nếu muốn tối ưu)
@app.post("/solve")
async def solve_math(request: MathRequest, _: None = Depends(verify_internal_key)):
    try:
        expr = sp.sympify(request.expression)
        result = sp.simplify(expr) 
        return {
            "status": "success",
            "result_latex": sp.latex(result),
            "raw_result": str(result)
        }
    except Exception as e:
        return {"status": "error", "message": str(e)}