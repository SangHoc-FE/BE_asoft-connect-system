# Stage 1: Build stage
FROM golang:1.24-alpine AS builder

# Cài đặt các package cần thiết (git, certificates)
RUN apk add --no-cache git

# Thiết lập thư mục làm việc
WORKDIR /app

# Copy dependency files trước để tận dụng Docker cache
COPY go.mod go.sum ./
RUN go mod download

# Copy toàn bộ source code
COPY . .

# Build ứng dụng
# CGO_ENABLED=0 đảm bảo build binary tĩnh hoàn toàn
RUN CGO_ENABLED=0 GOOS=linux go build -o asoft-connect-system .

# Stage 2: Run stage (Final image)
FROM alpine:latest

# Cài đặt CA certificates và Timezone (cần thiết cho HTTPS và log giờ đúng)
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# Copy binary từ stage builder
COPY --from=builder /app/asoft-connect-system .

# Copy file .env nếu muốn bake cứng vào image (Optional - khuyến nghị mount volume hoặc set ENV lúc run)
# COPY .env .

# Tạo thư mục cho logs (nếu cấu hình ghi log ra file)
RUN mkdir -p logs

# Command để chạy ứng dụng
CMD ["./asoft-connect-system"]

# docker build -t asoft-connect-system:latest .
# Cách 1: Mount file .env từ ngoài vào (Recommended)
# docker run -d --name worker-v1 --restart unless-stopped \
#   -v ${PWD}/.env:/app/.env \
#   -v ${PWD}/logs:/app/logs \
#   asoft-connect-system:latest

# Cách 2: Truyền biến môi trường trực tiếp
# docker run -d --name worker-v1 \
#   -e DB_HOST=192.168.1.10 \
#   -e DB_USERNAME=admin \
#   -e DB_PASSWORD=secret \
#   mkvc-warehouse-worker:latest