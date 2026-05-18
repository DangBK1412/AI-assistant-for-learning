from __future__ import annotations
import json
import re
import os
import asyncio
from typing import Any, Dict, List, Optional, Tuple

try:
    import ollama
    OLLAMA_OK = True
except ImportError:
    OLLAMA_OK = False

from math_engine import MathEngine, SolverResult

OLLAMA_HOST = os.getenv("OLLAMA_HOST", "http://ollama:11434")
LLM_MODEL = os.getenv("NS_LLM_MODEL", "qwen2.5:3b")


# ─────────────────────────────────────────────────────────────
# SCHEMA MÔ TẢ TẤT CẢ TOPICS ĐỂ LLM HIỂU
# ─────────────────────────────────────────────────────────────
TOPIC_SCHEMA = """
Danh sách topic SymPy có thể tính chính xác (dùng để điền "sympy_topic"):

| topic           | params cần thiết                                               | Mô tả |
|-----------------|----------------------------------------------------------------|-------|
| power           | base(int), exponent(int)                                       | Lũy thừa |
| evaluate        | expr_str(str)                                                  | Tính biểu thức số |
| divisibility    | n(int)                                                         | Ước số, phân tích TSNT |
| is_prime        | n(int)                                                         | Kiểm tra số nguyên tố |
| gcd_lcm         | a(int), b(int)                                                 | ƯCLN và BCNN |
| fraction        | a(int), b(int), op(str), c(int), d(int)                       | Phép tính phân số a/b op c/d |
| percentage      | part(float), whole(float)                                      | Tỉ số phần trăm |
| geometry_2d     | shape(str), **params                                           | Hình phẳng: rectangle,square,circle,trapezoid |
| square_root     | n(str hoặc số)                                                 | Căn bậc hai |
| absolute_value  | expr_str(str)                                                  | Giá trị tuyệt đối |
| proportion      | a, b, c, unknown_pos(1-4)                                      | Tỉ lệ thức |
| proportional    | x_val, y_val, find_x2, kind('direct'/'inverse')               | Đại lượng tỉ lệ thuận/nghịch |
| polynomial_ops  | p_str(str), q_str(str), op('+'/'-'/'*')                       | Đa thức 1 biến |
| triangle_check  | a(float), b(float), c(float)                                   | Kiểm tra và phân loại tam giác |
| experimental_prob | favorable(int), total(int)                                  | Xác suất thực nghiệm |
| identity        | identity_key(str), a_expr(str), b_expr(str)                   | Hằng đẳng thức: (a+b)^2, (a-b)^2, a^2-b^2, (a+b)^3, (a-b)^3, a^3+b^3, a^3-b^3 |
| rational_expr   | num_str, den_str, op('simplify'/'+'/'-'/'*'/'/'), [num2_str, den2_str] | Phân thức đại số |
| linear_eq       | lhs_str(str), rhs_str(str)                                     | PT bậc nhất 1 ẩn: lhs = rhs |
| linear_fn       | a(số), b(số), [x_val(số)]                                     | Hàm số y=ax+b |
| pythagorean     | a/b/c — để None cái cần tính                                   | Định lí Pythagore |
| quadrilateral   | shape(parallelogram/rhombus/rectangle), **params              | Diện tích tứ giác |
| system_linear   | a1,b1,c1, a2,b2,c2                                            | HPT: a1x+b1y=c1, a2x+b2y=c2 |
| linear_ineq     | lhs_str(str), op('<'/'<='/'>'/'>='), rhs_str(str)             | Bất PT bậc nhất |
| radical         | expr_str(str)                                                  | Rút gọn căn thức |
| trig            | angle_deg(float), ratio('sin'/'cos'/'tan'/'cot')              | Tỉ số lượng giác |
| quadratic_eq    | a(số), b(số), c(số)                                           | PT bậc hai ax²+bx+c=0 |
| viet            | a(số), b(số), c(số)                                           | Định lý Viét |
| quadratic_fn    | a(số), [x_val(số)]                                            | Hàm số y=ax² |
| circle          | r(số), [chord_distance(số)]                                   | Đường tròn |
| solid           | shape('cylinder'/'cone'/'sphere'), r(số), [h(số)]             | Hình không gian 3D |
| set_operations  | set_a(list), set_b(list) HOẶC given_intersection(list), given_union(list) | Phép toán tập hợp: giao, hợp, hiệu |

Nếu bài toán KHÔNG thuộc bất kỳ topic nào: sympy_topic = null
"""


