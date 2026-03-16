# Tổng Hợp Nghiệp Vụ Quản Lý Kho - MES WMS

## 📊 Tổng Quan

Hệ thống quản lý kho thành phẩm (FGW - Finished Goods Warehouse) với bảng trung tâm là `MES_WMS.FGW_TRANSACTION`.

## 🗂️ Cấu Trúc Module

### Backend Handles (29 modules)

| Module                                 | Chức năng                 |
| -------------------------------------- | ------------------------- |
| **DispatchHandle.cs**                  | Xuất kho (Dispatch)       |
| **ReceivingManagerHandle.cs**          | Nhập kho quản lý          |
| **ReceivingSpecialHandle.cs**          | Nhập kho đặc biệt         |
| **ImExportHandle.cs**                  | Xuất nhập nội bộ          |
| **InventoryHandle.cs**                 | Kiểm kho                  |
| **DataInventoryHandle.cs**             | Dữ liệu kiểm kho          |
| **ImExportReportNormalHandle.cs**      | Báo cáo xuất nhập thường  |
| **ImExportReportPeriodicHandle.cs**    | Báo cáo xuất nhập định kỳ |
| **PeriodicImportExportHandle.cs**      | Xuất nhập định kỳ         |
| **WarehouseStockHandle.cs**            | Tồn kho                   |
| **ShipmentRequestHandle.cs**           | Yêu cầu vận chuyển        |
| **ShipmentApproveHandle.cs**           | Duyệt vận chuyển          |
| **ShipmentIntructionHandle.cs**        | Hướng d ẫn vận chuyển     |
| **PackingConfirmHandle.cs**            | Xác nhận đóng gói         |
| **ShelfMarkerInteractiveMapHandle.cs** | Bản đồ vị trí kệ          |
| Và 14 modules khác...                  |                           |

## 🔄 Nghiệp Vụ Chính

### 1. XUẤT KHO (DISPATCH) ⬆️

#### 1.1. Xuất Hàng Thường (Normal Export)

**TRANS_CODE**: Không rõ (cần check config)

**Luồng xử lý:**

1. Tạo yêu cầu xuất kho (Invoice) với sản phẩm, số lượng
2. Chọn pallet và thùng hàng để xuất
3. Cập nhật `FGW_TRANSACTION`:
   - `TRANS_STATUS` = '1.1' (WORKER_EXPORT)
   - `USER_ID` = người thực hiện
4. Insert chi tiết vào `FGW_TRANSACTION_DETAIL`:
   - `TRANS_ID`
   - `TEM_ID_CARTON` (mã thùng)
   - `PALLET_ID`
5. Có thể đính kèm file vào `FGW_TRANSACTION_FILE`
6. Khi hoàn tất: `TRANS_STATUS` = '2' (TRANS_COMPLETE)

**File code:** `DispatchHandle.cs` (lines 1110-1140+)

#### 1.2. Xuất Hàng Trả Về Nội Bộ (Internal Return Export)

**TRANS_CODE**: `102` (INTERNAL_EXPORT)

**Mô tả:** Xuất hàng đã nhập trả về lại nội bộ

**Luồng xử lý:**

1. Tra cứu theo `Invoice_Id` (mã nhập hàng trả về)
2. Lấy danh sách sản phẩm đã nhập
3. Thông tin người nhận:
   - `User_Id`
   - `User_Name`
   - `Department`
4. Tạo transaction xuất kho
5. Insert vào `FGW_TRANSACTION`
6. Ghi chú (`Note`) là BẮT BUỘC
7. Đính kèm file

**File code:** `mes_fgw_p_dispatch_special.js` (xuất hàng đ ặc biệt)

#### 1.3. Xuất Hàng Báo Phế Trả Về (Scrap Return Export)

**TRANS_CODE**: `122` (SCRAP_EXPORT)

**Mô tả:** Xuất hàng báo phế để trả về

**Luồng xử lý:**

1. Tra cứu theo `Invoice_Id` (mã nhập báo phế)
2. Lấy danh sách hàng báo phế
3. Tạo transaction
4. Ghi chú BẮT BUỘC
5. File đính kèm BẮT BUỘC

#### 1.4. Xuất Hàng Báo Phế Do Hết Hạn (Scrap Expired Export)

**TRANS_CODE**: `222` (SCRAP_EXPIRED_EXPORT)

**Mô tả:** Xuất kho hàng đã hết hạn sử dụng

**Luồng xử lý:**

1. Tìm kiếm thùng hết hạn theo:
   - `Lot_Id`
   - `Product_Id`
2. Hiển thị 2 bảng:
   - Thùng sẵn sàng chọn
   - Thùng đã chọn
