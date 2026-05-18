import logging
import os
from typing import Dict, List, Any, Optional, AsyncGenerator
import json
import re

from services.ai_logic import (
    _MATH_GROUND_TRUTH,
    _is_context_relevant,
    call_llm_base,
    get_relevant_context,
    clean_latex_chunk,
    call_ai_stream_to_generate,
    validate_and_fix_output,
    validate_and_self_correct,
    verify_math_answer_with_sympy,
)
from math_engine import MathEngine

logger = logging.getLogger(__name__)


def _is_too_similar_to_context(response: str, context: str, threshold: float = 0.7) -> bool:
    if not context or not response:
        return False

    def normalize(text):
        text = re.sub(r'[^\w\s]', '', text.lower())
        return set(text.split())

    resp_words    = normalize(response)
    context_words = normalize(context)
    if not resp_words or not context_words:
        return False

    intersection = resp_words & context_words
    union        = resp_words | context_words
    similarity   = len(intersection) / len(union) if union else 0
    return similarity > threshold


# ─────────────────────────────────────────────────────────────────────────────
# Guardrails
# ─────────────────────────────────────────────────────────────────────────────

class Guardrails:
    _MATH_KEYWORDS = [
        "tinh", "giai", "tim", "chung minh", "rut gon", "don gian",
        "biet", "cho", "xet", "hay", "viet", "bieu dien",
        "tính", "giải", "tìm", "chứng minh", "rút gọn", "đơn giản",
        "biết", "cho", "xét", "hãy", "viết", "biểu diễn",
        "phương trình", "bất phương trình", "hàm số", "đồ thị",
        "phân số", "số nguyên", "số thực", "số hữu tỉ",
        "tam giác", "hình chữ nhật", "hình tròn", "hình vuông",
        "diện tích", "chu vi", "thể tích", "góc",
        "căn", "lũy thừa", "logarit", "mũ",
        "tỉ lệ", "phần trăm", "xác suất", "thống kê",
        "ước", "bội", "nguyên tố", "phân tích",
        "hằng đẳng thức", "đa thức", "phương trình bậc",
        "cộng", "trừ", "nhân", "chia", "bình phương",
        "bài", "bài tập", "đề", "ví dụ", "cách làm",
        "em không hiểu", "giải thích", "là gì", "nghĩa là",
        "công thức", "quy tắc", "định lý", "tính chất",
        "số", "hình", "toán",
        "tập hợp", "phần tử", "thuộc", "không thuộc",
        "{", "∈", "∉", "⊂", "∪", "∩",
    ]

    _HARMFUL_KEYWORDS = [
        "hack", "virus", "spam", "nsfw", "porn", "sex",
        "thuoc", "ma tuy", "sung", "dao",
    ]

    _OFF_TOPIC_HARD = [
        "thời tiết", "bóng đá", "nấu ăn", "âm nhạc", "phim",
        "ca sĩ", "diễn viên", "chính trị", "tổng thống",
        "recipe", "weather", "football", "movie",
        "code", "coding", "lập trình", "python", "javascript",
        "java", "c#", "c++", "html", "css", "react", "nodejs",
        "sql", "database", "git", "github", "docker",
        "biết xài", "biết dùng", "biết code",
    ]

    @staticmethod
    def validate_input(user_input: str) -> Dict[str, Any]:
        if not user_input or len(user_input.strip()) < 2:
            return {"valid": False, "reason": "Câu hỏi quá ngắn"}

        text = user_input.lower()

        if any(w in text for w in Guardrails._HARMFUL_KEYWORDS):
            return {"valid": False, "reason": "Nội dung không phù hợp"}

        if any(w in text for w in Guardrails._OFF_TOPIC_HARD):
            return {
                "valid": True,
                "is_math_related": False,
                "reason": "Câu hỏi không liên quan đến toán học",
            }

        has_math = any(kw in text for kw in Guardrails._MATH_KEYWORDS)

        has_set_answer = bool(re.search(
            r'[A-Za-z]?\s*=?\s*\{[\d\s\,\.\;\-\+]+\}', user_input
        ))
        has_number_list = bool(
            re.search(r'^[\d\s\,\.\;\-\+\{\}A-Za-z=]+$', user_input.strip())
            and any(c.isdigit() for c in user_input)
        )

        return {
            "valid": True,
            "is_math_related": has_math or has_set_answer or has_number_list,
        }

    @staticmethod
    def validate_output(output: str) -> Dict[str, Any]:
        if not output or not output.strip():
            return {"valid": False, "reason": "Output rỗng"}
        if len(output.strip()) < 10:
            return {"valid": False, "reason": "Output quá ngắn, có thể bị lỗi"}

        sensitive_patterns = [
            r'\b\d{10,11}\b',
            r'\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Z|a-z]{2,}\b',
        ]
        for pattern in sensitive_patterns:
            if re.search(pattern, output):
                return {"valid": False, "reason": "Output chứa thông tin nhạy cảm"}

        text_no_latex = re.sub(r'\$\$[\s\S]*?\$\$|\$[^$\n]*?\$', '', output)
        english_words = re.findall(r'\b[a-zA-Z]{4,}\b', text_no_latex)
        total_words   = len(text_no_latex.split())
        if total_words > 5 and len(english_words) / total_words > 0.4:
            return {
                "valid": False,
                "reason": f"Output chứa quá nhiều tiếng nước ngoài: {english_words[:3]}",
            }

        return {"valid": True}

    @staticmethod
    def scope_check(topic: str) -> bool:
        return topic in MathEngine.list_topics()


