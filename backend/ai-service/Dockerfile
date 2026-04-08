# STAGE 1: Builder
FROM python:3.11-slim AS builder
RUN apt-get update && apt-get install -y \
    build-essential libpq-dev libmupdf-dev \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY requirements.txt .
RUN pip install --no-cache-dir --upgrade pip && \
    pip install --no-cache-dir \
    --index-url https://pypi.org/simple \
    --extra-index-url https://download.pytorch.org/whl/cu121 \
    -r requirements.txt

# STAGE 2: Runner
FROM python:3.11-slim

# Cài đặt runtime dependencies
RUN apt-get update && apt-get install -y \
    libpq5 libmupdf-dev tesseract-ocr libtesseract-dev tesseract-ocr-vie \
    && rm -rf /var/lib/apt/lists/*

# 1. Tạo user và thư mục
RUN useradd -m -u 1000 celeryuser
WORKDIR /app
# Tạo sẵn folder để mount volume và đảm bảo quyền sở hữu
RUN mkdir -p /app/AI_Models && chown -R celeryuser:celeryuser /app/AI_Models

# 2. CẤU HÌNH BIẾN MÔI TRƯỜNG CHẠY OFFLINE (QUAN TRỌNG)
ENV HF_HOME=/app/AI_Models
ENV SENTENCE_TRANSFORMERS_HOME=/app/AI_Models
# Ép các thư viện không được dùng internet để tải model
ENV TRANSFORMERS_OFFLINE=1
ENV HF_DATASETS_OFFLINE=1

# 3. Copy thư viện từ builder
COPY --from=builder /usr/local/lib/python3.11/site-packages /usr/local/lib/python3.11/site-packages
COPY --from=builder /usr/local/bin /usr/local/bin

# 4. Copy source code và phân quyền
COPY . .
RUN chown -R celeryuser:celeryuser /app
RUN chmod +x /app/start.sh

USER celeryuser

CMD ["/app/start.sh"]