3. Chọn thùng để xuất (có thể chọn nhiều)
4. Ghi chú BẮT BUỘC
5. File đính kèm BẮT BUỘC
6. Tạo transaction

#### 1.5. Xuất Nội Bộ Tách Lẻ (Internal Split Export)

**TRANS_CODE**: `302` (INTERNAL_SPLIT_EXPORT)

**Mô tả:** Xuất hàng nội bộ với số lượng tách lẻ

**Luồng xử lý:**

1. Thêm thùng thủ công (Add button)
2. Nhập thông tin người nhận
3. Ghi chú KHÔNG BẮT BUỘC
4. Tạo transaction

**Đặc điểm:**

- Không cần Invoice_Id
- Cho phép thêm thùng tự do
- Linh hoạt nhất trong các loại xuất

### 2. NHẬP KHO (RECEIVING) ⬇️

#### 2.1. Nhập Hàng Trả Về Nội Bộ (Internal Import)

**TRANS_CODE**: `101` (INTERNAL_IMPORT)

**Mô tả:** Nhận hàng trả về từ nội bộ

**Luồng xử lý:**

1. Quét mã thùng hoặc nhập thủ công
2. Kiểm tra thông tin thùng
3. Insert vào `FGW_TRANSACTION`:
   - `TRANS_CODE` = '101'
   - `TRANS_DATE`
   - `PRODUCT_ID`
   - `QTY_CARTON`
   - `QTY_SHEET`
   - `USER_ID`
4. Insert chi tiết vào `FGW_TRANSACTION_DETAIL`
5. Cập nhật vị trí kho

**File:** `ReceivingManagerHandle.cs`, `ReceivingSpecialHandle.cs`

#### 2.2. Nhập Hàng Báo Phế (Scrap Import)

**TRANS_CODE**: `121` (SCRAP_IMPORT)

**Mô tả:** Nhận hàng báo phế từ sản xuất

**Luồng xử lý:**

1. Tương tự nhập hàng nội bộ
2. `TRANS_CODE` = '121'
3. Ghi chú lý do báo phế
4. Có thể đính kèm hình ảnh

### 3. KIỂM KHO (INVENTORY) 📋

#### 3.1. Tạo Phiếu Kiểm Kho

**Bảng:** `MES_DATA.FGW_INVENTORY`

**Luồng xử lý:**

1. Tạo `INVENTORY_ID`
2. Set `IS_ACTIVE` = '1'
3. Ghi chú mục đích kiểm kho
4. `TIME_CREATE_UNIX`

#### 3.2. Kiểm Kho Thực Tế

**Bảng:** `MES_DATA.FGW_INVENTORY_CHECKING`

**Luồng xử lý:**

1. Quét từng thùng
2. So sánh với tồn kho hệ thống
3. Đánh dấu:
   - `IS_CHECKED` = 'Y' (đã kiểm)
   - `IS_NEW_CARTON` = 'Y' (thùng mới phát hiện)
4. Ghi lại số lượng thực tế
5. Tính toán chênh lệch

**Báo cáo:**

- Tổng số sản phẩm
- Số lượng sheet/carton/m²
- Sản phẩm thừa/thiếu
- Thùng không tìm thấy

**File:** `InventoryHandle.cs`, `DataInventoryHandle.cs`

### 4. XUẤT NHẬP ĐỊNH KỲ 📅

**TRANS_CODE**: Theo loại (101, 102, 121, 122...)

**Đặc điểm:**

- Tự động tạo theo chu kỳ
- Hoặc theo lịch định sẵn
- Báo cáo tổng hợp theo kỳ

**File:** `PeriodicImportExportHandle.cs`, `ImExportReportPeriodicHandle.cs`

### 5. TỒN KHO (STOCK) 📦

**Bảng chính:** `MES_WMS.FGW_TRANSACTION`

**Tính toán tồn kho:**

```
Tồn = SUM(Nhập) - SUM(Xuất)
WHERE TRANS_STATUS = '2' (COMPLETED)
```

**Thông tin tồn kho:**

- `PRODUCT_ID` - Mã sản phẩm
- `QTY_CARTON` - Số lượng thùng
- `QTY_SHEET` - Số lượng sheet
- `WH_NAME` - Tên kho
- `CELL_ID` - Vị trí kệ
- `LOT_ID` - Số lô
- Ngày hết hạn

**File:** `WarehouseStockHandle.cs`

### 6. VẬN CHUYỂN (SHIPMENT) 🚚

#### 6.1. Yêu Cầu Vận Chuyển

**File:** `ShipmentRequestHandle.cs`

**Luồng:**

1. Tạo yêu cầu
2. Chọn hàng cần vận chuyển
3. Thông tin khách hàng
4. Địa chỉ giao hàng
5. Ngày giao dự kiến