# ─────────────────────────────────────────────────────────────
# BƯỚC 1: LLM PHÂN TÍCH INTENT & TRÍCH XUẤT PARAMS
# ─────────────────────────────────────────────────────────────

INTENT_SYSTEM_PROMPT = f"""
Bạn là một parser toán học THCS Việt Nam. Nhiệm vụ: phân tích câu hỏi và trích xuất thông tin.

{TOPIC_SCHEMA}

Trả về JSON hợp lệ (không có markdown, không giải thích thêm):
{{
  "sympy_topic": "<topic hoặc null>",
  "sympy_params": {{}},
  "grade": <6|7|8|9|null>,
  "math_problem": "<mô tả ngắn bài toán bằng tiếng Việt>",
  "needs_llm_only": <true nếu sympy_topic null, false nếu có topic>
}}

Ví dụ:
- "Tính 2^8" → sympy_topic: "power", sympy_params: {{"base": 2, "exponent": 8}}
- "Giải pt 2x+3=7" → sympy_topic: "linear_eq", sympy_params: {{"lhs_str": "2*x+3", "rhs_str": "7"}}
- "ƯCLN(48, 36)" → sympy_topic: "gcd_lcm", sympy_params: {{"a": 48, "b": 36}}
- "sin(30°)" → sympy_topic: "trig", sympy_params: {{"angle_deg": 30, "ratio": "sin"}}

# ── THÊM các ví dụ tập hợp ──
- "A={{1,2,3}}, B={{2,3,4}}, tính A∩B" → sympy_topic: "set_operations", sympy_params: {{"set_a": [1,2,3], "set_b": [2,3,4]}}
- "Cho A={{1,2,3,4,5}}, B={{4,5,6,7,8}}, tìm A∪B và A∩B" → sympy_topic: "set_operations", sympy_params: {{"set_a": [1,2,3,4,5], "set_b": [4,5,6,7,8]}}
- "|A∩B| bằng bao nhiêu nếu A={{1,2,3,4,5}}, B={{4,5,6,7,8}}" → sympy_topic: "set_operations", sympy_params: {{"set_a": [1,2,3,4,5], "set_b": [4,5,6,7,8]}}
- "Kiểm tra A∩B={{3,4}}, A∪B={{1,2,3,4,5}}" → sympy_topic: "set_operations", sympy_params: {{"given_intersection": [3,4], "given_union": [1,2,3,4,5]}}
...
"""


async def _call_llm(messages: List[Dict], is_json: bool = False) -> Optional[Any]:
    if not OLLAMA_OK:
        raise RuntimeError("Ollama chưa được cài đặt")
    client = ollama.AsyncClient(host=OLLAMA_HOST)
    try:
        response = await client.chat(
            model=LLM_MODEL,
            messages=messages,
            format="json" if is_json else None,
            options={
                "temperature": 0.05 if is_json else 0.6,
                "top_p": 0.8,
                "num_predict": 1024,
                "repeat_penalty": 1.2,
            }
        )
        content = response["message"]["content"]
        if is_json:
            content = re.sub(r"```json|```", "", content).strip()
            return json.loads(content)
        return content
    except Exception as e:
        print(f"LLM Error: {e}")
        return None


async def _parse_intent(question: str) -> Optional[Dict]:
    messages = [
        {"role": "system", "content": INTENT_SYSTEM_PROMPT},
        {"role": "user", "content": f"Câu hỏi: {question}"}
    ]
    return await _call_llm(messages, is_json=True)


# ─────────────────────────────────────────────────────────────
# BƯỚC 2: GỌI SYMPY (chính xác 100%)
# ─────────────────────────────────────────────────────────────

def _run_sympy(topic: str, params: Dict) -> SolverResult:
    return MathEngine.solve(topic, **params)


# ─────────────────────────────────────────────────────────────
# BƯỚC 3: LLM GIẢI THÍCH KẾT QUẢ (có thể stream)
# ─────────────────────────────────────────────────────────────

EXPLAIN_SYSTEM_PROMPT = """
Bạn là giáo viên toán THCS Việt Nam. Nhận kết quả tính toán chính xác từ SymPy,
hãy trình bày lời giải HOÀN CHỈNH cho học sinh, theo format:

## Bài giải
**Bước 1: ...**
...
**Kết luận:** ...

Quy tắc:
- Chỉ dùng Tiếng Việt
- Công thức dùng $...$
- KHÔNG bịa kết quả — chỉ được dùng kết quả SymPy đã cung cấp
- Với bài tập tập hợp: dùng ký hiệu $A \\cap B$, $A \\cup B$, $A \\setminus B$
- |A∩B| = số phần tử của tập giao, KHÔNG phải giá trị số học
- Trình bày rõ ràng, phù hợp học sinh THCS
"""


