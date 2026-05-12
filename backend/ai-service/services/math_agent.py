from asyncio import log
from typing import Dict, List, Any, Optional, AsyncGenerator
import json
import re
from services.ai_logic import (
    _is_context_relevant,
    call_llm_base,
    get_relevant_context,
    clean_latex_chunk,
    call_ai_stream_to_generate,
    validate_and_fix_output,
    validate_and_self_correct
)
from math_engine import MathEngine


def _is_too_similar_to_context(response: str, context: str, threshold: float = 0.7) -> bool:
    """
    Check if response is too similar to context (indicating copy-paste).
    Uses simple Jaccard similarity on words.
    """
    if not context or not response:
        return False
    
    # Normalize: lowercase, remove punctuation, split into words
    def normalize(text):
        text = re.sub(r'[^\w\s]', '', text.lower())
        return set(text.split())
    
    resp_words = normalize(response)
    context_words = normalize(context)
    
    if not resp_words or not context_words:
        return False
    
    intersection = resp_words & context_words
    union = resp_words | context_words
    
    similarity = len(intersection) / len(union) if union else 0
    return similarity > threshold


class Guardrails:
    """Kiem soat input/output cho EduAI Toan THCS"""

    # Tu khoa toan hoc mo rong - bao gom cach hoc sinh hay goi
    _MATH_KEYWORDS = [
        # Dong tu hanh dong
        "tinh", "giai", "tim", "chung minh", "rut gon", "don gian",
        "biet", "cho", "xet", "hay", "viet", "bieu dien",
        # Tieng Viet co dau
        "tính", "giải", "tìm", "chứng minh", "rút gọn", "đơn giản",
        "biết", "cho", "xét", "hãy", "viết", "biểu diễn",
        # Khai niem toan
        "phương trình", "bất phương trình", "hàm số", "đồ thị",
        "phân số", "số nguyên", "số thực", "số hữu tỉ",
        "tam giác", "hình chữ nhật", "hình tròn", "hình vuông",
        "diện tích", "chu vi", "thể tích", "góc",
        "căn", "lũy thừa", "logarit", "mũ",
        "tỉ lệ", "phần trăm", "xác suất", "thống kê",
        "ước", "bội", "nguyên tố", "phân tích",
        "hằng đẳng thức", "đa thức", "phương trình bậc",
        "cộng", "trừ", "nhân", "chia", "bình phương",
        # Cach hoc sinh hay goi
        "bài", "bài tập", "đề", "ví dụ", "cách làm",
        "em không hiểu", "giải thích", "là gì", "nghĩa là",
        "công thức", "quy tắc", "định lý", "tính chất",
        "số", "hình", "toán",
    ]

    # Noi dung tuyet doi khong phu hop
    _HARMFUL_KEYWORDS = [
        "hack", "virus", "spam", "nsfw", "porn", "sex",
        "thuoc", "ma tuy", "sung", "dao",
    ]

    # Off-topic ro rang (khong phai toan)
    _OFF_TOPIC_HARD = [
        "thời tiết", "bóng đá", "nấu ăn", "âm nhạc", "phim",
        "ca sĩ", "diễn viên", "chính trị", "tổng thống",
        "recipe", "weather", "football", "movie",
    ]

    @staticmethod
    def validate_input(user_input: str) -> Dict[str, Any]:
        """
        Kiem tra input. Logic moi:
        1. Qua ngan -> invalid
        2. Noi dung doc hai -> invalid  
        3. Off-topic ro rang -> not math
        4. Co tu khoa toan -> math
        5. Khong ro rang -> cho phep (de LLM tu quyet dinh)
        """
        if not user_input or len(user_input.strip()) < 2:
            return {"valid": False, "reason": "Câu hỏi quá ngắn"}

        text = user_input.lower()

        # Check noi dung doc hai
        if any(w in text for w in Guardrails._HARMFUL_KEYWORDS):
            return {"valid": False, "reason": "Nội dung không phù hợp"}

        # Off-topic ro rang
        is_off_topic = any(w in text for w in Guardrails._OFF_TOPIC_HARD)
        if is_off_topic:
            return {
                "valid": True,
                "is_math_related": False,
                "reason": "Câu hỏi không liên quan đến toán học"
            }

        # Co tu khoa toan
        has_math = any(kw in text for kw in Guardrails._MATH_KEYWORDS)

        # Khong co tu khoa nao -> van cho phep, de LLM xu ly
        # Vi hoc sinh co the hoi theo nhieu cach khac nhau
        return {
            "valid": True,
            "is_math_related": has_math or True,  # mac dinh cho phep
        }

    @staticmethod
    def validate_output(output: str) -> Dict[str, Any]:
        """
        Kiem tra output thuc te hon:
        1. Output rong
        2. Chi co whitespace / ky tu dac biet
        3. Qua ngan (< 10 ky tu) - co the la loi
        4. Thong tin nhay cam (so dien thoai, email)
        5. Tieng nuoc ngoai qua nhieu
        """
        if not output or not output.strip():
            return {"valid": False, "reason": "Output rỗng"}

        if len(output.strip()) < 10:
            return {"valid": False, "reason": "Output quá ngắn, có thể bị lỗi"}

        # Check thong tin nhay cam
        sensitive_patterns = [
            r'\b\d{10,11}\b',  # so dien thoai VN
            r'\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Z|a-z]{2,}\b',  # email
        ]
        for pattern in sensitive_patterns:
            if re.search(pattern, output):
                return {"valid": False, "reason": "Output chứa thông tin nhạy cảm"}

        # Check tieng nuoc ngoai qua nhieu (ngoai LaTeX block)
        text_no_latex = re.sub(r'\$\$[\s\S]*?\$\$|\$[^$\n]*?\$', '', output)
        english_words = re.findall(r'\b[a-zA-Z]{4,}\b', text_no_latex)
        total_words = len(text_no_latex.split())
        if total_words > 5 and len(english_words) / total_words > 0.4:
            return {
                "valid": False,
                "reason": f"Output chứa quá nhiều tiếng nước ngoài: {english_words[:3]}"
            }

        return {"valid": True}

    @staticmethod
    def scope_check(topic: str) -> bool:
        """Kiem tra topic co trong pham vi THCS khong"""
        return topic in MathEngine.list_topics()


