# --- STAGE 1: Builder ---
FROM golang:1.24-bookworm AS builder

RUN apt-get update && apt-get install -y \
    gcc \
    g++ \
    build-essential \
    curl \
    ca-certificates \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /tmp

RUN curl -fSL https://github.com/daulet/tokenizers/releases/download/v1.26.0/libtokenizers.linux-amd64.tar.gz -o libtokenizers.tar.gz \
    && tar -xzf libtokenizers.tar.gz -C /usr/local/lib/ \
    && ldconfig \
    && rm libtokenizers.tar.gz

WORKDIR /app

# Bật CGO là bắt buộc để sử dụng thư viện tokenizers
ENV CGO_ENABLED=1 
ENV GOOS=linux

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build ứng dụng
RUN go build -o main ./cmd/api/main.go

# --- STAGE 2: Production ---
FROM debian:bookworm-slim AS production
WORKDIR /app

RUN apt-get update && apt-get install -y \
    ca-certificates \
    curl \
    && rm -rf /var/lib/apt/lists/*

COPY --from=builder /usr/local/lib/libtokenizers* /usr/local/lib/
RUN ldconfig

# Tạo user và thư mục uploads bảo mật
RUN groupadd -r appgroup && useradd -r -g appgroup appuser
RUN mkdir -p /app/uploads && chown -R appuser:appgroup /app && chmod 775 /app/uploads

# Copy binary từ stage builder
COPY --from=builder /app/main .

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

HEALTHCHECK --interval=3s --timeout=3s --start-period=10s --retries=3 \
  CMD curl -f http://localhost:8080/health || exit 1

CMD ["./main"]