#### 6.2. Duyệt Vận Chuyển

**File:** `ShipmentApproveHandle.cs`

**Quy trình phê duyệt:**

- Step 1: Sale
- Step 2: PC (Planning/Control)
- Step 3: Warehouse
- Step 4: Worker
- Step 5: Warehouse Confirm Complete

**Trạng thái:**

- `REQUIRE_STATUS`:
  - '1': ACTIVE (đang chờ)
  - '2': PENDING_CANCEL
  - '3': CANCEL
  - '4': COMPLETE (hoàn thành)
- `FLOW_STATUS`: '1' → '2' → '3' → '4' → '5'

#### 6.3. Hướng Dẫn Vận Chuyển

**File:** `ShipmentIntructionHandle.cs`

### 7. ĐÓNG GÓI (PACKING) 📦

**File:** `PackingConfirmHandle.cs`

**Chức năng:**

- Xác nhận đã đóng gói xong
- In tem nhãn
- Quản lý thông tin tem
- Lịch sử in tem

**Liên quan:**

- `InfoTemHandle.cs` - Thông tin tem
- `ManageTemHandle.cs` - Quản lý tem
- `StampManagerHandle.cs` - Quản lý con dấu
- `SatoPrintStampHandle.cs` - In tem Sato

### 8. BÁO CÁO (REPORTS) 📊

#### 8.1. Báo Cáo Xuất Nhập Thường

**File:** `ImExportReportNormalHandle.cs`

**Nội dung:**

- Tổng nhập theo ngày/tháng
- Tổng xuất theo ngày/tháng
- Chi tiết theo sản phẩm
- Chi tiết theo loại giao dịch

#### 8.2. Báo Cáo Xuất Nhập Định Kỳ

**File:** `ImExportReportPeriodicHandle.cs`

**Nội dung:**

- Báo cáo theo tuần/tháng/quý
- So sánh với kỳ trước
- Xu hướng nhập xuất

#### 8.3. Báo Cáo Tồn Kho

**Thông tin:**

- Tồn kho hiện tại
- Tồn kho theo kho
- Tồn kho theo sản phẩm
- Hàng sắp hết hạn
- Hàng tồn lâu

#### 8.4. Crystal Reports - Invoice

**File:** `CrystalReportInvoiceHandle.cs`

**Chức năng:**

- In phiếu xuất kho
- In phiếu nhập kho
- Format chuẩn theo template

### 9. SNAPSHOT 📸

**File:** `SnapShotHandle.cs`

**Chức năng:**

- Lưu trạng thái kho tại thời điểm
- So sánh snapshot khác nhau
- Phục hồi dữ liệu

## 📋 Bảng Database Chính

### MES_WMS.FGW_TRANSACTION (Bảng trung tâm)

**Cấu trúc:**

```sql
- ID (PK, Auto)
- CREATE_DATE
- EDIT_DATE
- TRANS_ID (Unique)
- TRANS_CODE (101, 102, 121, 122, 222, 302...)
- TRANS_DATE
- TRANS_DATE_UNIX
- PRODUCT_ID
- QTY_CARTON
- QTY_SHEET
- TRANS_STATUS
- USER_ID
- RELATE_ID (Invoice_Id liên quan)
- NOTE
- CREDIT_CODE (Mã ghi có)
- DEBIT_CODE (Mã ghi nợ)
- VALUE_1 đến VALUE_5 (Các trường mở rộng)
```

### Các Bảng Liên Quan

#### MES_WMS.FGW_TRANSACTION_DETAIL

```sql
- TRANS_ID (FK)
- TEM_ID_CARTON (Mã thùng)
- PALLET_ID (Mã pallet)
```

#### MES_WMS.FGW_TRANSACTION_FILE

```sql
- TRANS_ID (FK)
- FILE_PATH
- FILE_NAME
```

#### MES_DATA.FGW_INVENTORY

```sql
- INVENTORY_ID (PK)
- IS_ACTIVE
- NOTE
- TIME_CREATE_UNIX
- TIME_END_UNIX
```

#### MES_DATA.FGW_INVENTORY_CHECKING

```sql
- INVENTORY_ID (FK)
- PRODUCT_ID
- CARTON_TEM_ID
- IS_CHECKED
- IS_NEW_CARTON
- CREATE_DATE
```

#### MES_DATA.S_OE_EXPORT_REQUIRE

```sql
- INVOICE_ID (PK)
- TRANS_ID (FK to FGW_TRANSACTION)
- DELIVERY_DATE
- REQUIRE_STATUS
- FLOW_STATUS
- USER_CANCEL_2, USER_CANCEL_3
```

