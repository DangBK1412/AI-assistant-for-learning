# --- STAGE 1: Base (Môi trường chung) ---
FROM golang:1.24-alpine AS base
WORKDIR /app
# Cài đặt git và build-base nếu dự án có dùng CGO hoặc thư viện từ git
RUN apk add --no-cache git build-base 
COPY go.mod go.sum ./
RUN go mod download
COPY . .

# --- STAGE 2: Tester (Chỉ dùng để test và lint) ---
FROM base AS tester
RUN go install github.com/vektra/mockery/v2@latest
RUN go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# can use to recreate mock
# RUN mockery --all

# Chỉ để RUN lint ở đây vì lint là cố định
RUN golangci-lint run ./...
# Không để RUN go test ở đây nếu muốn chạy linh hoạt từ Compose
ENTRYPOINT ["go", "test"]

# --- STAGE 3: Builder (Chỉ dùng để biên dịch) ---
FROM base AS builder
# Tối ưu binary: 
# CGO_ENABLED=0 để chạy được trên alpine sạch
# -ldflags="-s -w" để giảm dung lượng file (xóa debug info)
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o main ./cmd/api/main.go

# --- STAGE 4: Production ---
FROM alpine:3.19 AS production
WORKDIR /app

# Bảo mật: Tạo một user thường để chạy app, không dùng root
RUN adduser -D appuser
USER appuser

# Chỉ copy đúng file đã build từ stage builder sang
COPY --from=builder /app/main .

# Nếu có file config, hãy copy nó vào
COPY --from=builder /app/config ./config

EXPOSE 8080
CMD ["./main"]