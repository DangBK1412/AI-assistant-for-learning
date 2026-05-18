from __future__ import annotations

import json
import logging
import os
import re
from typing import Any, Callable, Coroutine, Dict, List, Optional
from google import genai as google_genai 
from dotenv import load_dotenv
from openai import AsyncOpenAI
from openai import RateLimitError as OpenAIRateLimitError

load_dotenv()
logger = logging.getLogger(__name__)


MAX_REFLECT_RETRIES = 2   # Số lần reflect tối đa trước khi chấp nhận kết quả
AGENT_MODEL_GEMINI  = "gemini-2.0-flash"      # Valid Gemini API model ID
AGENT_MODEL_OPENAI  = "gpt-4o-mini"

class ProviderQuotaError(Exception):
    """Raise khi provider hết quota / rate limit — cần fallback sang provider khác."""

gemini_client = google_genai.Client(api_key=os.getenv("GEMINI_API_KEY"))
openai_client = AsyncOpenAI(api_key=os.getenv("OPENAI_API_KEY"))

async def call_gemini_api(
    messages: List[Dict[str, str]],
    is_json: bool = False,
) -> Any:
    """
    Gọi Gemini và trả về str (hoặc dict nếu is_json=True).
    Raise ProviderQuotaError khi 429/RESOURCE_EXHAUSTED để _call_fallback
    có thể update _quota_state đúng cách.
    Trả về None khi lỗi khác.
    """
    try:
        system_instr, user_parts = _split_messages(messages)

        response = await gemini_client.aio.models.generate_content(
            model=AGENT_MODEL_GEMINI,
            contents=user_parts,
            config=google_genai.types.GenerateContentConfig(
                system_instruction=system_instr or None,
                response_mime_type="application/json" if is_json else "text/plain",
                temperature=0.2 if is_json else 0.7,
            ),
        )

        content = response.text
        if not content or not content.strip():
            logger.warning("Gemini returned empty response")
            return None
        
        if is_json:
            parsed = _safe_parse_json(content)
            if parsed is None:
                logger.warning("Failed to parse Gemini JSON response: %.100s", content)
                return None
            return parsed
        return content.strip()

    except Exception as e:
        err_str = str(e)
        if "429" in err_str or "RESOURCE_EXHAUSTED" in err_str:
            raise ProviderQuotaError(err_str) from e
        logger.error("Gemini API error: %s", e)
        return None


async def call_gpt_api(
    messages: List[Dict[str, str]],
    is_json: bool = False,
    model: str = AGENT_MODEL_OPENAI,
) -> Any:
    try:
        response = await openai_client.chat.completions.create(
            model=model,
            messages=messages,
            response_format={"type": "json_object"} if is_json else None,
            temperature=0.2 if is_json else 0.7,
        )
        content = response.choices[0].message.content
        if not content or not content.strip():
            logger.warning("OpenAI returned empty response")
            return None
        
        if is_json:
            parsed = _safe_parse_json(content)
            if parsed is None:
                logger.warning("Failed to parse OpenAI JSON response: %.100s", content)
                return None
            return parsed
        return content.strip()

    except OpenAIRateLimitError as e:
        logger.warning("OpenAI quota exceeded, will fallback to Gemini: %s", e)
        raise ProviderQuotaError("OpenAI quota exceeded") from e

    except Exception as e:
        logger.error("OpenAI API error: %s", e)
        return None

import asyncio
import time

class _QuotaState:
    _COOLDOWN_SECS = 60

    def __init__(self) -> None:
        self._blocked_until: Dict[str, float] = {}

    def mark_exhausted(self, provider: str, retry_after_secs: float = 60.0) -> None:
        self._blocked_until[provider] = time.monotonic() + retry_after_secs
        logger.warning("[QuotaState] Provider '%s' blocked for %.0fs", provider, retry_after_secs)

    def is_available(self, provider: str) -> bool:
        blocked = self._blocked_until.get(provider, 0.0)
        return time.monotonic() >= blocked

    def all_exhausted(self, *providers: str) -> bool:
        return all(not self.is_available(p) for p in providers)