class Reasoning:
    """Phan tich query, quyet dinh hanh dong"""

    def __init__(self):
        self.available_actions = {
            "answer_directly":        "Tra loi truc tiep cau hoi don gian, khai niem",
            "use_tool_math_solve":    "Dung cong cu tinh toan, giai phuong trinh",
            "use_tool_generate_question": "Tao bai tap toan",
            "use_tool_rag_search":    "Tim kiem thong tin tu RAG",
            "reject":                 "Tu choi vi off-topic hoac khong an toan"
        }

    async def analyze_query(self, user_input: str) -> Dict[str, Any]:
        """Phan tich query va quyet dinh hanh dong"""
        guardrail_check = Guardrails.validate_input(user_input)

        if not guardrail_check["valid"]:
            return {
                "action": "reject",
                "reason": guardrail_check["reason"],
                "confidence": 1.0
            }

        # Off-topic ro rang -> reject nhe nhang
        if not guardrail_check.get("is_math_related", True):
            return {
                "action": "reject",
                "reason": "Tôi chỉ hỗ trợ các câu hỏi về Toán THCS (lớp 6-9). Bạn có bài toán nào cần giải không?",
                "confidence": 0.9
            }

        # Fast-path: phat hien y dinh ro rang khong can LLM
        text = user_input.lower()

        # Y dinh tao bai tap
        gen_signals = ["tạo", "ra đề", "cho em bài", "luyện tập", "kiểm tra", "đố em", "bài tập mới"]
        if any(s in text for s in gen_signals):
            return {"action": "use_tool_generate_question", "reason": "Phát hiện yêu cầu tạo bài tập", "confidence": 0.9}

        # Y dinh tim kiem kien thuc hoac xin giải thích
        rag_signals = ["là gì", "định nghĩa", "khái niệm", "ví dụ về", "giải thích", "công thức của", 
                       "không hiểu", "không rõ", "chưa hiểu", "giải thích dùm", "giải thích giúp"]
        if any(s in text for s in rag_signals):
            return {"action": "use_tool_rag_search", "reason": "Phát hiện yêu cầu giải thích hoặc tìm kiếm kiến thức", "confidence": 0.85}

        # Y dinh giai toan cu the
        solve_signals = ["tính", "giải", "tìm x", "chứng minh", "rút gọn", "=", "+", "×", "÷"]
        math_expr_pattern = re.compile(r"\b\d+\s*[\+\-\×\*\/\÷\^]\s*\d+\b")
        if any(s in text for s in solve_signals) or math_expr_pattern.search(text):
            return {"action": "use_tool_math_solve", "reason": "Phát hiện bài toán cần giải", "confidence": 0.85}

        # Khong ro -> dung LLM classify (goi nhe, model nho du)
        prompt = (
            "Phân tích câu hỏi của học sinh THCS và chọn action phù hợp nhất:\n\n"
            f"Câu hỏi: {user_input}\n\n"
            "Các action khả dụng:\n"
            "- answer_directly: Hỏi khái niệm, định nghĩa, cách làm chung hoặc yêu cầu giải thích\n"
            "- use_tool_math_solve: Có bài toán cụ thể cần tính toán/giải\n"
            "- use_tool_rag_search: Cần tìm tài liệu, ví dụ, công thức, cần giải thích chi tiết\n"
            "- use_tool_generate_question: Rõ ràng yêu cầu tạo/sinh bài tập mới\n\n"
            "QUAN TRỌNG: Nếu học sinh nói 'không hiểu', 'không rõ' → chọn answer_directly hoặc use_tool_rag_search\n"
            'Trả về JSON: {"action": "...", "reason": "...", "confidence": 0.0-1.0}'
        )

        result = await call_llm_base(
            [{"role": "user", "content": prompt}],
            is_json=True
        )

        if not result or "action" not in result:
            return {
                "action": "answer_directly",
                "reason": "Fallback mac dinh",
                "confidence": 0.5
            }

        # Validate action hop le
        valid_actions = set(self.available_actions.keys())
        if result.get("action") not in valid_actions:
            result["action"] = "answer_directly"

        return result


