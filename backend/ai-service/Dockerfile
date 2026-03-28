# STAGE 1: Builder
FROM python:3.11-slim AS builder

RUN apt-get update && apt-get install -y \
    build-essential \
    libpq-dev \
    libmupdf-dev \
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
    libpq5 \
    libmupdf-dev \
    && rm -rf /var/lib/apt/lists/*

# 1. TẠO USER ĐỂ TRÁNH CHẠY ROOT (BẢO MẬT & TRÁNH LỖI PERMISSION)
RUN useradd -m -u 1000 celeryuser
WORKDIR /app

# 2. TẠO THƯ MỤC CACHE VÀ CẤP QUYỀN TRƯỚC
RUN mkdir -p /app/hf_cache && chown -R celeryuser:celeryuser /app/hf_cache
# Biến môi trường để các thư viện AI luôn dùng folder này
ENV HF_HOME=/app/hf_cache
ENV SENTENCE_TRANSFORMERS_HOME=/app/hf_cache

# Copy thư viện từ builder
COPY --from=builder /usr/local/lib/python3.11/site-packages /usr/local/lib/python3.11/site-packages
COPY --from=builder /usr/local/bin /usr/local/bin

COPY . .
RUN chown -R celeryuser:celeryuser /app

# Chuyển sang dùng user mới tạo
USER celeryuser

CMD ["celery", "-A", "tasks", "worker", "--loglevel=info", "-P", "solo"]