import os
from tasks import process_pdf

pending_ids = [1, 2, 3, 4, 5, 6, 7, 8]
file_paths = {
    1: "/app/uploads/fb74bf99-6a27-4941-a76e-9ef735efa48b.pdf",
    2: "/app/uploads/10b0dfb9-4c76-4554-9fb9-2058fd86a8c5.pdf",
    3: "/app/uploads/2ca366ce-0969-4a65-9b38-4e9a077aa995.pdf",
    4: "/app/uploads/2ee871b5-295b-4a73-a8bc-516e8d31f350.pdf",
    5: "/app/uploads/6878ae3f-412d-428b-bbbd-fbdef61d43a8.pdf",
    6: "/app/uploads/62286a52-1788-49f0-8503-aea7d7ed6d9b.pdf",
    7: "/app/uploads/ba62d82a-5430-4ec9-9394-d27a6bf817a2.pdf", 
    8: "/app/uploads/c17a87da-c9db-489c-8295-a767bfcd3ffa.pdf"
}

for doc_id in pending_ids:
    print(f"Đang gửi task xử lý document ID: {doc_id}")
    process_pdf.delay(doc_id, file_paths[doc_id])

print("Đã trigger xong. Kiểm tra log của Celery worker.")