class Tools:
    """Cac tool ma Agent co the su dung"""

    @staticmethod
    async def math_solve(problem: str) -> Dict[str, Any]:
        rag_context = await get_relevant_context(problem)
        topic = await Tools._detect_topic_from_context(rag_context)

        system_prompt = (
            "Bạn là trợ lý toán THCS. Trả lời bằng Tiếng Việt, giải chi tiết nếu cần. "
            "Nếu là bài toán cụ thể, đưa ra lời giải và kết luận rõ ràng."
        )
        user_prompt = f"Giải toán sau và cho kết quả rõ ràng:\n{problem}"
        from services.ai_logic import _is_context_relevant
        if rag_context and _is_context_relevant(rag_context, user_prompt):
          system += f"\\n\\nTài liệu tham khảo (liên quan):\\n{rag_context}"
        else:
          log.info("[MathAgent] Context không liên quan → bỏ qua RAG inject")

        response = await call_llm_base([
            {"role": "system", "content": system_prompt},
            {"role": "user", "content": user_prompt},
        ], verify=True, query=problem + " " + (rag_context or ""))
        return {"solution": response, "topic": topic}

    @staticmethod
    async def generate_question(topic_id: int, user_content: str) -> AsyncGenerator[str, None]:
        topic_context = {"id": topic_id, "name": "Unknown", "grade": 6}
        async for chunk in call_ai_stream_to_generate(
            topic_context=topic_context,
            user_content=user_content
        ):
            yield clean_latex_chunk(chunk)

    @staticmethod
    async def rag_search(query: str) -> str:
        return await get_relevant_context(query)

    @staticmethod
    async def _detect_topic_from_context(context: str) -> Optional[str]:
        topics = MathEngine.list_topics()
        prompt = f"Context: {context[:500]}\nTopic key phu hop nhat: {', '.join(topics)}\nChi tra ve key."
        result = await call_llm_base([{"role": "user", "content": prompt}])
        for topic in topics:
            if topic in str(result):
                return topic
        return None


