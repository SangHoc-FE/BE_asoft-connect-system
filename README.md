# ASoft Connect System

Dịch vụ worker Go để đồng bộ transaction kho từ Oracle database (MES_WMS.TRANSACTION_LOG) sang hệ thống bên thứ 3.

## Tính năng

- ✅ **Kết nối Oracle Database** - Sử dụng go-ora driver
- ✅ **Worker Polling** - Tự động đọc và xử lý transaction theo chu kỳ
- ✅ **Phân loại Transaction** - Hỗ trợ INBOUND, OUTBOUND, TRANSFER, ADJUSTMENT
- ✅ **Ghi log đầy đủ** - Sử dụng zap logger (console + file)
- ✅ **Cấu hình từ .env** - Quản lý config dễ dàng
- ✅ **Retry Logic** - Tự động retry khi gọi API thất bại
- ✅ **Graceful Shutdown** - Tắt worker an toàn

## Cấu trúc dự án

```
mkvc-warehouse-worker/
├── config/
│   └── config.go           # Quản lý cấu hình từ .env
├── database/
│   ├── connection.go       # Kết nối Oracle database
│   └── transaction_log.go  # CRUD operations cho TRANSACTION_LOG
├── logger/
│   └── logger.go           # Cấu hình zap logger
├── worker/
│   ├── worker.go           # Worker polling logic
│   └── processor.go        # Xử lý và phân loại transaction
├── main.go                 # Entry point
├── .env                    # Cấu hình (cần điền thông tin)
├── .gitignore
├── go.mod
└── README.md
```

## Yêu cầu hệ thống

- Go 1.21 trở lên
- Oracle Database (hoặc database tương thích)
- Bảng `MES_WMS.TRANSACTION_LOG` đã được tạo

## Cài đặt

### 1. Clone hoặc download project

### 2. Cài đặt dependencies

```bash
go mod tidy
```

### 3. Cấu hình file .env

Chỉnh sửa file `.env` với thông tin database và API của bạn:

```env
# Database Configuration
DB_HOST=localhost
DB_PORT=1521
DB_SERVICE_NAME=ORCL
DB_USERNAME=mes_wms
DB_PASSWORD=your_password_here

# Worker Configuration
WORKER_POLL_INTERVAL=5      # Giây
WORKER_BATCH_SIZE=100

# Logging Configuration
LOG_LEVEL=info              # debug, info, warn, error
LOG_FILE=logs/warehouse-worker.log

# Third-party API Configuration
API_ENDPOINT=http://localhost:8080/api/warehouse
API_TIMEOUT=30              # Giây
API_RETRY_COUNT=3
```

## Schema Database

Bảng `MES_WMS.TRANSACTION_LOG` cần có cấu trúc sau:

```sql
CREATE TABLE MES_WMS.TRANSACTION_LOG (
    ID NUMBER PRIMARY KEY,
    TRANSACTION_ID VARCHAR2(100) NOT NULL,
    TYPE VARCHAR2(50) NOT NULL,           -- INBOUND, OUTBOUND, TRANSFER, ADJUSTMENT
    ACTION VARCHAR2(50) NOT NULL,
    CONTENT CLOB,                         -- JSON content
    STATUS VARCHAR2(20) DEFAULT 'PENDING', -- PENDING, PROCESSING, COMPLETED, FAILED
    CREATED_AT TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PROCESSED_AT TIMESTAMP
);
```

## Sử dụng

### Test kết nối database

```bash
go run main.go --test-db
```

Hoặc sau khi build:

```bash
warehouse-worker.exe --test-db
```

### Chạy worker

```bash
go run main.go
```

Hoặc build và chạy:

```bash
go build -o warehouse-worker.exe
.\warehouse-worker.exe
```

### Tắt worker

Nhấn `Ctrl+C` để tắt worker một cách an toàn (graceful shutdown).

## Luồng xử lý

1. **Polling**: Worker kiểm tra bảng `TRANSACTION_LOG` theo chu kỳ (mặc định 5 giây)
2. **Fetch**: Lấy các transaction có `STATUS = 'PENDING'`
3. **Mark Processing**: Đánh dấu transaction thành `PROCESSING`
4. **Classify**: Phân loại transaction theo `TYPE` (INBOUND, OUTBOUND, TRANSFER, ADJUSTMENT)
5. **Transform**: Chuyển đổi data sang format API
6. **Send**: Gửi đến API bên thứ 3 (với retry logic)
7. **Update Status**:
   - Thành công → `COMPLETED`
   - Thất bại → `FAILED`

## Logging

Log được ghi ra 2 nơi:

- **Console**: Format dễ đọc với màu sắc
- **File**: Format JSON tại `logs/warehouse-worker.log`

Các mức log:

- `debug`: Chi tiết nhất, dùng cho development
- `info`: Thông tin hoạt động bình thường (mặc định)
- `warn`: Cảnh báo
- `error`: Lỗi

## Transaction Types

Worker hỗ trợ các loại transaction sau:

| Type       | Category             | Mô tả              |
| ---------- | -------------------- | ------------------ |
| INBOUND    | warehouse_inbound    | Nhập kho           |
| OUTBOUND   | warehouse_outbound   | Xuất kho           |
| TRANSFER   | warehouse_transfer   | Chuyển kho         |
| ADJUSTMENT | warehouse_adjustment | Điều chỉnh tồn kho |
| Other      | warehouse_other      | Loại khác          |

## API Integration

Payload gửi đến API bên thứ 3:

```json
{
  "transaction_id": "TXN001",
  "type": "INBOUND",
  "action": "CREATE",
  "category": "warehouse_inbound",
  "timestamp": "2025-12-05T09:58:00+07:00",
  "data": {
    // Content từ TRANSACTION_LOG.CONTENT (JSON)
  }
}
```

## Troubleshooting

### Không kết nối được database

```
Failed to connect to database
```

**Giải pháp**:

- Kiểm tra thông tin trong `.env` (host, port, service name, username, password)
- Kiểm tra database có đang chạy không
- Kiểm tra firewall/network

### Không có transaction để xử lý

```
No pending transactions found
```

**Bình thường**: Không có transaction nào với `STATUS = 'PENDING'`

### API call thất bại

```
Failed to send to API
```

**Giải pháp**:

- Kiểm tra `API_ENDPOINT` trong `.env`
- Kiểm tra API bên thứ 3 có đang hoạt động không
- Xem log để biết status code và response

## Development

### Thêm loại transaction mới

Chỉnh sửa `worker/processor.go` trong hàm `classifyAndTransform()`:

```go
case "NEW_TYPE":
    payload["category"] = "warehouse_new_type"
    p.Logger.Debug("Classified as warehouse new type")
```

### Thay đổi retry logic

Chỉnh sửa `worker/processor.go` trong hàm `sendToAPI()` hoặc điều chỉnh `API_RETRY_COUNT` trong `.env`.

## License

Proprietary - MKVC Internal Use Only
