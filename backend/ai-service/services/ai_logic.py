import os
import json
import ollama
from typing import Any, List, Dict, Optional

from sympy import re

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
    
async def call_ai_service_to_analyze(context_text: str, trigger_type: str, topics_context: str) -> Dict[str, Any]:
    """Phân tích hội thoại để phát hiện lỗi sai và mapping với TopicID thực tế từ DB."""
    
    system_prompt = (
        "Bạn là một chuyên gia giáo dục Toán học bậc THCS tại Việt Nam.\n"
        "NHIỆM VỤ: Phân tích hội thoại để phát hiện lỗi sai và phân loại kiến thức.\n\n"
        "DANH SÁCH CHỦ ĐỀ (TOPICS) HỢP LỆ TỪ DATABASE:\n"
        "Dưới đây là các ID và tên chủ đề bạn ĐƯỢC PHÉP sử dụng. Hãy chọn ID phù hợp nhất.\n"
        f"{topics_context}\n\n"
        "YÊU CẦU TRẢ VỀ JSON DUY NHẤT:\n"
        "- has_mistake (bool): True nếu phát hiện học sinh làm sai hoặc hổng kiến thức.\n"
        "- mistake_type (string): Phân loại ('Tính toán', 'Logic', 'Hổng kiến thức') hoặc null nếu không có lỗi.\n"
        "- topic_id (int): BẮT BUỘC chọn ID chính xác từ danh sách trên dựa vào nội dung bài toán.\n"
        "- is_solved (bool): True nếu học sinh đã hoàn thành đúng bài tập hiện tại.\n"
        "- reason (string): Giải thích ngắn gọn về lỗi hoặc tiến độ của học sinh."
    )

    user_task = (
        f"TRIGGER: {trigger_type}\n"
        f"CONTEXT HISTORY:\n{context_text}\n"
        "Yêu cầu: Phân tích dựa trên danh sách Topic đã cho và trả về định dạng JSON."
    )

    messages = [
        {"role": "system", "content": system_prompt},
        {"role": "user", "content": user_task}
    ]

    # Gọi base LLM (đã hỗ trợ cấu hình response_format={"type": "json_object"})
    result = await call_llm_base(messages, is_json=True)

    # Default fallback nếu parse lỗi hoặc AI không trả về topic_id
    default_result = {
        "has_mistake": False,
        "mistake_type": None,
        "topic_id": 1, 
        "is_solved": False,
        "reason": "Fallback: Could not determine topic precisely"
    }
    
    if result:
        # Đảm bảo topic_id trả về là kiểu int
        try:
            result["topic_id"] = int(result.get("topic_id", 1))
        except:
            result["topic_id"] = 1
        return result
        
    return default_result

async def call_ai_to_generate_question(topic_context: Dict[str, Any], difficulty: str) -> Optional[Dict[str, Any]]:
    """Gọi LLM để tạo câu hỏi toán học dựa trên context từ Go."""
    
    system_prompt = (
        "Bạn là chuyên gia soạn đề Toán THCS tại Việt Nam.\n"
        "NHIỆM VỤ: Tạo 1 câu hỏi toán học chất lượng cao.\n"
        "YÊU CẦU ĐỊNH DẠNG JSON:\n"
        "- content (string): Đề bài (Sử dụng LaTeX $ cho inline, $$ cho block).\n"
        "- solution (string): Lời giải chi tiết (Sử dụng LaTeX).\n"
        "- difficulty (string): Trả về đúng mức độ được yêu cầu.\n"
    )

    user_task = (
        f"CHỦ ĐỀ: {topic_context.get('name')}\n"
        f"KHỐI LỚP: {topic_context.get('grade')}\n"
        f"MỨC ĐỘ: {difficulty}\n"
        f"GHI CHÚ: {topic_context.get('instructions')}\n"
        "Hãy tạo một câu hỏi mới lạ, tránh lặp lại các bài toán quá cơ bản."
    )

    messages = [
        {"role": "system", "content": system_prompt},
        {"role": "user", "content": user_task}
    ]

    # Sử dụng lại hàm call_llm_base bạn đã viết rất tốt ở trên
    return await call_llm_base(messages, is_json=True)

async def call_ai_stream_to_generate(topic_context: Dict[str, Any], difficulty: str):
    """
    Generator function gọi Ollama ở chế độ Stream.
    Yield từng chunk (mảnh) text để gửi về Redis.
    """
    system_prompt = (
        "Bạn là chuyên gia soạn đề Toán EduAI cho học sinh THCS Việt Nam.\n"
        "NHIỆM VỤ: Tạo 1 bài tập toán học chất lượng.\n"
        "QUY TẮC:\n"
        "1. Luôn dùng LaTeX: $ cho công thức trong dòng, $$ cho khối riêng.\n"
        "2. Ngôn ngữ: Tiếng Việt, trình bày rõ ràng, sư phạm.\n"
        "3. Tuyệt đối không trả về JSON hay code block, chỉ trả về nội dung đề bài trực tiếp."
    )

    user_task = (
        f"CHỦ ĐỀ: {topic_context.get('name')}\n"
        f"KHỐI LỚP: {topic_context.get('grade')}\n"
        f"MỨC ĐỘ: {difficulty}\n"
        "Hãy tạo đề bài cho bài tập này."
    )

    messages = [
        {"role": "system", "content": system_prompt},
        {"role": "user", "content": user_task}
    ]

    try:
        # Gọi stream từ Ollama
        async for part in await client.chat(
            model="qwen2.5:3b", # Hoặc model bạn đang dùng
            messages=messages,
            stream=True,
            options={"temperature": 0.7}
        ):
            # part['message']['content'] chứa chunk văn bản mới nhất
            yield part['message']['content']
            
    except Exception as e:
        print(f"!!! Streaming Error: {e}")
        yield f"Lỗi trong quá trình tạo câu hỏi: {str(e)}"
        
async def call_ai_to_judge_performance(user_content: str, ai_response: str) -> int:
    system_prompt = (
        "Bạn là giám khảo Toán EduAI. Hãy chấm điểm câu trả lời của học sinh (0-100).\n"
        "100: Đúng hoàn toàn | 50: Có ý đúng nhưng chưa xong | 0: Sai hoặc nói 'không biết'.\n"
        "Chỉ trả về 1 con số duy nhất."
    )
    messages = [
        {"role": "system", "content": system_prompt},
        {"role": "user", "content": f"Học sinh: {user_content}\nAI: {ai_response}"}
    ]
    result = await call_llm_base(messages, is_json=False)
    try:
        score = int(re.search(r'\d+', str(result)).group())
        return min(max(score, 0), 100)
    except:
        return 50