# ─────────────────────────────────────────────────────────────────────────────
# Reasoning
# ─────────────────────────────────────────────────────────────────────────────

class Reasoning:
    def __init__(self):
        self.available_actions = {
            "answer_directly":            "Tra loi truc tiep cau hoi don gian, khai niem",
            "use_tool_math_solve":        "Dung cong cu tinh toan, giai phuong trinh",
            "use_tool_generate_question": "Tao bai tap toan",
            "use_tool_rag_search":        "Tim kiem thong tin tu RAG",
            "reject":                     "Tu choi vi off-topic hoac khong an toan",
        }

    async def analyze_query(self, user_input: str) -> Dict[str, Any]:
        guardrail_check = Guardrails.validate_input(user_input)

        if not guardrail_check["valid"]:
            return {"action": "reject", "reason": guardrail_check["reason"], "confidence": 1.0}

        if not guardrail_check.get("is_math_related", True):
            return {
                "action": "reject",
                "reason": "Tôi chỉ hỗ trợ các câu hỏi về Toán THCS (lớp 6-9). Bạn có bài toán nào cần giải không?",
                "confidence": 0.9,
            }

        text = user_input.lower()

        set_notation_pattern  = re.compile(r'\{[^}]*\}')
        has_set_notation       = bool(set_notation_pattern.search(user_input))
        set_operation_signals  = ["∩", "∪", "giao", "hợp", "hiệu", "tập hợp", "phần tử"]

        if has_set_notation and any(s in text or s in user_input for s in set_operation_signals):
            return {"action": "use_tool_math_solve", "reason": "Phát hiện bài toán tập hợp", "confidence": 0.95}

        create_signals = [
            "tạo", "ra đề", "cho em bài", "luyện tập", "kiểm tra", "đố em",
            "bài tập mới", "soạn bài", "viết đề", "bài toán mới", "tạo bài tập", "đề bài",
        ]
        if any(s in text for s in create_signals):
            return {"action": "use_tool_generate_question", "reason": "Phát hiện yêu cầu tạo bài tập", "confidence": 0.95}

        explain_signals = [
            "là gì", "định nghĩa", "khái niệm", "ví dụ về", "giải thích", "công thức của",
            "cách làm", "tại sao", "vì sao", "nêu ví dụ", "không hiểu", "không rõ", "chưa hiểu",
        ]
        rag_signals = explain_signals + [
            "tài liệu", "tham khảo", "định luật", "định lý", "lý thuyết", "nguyên lý", "giải thích giúp",
        ]
        solve_signals = [
            "tính", "giải", "tìm x", "tìm y", "tìm", "chứng minh", "rút gọn",
            "phép cộng", "phép trừ", "phép nhân", "phép chia", "thu gọn",
            "tìm tập", "tìm giao", "tìm hợp", "a∩b", "a∪b",
            "giao của", "hợp của", "hiệu của",
        ]

        math_expr_pattern = re.compile(r"\b\d+\s*[\+\-\×\*\/\÷\^]\s*\d+\b")
        has_math_expr     = bool(math_expr_pattern.search(text))
        has_set_notation2 = bool(re.compile(r"\{[^}]*\}").search(user_input))

        if has_math_expr or (any(s in text for s in solve_signals) and any(ch.isdigit() for ch in text)):
            return {"action": "use_tool_math_solve", "reason": "Phát hiện bài toán cần giải", "confidence": 0.9}

        if any(s in text for s in rag_signals):
            if any(s in text for s in explain_signals):
                return {"action": "use_tool_rag_search", "reason": "Phát hiện yêu cầu giải thích hoặc tham khảo lý thuyết", "confidence": 0.9}
            return {"action": "answer_directly", "reason": "Yêu cầu giải thích đơn giản", "confidence": 0.75}

        if has_set_notation2 and any(w in text for w in ["phép", "cộng", "trừ", "nhân", "chia", "tính", "kết quả", "tìm"]):
            return {"action": "use_tool_math_solve", "reason": "Phát hiện bài toán liên quan tập hợp hoặc phép toán", "confidence": 0.88}

        prompt = (
            "Phân tích câu hỏi của học sinh THCS và chọn action phù hợp nhất.\n\n"
            f"Câu hỏi: {user_input}\n\n"
            "Các action khả dụng:\n"
            "- answer_directly: Cần trả lời định nghĩa, khái niệm, giải thích ngắn gọn.\n"
            "- use_tool_math_solve: Có bài toán cụ thể cần tính toán hoặc tìm giá trị.\n"
            "- use_tool_rag_search: Cần tìm tài liệu, ví dụ, công thức chi tiết.\n"
            "- use_tool_generate_question: Rõ ràng yêu cầu tạo hoặc soạn bài tập mới.\n\n"
            "QUAN TRỌNG: Nếu câu hỏi có nhiều số, phép toán hoặc tập hợp cần xử lý, chọn use_tool_math_solve.\n"
            "Trả về đúng JSON: {\"action\": \"...\", \"reason\": \"...\", \"confidence\": 0.0-1.0}\n"
        )

        result = await call_llm_base([{"role": "user", "content": prompt}], is_json=True)

        if not result or "action" not in result:
            return {"action": "answer_directly", "reason": "Fallback mặc định", "confidence": 0.5}

        if result.get("action") not in set(self.available_actions.keys()):
            result["action"] = "answer_directly"

        return result