class MathAgent:
    """Agent chinh: Guardrails + Reasoning + Tools"""

    def __init__(self):
        self.guardrails = Guardrails()
        self.reasoning  = Reasoning()
        self.tools      = Tools()

    async def process_query(
        self,
        user_input: str,
        conversation_history: list[dict] | None = None,
        is_grading_mode: bool = False,
    ) -> Dict[str, Any]:

        def _build_messages(system_prompt: str) -> list[dict]:
            msgs = [{"role": "system", "content": system_prompt}]
            if conversation_history:
                for m in conversation_history:
                    role    = m.get("role", "")
                    content = m.get("content", "").strip()
                    # Chỉ lấy user/assistant, bỏ system (đã có system_prompt riêng)
                    if role in ("user", "assistant") and content:
                        msgs.append({"role": role, "content": content})
            return msgs
        
        def _rag_query() -> str:
            if not conversation_history:
                return user_input
            # Ghép tất cả content để RAG tìm kiếm chính xác hơn
            return " ".join(
                m.get("content", "")
                for m in conversation_history
                if m.get("role") in ("user", "assistant")
            )
        # Neu la che do cham bai → bypass Reasoning, goi LLM truc tiep
        if is_grading_mode:
            rag_context = await get_relevant_context(_rag_query())

            system = (
                "Bạn là giáo viên toán THCS chấm bài. "
                "Xem đáp án học sinh trong lịch sử hội thoại, nhận xét đúng/sai, "
                "giải thích ngắn gọn bằng Tiếng Việt. "
                "KHÔNG ra thêm bài tập. KHÔNG hỏi thêm. Công thức dùng $...$.\n\n"
                "HƯỚNG DẪN:\n"
                "- Dùng tài liệu tham khảo để chấm chính xác\n"
                "- KHÔNG copy nguyên văn\n"
                "- Nhận xét ngắn gọn, chỉ ra lỗi nếu có"
            )
            if rag_context:
                system += f"\n\nTài liệu tham khảo:\n{rag_context}"

            msgs = _build_messages(system)
            # Đảm bảo user_input (turn hiện tại) là message cuối cùng
            if not msgs or msgs[-1].get("content") != user_input:
                msgs.append({"role": "user", "content": user_input})

            response = await call_llm_base(msgs)
            if response:
                response = await validate_and_self_correct(str(response))
            return {"response": response, "action_taken": "grading"}
    
        # Flow binh thuong
        analysis = await self.reasoning.analyze_query(user_input)
    
        if analysis["action"] == "reject":
            return {"response": analysis["reason"], "action_taken": "reject"}
    
        if analysis["action"] == "answer_directly":
            rag_context = await get_relevant_context(_rag_query())

            system = (
                "Bạn là trợ lý toán THCS Việt Nam. "
                "Trả lời bằng Tiếng Việt chuẩn, KHÔNG bịa từ. Công thức dùng $...$.\n\n"
                "HƯỚNG DẪN:\n"
                "- Nếu có tài liệu tham khảo, hãy dùng để trả lời chính xác\n"
                "- KHÔNG copy nguyên văn từ tài liệu\n"
                "- Tóm tắt và giải thích đơn giản cho học sinh THCS"
            )
            if rag_context:
                system += f"\n\nTài liệu tham khảo:\n{rag_context}"

            msgs = _build_messages(system)
            if not msgs or msgs[-1].get("content") != user_input:
                msgs.append({"role": "user", "content": user_input})

            response = await call_llm_base(msgs)
            if response:
                response = await validate_and_self_correct(str(response))
            return {"response": response, "action_taken": "answer_directly"}

        elif analysis["action"] == "use_tool_math_solve":
            result = await self.tools.math_solve(user_input)
            return {
                "response": result.get("solution", "Không thể giải bài toán này."),
                "action_taken": "math_solve"
            }
    
        elif analysis["action"] == "use_tool_generate_question":
            return {
                "response": "Chức năng tạo bài tập cần thông tin topic cụ thể từ hệ thống.",
                "action_taken": "generate_question"
            }
    
        elif analysis["action"] == "use_tool_rag_search":
            context = await self.tools.rag_search(_rag_query())
            if not context:
                return {
                    "response": "Không tìm thấy thông tin liên quan trong tài liệu.",
                    "action_taken": "rag_search",
                }

            msgs = _build_messages(
                "Bạn là trợ lý toán THCS Việt Nam. "
                "Trả lời bằng Tiếng Việt chuẩn, KHÔNG bịa từ. Công thức dùng $...$.\n\n"
                "HƯỚNG DẪN QUAN TRỌNG:\n"
                "- Dùng thông tin từ tài liệu tham khảo để trả lời chính xác\n"
                "- KHÔNG copy nguyên văn từ tài liệu\n"
                "- Tóm tắt và giải thích bằng lời của mình\n"
                "- Đảm bảo format LaTeX đúng: dùng $...$ cho công thức\n"
                "- Nếu tài liệu có ví dụ, hãy trình bày lại một cách rõ ràng"
            )
            msgs.append({
                "role": "user",
                "content": f"Câu hỏi: {user_input}\n\nTài liệu tham khảo:\n{context[:1500]}\n\n"
                          "Hãy trả lời dựa trên tài liệu trên, nhưng viết bằng lời của bạn, không copy nguyên."
            })

            response = await call_llm_base(msgs)
            if response:
                response = await validate_and_self_correct(str(response), query=user_input + " " + context[:500])
                # Additional check: if response is too similar to context, reject
                if _is_too_similar_to_context(str(response), context):
                    response = "Xin lỗi, tôi không thể trả lời chính xác câu hỏi này. Bạn có thể hỏi lại với cách khác không?"
            return {"response": response, "action_taken": "rag_search"}
        
        elif analysis["action"] == "use_tool_generate_question":
            return {
                "response": "Chức năng tạo bài tập cần thông tin topic cụ thể từ hệ thống.",
                "action_taken": "generate_question",
            }
    
        return {"response": "Không hiểu yêu cầu, bạn có thể hỏi lại không?", "action_taken": "unknown"}

    async def stream_generate_question(self, topic_id: int, user_content: str) -> AsyncGenerator[str, None]:
        async for chunk in self.tools.generate_question(topic_id, user_content):
            check = self.guardrails.validate_output(chunk)
            if check["valid"]:
                yield chunk
            else:
                print(f"[MathAgent] Filtered chunk: {check['reason']}")