# --- STAGE 1: Base (Môi trường chung) ---
FROM golang:1.24-alpine AS base
WORKDIR /app
# Cài đặt git và build-base nếu dự án có dùng CGO hoặc thư viện từ git
RUN apk add --no-cache git build-base 
COPY go.mod go.sum ./
RUN go mod download
COPY . .

# --- STAGE 2: Tester ---
FROM base AS tester
RUN go install github.com/vektra/mockery/v2@latest
RUN go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# can use to recreate mock
# RUN mockery --all

RUN golangci-lint run ./...

ENTRYPOINT ["go", "test"]

# --- STAGE 3: Builder (for compile) ---
FROM base AS builder
# Tối ưu binary: 
# CGO_ENABLED=0 để chạy được trên alpine sạch
# -ldflags="-s -w" để giảm dung lượng file (xóa debug info)
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o main ./cmd/api/main.go

# --- STAGE 4: Production ---
FROM alpine:3.19 AS production
WORKDIR /app

# Tạo user và group
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

# Tạo thư mục uploads và gán quyền sở hữu cho appuser ngay từ đầu
RUN mkdir -p /app/uploads && chown -R appuser:appgroup /app

# COPY file và gán quyền sở hữu trực tiếp trong lệnh copy
COPY --from=builder --chown=appuser:appgroup /app/main .
COPY --from=builder --chown=appuser:appgroup /app/config ./config

# Chuyển sang user appuser
USER appuser

EXPOSE 8080
CMD ["./main"]