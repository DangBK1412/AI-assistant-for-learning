import psycopg
from sentence_transformers import SentenceTransformer
from pgvector.psycopg import register_vector
import urllib
import numpy as np

# Cấu hình giống hệt file worker của bạn
MODEL_PATH = r"C:\AI_Models\vietnamese-sbert"
password = urllib.parse.quote("StrongestAdminPass!@#")
DB_URL = f"postgresql://admin_pro123:{password}@localhost:6543/math_assistant"

def test_query(question):
    model = SentenceTransformer(MODEL_PATH)
    # 1. Chuyển câu hỏi thành Vector
    query_embedding = np.array(model.encode(question))
    
    print(f"Vector Shape: {query_embedding.shape}")

    with psycopg.connect(DB_URL) as conn:
        register_vector(conn)
        with conn.cursor() as cur:
            # 2. Tìm kiếm nội dung liên quan
            # Khi dùng pgvector, truyền thẳng numpy array vào %s rất ổn định
            cur.execute("""
                SELECT content, 1 - (embedding <=> %s::vector) AS similarity
                FROM document_chunks
                ORDER BY similarity DESC
                LIMIT 3
            """, (query_embedding,))
            
            results = cur.fetchall()
            
            if not results:
                print("--- [!] Không tìm thấy dữ liệu phù hợp trong Database ---")
                return

            print(f"\n--- KẾT QUẢ CHO CÂU HỎI: '{question}' ---")
            for i, (content, score) in enumerate(results):
                # Dùng np.round hoặc format để làm đẹp điểm số
                print(f"\n[{i+1}] (Độ khớp: {score:.4f}):\n{content[:200]}...")

if __name__ == "__main__":
    test_query("Thứ tự thực hiện các phép tính như thế nào?")