# Hướng dẫn triển khai Docker trên Server

Tài liệu này hướng dẫn cách build và chạy hệ thống ASoft Connect System bằng Docker.

## 1. Chuẩn bị trên Server

Đảm bảo server của bạn đã cài đặt:

- **Docker**
- **Docker Compose**

## 2. Các bước triển khai

### Bước 1: Copy mã nguồn lên server

Bạn có thể dùng `git clone` hoặc dùng SCP để đẩy mã nguồn lên server.

### Bước 2: Cấu hình biến môi trường

Tạo file `.env` trên server dựa trên mẫu `.env.example`:

```bash
cp .env.example .env
# Sau đó chỉnh sửa các thông số thực tế của database và API
nano .env
```

> [!IMPORTANT]
> Hãy đảm bảo các thông số `DB_HOST`, `DB_USERNAME`, `DB_PASSWORD` và các API Endpoint là chính xác với môi trường production.

### Bước 3: Triển khai bằng Docker Compose (Khuyên dùng)

Đây là cách đơn giản và chuyên nghiệp nhất:

```bash
# Build và chạy container ở chế độ chạy ngầm (detached mode)
docker-compose up -d --build
```

**Các lệnh quản lý khác:**

- `docker-compose ps`: Xem trạng thái container.
- `docker-compose logs -f`: Theo dõi log của hệ thống.
- `docker-compose down`: Dừng và xóa container.
- `docker-compose restart`: Khởi động lại hệ thống.

### Bước 4: Kiểm tra log

Bạn nên kiểm tra xem hệ thống có kết nối được với Database MES và Koubai không:

```bash
docker logs -f asoft-connect-system
```

## 3. Cấu hình Dockerfile (Thông tin thêm)

Hệ thống sử dụng **Multi-stage build**:

- **Stage 1 (Builder):** Sử dụng `golang:1.24-alpine` để build binary tĩnh (static binary).
- **Stage 2 (Runner):** Sử dụng `alpine:latest` cực kỳ nhẹ (chỉ khoảng 10-20MB) giúp container khởi động nhanh và tiết kiệm dung lượng server.

## 4. Troubleshooting

- **Lỗi kết nối Oracle Database:** Kiểm tra xem server có trong cùng mạng hoặc có quyền truy cập vào IP/Port của server Oracle không.
- **Log không hiển thị:** Đảm bảo thư mục `logs/` có quyền ghi (`chmod -R 777 logs`).