#### MES_DATA.S_OE_EXPORT_REQUIRE_PRODUCT

```sql
- INVOICE_ID (FK)
- PRODUCT_ID
- SALE_ORDER_ID
- QTY_SHEET
- QTY_EMPTY_CARTON
- QTY_FCL
```

## 🔑 Mã Loại Giao Dịch (TRANS_CODE)

| Code    | Tên                   | Mô Tả                     |
| ------- | --------------------- | ------------------------- |
| **101** | INTERNAL_IMPORT       | Nhập hàng trả về nội bộ   |
| **102** | INTERNAL_EXPORT       | Xuất hàng trả về nội bộ   |
| **121** | SCRAP_IMPORT          | Nhập hàng báo phế         |
| **122** | SCRAP_EXPORT          | Xuất hàng báo phế trả về  |
| **222** | SCRAP_EXPIRED_EXPORT  | Xuất hàng báo phế hết hạn |
| **302** | INTERNAL_SPLIT_EXPORT | Xuất nội bộ tách lẻ       |

## 🔄 Luồng Transaction Chung

```mermaid
graph TD
    A[Tạo Transaction] -->|Insert| B[FGW_TRANSACTION]
    B --> C{Loại?}
    C -->|Nhập Kho| D[TRANS_CODE=101/121]
    C -->|Xuất Kho| E[TRANS_CODE=102/122/222/302]
    D --> F[Insert Detail]
    E --> F
    F --> G[FGW_TRANSACTION_DETAIL]
    F --> H[Update Status]
    H --> I{Hoàn thành?}
    I -->|Yes| J[TRANS_STATUS=2]
    I -->|No| K[TRANS_STATUS=1.1]

    style B fill:#ff9999
    style G fill:#99ccff
```

## 📱 Mobile App

**Thư mục:** `3.Mobile\fgw\`

**Chức năng:**

- `warehouseexport` - Xuất kho mobile
- `warehouseimport` - Nhập kho mobile

## 🎯 Trigger Cần Tạo

### Cho Worker Service

**Bảng:** `MES_WMS.FGW_TRANSACTION`

**Trigger:** `TRG_FGW_TRANSACTION_LOG`

**Luồng:**

```sql
INSERT/UPDATE on FGW_TRANSACTION
  → Insert to TRANSACTION_LOG
    - TRANSACTION_ID = TRANS_ID
    - TRANS_CODE = TRANS_CODE
    - ACTION = 'CREATE'/'UPDATE'
    - STATUS = 'PENDING'
  → Worker đọc và đồng bộ
```

## 📚 Tóm Tắt Nghiệp Vụ

### Nhập Kho 7 ⬇️

1. ✅ Nhập hàng trả về nội bộ (101)
2. ✅ Nhập hàng báo phế (121)

### Xuất Kho ⬆️

1. ✅ Xuất hàng thường
2. ✅ Xuất hàng trả về nội bộ (102)
3. ✅ Xuất hàng báo phế trả về (122)
4. ✅ Xuất hàng báo phế hết hạn (222)
5. ✅ Xuất nội bộ tách lẻ (302)

### Quản Lý 📊

1. ✅ Kiểm kho định kỳ
2. ✅ Tồn kho real-time
3. ✅ Vận chuyển & phê duyệt
4. ✅ Báo cáo đa dạng
5. ✅ Snapshot lịch sử

## 🔧 Cấu Hình Worker

Worker service cần đồng bộ:

- ✅ Insert transaction (CREATE)
- ✅ Update transaction (UPDATE)
- ✅ Phân loại theo TRANS_CODE
- ✅ Gửi đến API bên thứ 3

**Config trong .env:**

```env
# Transaction codes
FGW_TRANSACTION_DEFINE_INTERNAL_IM=101
FGW_TRANSACTION_DEFINE_INTERNAL_EX=102
FGW_TRANSACTION_DEFINE_SCRAP_IM=121
FGW_TRANSACTION_DEFINE_SCRAP_EX=122
FGW_TRANSACTION_DEFINE_SCRAP_EXPIRED_EX=222
FGW_TRANSACTION_DEFINE_INTERNAL_SPLIT_EX=302
```

## ✅ Kết Luận

Hệ thống WMS quản lý toàn bộ nghiệp vụ kho thành phẩm với:

- **29 modules** xử lý nghiệp vụ
- **6+ loại giao dịch** chính
- **5 bảng** database trung tâm
- **Workflow** phê duyệt 5 cấp
- **Mobile app** hỗ trợ
- **Báo cáo** đa dạng
- **Integration** sẵn sàng với worker service

**Trigger đã tối ưu** để đồng bộ tất cả transaction sang hệ thống bên thứ 3!
