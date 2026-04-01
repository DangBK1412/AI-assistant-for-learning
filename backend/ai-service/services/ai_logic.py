import os
import json
import ollama
from typing import Any, List, Dict, Optional

OLLAMA_HOST = os.getenv("OLLAMA_HOST", "http://ollama:11434")
client = ollama.AsyncClient(host=OLLAMA_HOST)

# Prompt cho Chatbot
SYSTEM_PROMPT = (
    "Bạn là trợ lý toán học EduAI. Quy tắc hiển thị:\n"
    "1. CÔNG THỨC TRONG DÒNG: Luôn viết dạng $A = B$. Tuyệt đối KHÔNG xuống dòng sau dấu $.\n"
    "2. CÔNG THỨC KHỐI: Chỉ dùng $$ khi công thức rất dài. Đặt $$ ở dòng riêng.\n"
    "3. KÝ TỰ: Chỉ dùng ký tự Latinh (a, b, c, r, h...). KHÔNG dùng ký tự lạ.\n"
    "4. NGÔN NGỮ: Giải thích ngắn gọn bằng tiếng Việt, công thức viết ngay sau dấu hai chấm."
)

async def call_llm_base(messages: List[Dict[str, str]], model: str = "qwen2.5:3b", is_json: bool = False) -> Any:
    """Hàm gọi Ollama Async dùng chung cho toàn bộ service"""
    options = {
        "temperature": 0.1 if is_json else 0.7, 
        "top_p": 0.8,
        "num_predict": 1024
    }
    
    try:
        response = await client.chat(
            model=model,
            messages=messages,
            format="json" if is_json else None,
            options=options
        )
        content = response['message']['content']
        
        if is_json:
            # Làm sạch chuỗi nếu AI trả về markdown code block
            clean_content = content.replace("```json", "").replace("```", "").strip()
            return json.loads(clean_content)
        return content
        
    except Exception as e:
        print(f"!!! LLM Base Error: {e}")
        return None if is_json else f"Lỗi hệ thống AI: {str(e)}"
    
async def call_ai_service_to_analyze(context_text: str, trigger_type: str) -> Dict[str, Any]:
    """Phân tích hội thoại để phát hiện lỗi sai và mapping với TopicID."""
    
    system_prompt = (
        "Bạn là một chuyên gia giáo dục Toán học. Phân tích hội thoại giữa học sinh và trợ lý.\n"
        "Xác định xem học sinh có mắc lỗi sai kiến thức, tính toán hay logic không.\n"
        "Trả về JSON duy nhất với các trường:\n"
        "- has_mistake (bool): True nếu phát hiện lỗi sai.\n"
        "- mistake_type (string): Phân loại lỗi ('Tính toán', 'Logic', 'Hổng kiến thức').\n"
        "- topic_id (int): ID chủ đề (Ví dụ: 1-Hằng đẳng thức, 2-Phương trình, 3-Hình học).\n"
        "- is_solved (bool): True nếu học sinh đã giải xong bài đúng.\n"
        "- reason (string): Giải thích ngắn gọn lỗi sai."
    )

    user_task = (
        f"TRIGGER: {trigger_type}\n"
        f"CONTEXT HISTORY:\n{context_text}\n"
        "Yêu cầu: Phân tích và trả về JSON kết quả."
    )

    messages = [
        {"role": "system", "content": system_prompt},
        {"role": "user", "content": user_task}
    ]

    result = await call_llm_base(messages, is_json=True)

    # Default fallback nếu parse lỗi
    default_result = {
        "has_mistake": False,
        "mistake_type": None,
        "topic_id": 1, # Mặc định topic 1 nếu không xác định được
        "is_solved": False,
        "reason": "Analysis failed"
    }
    return result if result else default_result