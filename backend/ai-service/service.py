import os

from tasks import get_model
from pgvector.psycopg import register_vector
import psycopg


def search_context(query, doc_id=None, limit=5):
    model = get_model()
    # 1. Chuyển câu hỏi của học sinh thành Vector
    query_embedding = model.encode(query).tolist()
    
    db_url = os.getenv("VECTOR_DB_URL")
    with psycopg.connect(db_url) as conn:
        register_vector(conn)
        with conn.cursor() as cur:
            # 2. Sử dụng phép toán <=> (Cosine Distance) để tìm các đoạn gần nhất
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
            
            # Trả về danh sách các đoạn văn bản thô
            return [row[0] for row in rows]