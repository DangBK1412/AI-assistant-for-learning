from fastapi import FastAPI, Request, HTTPException, Depends
from fastapi.responses import StreamingResponse
import os
import json
from pydantic import BaseModel
import sympy as sp
from typing import List, Optional, AsyncGenerator
from auth import verify_internal_key
import ollama

SYSTEM_PROMPT = (
    "Bạn là trợ lý toán học EduAI. Quy tắc hiển thị:\n"
    "1. CÔNG THỨC TRONG DÒNG: Luôn viết dạng $A = B$. Tuyệt đối KHÔNG xuống dòng sau dấu $.\n"
    "2. CÔNG THỨC KHỐI: Chỉ dùng $$ khi công thức rất dài. Đặt $$ ở dòng riêng.\n"
    "3. KÝ TỰ: Chỉ dùng ký tự Latinh (a, b, c, r, h...). KHÔNG dùng ký tự lạ.\n"
    "4. NGÔN NGỮ: Giải thích ngắn gọn bằng tiếng Việt, công thức viết ngay sau dấu hai chấm."
)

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
    temperature: Optional[float] = 0.1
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
                processed_content = content.replace("\n$", " $").replace("$\n", "$ ")
                
                data = json.dumps({"content": processed_content})
                yield f"data: {data}\n\n"
        
        yield "data: [DONE]\n\n"
    except Exception as e:
        yield f"data: {json.dumps({'error': str(e)})}\n\n"

# Endpoint chuẩn OpenAI format (v1/chat/completions) - Hỗ trợ cả Stream và Normal
@app.post("/v1/chat/completions")
async def chat_completions(req: ChatRequest):
    ollama_messages = [{"role": "system", "content": SYSTEM_PROMPT}]
    
    for m in req.messages:
        ollama_messages.append({"role": m.role, "content": m.content})
        
    options = {
        "temperature": req.temperature,
        "num_predict": req.max_tokens,
        "top_p": 0.9,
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