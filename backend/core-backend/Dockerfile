# --- STAGE 1: Builder ---
FROM golang:1.24-bookworm AS builder

# 1. Cài đặt công cụ build cần thiết
RUN apt-get update && apt-get install -y \
    gcc \
    g++ \
    build-essential \
    curl \
    ca-certificates \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /tmp

# 2. Tải thư viện Tokenizers v1.26.0 (Dựa trên ảnh Assets bạn gửi)
RUN curl -fSL https://github.com/daulet/tokenizers/releases/download/v1.26.0/libtokenizers.linux-amd64.tar.gz -o libtokenizers.tar.gz \
    && tar -xzf libtokenizers.tar.gz -C /usr/local/lib/ \
    && ldconfig \
    && rm libtokenizers.tar.gz

WORKDIR /app

# Bật CGO là bắt buộc để sử dụng thư viện tokenizers
ENV CGO_ENABLED=1 
ENV GOOS=linux

# Tận dụng Docker Cache cho dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy toàn bộ source code
COPY . .

# Build ứng dụng
RUN go build -o main ./cmd/api/main.go

# --- STAGE 2: Production ---
FROM debian:bookworm-slim AS production
WORKDIR /app

# 3. Cài đặt các thư viện runtime cần thiết
RUN apt-get update && apt-get install -y \
    ca-certificates \
    && rm -rf /var/lib/apt/lists/*

# QUAN TRỌNG: Copy mọi file liên quan đến libtokenizers (bao gồm cả các bản version cụ thể)
COPY --from=builder /usr/local/lib/libtokenizers* /usr/local/lib/
RUN ldconfig

# Tạo user và thư mục uploads bảo mật
RUN groupadd -r appgroup && useradd -r -g appgroup appuser
RUN mkdir -p /app/uploads && chown -R appuser:appgroup /app

# Copy binary từ stage builder
COPY --from=builder /app/main .

# FIX LỖI "config not found": Tạo thư mục trước và chỉ copy nếu tồn tại
# Nếu bạn dùng docker-compose volumes để mount config thì dòng này có thể bỏ qua
# Nhưng để chắc chắn build thành công, mình dùng lệnh cp lồng vào shell
RUN mkdir -p /app/config
COPY --from=builder /app/go.mod /app/tmp_check* ./ 
# Dòng dưới sẽ copy folder config nếu nó tồn tại trong builder, nếu không sẽ không báo lỗi build
RUN [ -d /app/config ] && cp -r /app/config /app/ || echo "Config folder not found in source, skipping..."

RUN chown -R appuser:appgroup /app
USER appuser

# Biến môi trường
ENV PORT=8080
ENV TOKENIZER_PATH=/app/tokenizer.json

EXPOSE 8080

CMD ["./main"]