async def _stream_explanation(
    question: str,
    sympy_result: SolverResult,
    grade: Optional[int] = None
):
    """Generator async: stream giải thích từng chunk"""
    if not OLLAMA_OK:
        yield "Ollama chưa được cài đặt.\n"
        return

    sympy_summary = json.dumps({
        "topic": sympy_result.topic,
        "result": sympy_result.result,
        "steps": sympy_result.steps,
        "latex": sympy_result.result_latex,
    }, ensure_ascii=False, indent=2)

    user_content = (
        f"Câu hỏi của học sinh: {question}\n\n"
        f"Kết quả tính chính xác từ SymPy:\n{sympy_summary}\n\n"
        "Hãy trình bày lời giải hoàn chỉnh dựa trên kết quả trên."
    )
    if grade:
        user_content += f"\n(Học sinh lớp {grade})"

    client = ollama.AsyncClient(host=OLLAMA_HOST)
    buffer = ""
    FLUSH_SIZE = 60

    try:
        stream = await client.chat(
            model=LLM_MODEL,
            messages=[
                {"role": "system", "content": EXPLAIN_SYSTEM_PROMPT},
                {"role": "user", "content": user_content},
            ],
            options={
                "temperature": 0.2,
                "top_p": 0.85,
                "num_predict": 1500,
                "repeat_penalty": 1.3,
            },
            stream=True,
        )

        async for part in stream:
            if not part or "message" not in part:
                continue
            chunk = part["message"]["content"]
            buffer += chunk

            while "\n" in buffer:
                line, buffer = buffer.split("\n", 1)
                yield line + "\n"

            if len(buffer) >= FLUSH_SIZE:
                last_space = buffer.rfind(" ")
                if last_space > 0:
                    yield buffer[:last_space] + " "
                    buffer = buffer[last_space + 1:]

        if buffer.strip():
            yield buffer + "\n"
        elif buffer:
            yield "\n"

    except Exception as e:
        yield f"\nLỗi giải thích: {e}\n"


async def _get_explanation_text(question: str, sympy_result: SolverResult,
                                 grade: Optional[int] = None) -> str:
    """Non-streaming: trả về toàn bộ giải thích"""
    chunks = []
    async for chunk in _stream_explanation(question, sympy_result, grade):
        chunks.append(chunk)
    return "".join(chunks)


# ─────────────────────────────────────────────────────────────
# LLM-ONLY (cho bài toán SymPy không cover)
# ─────────────────────────────────────────────────────────────

LLM_ONLY_SYSTEM = """
Bạn là giáo viên toán THCS Việt Nam. Giải bài toán theo format:

## Bài giải
**Bước 1:** ...
**Kết luận:** ...

Chỉ tiếng Việt. Công thức dùng $...$. KHÔNG bịa số liệu.
"""


async def _stream_llm_only(question: str, grade: Optional[int] = None):
    if not OLLAMA_OK:
        yield "Ollama chưa được cài đặt.\n"
        return
    client = ollama.AsyncClient(host=OLLAMA_HOST)
    user_q = question + (f"\n(Học sinh lớp {grade})" if grade else "")
    try:
        stream = await client.chat(
            model=LLM_MODEL,
            messages=[
                {"role": "system", "content": LLM_ONLY_SYSTEM},
                {"role": "user", "content": user_q},
            ],
            options={"temperature": 0.3, "top_p": 0.85, "num_predict": 1500},
            stream=True,
        )
        buffer = ""
        async for part in stream:
            if not part or "message" not in part:
                continue
            buffer += part["message"]["content"]
            while "\n" in buffer:
                line, buffer = buffer.split("\n", 1)
                yield line + "\n"
        if buffer.strip():
            yield buffer + "\n"
    except Exception as e:
        yield f"Lỗi: {e}\n"


# ─────────────────────────────────────────────────────────────
# PUBLIC API CHÍNH
# ─────────────────────────────────────────────────────────────

