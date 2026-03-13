from fastapi import FastAPI, Request, HTTPException, Depends
import os
from pydantic import BaseModel
import sympy as sp
from typing import List
from auth import verify_internal_key

app = FastAPI()

class MathRequest(BaseModel):
    expression: str

class Message(BaseModel):
    role: str
    content: str

class ChatRequest(BaseModel):
    model: str
    messages: List[Message]
    temperature: float = 0.7
    max_tokens: int = 512
    
INTERNAL_SERVICE_KEY = os.getenv("AI_INTERNAL_SERVICE_KEY", "default-secret")

@app.get("/health")
def health_check():
    return {"status": "ok"}

@app.post("/solve")
async def solve_math(
    request: MathRequest,
    _: None = Depends(verify_internal_key)
):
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

@app.post("/v1/chat/completions")
async def chat(req: ChatRequest):
    # TODO: gọi model thật
    return {
        "id": "chatcmpl-001",
        "object": "chat.completion",
        "choices": [
            {
                "index": 0,
                "message": {
                    "role": "assistant",
                    "content": "Hello from AI service"
                },
                "finish_reason": "stop"
            }
        ],
        "usage": {
            "prompt_tokens": 10,
            "completion_tokens": 5,
            "total_tokens": 15
        }
    }