_quota_state = _QuotaState()


def _parse_retry_delay(error_msg: str, default: float = 60.0) -> float:
    """Trích retry delay từ message lỗi Gemini (retryDelay: '18s')."""
    import re
    m = re.search(r"retry(?:Delay)?['\"]?\s*[:\s]+['\"]?(\d+(?:\.\d+)?)", str(error_msg))
    return float(m.group(1)) + 2 if m else default

LLMFn = Callable[[List[Dict[str, str]], bool], Coroutine[Any, Any, Any]]

ContextFn = Callable[[str], Coroutine[Any, Any, str]]


class EduAgent:
    """
    Agent giáo dục Toán THCS với 4 bước: Gate → Retrieve → Answer → Reflect.

    Tối ưu token:
      - Gate chỉ dùng LLM khi keyword fast-path không khớp
      - Reflect chỉ chạy 1 lần (MAX_REFLECT_RETRIES=1) — đủ phát hiện lỗi rõ ràng
      - Khi cả 2 provider hết quota → bỏ Gate/Reflect, chỉ giữ Answer với Ollama

    Args:
        llm_fn:          Hàm LLM chính (OpenAI hoặc Gemini).
        fallback_llm_fn: Hàm LLM dự phòng khi primary bị quota.
        ollama_fn:       Hàm LLM Ollama local — last resort khi cả 2 cloud hết quota.
        get_context_fn:  Hàm RAG async(query) → str.
    """
    _MATH_KEYWORDS = (
        "toán", "bài", "giải", "tính", "phương trình", "hình", "số",
        "phần trăm", "căn", "đại số", "hàm số", "tam giác", "góc",
        "diện tích", "thể tích", "xác suất", "thống kê", "đồ thị",
        "ước", "bội", "phân số", "hằng đẳng thức", "bất phương trình",
        "chứng minh", "đề", "luyện", "bài tập", "ví dụ", "cách làm",
    )
    _OFF_TOPIC_KEYWORDS = (
        "thời tiết", "bóng đá", "nấu ăn", "lịch sử", "địa lý",
        "âm nhạc", "phim", "thể thao", "chính trị", "kinh tế",
    )

    # Tên provider để theo dõi quota state
    _PRIMARY_KEY  = "openai"
    _FALLBACK_KEY = "gemini"

    def __init__(
        self,
        llm_fn: Optional[LLMFn] = None,
        fallback_llm_fn: Optional[LLMFn] = None,
        ollama_fn: Optional[LLMFn] = None,
        get_context_fn: Optional[ContextFn] = None,
        primary_key: str = "openai",
        fallback_key: str = "gemini",
    ) -> None:
        self._llm          = llm_fn or call_gemini_api
        self._fallback_llm = fallback_llm_fn or call_gemini_api
        self._ollama_fn    = ollama_fn
        self._get_context  = get_context_fn
        self._primary_key  = primary_key
        self._fallback_key = fallback_key

    async def _call_llm(
        self,
        messages: List[Dict[str, str]],
        is_json: bool,
        provider_key: str = _PRIMARY_KEY,
    ) -> Any:
        # Nếu primary đang trong cooldown, skip thẳng sang fallback
        if not _quota_state.is_available(self._primary_key):
            return await self._call_fallback(messages, is_json)

        try:
            return await self._llm(messages, is_json)
        except ProviderQuotaError as e:
            delay = _parse_retry_delay(str(e), default=3600.0)
            _quota_state.mark_exhausted(self._primary_key, retry_after_secs=delay)
            logger.warning("[Agent] Primary (%s) quota exhausted → fallback", self._primary_key)
            return await self._call_fallback(messages, is_json)

    async def _call_fallback(
        self,
        messages: List[Dict[str, str]],
        is_json: bool,
    ) -> Any:
        """Thử fallback provider; nếu cũng hết quota thì dùng Ollama."""
        if not _quota_state.is_available(self._fallback_key):
            logger.warning("[Agent] Fallback (%s) also in cooldown → Ollama/None", self._fallback_key)
            return await self._call_ollama_or_none(messages, is_json)

        try:
            return await self._fallback_llm(messages, is_json)
        except ProviderQuotaError as e:
            # call_gemini_api / call_gpt_api đã raise ProviderQuotaError với đầy đủ info
            delay = _parse_retry_delay(str(e), default=60.0)
            _quota_state.mark_exhausted(self._fallback_key, retry_after_secs=delay)
            logger.warning("[Agent] Fallback (%s) quota exhausted (%.0fs) → Ollama", self._fallback_key, delay)
            return await self._call_ollama_or_none(messages, is_json)
        except Exception as e:
            logger.error("[Agent] Fallback (%s) error: %s", self._fallback_key, e)
            return await self._call_ollama_or_none(messages, is_json)

    async def _call_ollama_or_none(
        self,
        messages: List[Dict[str, str]],
        is_json: bool,
    ) -> Any:
        """Last resort: Ollama local. Nếu không có thì trả None."""
        if self._ollama_fn:
            try:
                logger.info("[Agent] Using Ollama local as last resort")
                return await self._ollama_fn(messages, is_json)
            except Exception as e:
                logger.error("[Agent] Ollama error: %s", e)
        return None

    # ------------------------------------------------------------------
    # Public API
    # ------------------------------------------------------------------

    def _cloud_available(self) -> bool:
        """True nếu còn ít nhất 1 cloud provider có thể dùng."""
        return (
            _quota_state.is_available(self._primary_key)
            or _quota_state.is_available(self._fallback_key)
        )

    async def run(
        self,
        messages: List[Dict[str, str]],
        is_json: bool = False,
        skip_gate=False, skip_reflect=False
    ) -> Any:
        """
        Chạy pipeline Agent. Check quota TRƯỚC MỖI BƯỚC để tránh
        gọi LLM khi biết chắc sẽ fail.

          - Có cloud:    Gate → Retrieve → Answer → Reflect
          - Hết cloud:   Retrieve → Answer (Ollama) — bỏ Gate/Reflect
        """
        user_query = _extract_last_user_message(messages)

        # ── Bước 1: GATE — chỉ chạy khi còn cloud ─────────────────────
        if not skip_gate and self._cloud_available():
            gate_result = await self._step_gate(user_query)
            if not gate_result["in_scope"]:
                logger.info("[Agent] GATE rejected")
                return gate_result["reason"]
        else:
            logger.warning("[Agent] No cloud provider available — skip Gate/Reflect, use Ollama")

        # ── Bước 2: RETRIEVE ───────────────────────────────────────────
        rag_context = ""
        if self._get_context:
            try:
                rag_context = await self._get_context(user_query)
                logger.info("[Agent] RETRIEVE: %d chars", len(rag_context))
            except Exception as e:
                logger.warning("[Agent] RETRIEVE failed (ignored): %s", e)

        # ── Bước 3: ANSWER ─────────────────────────────────────────────
        enriched_messages = _inject_rag_context(messages, rag_context)
        answer = await self._step_answer(enriched_messages, is_json)

        # ── Bước 4: REFLECT — check lại quota SAU Answer vì có thể đã hết ──
        if not skip_reflect and self._cloud_available():
            reflection = await self._step_reflect(user_query, answer)
            if not reflection["ok"]:
                logger.info("[Agent] REFLECT fail: %s — regenerating", reflection["issue"])
                enriched_messages = _append_self_critique(
                    enriched_messages, str(answer), reflection["issue"]
                )
                answer = await self._step_answer(enriched_messages, is_json)
        else:
            logger.info("[Agent] No cloud available — skip Reflect")

        return answer

    # ------------------------------------------------------------------
    # Bước 1 — GATE
    # ------------------------------------------------------------------

    async def _step_gate(self, user_query: str) -> Dict[str, Any]:
        """
        Trả về {"in_scope": bool, "reason": str}.
        Kiểm tra nhanh bằng keyword trước; chỉ gọi LLM khi không chắc.
        """
        query_lower = user_query.lower()

        # Fast-path: từ khoá rõ ràng ngoài phạm vi
        for kw in self._OFF_TOPIC_KEYWORDS:
            if kw in query_lower:
                return {
                    "in_scope": False,
                    "reason": (
                        f"Tôi là trợ lý Toán THCS, không thể trả lời câu hỏi về "
                        f"chủ đề này. Bạn hãy hỏi các câu hỏi liên quan đến "
                        f"Toán học nhé!"
                    ),
                }
        
        for kw in self._MATH_KEYWORDS:
            if kw in query_lower:
                return {"in_scope": True, "reason": ""}
            
        if not self._cloud_available():
            return {"in_scope": True, "reason": ""}

        # LLM gate: phân loại câu hỏi có thuộc Toán THCS không
        gate_messages = [
            {
                "role": "system",
                "content": (
                    "Bạn là bộ lọc câu hỏi cho hệ thống dạy Toán THCS Việt Nam.\n"
                    "Nhiệm vụ: phán đoán câu hỏi có thuộc phạm vi Toán THCS không.\n"
                    "Phạm vi HỢP LỆ: số học, đại số, hình học, thống kê, lượng giác "
                    "(lớp 6-9), xin giải bài toán, hỏi khái niệm toán, yêu cầu tạo đề.\n"
                    "Phạm vi KHÔNG HỢP LỆ: chủ đề ngoài toán học, câu hỏi gây hại, "
                    "yêu cầu nội dung không phù hợp.\n\n"
                    "Trả về JSON: {\"in_scope\": true/false, \"reason\": \"<lý do ngắn gọn>\"}"
                ),
            },
            {"role": "user", "content": f"Câu hỏi: {user_query}"},
        ]

        result = await self._call_llm(gate_messages, True)   # is_json=True

        if isinstance(result, dict) and "in_scope" in result:
            if not result["in_scope"]:
                # Làm mềm lý do từ chối nếu LLM trả về tiếng Anh / cứng nhắc
                result["reason"] = (
                    "Tôi chỉ hỗ trợ các câu hỏi về Toán THCS (lớp 6-9). "
                    "Bạn có câu hỏi toán nào muốn hỏi không?"
                )
            return result

        # Fallback nếu LLM trả về không hợp lệ → cho phép đi tiếp
        logger.warning("[Agent] GATE LLM returned invalid result, defaulting in_scope=True")
        # Nếu result là None hoặc dict không có 'in_scope' key, cho phép tiếp tục
        if result is None:
            logger.info("[Agent] All providers unavailable in GATE step, allowing query to proceed")
        return {"in_scope": True, "reason": ""}

    # ------------------------------------------------------------------
    # Bước 3 — ANSWER
    # ------------------------------------------------------------------

    async def _step_answer(
        self,
        messages: List[Dict[str, str]],
        is_json: bool,
    ) -> Any:
        """Gọi LLM sinh câu trả lời chính thức."""
        result = await self._call_llm(messages, is_json)
        if result is None:
            # Tất cả provider đều không khả dụng - cảnh báo rõ ràng
            error_msg = "Xin lỗi, hệ thống AI tạm thời không khả dụng do quá tải. Vui lòng thử lại sau vài phút."
            logger.error("[Agent] All providers exhausted, no fallback available")
            return {} if is_json else error_msg
        
        # Validate result để tránh gửi content rỗng hoặc malformed
        if is_json:
            if not isinstance(result, dict) or not result:
                logger.warning("[Agent] ANSWER returned empty/invalid JSON: %s", result)
                return {}
        else:
            if not isinstance(result, str) or not result.strip():
                logger.warning("[Agent] ANSWER returned empty/invalid text: %s", result)
                return "Xin lỗi, hệ thống không thể tạo câu trả lời. Vui lòng thử lại."
        
        return result

    # ------------------------------------------------------------------
    # Bước 4 — REFLECT
    # ------------------------------------------------------------------

    async def _step_reflect(
        self,
        original_query: str,
        answer: Any,
    ) -> Dict[str, Any]:
        """
        Tự đánh giá câu trả lời. Trả về {"ok": bool, "issue": str}.
        """
        answer_text = (
            json.dumps(answer, ensure_ascii=False)
            if isinstance(answer, dict) else str(answer)
        )
        
        if len(answer_text.strip()) > 100:
            # Kiểm tra tiếng Anh lộ liễu ngoài LaTeX/code block
            text_only = re.sub(r'\$[^$]+\$|\$\$[\s\S]+?\$\$|```[\s\S]+?```', '', answer_text)
            english_ratio = len(re.findall(r'\b[a-zA-Z]{4,}\b', text_only)) / max(len(text_only.split()), 1)
            if english_ratio < 0.15:  # < 15% từ tiếng Anh → OK
                return {"ok": True, "issue": ""}

        reflect_messages = [
            {
                "role": "system",
                "content": (
                    "Bạn là giáo viên Toán THCS kiểm tra chất lượng câu trả lời AI.\n"
                    "Đánh giá theo các tiêu chí:\n"
                    "1. Ngôn ngữ: toàn bộ phải là Tiếng Việt\n"
                    "2. Liên quan: có trả lời đúng câu hỏi không\n"
                    "3. Toán học: có lỗi tính toán lộ liễu không\n"
                    "4. Cấu trúc: nếu là JSON thì phải hợp lệ\n\n"
                    "Trả về JSON: {\"ok\": true/false, \"issue\": \"<mô tả lỗi hoặc rỗng>\"}"
                ),
            },
            {
                "role": "user",
                "content": (
                    f"CÂU HỎI GỐC:\n{original_query}\n\n"
                    f"CÂU TRẢ LỜI CỦA AI:\n{answer_text}"
                ),
            },
        ]

        result = await self._call_llm(reflect_messages, True)   # is_json=True

        if isinstance(result, dict) and "ok" in result:
            return result

        # Fallback: không phân tích được → coi là ổn
        logger.warning("[Agent] REFLECT LLM returned invalid result, defaulting ok=True")
        return {"ok": True, "issue": ""}