class NeuralSymbolicSolver:
    """
    Sử dụng trong code của bạn:

        solver = NeuralSymbolicSolver()

        # Non-streaming:
        result = await solver.solve(question)

        # Streaming:
        async for chunk in solver.solve_stream(question):
            print(chunk, end="", flush=True)
    """

    async def solve(self, question: str,
                    grade: Optional[int] = None,
                    force_topic: Optional[str] = None,
                    force_params: Optional[Dict] = None,
                    ) -> Dict[str, Any]:
        """
        Trả về dict:
        {
            "success": bool,
            "mode": "neural_symbolic" | "llm_only" | "sympy_direct",
            "intent": {...},          # từ LLM phân tích
            "sympy_result": {...},    # kết quả SymPy (nếu có)
            "explanation": "...",     # lời giải tiếng Việt
            "error": "..."            # nếu có lỗi
        }
        """
        output = {"success": False, "mode": None, "intent": None,
                  "sympy_result": None, "explanation": "", "error": ""}

        # Nếu force topic (gọi trực tiếp từ code, không cần LLM parse)
        if force_topic and force_params is not None:
            sympy_res = _run_sympy(force_topic, force_params)
            if sympy_res.success:
                explanation = await _get_explanation_text(question, sympy_res, grade)
                output.update({
                    "success": True, "mode": "sympy_direct",
                    "sympy_result": sympy_res.to_dict(),
                    "explanation": explanation,
                })
            else:
                output["error"] = sympy_res.error
            return output

        # Bước 1: LLM phân tích intent
        intent = await _parse_intent(question)
        output["intent"] = intent

        if not intent:
            output["error"] = "LLM không phân tích được câu hỏi"
            return output

        topic = intent.get("sympy_topic")
        params = intent.get("sympy_params", {})
        detected_grade = grade or intent.get("grade")

        if not topic or intent.get("needs_llm_only"):
            # LLM-only mode
            explanation = await _get_explanation_text(
                question,
                SolverResult(False, "", None),  # dummy
                detected_grade
            ) if False else ""
            # dùng LLM only stream → collect
            chunks = []
            async for chunk in _stream_llm_only(question, detected_grade):
                chunks.append(chunk)
            output.update({
                "success": True, "mode": "llm_only",
                "explanation": "".join(chunks),
            })
            return output

        # Bước 2: SymPy giải chính xác
        sympy_res = _run_sympy(topic, params)
        output["sympy_result"] = sympy_res.to_dict()

        if not sympy_res.success:
            # SymPy thất bại → fallback LLM-only
            chunks = []
            async for chunk in _stream_llm_only(question, detected_grade):
                chunks.append(chunk)
            output.update({
                "success": True, "mode": "llm_only_fallback",
                "explanation": "".join(chunks),
                "error": sympy_res.error,
            })
            return output

        # Bước 3: LLM giải thích kết quả SymPy
        explanation = await _get_explanation_text(question, sympy_res, detected_grade)
        output.update({
            "success": True, "mode": "neural_symbolic",
            "explanation": explanation,
        })
        return output

    async def solve_stream(self, question: str,
                           grade: Optional[int] = None,
                           force_topic: Optional[str] = None,
                           force_params: Optional[Dict] = None,
                           ):
        """
        Stream từng chunk text. Yield dict cho từng bước.
        """
        # Yield thông báo bắt đầu
        yield {"type": "start", "question": question}

        # Parse intent
        if force_topic and force_params is not None:
            topic, params = force_topic, force_params
            intent = None
            detected_grade = grade
        else:
            intent = await _parse_intent(question)
            if not intent:
                yield {"type": "error", "content": "Không phân tích được câu hỏi"}
                return
            topic = intent.get("sympy_topic")
            params = intent.get("sympy_params", {})
            detected_grade = grade or intent.get("grade")
            yield {"type": "intent", "content": intent}

        # SymPy
        if topic and not (intent or {}).get("needs_llm_only"):
            sympy_res = _run_sympy(topic, params)
            yield {"type": "sympy_result", "content": sympy_res.to_dict()}

            if sympy_res.success:
                yield {"type": "explanation_start"}
                async for chunk in _stream_explanation(question, sympy_res, detected_grade):
                    yield {"type": "text_chunk", "content": chunk}
                yield {"type": "done", "mode": "neural_symbolic"}
                return
            else:
                yield {"type": "sympy_error", "content": sympy_res.error}

        # LLM-only fallback
        yield {"type": "explanation_start", "mode": "llm_only"}
        async for chunk in _stream_llm_only(question, detected_grade):
            yield {"type": "text_chunk", "content": chunk}
        yield {"type": "done", "mode": "llm_only"}

    def solve_sympy_only(self, topic: str, **params) -> Dict:
        """
        Gọi trực tiếp SymPy KHÔNG cần LLM (dùng khi đã biết topic).
        Hữu ích cho kiểm tra nhanh hoặc batch processing.
        """
        result = MathEngine.solve(topic, **params)
        return result.to_dict()

    @staticmethod
    def list_topics() -> List[str]:
        return MathEngine.list_topics()