import os
import json
import re
import ollama
import psycopg
from pgvector.psycopg import register_vector
from typing import Any, List, Dict, Optional

OLLAMA_HOST = os.getenv("OLLAMA_HOST", "http://ollama:11434")
VECTOR_DB_URL = os.getenv("VECTOR_DB_URL")

# --- HÀM TRUY XUẤT VECTOR ---

async def get_relevant_context(user_query: str, doc_id: Optional[int] = None, limit: int = 3) -> str:
    """
    Tìm kiếm ngữ cảnh từ database sử dụng pgvector.
    Hàm này async hóa logic bạn cung cấp để dùng trong các service AI.
    """
    try:
        # 1. Chuyển đổi query thành vector sử dụng Ollama (để đồng bộ với Python service)
        local_client = ollama.AsyncClient(host=OLLAMA_HOST)
        embed_resp = await local_client.embeddings(model="nomic-embed-text", prompt=user_query)
        query_embedding = embed_resp['embedding']

        with psycopg.connect(VECTOR_DB_URL) as conn:
            register_vector(conn)
            with conn.cursor() as cur:
                # Sử dụng phép toán <=> (Cosine Distance) để tìm các đoạn gần nhất
                # Nếu có doc_id, ta lọc theo tài liệu cụ thể, nếu không thì tìm toàn bộ
                sql = """
                    SELECT content 
                    FROM document_chunks 
                    WHERE 1=1
                """
                params = []
                if doc_id:
                    sql += " AND document_id = %s"
                    params.append(doc_id)
                
                sql += " ORDER BY embedding <=> %s LIMIT %s"
                params.extend([query_embedding, limit])
                
                cur.execute(sql, params)
                rows = cur.fetchall()
                
                if not rows:
                    return ""
                return "\n".join([row[0] for row in rows])
    except Exception as e:
        print(f"!!! RAG Search Error: {e}")
        return ""

# --- HÀM GỌI LLM CƠ BẢN ---

async def call_llm_base(messages: List[Dict[str, str]], model: str = "qwen2.5:3b", is_json: bool = False) -> Any:
    local_client = ollama.AsyncClient(host=OLLAMA_HOST)
    options = {"temperature": 0.1 if is_json else 0.7, "top_p": 0.8, "num_predict": 1024}
    
    try:
        response = await local_client.chat(
            model=model,
            messages=messages,
            format="json" if is_json else None,
            options=options
        )
        content = response['message']['content']
        if is_json:
            clean_content = content.replace("```json", "").replace("```", "").strip()
            return json.loads(clean_content)
        return content
    except Exception as e:
        print(f"!!! LLM Base Error: {e}")
        return None if is_json else f"Lỗi hệ thống AI: {str(e)}"

# --- CÁC HÀM NGHIỆP VỤ EDU-AI ---

async def call_ai_service_to_analyze(context_text: str, trigger_type: str, topics_context: str) -> Dict[str, Any]:
    """Phân tích hội thoại và lỗi sai bằng RAG"""
    # Lấy context từ tài liệu (mặc định không lọc theo doc_id để bao quát kiến thức)
    rag_context = await get_relevant_context(context_text)
    
    system_prompt = (
        "Bạn là chuyên gia giáo dục Toán THCS Việt Nam.\n"
        f"KIẾN THỨC THAM KHẢO:\n{rag_context}\n\n"
        f"DANH SÁCH CHỦ ĐỀ HỢP LỆ:\n{topics_context}\n\n"
        "NHIỆM VỤ: Phân tích hội thoại, phát hiện lỗi sai. Trả về JSON:\n"
        "- has_mistake (bool), mistake_type (string), topic_id (int), is_solved (bool), reason (string)."
    )

    messages = [
        {"role": "system", "content": system_prompt},
        {"role": "user", "content": f"TRIGGER: {trigger_type}\nCONTEXT: {context_text}"}
    ]
    
    result = await call_llm_base(messages, is_json=True)
    
    # Xử lý an toàn cho topic_id
    if result:
        tid = result.get("topic_id") or result.get("topicID")
        result["topic_id"] = int(tid) if tid else 0
    return result or {"has_mistake": False, "topic_id": 0, "reason": "AI Error"}

async def call_ai_to_generate_question(topic_context: Dict[str, Any], difficulty: str) -> Optional[Dict[str, Any]]:
    """Tạo câu hỏi dựa trên nội dung tài liệu chuẩn"""
    search_query = f"Kiến thức lớp {topic_context.get('grade')} về {topic_context.get('name')}"
    rag_context = await get_relevant_context(search_query)
    
    system_prompt = (
        "Bạn là chuyên gia soạn đề Toán THCS.\n"
        f"Dựa trên tài liệu: {rag_context}\n"
        "Tạo 1 câu hỏi JSON: content (LaTeX), solution (LaTeX), difficulty."
    )

    messages = [
        {"role": "system", "content": system_prompt},
        {"role": "user", "content": f"Chủ đề: {topic_context.get('name')}, Mức độ: {difficulty}"}
    ]
    return await call_llm_base(messages, is_json=True)

async def call_ai_stream_to_generate(topic_context: Dict[str, Any], difficulty: str):
    """Stream nội dung bài tập từ RAG"""
    search_query = f"Bài tập {topic_context.get('name')} lớp {topic_context.get('grade')}"
    rag_context = await get_relevant_context(search_query)

    system_prompt = (
        "Bạn là trợ lý soạn đề EduAI. Dùng LaTeX.\n"
        f"NGỮ CẢNH: {rag_context}\n"
        "Chỉ trả về đề bài, không JSON."
    )

    local_client = ollama.AsyncClient(host=OLLAMA_HOST)
    try:
        stream = await local_client.chat(
            model="qwen2.5:3b",
            messages=[
                {"role": "system", "content": system_prompt},
                {"role": "user", "content": f"Tạo bài tập {topic_context.get('name')} mức {difficulty}"}
            ],
            stream=True
        )
        async for part in stream:
            yield part['message']['content']
    finally:
        await local_client._client.aclose()

async def call_ai_to_judge_performance(user_content: str, ai_response: str) -> int:
    """Chấm điểm dựa trên tài liệu tham khảo"""
    rag_context = await get_relevant_context(user_content)

    system_prompt = (
        "Bạn là giám khảo Toán.\n"
        f"ĐÁP ÁN THAM KHẢO:\n{rag_context}\n"
        "Chấm điểm học sinh (0-100). Chỉ trả về số."
    )
    
    messages = [
        {"role": "system", "content": system_prompt},
        {"role": "user", "content": f"Học sinh: {user_content}\nAI: {ai_response}"}
    ]
    
    result = await call_llm_base(messages)
    try:
        score_match = re.search(r'\d+', str(result))
        return min(max(int(score_match.group()), 0), 100) if score_match else 50
    except:
        return 50