# ---------------------------------------------------------------------------
# Master router — giữ nguyên để ai_logic.py không cần sửa
# ---------------------------------------------------------------------------

async def call_ai_agent(
    messages: List[Dict[str, str]],
    is_json: bool = False,
    get_context_fn: Optional[ContextFn] = None,
    ollama_fn: Optional[LLMFn] = None,
    skip_gate=False, skip_reflect=False
) -> Any:
    provider = os.getenv("AI_PROVIDER", "gemini").lower()
    if (not _quota_state.is_available("openai") and
        not _quota_state.is_available("gemini")):
        if ollama_fn:
            logger.warning("[Agent] Both providers in cooldown → direct Ollama")
            return await ollama_fn(messages, is_json)
        return "Hệ thống đang bận, vui lòng thử lại sau." if not is_json else {}
    
    if provider == "openai":
        primary_fn   = call_gpt_api
        fallback_fn  = call_gemini_api
        primary_key  = "openai"
        fallback_key = "gemini"
    elif provider == "gemini":
        primary_fn   = call_gemini_api
        fallback_fn  = call_gemini_api
        primary_key  = "gemini"
        fallback_key = "gemini"
    else:
        logger.warning("[Agent] Provider '%s' không hỗ trợ Agent, dùng Gemini", provider)
        primary_fn   = call_gemini_api
        fallback_fn  = call_gemini_api
        primary_key  = "gemini"
        fallback_key = "gemini"

    agent = EduAgent(
        llm_fn=primary_fn,
        fallback_llm_fn=fallback_fn,
        ollama_fn=ollama_fn,
        get_context_fn=get_context_fn,
        primary_key=primary_key,
        fallback_key=fallback_key,
    )
    return await agent.run(messages, is_json=is_json,skip_gate=skip_gate, 
                           skip_reflect=skip_reflect)


