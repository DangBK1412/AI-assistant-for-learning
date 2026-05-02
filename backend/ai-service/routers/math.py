from __future__ import annotations
import json
import asyncio
from typing import Any, Dict, List, Optional, Union

from fastapi import APIRouter, HTTPException, Query
from fastapi.responses import StreamingResponse
from pydantic import BaseModel, Field

from neural_symbolic import NeuralSymbolicSolver
from math_engine import MathEngine

ns_router = APIRouter(prefix="/v1/math", tags=["Neural-Symbolic Math"])
_solver = NeuralSymbolicSolver()


# ─────────────────────────────────────────────────────────────
# REQUEST / RESPONSE SCHEMAS
# ─────────────────────────────────────────────────────────────

class SolveRequest(BaseModel):
    question: str = Field(..., description="Câu hỏi toán học bằng tiếng Việt",
                          example="Giải phương trình 2x² - 5x + 3 = 0")
    grade: Optional[int] = Field(None, ge=6, le=9,
                                  description="Lớp học (6-9), tùy chọn")
    stream: bool = Field(False, description="Bật streaming response")

class DirectSolveRequest(BaseModel):
    topic: str = Field(..., description="Topic SymPy", example="quadratic_eq")
    params: Dict[str, Any] = Field(..., description="Tham số cho solver",
                                    example={"a": 2, "b": -5, "c": 3})
    question: Optional[str] = Field(None, description="Câu hỏi gốc (để LLM giải thích)")
    grade: Optional[int] = Field(None, ge=6, le=9)

class SolveResponse(BaseModel):
    success: bool
    mode: str
    intent: Optional[Dict] = None
    sympy_result: Optional[Dict] = None
    explanation: str
    error: str = ""


# ─────────────────────────────────────────────────────────────
# ENDPOINTS
# ─────────────────────────────────────────────────────────────

@ns_router.get("/topics", summary="Danh sách các topic SymPy hỗ trợ")
async def list_topics() -> Dict[str, List[str]]:
    """Trả về danh sách tất cả topic SymPy có thể giải chính xác."""
    return {"topics": MathEngine.list_topics()}


@ns_router.post("/solve", response_model=SolveResponse,
                summary="Giải toán Neural-Symbolic (non-streaming)")
async def solve(req: SolveRequest) -> SolveResponse:
    """
    Pipeline đầy đủ:
    1. LLM phân tích intent & trích xuất params
    2. SymPy tính chính xác
    3. LLM trình bày lời giải
    """
    if req.stream:
        raise HTTPException(
            status_code=400,
            detail="Dùng endpoint /solve/stream để nhận streaming response"
        )
    result = await _solver.solve(req.question, grade=req.grade)
    return SolveResponse(**result)


@ns_router.post("/solve/stream", summary="Giải toán Neural-Symbolic (streaming SSE)")
async def solve_stream(req: SolveRequest):
    """
    Streaming Server-Sent Events.
    Client nhận từng chunk JSON qua SSE:
      data: {"type": "intent", "content": {...}}
      data: {"type": "sympy_result", "content": {...}}
      data: {"type": "text_chunk", "content": "**Bước 1:**..."}
      data: {"type": "done", "mode": "neural_symbolic"}
    """
    async def event_generator():
        try:
            async for event in _solver.solve_stream(req.question, grade=req.grade):
                yield f"data: {json.dumps(event, ensure_ascii=False)}\n\n"
        except Exception as e:
            yield f"data: {json.dumps({'type': 'error', 'content': str(e)})}\n\n"

    return StreamingResponse(
        event_generator(),
        media_type="text/event-stream",
        headers={
            "Cache-Control": "no-cache",
            "X-Accel-Buffering": "no",
        }
    )


@ns_router.post("/solve/direct", response_model=SolveResponse,
                summary="Gọi trực tiếp SymPy solver (bỏ qua LLM parse)")
async def solve_direct(req: DirectSolveRequest) -> SolveResponse:
    """
    Khi bạn đã biết topic và params (ví dụ: từ UI có form nhập tham số),
    gọi thẳng SymPy để tính chính xác, sau đó LLM giải thích.
    """
    result = await _solver.solve(
        question=req.question or f"Giải {req.topic} với params {req.params}",
        grade=req.grade,
        force_topic=req.topic,
        force_params=req.params,
    )
    return SolveResponse(**result)


@ns_router.post("/sympy/only", summary="Chỉ gọi SymPy, không LLM (tốc độ cao nhất)")
async def sympy_only(req: DirectSolveRequest) -> Dict:
    """
    Tính chính xác bằng SymPy, không cần LLM giải thích.
    Dùng cho: batch grading, kiểm tra đáp án, tính nhanh.
    """
    result = _solver.solve_sympy_only(req.topic, **req.params)
    return result


# ─────────────────────────────────────────────────────────────
# QUICK TEST EXAMPLES (gọi từ /solve/direct)
# ─────────────────────────────────────────────────────────────

@ns_router.get("/examples", summary="Ví dụ request mẫu cho từng topic")
async def get_examples() -> Dict:
    return {
        "examples": [
            {
                "desc": "PT bậc hai (Lớp 9)",
                "endpoint": "POST /solve",
                "body": {"question": "Giải phương trình 2x² - 5x + 3 = 0", "grade": 9}
            },
            {
                "desc": "HPT 2 ẩn (Lớp 9)",
                "endpoint": "POST /solve/direct",
                "body": {
                    "topic": "system_linear",
                    "params": {"a1": 2, "b1": 1, "c1": 5, "a2": 1, "b2": -1, "c2": 1},
                    "grade": 9
                }
            },
            {
                "desc": "Định lý Viét",
                "endpoint": "POST /sympy/only",
                "body": {"topic": "viet", "params": {"a": 1, "b": -5, "c": 6}}
            },
            {
                "desc": "Hằng đẳng thức (a+b)²",
                "endpoint": "POST /sympy/only",
                "body": {
                    "topic": "identity",
                    "params": {"identity_key": "(a+b)^2", "a_expr": "2*x", "b_expr": "3"}
                }
            },
            {
                "desc": "Diện tích hình chữ nhật",
                "endpoint": "POST /sympy/only",
                "body": {
                    "topic": "geometry_2d",
                    "params": {"shape": "rectangle", "a": 8, "b": 5}
                }
            },
            {
                "desc": "ƯCLN & BCNN",
                "endpoint": "POST /sympy/only",
                "body": {"topic": "gcd_lcm", "params": {"a": 48, "b": 36}}
            },
            {
                "desc": "Hình trụ thể tích",
                "endpoint": "POST /sympy/only",
                "body": {"topic": "solid", "params": {"shape": "cylinder", "r": 3, "h": 10}}
            },
            {
                "desc": "sin(60°) chính xác",
                "endpoint": "POST /sympy/only",
                "body": {"topic": "trig", "params": {"angle_deg": 60, "ratio": "sin"}}
            },
            {
                "desc": "Bất phương trình",
                "endpoint": "POST /sympy/only",
                "body": {
                    "topic": "linear_ineq",
                    "params": {"lhs_str": "3*x - 2", "op": ">", "rhs_str": "7"}
                }
            },
            {
                "desc": "Phân số: 2/3 + 3/4",
                "endpoint": "POST /sympy/only",
                "body": {
                    "topic": "fraction",
                    "params": {"a": 2, "b": 3, "op": "+", "c": 3, "d": 4}
                }
            },
        ]
    }