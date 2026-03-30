import os
from dotenv import load_dotenv

# 1. Tải các biến môi trường từ file .env vào os.environ
load_dotenv()

# 2. Lấy giá trị key, có thể đặt giá trị mặc định nếu không tìm thấy
INTERNAL_SERVICE_KEY = os.getenv("AI_INTERNAL_SERVICE_KEY")

# 3. (Tùy chọn) Kiểm tra nếu Key trống thì báo lỗi ngay lúc khởi động
if not INTERNAL_SERVICE_KEY:
    raise ValueError("LỖI: AI_INTERNAL_SERVICE_KEY chưa được cấu hình trong file .env")

print(f"Service Key đã được tải thành công.")