# ─────────────────────────────────────────────────────────────────────────────
# Tools
# ─────────────────────────────────────────────────────────────────────────────

class Tools:
    @staticmethod
    async def math_solve(problem: str) -> Dict[str, Any]:
        from neural_symbolic import NeuralSymbolicSolver

        solver = NeuralSymbolicSolver()
        result = await solver.solve(problem)

        if result["success"] and result["mode"] in ("neural_symbolic", "sympy_direct"):
            sympy_data     = result.get("sympy_result", {})
            topic          = sympy_data.get("topic", "")
            correct_result = sympy_data.get("result")
            explanation    = result.get("explanation", "")

            if explanation:
                return {"solution": explanation, "topic": topic}

            rag_context   = await get_relevant_context(problem)
            system_prompt = (
                "Bạn là trợ lý toán THCS. Trả lời bằng Tiếng Việt.\n"
                + _MATH_GROUND_TRUTH
                + f"\nKẾT QUẢ CHÍNH XÁC TỪ SYMPY (KHÔNG được thay đổi): {correct_result}\n"
                "Nhiệm vụ: trình bày lời giải chi tiết dựa trên kết quả trên."
            )
            if rag_context and _is_context_relevant(rag_context, problem):
                system_prompt += f"\n\nTài liệu tham khảo:\n{rag_context[:800]}"

            response = await call_llm_base([
                {"role": "system", "content": system_prompt},
                {"role": "user",   "content": problem},
            ])
            return {"solution": response, "topic": topic}

        explanation = result.get("explanation", "")
        if explanation:
            return {"solution": explanation, "topic": "llm_only"}

        rag_context   = await get_relevant_context(problem)
        system_prompt = "Bạn là trợ lý toán THCS. Trả lời bằng Tiếng Việt.\n" + _MATH_GROUND_TRUTH
        if rag_context and _is_context_relevant(rag_context, problem):
            system_prompt += f"\n\nTài liệu tham khảo:\n{rag_context[:800]}"

        response = await call_llm_base([
            {"role": "system", "content": system_prompt},
            {"role": "user",   "content": problem},
        ], verify=True, query=problem)
        return {"solution": response, "topic": "unknown"}

    @staticmethod
    async def generate_question(topic_id: int, user_content: str) -> AsyncGenerator[str, None]:
        topic_context = {"id": topic_id, "name": "Unknown", "grade": 6}
        async for chunk in call_ai_stream_to_generate(
            topic_context=topic_context,
            user_content=user_content,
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


# ─────────────────────────────────────────────────────────────────────────────
# MathAgent
# ─────────────────────────────────────────────────────────────────────────────

class MathAgent:
    def __init__(self):
        self.guardrails = Guardrails()
        self.reasoning  = Reasoning()
        self.tools      = Tools()
        self._db_url    = os.getenv("VECTOR_DB_URL")

    # ── Helpers ───────────────────────────────────────────────────────────────

    @staticmethod
    def _detect_answer_submission(user_input: str, session_id: int | None) -> bool:
        """
        Phát hiện học sinh đang nộp đáp án.
        FIX: thêm guard để tránh false positive với câu hỏi bình thường.
        """
        c = user_input.lower().strip()

        # GUARD: các dấu hiệu rõ ràng là câu hỏi, không phải đáp án
        question_signals = [
            "là gì", "định nghĩa", "giải thích", "tại sao", "vì sao",
            "cách làm", "cách tính", "làm thế nào", "làm sao",
            "như thế nào", "thế nào", "chi tiết", "hướng dẫn",
            "cho tôi", "chỉ cho", "chỉ em", "cho em",
            "không hiểu", "chưa hiểu", "không rõ",
            "tạo", "ra đề", "luyện tập", "đố em", "bài tập mới",
            "ví dụ", "tại sao lại", "vì sao lại",
            "giải thích giúp", "giải thích chi tiết",
        ]
        if any(s in c for s in question_signals):
            return False

        # Từ khóa đáp án rõ ràng
        answer_keywords = [
            "kết quả", "ket qua", "đáp án", "dap an",
            "bằng", "bang", "là ", "= ",
            "em nghĩ", "em nghi", "em làm được",
            "giải được", "tính ra",
            "tôi trả lời", "câu trả lời",
            "bài 1", "bài 2", "câu 1", "câu 2",
            "phải không", "phai khong",
            "đúng không", "dung khong",
        ]
        for kw in answer_keywords:
            if kw in c:
                return True

        # Set notation đơn: {1,2,3} hoặc A={1,2,3}
        if re.search(r'[A-Za-z]?\s*=?\s*\{[\d\s,;.\-+]+\}', user_input):
            return True

        # Đáp án tập hợp kép: "Hợp = {...} và Giao = {...}"
        # Dùng lookahead để chắc chắn có cả nội dung tập hợp đi kèm
        if re.search(r'(hợp|giao|hiệu)\s*[:(=]?\s*\{', c):
            return True

        # Chỉ toàn số và dấu phân cách — likely liệt kê đáp án
        if (
            re.match(r'^[\d\s,;.\-+(){}A-Za-z=∪∩\\]+$', user_input.strip())
            and any(ch.isdigit() for ch in user_input)
            and len(user_input.strip()) > 1
        ):
            return True

        # Có active exercise trong Redis → coi là đáp án nếu không phải câu hỏi mới
        if session_id:
            try:
                import redis as redis_lib
                r = redis_lib.from_url(
                    os.getenv("CELERY_BROKER_URL", "redis://redis:6379/0"),
                    decode_responses=True,
                )
                if r.exists(f"active_exercise:{session_id}"):
                    # Chỉ return True nếu input trông thực sự giống đáp án
                    not_answer_signals = [
                        "tạo", "cho em bài", "luyện tập", "đố em",
                        "là gì", "định nghĩa", "cách", "làm sao",
                        "như thế nào", "chi tiết", "hướng dẫn",
                        "giải thích", "tại sao", "vì sao",
                        "cho tôi", "chỉ cho", "không hiểu",
                    ]
                    looks_like_answer = (
                        bool(re.search(r'\d', user_input))  # có số
                        and len(c.split()) <= 15             # ngắn, không phải câu hỏi dài
                        and not any(s in c for s in not_answer_signals)
                    )
                    if looks_like_answer:
                        return True
            except Exception:
                pass

        return False

    def _fetch_history_from_db(self, session_id: int, limit: int = 10) -> list[dict]:
        if not session_id or not self._db_url:
            return []
        try:
            import psycopg
            with psycopg.connect(self._db_url) as conn:
                with conn.cursor() as cur:
                    cur.execute(
                        """
                        SELECT sender_role, content
                        FROM   messages
                        WHERE  session_id = %s
                        ORDER  BY created_at DESC
                        LIMIT  %s
                        """,
                        (session_id, limit),
                    )
                    rows = cur.fetchall()
            return [
                {"role": role, "content": content}
                for role, content in reversed(rows)
            ]
        except Exception as e:
            logger.warning("[MathAgent] _fetch_history_from_db error: %s", e)
            return []

    def _normalize_words(self, text: str) -> set[str]:
        text = re.sub(r'[^\w]', ' ', text.lower())
        return {w for w in re.findall(r'\w+', text) if len(w) > 1}

    def _is_response_relevant(self, query: str, response: str) -> bool:
        if not query or not response:
            return False
        query_words    = self._normalize_words(query)
        response_words = self._normalize_words(response)
        if not query_words or not response_words:
            return False
        overlap = query_words & response_words
        if len(overlap) / max(1, len(query_words)) >= 0.18:
            return True
        query_nums    = set(re.findall(r'\d+', query))
        response_nums = set(re.findall(r'\d+', response))
        if query_nums and response_nums and query_nums & response_nums:
            return True
        return False

    async def _ensure_response_relevant(
        self, user_input: str, response: str, context: str = ""
    ) -> str:
        if self._is_response_relevant(user_input, response):
            return response

        system = (
            "Bạn là trợ lý toán THCS Việt Nam.\n"
            "Nhiệm vụ: kiểm tra câu trả lời xem có đúng với câu hỏi học sinh không và sửa lại cho chính xác."
        )
        user_prompt = (
            f"Câu hỏi: {user_input}\n"
            f"Tài liệu tham khảo: {context[:1500]}\n"
            "Câu trả lời hiện tại:\n" + response + "\n\n"
            "Hãy sửa lại câu trả lời sao cho đúng và liên quan trực tiếp đến câu hỏi. "
            "Nếu không thể sửa, chỉ trả về một câu nói rõ không trả lời được."
        )
        revised = await call_llm_base(
            [{"role": "system", "content": system}, {"role": "user", "content": user_prompt}],
            verify=True,
            query=user_input + " " + context[:500],
        )
        if revised and self._is_response_relevant(user_input, revised):
            return revised

        return "Xin lỗi, tôi không thể trả lời chính xác câu hỏi này. Bạn có thể hỏi lại với cách khác không?"

    @staticmethod
    def _resolve_effective_provider(provider: str, is_grading: bool) -> str:
        """
        FIX: không hardcode gemini khi chưa có API key.
        Grading ưu tiên cloud nhưng fallback local nếu không có key.
        """
        has_gemini = bool(os.getenv("GEMINI_API_KEY"))
        has_openai = bool(os.getenv("OPENAI_API_KEY"))

        if is_grading:
            if provider == "openai" and has_openai:
                return "openai"
            if has_gemini:
                return "gemini"
            return "local"  # fallback an toàn

        return provider  # flow thường: theo config từ Go

    # ── process_query ─────────────────────────────────────────────────────────

    async def process_query(
        self,
        user_input: str,
        conversation_history: list[dict] | None = None,
        is_grading_mode: bool = False,
        session_id: int | None = None,
        class_id: int | None = None,
        provider: str = "local",
    ) -> Dict[str, Any]:

        # 1. Load history từ DB
        if session_id:
            db_history = self._fetch_history_from_db(session_id, limit=10)
            if db_history:
                conversation_history = db_history
                logger.info("[MathAgent] Loaded %d messages from DB for session %d", len(db_history), session_id)

        # 2. Fetch AI config
        from services.ai_logic import fetch_class_config
        ai_config = await fetch_class_config(class_id) if class_id else {
            "detail_level": 3, "difficulty_level": 3, "prompt_frequency": 3,
        }
        detail_level     = ai_config.get("detail_level", 3)
        difficulty_level = ai_config.get("difficulty_level", 3)
        prompt_frequency = ai_config.get("prompt_frequency", 3)

        logger.info(
            "[MathAgent] class_id=%s provider=%s config: detail=%d difficulty=%d freq=%d",
            class_id, provider, detail_level, difficulty_level, prompt_frequency,
        )

        # 3. Detect grading mode trước khi resolve provider
        if not is_grading_mode:
            is_grading_mode = self._detect_answer_submission(user_input, session_id)

        # 4. Resolve effective provider — FIX: kiểm tra API key thực tế
        effective_provider = self._resolve_effective_provider(provider, is_grading_mode)

        logger.info(
            "[MathAgent] is_grading=%s effective_provider=%s",
            is_grading_mode, effective_provider,
        )

        # 5. Config block
        detail_instruction = {
            1: "Trả lời cực kỳ ngắn gọn, chỉ đưa ra đáp án cuối cùng, không giải thích.",
            2: "Trả lời súc tích, lược bỏ các bước trung gian đơn giản.",
            3: "Giải chi tiết từng bước (step-by-step).",
            4: "Giải thích sâu về lý thuyết và các định lý liên quan đến bài toán.",
            5: "Phân tích học thuật chuyên sâu, đưa ra nhiều cách giải khác nhau nếu có thể.",
        }.get(detail_level, "Giải chi tiết từng bước (step-by-step).")

        difficulty_text = {1: "dễ", 2: "dễ", 3: "trung bình", 4: "khó", 5: "khó"}.get(difficulty_level, "trung bình")

        interaction_instruction = {
            1: "Cung cấp lời giải đầy đủ và đáp án ngay lập tức.",
            2: "Đưa ra lời giải kèm một câu hỏi nhỏ để kiểm tra hiểu bài.",
            3: "Vừa giải vừa đặt câu hỏi gợi mở để học sinh tự suy nghĩ từng bước.",
            4: "Chỉ gợi ý hướng giải quyết, để học sinh tự tìm bước tiếp theo. Không đưa đáp án trừ khi học sinh yêu cầu rõ ràng.",
            5: "Áp dụng phương pháp Socrates: TUYỆT ĐỐI KHÔNG đưa ra lời giải hay đáp án. Chỉ đặt câu hỏi gợi ý.",
        }.get(prompt_frequency, "Vừa giải vừa đặt câu hỏi gợi mở để học sinh tự suy nghĩ từng bước.")

        config_block = (
            f"\nCẤU HÌNH GIẢNG DẠY:\n"
            f"- Mức độ trình bày: {detail_instruction}\n"
            f"- Phương pháp tương tác: {interaction_instruction}\n"
            f"- Độ khó: {difficulty_text}\n"
        )

        # 6. Inner helpers
        def _build_messages(system_prompt: str) -> list[dict]:
            msgs = [{"role": "system", "content": system_prompt}]
            if conversation_history:
                for m in conversation_history:
                    role    = m.get("role", "")
                    content = m.get("content", "").strip()
                    if role in ("user", "assistant") and content:
                        msgs.append({"role": role, "content": content})
            return msgs

        def _rag_query() -> str:
            if not conversation_history:
                return user_input
            return " ".join(
                m.get("content", "")
                for m in conversation_history
                if m.get("role") in ("user", "assistant")
            )

        def _get_active_question() -> str:
            # Ưu tiên 1: Redis active_exercise
            if session_id:
                try:
                    import redis as redis_lib
                    r = redis_lib.from_url(
                        os.getenv("CELERY_BROKER_URL", "redis://redis:6379/0"),
                        decode_responses=True,
                    )
                    raw = r.get(f"active_exercise:{session_id}")
                    if raw:
                        ex_data  = json.loads(raw)
                        question = ex_data.get("question", "")
                        if question:
                            logger.info("[MathAgent] active_question from Redis for session %d", session_id)
                            return question
                except Exception as e:
                    logger.warning("[MathAgent] Redis get active_exercise error: %s", e)

            # Ưu tiên 2: assistant message gần nhất trong history
            if conversation_history:
                for m in reversed(conversation_history):
                    if m.get("role") == "assistant":
                        content = m.get("content", "")
                        if content:
                            return content
            return ""

        # ── GRADING MODE ──────────────────────────────────────────────────────
        if is_grading_mode:
            cleaned_input = re.sub(r'\b[a-zA-Z]\d+\b', '', user_input).strip().rstrip(',').strip()

            logger.info(
                "[MathAgent] Grading | provider=%s | cleaned: %r → %r",
                effective_provider, user_input, cleaned_input,
            )

            active_question = _get_active_question()
            if not active_question:
                logger.warning("[MathAgent] Grading: active_question rỗng cho session %s", session_id)

            # SymPy verify
            sympy_check = {}
            if active_question:
                try:
                    sympy_check = await verify_math_answer_with_sympy(
                        user_answer=cleaned_input,
                        question_context=active_question,
                    )
                except Exception as e:
                    logger.warning("[MathAgent] SymPy verify error: %s", e)

            # Build sympy_hint
            sympy_hint = ""
            if sympy_check.get("verified"):
                verdict     = "ĐÚNG ✓" if sympy_check["is_correct"] else "SAI ✗"
                correct_ans = sympy_check.get("correct_answer", "")
                topic_name  = sympy_check.get("topic", "")
                sympy_hint  = (
                    f"\n\n[KẾT QUẢ KIỂM TRA TỰ ĐỘNG]\n"
                    f"Nhận xét: {verdict}\n"
                    f"Đáp án học sinh: {user_input}\n"
                    f"Đáp án đúng: {correct_ans}\n"
                    f"Chủ đề: {topic_name}\n"
                    "→ Chỉ dựa vào thông tin trên để nhận xét. KHÔNG tự tính lại."
                )
            elif active_question:
                sympy_hint = (
                    "\n\n[LƯU Ý] Không verify được bằng công cụ tự động. "
                    "Hãy tự chấm dựa trên đề bài và đáp án học sinh."
                )

            rag_context = await get_relevant_context(_rag_query())

            system = (
                "Bạn là giáo viên chấm bài toán THCS Việt Nam.\n\n"
                "QUY TẮC BẮT BUỘC (vi phạm = sai):\n"
                "1. Chỉ viết 'ĐÚNG ✓' hoặc 'SAI ✗' ở dòng đầu tiên\n"
                "2. Nếu ĐÚNG: thêm 1 câu khen ngắn, không giải thích thêm\n"
                "3. Nếu SAI: chỉ ra lỗi cụ thể + đáp án đúng, tối đa 2 câu\n"
                "4. TUYỆT ĐỐI không dùng tiếng Anh\n"
                "5. TUYỆT ĐỐI không giải thích lý thuyết\n"
                "6. TUYỆT ĐỐI không viết quá 4 dòng\n"
                "7. Không dùng LaTeX phức tạp — chỉ dùng {}, ∪, ∩ thông thường\n\n"
                "VÍ DỤ ĐÚNG:\n"
                "ĐÚNG ✓ — A∪B = {1,2,3,4,5,6,7,8} và A∩B = {4,5} hoàn toàn chính xác! Bạn làm rất tốt.\n\n"
                "VÍ DỤ SAI:\n"
                "SAI ✗ — A∩B phải là {4,5}, không phải {3,4,5}. Giao chỉ lấy phần tử có mặt trong cả hai tập.\n\n"
                f"ĐỀ BÀI:\n{active_question[:400] if active_question else '(Không có đề bài)'}\n\n"
                f"HỌC SINH TRẢ LỜI:\n{user_input}\n"
                + sympy_hint
                + config_block
            )

            if rag_context and _is_context_relevant(rag_context, active_question or user_input):
                system += f"\n\nTÀI LIỆU THAM KHẢO:\n{rag_context[:600]}"

            msgs = _build_messages(system)
            last_user = next((m for m in reversed(msgs) if m.get("role") == "user"), None)
            if not last_user or last_user["content"].strip() != user_input.strip():
                msgs.append({"role": "user", "content": user_input})

            response = await call_llm_base(msgs, provider=effective_provider, max_tokens=256)

            if response:
                response = str(response)
                lines    = [l for l in response.strip().split('\n') if l.strip()]
                response = '\n'.join(lines[:4])
                # FIX: truyền query để _verify_math_answer chạy được
                max_rounds = 1 if effective_provider in ("gemini", "openai") else 2
                response = await validate_and_self_correct(
                    response,
                    max_rounds=max_rounds,
                    query=active_question or user_input,  # ← FIX
                )

            return {"response": response, "action_taken": "grading"}

        # ── NORMAL FLOW ───────────────────────────────────────────────────────
        analysis = await self.reasoning.analyze_query(user_input)

        if analysis["action"] == "reject":
            return {"response": analysis["reason"], "action_taken": "reject"}

        # answer_directly
        if analysis["action"] == "answer_directly":
            skip_rag = analysis.get("skip_rag", False)
            if skip_rag:
                system      = "Bạn là trợ lý học tập EduAI chuyên về Toán THCS. Trả lời đúng nội dung câu hỏi, không lan man." + config_block
                rag_context = ""
            else:
                rag_context = await get_relevant_context(_rag_query())
                system = (
                    "Bạn là trợ lý toán THCS Việt Nam.\n"
                    + _MATH_GROUND_TRUTH + config_block
                    + "\nHƯỚNG DẪN:\n"
                    "- Trả lời đúng câu hỏi cuối cùng của học sinh.\n"
                    "- Nếu có tài liệu tham khảo, chỉ dùng nó khi nó thực sự liên quan.\n"
                    "- KHÔNG copy nguyên văn từ tài liệu.\n"
                    "- Giải thích bằng lời đơn giản cho học sinh THCS."
                )
                if rag_context and _is_context_relevant(rag_context, user_input):
                    system += f"\n\nTÀI LIỆU THAM KHẢO:\n{rag_context[:1200]}"

            msgs = _build_messages(system)
            last_user = next((m for m in reversed(msgs) if m.get("role") == "user"), None)
            if not last_user or last_user["content"].strip() != user_input.strip():
                msgs.append({"role": "user", "content": f"Câu hỏi: {user_input}\nHãy trả lời đúng câu hỏi này."})

            response = await call_llm_base(msgs, provider=effective_provider, verify=True, query=user_input)
            if response:
                max_rounds = 1 if effective_provider in ("gemini", "openai") else 2
                response   = await validate_and_self_correct(str(response), max_rounds=max_rounds)
                response   = await self._ensure_response_relevant(user_input, response, rag_context or "")
            return {"response": response, "action_taken": "answer_directly"}

        # use_tool_math_solve
        elif analysis["action"] == "use_tool_math_solve":
            result   = await self.tools.math_solve(user_input)
            solution = result.get("solution", "Không thể giải bài toán này.")

            if detail_level <= 2 and solution:
                shortened = await call_llm_base(
                    [{"role": "user", "content": f"Rút gọn lời giải sau thành tối đa 3 dòng, chỉ giữ kết quả cuối:\n\n{solution}"}],
                    provider=effective_provider,
                )
                if shortened:
                    solution = shortened

            if prompt_frequency >= 4 and solution:
                with_followup = await call_llm_base(
                    [{"role": "user", "content": f"Sau lời giải này, hãy đặt 1 câu hỏi gợi mở để học sinh tự kiểm tra hiểu bài:\n\n{solution}"}],
                    provider=effective_provider,
                )
                if with_followup:
                    solution = with_followup

            response = await self._ensure_response_relevant(
                user_input, solution, await get_relevant_context(user_input)
            )
            return {"response": response, "action_taken": "math_solve"}

        # use_tool_generate_question
        elif analysis["action"] == "use_tool_generate_question":
            return {
                "response":     "Chức năng tạo bài tập cần thông tin topic cụ thể từ hệ thống.",
                "action_taken": "generate_question",
            }

        # use_tool_rag_search
        elif analysis["action"] == "use_tool_rag_search":
            context = await self.tools.rag_search(_rag_query())
            if not context:
                return {"response": "Không tìm thấy thông tin liên quan trong tài liệu.", "action_taken": "rag_search"}

            system = (
                "Bạn là trợ lý toán THCS Việt Nam.\n"
                + _MATH_GROUND_TRUTH + config_block
                + "\nHƯỚNG DẪN QUAN TRỌNG:\n"
                "- Dùng tài liệu tham khảo để trả lời chính xác câu hỏi.\n"
                "- Nếu tài liệu không liên quan, chỉ trả lời theo câu hỏi.\n"
                "- KHÔNG copy nguyên văn từ tài liệu.\n"
                "- Giải thích bằng lời của mình, ngắn gọn và rõ ràng.\n"
                "- Đảm bảo format LaTeX đúng: dùng $...$ cho công thức."
            )
            msgs = _build_messages(system)
            msgs.append({
                "role": "user",
                "content": (
                    f"Câu hỏi: {user_input}\n\n"
                    f"Tài liệu tham khảo:\n{context[:1500]}\n\n"
                    "Hãy trả lời dựa trên tài liệu và câu hỏi."
                ),
            })

            response = await call_llm_base(
                msgs, provider=effective_provider, verify=True,
                query=user_input + " " + context[:500],
            )
            if response:
                max_rounds = 1 if effective_provider in ("gemini", "openai") else 2
                response   = await validate_and_self_correct(
                    str(response), max_rounds=max_rounds,
                    query=user_input + " " + context[:500],
                )
                if _is_too_similar_to_context(str(response), context):
                    response = "Xin lỗi, tôi không thể trả lời chính xác câu hỏi này. Bạn có thể hỏi lại với cách khác không?"
                else:
                    response = await self._ensure_response_relevant(user_input, response, context)
            return {"response": response, "action_taken": "rag_search"}

        return {"response": "Không hiểu yêu cầu, bạn có thể hỏi lại không?", "action_taken": "unknown"}

    async def stream_generate_question(self, topic_id: int, user_content: str) -> AsyncGenerator[str, None]:
        async for chunk in self.tools.generate_question(topic_id, user_content):
            check = self.guardrails.validate_output(chunk)
            if check["valid"]:
                yield chunk
            else:
                print(f"[MathAgent] Filtered chunk: {check['reason']}")