# ---------------------------------------------------------------------------
# Helpers nội bộ
# ---------------------------------------------------------------------------

def _split_messages(
    messages: List[Dict[str, str]],
) -> tuple[str, str]:
    """Tách system instruction và phần user/assistant thành 2 string."""
    system_parts: List[str] = []
    other_parts:  List[str] = []

    for m in messages:
        role    = m.get("role", "user")
        content = m.get("content", "")
        if role == "system":
            system_parts.append(content)
        else:
            other_parts.append(f"{role}: {content}")

    return "\n".join(system_parts), "\n".join(other_parts)


def _extract_last_user_message(messages: List[Dict[str, str]]) -> str:
    """Lấy nội dung tin nhắn user cuối cùng."""
    for m in reversed(messages):
        if m.get("role") == "user":
            return m.get("content", "")
    return ""


def _inject_rag_context(
    messages: List[Dict[str, str]],
    rag_context: str,
) -> List[Dict[str, str]]:
    """
    Chèn RAG context vào system message đầu tiên.
    Nếu không có system message thì thêm mới.
    """
    if not rag_context:
        return messages

    injected = list(messages)   # shallow copy, không mutate bản gốc
    rag_block = f"\n\n--- KIẾN THỨC THAM KHẢO (RAG) ---\n{rag_context}\n---"

    for i, m in enumerate(injected):
        if m.get("role") == "system":
            injected[i] = {**m, "content": m["content"] + rag_block}
            return injected

    # Không có system message → thêm mới ở đầu
    injected.insert(0, {"role": "system", "content": rag_block.strip()})
    return injected


