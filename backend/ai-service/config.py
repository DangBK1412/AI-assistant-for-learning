import os
from dotenv import load_dotenv

load_dotenv()

INTERNAL_SERVICE_KEY = os.getenv("AI_INTERNAL_SERVICE_KEY")

if not INTERNAL_SERVICE_KEY:
    raise ValueError("LỖI: AI_INTERNAL_SERVICE_KEY chưa được cấu hình trong file .env")

print(f"Service Key đã được tải thành công.")