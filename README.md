# Hướng dẫn cài đặt và chạy dự án AI Assistant for Learning

Dự án này sử dụng kiến trúc với các thành phần backend (Go và Python), frontend (React) và các dịch vụ hỗ trợ như PostgreSQL, Redis, Ollama, và Nginx.

## 1. Yêu cầu hệ thống

Đảm bảo bạn đã cài đặt các công cụ sau:

*   Docker và Docker Compose
*   Git
*   Python 3.9+
*   Node.js và npm/yarn (cho frontend)
*   Go 1.21+ (cho backend Go)

## 2. Cấu hình môi trường

**Cấu hình biến môi trường:**

Tạo một file `.env` từ `.env.example` trong thư mục gốc của dự án và điều chỉnh các giá trị nếu cần. Các biến quan trọng bao gồm:

*   `DB_HOST`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`: Thông tin kết nối PostgreSQL.
*   `REDIS_HOST`: Host của Redis.
*   `AI_INTERNAL_SERVICE_KEY`: Key bảo mật cho dịch vụ AI.
*   `OLLAMA_MODELS_PATH`: Đường dẫn lưu trữ model cho Ollama (ví dụ: `./ollama_models`).
*   `AI_MODELS_STORE_PATH`: Đường dẫn lưu trữ model cho AI Service (HuggingFace/SentenceTransformers) (ví dụ: `./ai_models`).
*   `NS_LLM_MODEL`: Tên model Ollama được sử dụng (mặc định là `qwen2.5:3b`).
*   `MODEL_LOCAL_PATH`: Đường dẫn local đến model SentenceTransformer (mặc định là `/app/AI_Models/vietnamese-sbert`).

**Ví dụ file .env:**

```env
DB_HOST=postgres
DB_PORT=5432
DB_USER=admin_pro123
DB_PASSWORD=StrongestAdminPass123
DB_NAME=math_assistant
DB_SSLMODE=disable

REDIS_HOST=redis
REDIS_PORT=6379
CELERY_BROKER_DOCKER=redis://redis:6379/0
CELERY_BROKER_URL=redis://localhost:6379/0

APP_PORT=8080
JWT_SECRET=your_jwt_secret_key_here
AI_INTERNAL_SERVICE_KEY=svc-go-ai-secret
AI_SERVICE_URL=http://ai-service:5000
GO_API_URL=http://go-core:8080/api/v1/ai

UPLOAD_DIR=./uploads
OLLAMA_MODELS_PATH=./ollama_models
AI_MODELS_STORE_PATH=./ai_models
TRANSFORMERS_OFFLINE=1
HF_DATASETS_OFFLINE=1

NS_LLM_MODEL=qwen2.5:3b # Model Ollama
MODEL_LOCAL_PATH=./AI_Models/vietnamese-sbert # Model SentenceTransformer

VITE_BACKEND_API_URL=/api/v1
```

## 3. Chạy dự án với Docker Compose

Chạy tất cả các services (Postgres, Redis, Go Backend, AI Service Python, Nginx, Frontend):

```bash
docker-compose up --build -d
```

Để xem logs:

```bash
docker-compose logs -f
```

Để dừng các services:

```bash
docker-compose down
```

## 4. Các Model AI được sử dụng

*   **Ollama (LLM cho xử lý ngôn ngữ tự nhiên và giải thích):**
    *   **Tên Model:** `qwen2.5:3b` (mặc định, có thể thay đổi bằng biến `NS_LLM_MODEL` trong `.env`)
    *   **Mô tả:** Được sử dụng để phân tích ý định của người dùng (intent parsing) và tạo ra các giải thích chi tiết cho các bài toán toán học. Ollama chạy cục bộ và yêu cầu bạn phải cài đặt Ollama runtime và tải model tương ứng.
    *   **Cách tải model:**
        Nếu bạn đã cài đặt Ollama, bạn có thể tải model bằng lệnh sau:
        ```bash
        ollama pull qwen2.5:3b
        ```
        **Link tham khảo:** [Ollama Models](https://ollama.com/library/qwen2.5)

*   **SentenceTransformer (Embeddings cho tìm kiếm ngữ cảnh):**
    *   **Tên Model:** `vietnamese-sbert` (mặc định, cấu hình qua `MODEL_LOCAL_PATH` trong `.env`)
    *   **Mô tả:** Được sử dụng để chuyển đổi văn bản thành các vector số (embeddings) để thực hiện tìm kiếm ngữ cảnh (context search) trong cơ sở dữ liệu vector. Model này được tải và lưu trữ cục bộ.
    *   **Cách tải model:**
        Model này có thể được tải tự động bởi `SentenceTransformer` nếu chưa có. Tuy nhiên, để đảm bảo hoạt động offline, bạn nên đặt biến môi trường `TRANSFORMERS_OFFLINE=1` và `HF_DATASETS_OFFLINE=1` và đảm bảo model đã được tải vào thư mục được chỉ định bởi `MODEL_LOCAL_PATH`.
        Bạn có thể tải model `vietnamese-sbert` từ Hugging Face:
        **Link tham khảo:** [vietnamese-sbert trên Hugging Face](https://huggingface.co/keepitreal/vietnamese-sbert)

*   **EasyOCR (Nhận dạng ký tự quang học):**
    *   **Mô tả:** Được sử dụng để trích xuất văn bản từ hình ảnh trong các tệp PDF, đặc biệt hữu ích cho các trang PDF chứa hình ảnh hoặc văn bản không thể sao chép trực tiếp. Hỗ trợ tiếng Việt (`vi`) và tiếng Anh (`en`).
    *   **Link tham khảo:** [EasyOCR GitHub](https://github.com/JaidedAI/EasyOCR)

## 5. Truy cập ứng dụng

Sau khi tất cả các services đã chạy, bạn có thể truy cập frontend tại:

```
http://localhost:80
```

Hoặc cổng mà Nginx được cấu hình.