def _append_self_critique(
    messages: List[Dict[str, str]],
    bad_answer: str,
    issue: str,
) -> List[Dict[str, str]]:
    """
    Thêm cặp (assistant câu trả lời cũ) + (user yêu cầu sửa)
    vào cuối message list để LLM biết cần cải thiện gì.
    """
    return messages + [
        {"role": "assistant", "content": bad_answer},
        {
            "role": "user",
            "content": (
                f"Câu trả lời trên có vấn đề: {issue}\n"
                "Hãy sửa lại, đảm bảo:\n"
                "- Toàn bộ nội dung bằng Tiếng Việt\n"
                "- Các bước tính toán chính xác\n"
                "- Đúng định dạng yêu cầu"
            ),
        },
    ]


def _safe_parse_json(text: str) -> Optional[Dict]:
    """Parse JSON an toàn, xử lý markdown fence, trailing commas, và dữ liệu không hoàn chỉnh."""
    if not text:
        return None
    
    try:
        # Bỏ markdown fence
        clean = text.replace("```json", "").replace("```", "").strip()
        if not clean:
            return None
        
        # Thử parse JSON thuần
        return json.loads(clean)
    
    except json.JSONDecodeError:
        # Thử fix trailing commas: , } → }
        try:
            fixed = re.sub(r',(\s*[}\]])', r'\1', clean)
            return json.loads(fixed)
        except json.JSONDecodeError:
            pass
        
        # Nếu JSON bị cắt giữa chừng, thử hoàn thành nó
        try:
            # Đếm { và }, nếu } thiếu thì thêm
            open_braces = clean.count('{')
            close_braces = clean.count('}')
            if open_braces > close_braces:
                fixed = clean + '}' * (open_braces - close_braces)
                return json.loads(fixed)
        except json.JSONDecodeError:
            pass
        
        logger.warning("JSON parse failed after retries | raw: %.100s", text)
        return None
    
    except (TypeError, ValueError) as e:
        logger.warning("JSON parse error: %s", e)
        return None