package model

// ASoftImportWarehouse đại diện cho payload nhập kho cho ASOFT API
type ASoftImportWarehouse struct {
	DivisionID    string `json:"divisionID"`
	VoucherTypeID string `json:"voucherTypeID"`
	VoucherNo     string `json:"voucherNo"`
	VoucherDate   string `json:"voucherDate"`
	ObjectID      string `json:"objectID"`
	// UserID        string `json:"userID"`
	EmployeeID string `json:"employeeID"`
	// IsStandard      bool                         `json:"isStandard"`
	// IsUpdateVoucher bool                         `json:"isUpdateVoucher"`
	WareHouseID     string `json:"wareHouseID"`
	CurrencyID      string `json:"currencyID"`
	InventoryTypeID string `json:"inventoryTypeID"`
	TranMonth       int    `json:"tranMonth"`
	TranYear        int    `json:"tranYear"`
	PONo            string `json:"poNo"`
	InvoiceNo       string `json:"invoiceNo"`
	FOC             string `json:"foc"`
	Serial          string `json:"serial"`
	PaymentTermID   string `json:"paymentTermID"`
	DepartmentID    string `json:"departmentID"`
	// Description     string                       `json:"description"`
	Details []ASoftImportWarehouseDetail `json:"details"`
}

// ASoftImportWarehouseDetail đại diện cho chi tiết dòng nhập kho
type ASoftImportWarehouseDetail struct {
	Orders         int     `json:"orders"`
	InventoryID    string  `json:"inventoryID"`
	InventoryName  string  `json:"inventoryName"`
	UnitID         string  `json:"unitID"`
	Quantity       float64 `json:"quantity"`
	UnitPrice      float64 `json:"unitPrice"`
	OriginalAmount float64 `json:"originalAmount"`
	//SourceNo       string  `json:"sourceNo"`
	//Notes string `json:"notes"`
}

// ASoftExportWarehouse đại diện cho payload xuất kho cho ASOFT API
type ASoftExportWarehouse struct {
	DivisionID    string `json:"divisionID"`
	VoucherTypeID string `json:"voucherTypeID"`
	VoucherNo     string `json:"voucherNo"`
	VoucherDate   string `json:"voucherDate"`
	ObjectID      string `json:"objectID"`
	// UserID        string `json:"userID"`
	EmployeeID string `json:"employeeID"`
	// IsStandard      bool                         `json:"isStandard"`
	// IsUpdateVoucher bool                         `json:"isUpdateVoucher"`
	WareHouseID string `json:"wareHouseID"`
	CurrencyID  string `json:"currencyID"`
	TranMonth   int    `json:"tranMonth"`
	TranYear    int    `json:"tranYear"`
	// Description     string                       `json:"description"`
	Details         []ASoftExportWarehouseDetail `json:"details"`
	InventoryTypeID string                       `json:"inventoryTypeID"`
}

// ASoftExportWarehouseDetail đại diện cho chi tiết dòng xuất kho
type ASoftExportWarehouseDetail struct {
	Orders         int     `json:"orders"`
	InventoryID    string  `json:"inventoryID"`
	UnitID         string  `json:"unitID"`
	Quantity       float64 `json:"quantity"`
	UnitPrice      float64 `json:"unitPrice"`
	OriginalAmount float64 `json:"originalAmount"`
	SourceNo       string  `json:"sourceNo"`
	//Notes          string  `json:"notes"`
}

// ASoftRelocationWarehouse đại diện cho payload chuyển kho cho ASOFT API (Koubai)
type ASoftRelocationWarehouse struct {
	DivisionID      string                  `json:"divisionID"`
	VoucherTypeID   string                  `json:"voucherTypeID"`
	VoucherNo       string                  `json:"voucherNo"`
	VoucherDate     string                  `json:"voucherDate"`
	EmployeeID      string                  `json:"employeeID"`
	WareHouseID2    string                  `json:"wareHouseID2"` // Kho xuất
	WareHouseID     string                  `json:"wareHouseID"`  // Kho nhập
	InventoryTypeID string                  `json:"inventoryTypeID"`
	Details         []ASoftRelocationDetail `json:"details"`
}

// ASoftRelocationDetail đại diện cho chi tiết dòng chuyển kho
type ASoftRelocationDetail struct {
	InventoryID    string  `json:"inventoryID"`
	UnitID         string  `json:"unitID"`
	Quantity       float64 `json:"quantity"`
	UnitPrice      float64 `json:"unitPrice"`
	OriginalAmount float64 `json:"originalAmount"`
	SourceNo       string  `json:"sourceNo"`
	ReVoucherNo    string  `json:"reVoucherNo"`
	LimitDate      string  `json:"limitDate"` // Format: 2025-07-11T02:03:48.235Z
}

// DeleteImportRequest đại diện cho yêu cầu xóa phiếu nhập kho
type DeleteImportRequest struct {
	DivisionID   string `json:"divisionID"`
	VoucherID    string `json:"voucherID"`
	UserID       string `json:"userID"`
	TranMonth    int    `json:"tranMonth"`
	TranYear     int    `json:"tranYear"`
	DeleteReason string `json:"deleteReason"`
}

// DeleteExportRequest đại diện cho yêu cầu xóa phiếu xuất kho
type DeleteExportRequest struct {
	DivisionID   string `json:"divisionID"`
	VoucherID    string `json:"voucherID"`
	UserID       string `json:"userID"`
	TranMonth    int    `json:"tranMonth"`
	TranYear     int    `json:"tranYear"`
	DeleteReason string `json:"deleteReason"`
}

// Định nghĩa các hằng số tiền tệ từ Database
const (
	DBCurrencyVND = "1"
	DBCurrencyUSD = "2"
	DBCurrencyJPY = "0"
)

// Định nghĩa các hằng số tiền tệ gửi cho ASoft API
const (
	ASoftCurrencyJPY = "JPY"
	ASoftCurrencyUSD = "USD"
	ASoftCurrencyRMB = "RMB"
	ASoftCurrencyVND = "VND"
	ASoftCurrencyHKD = "HKD"
	ASoftCurrencyEUR = "EUR"
)

// To do: Chưa dùng
const (
	KoubaiCurrencyJPY = "JPY"
	KoubaiCurrencyUSD = "USD"
	KoubaiCurrencyVND = "VND"
	KoubaiCurrencyEUR = "EUR"
	KoubaiCurrencyRMB = "RMB"
	KoubaiCurrencyHKD = "HKD"
)

// MapToASoftCurrency chuyển đổi mã tiền tệ từ Database sang mã ASoft API
func MapToASoftCurrency(dbCurrencyID string) string {
	switch dbCurrencyID {
	case DBCurrencyUSD:
		return ASoftCurrencyUSD
	case DBCurrencyVND:
		return ASoftCurrencyVND
	case DBCurrencyJPY:
		return ASoftCurrencyJPY
	default:
		// Fallback nếu có giá trị khác từ DB (ví dụ chuỗi "USD", "VND")
		if dbCurrencyID == "USD" {
			return ASoftCurrencyUSD
		}
		if dbCurrencyID == "VND" {
			return ASoftCurrencyVND
		}
		if dbCurrencyID == "JPY" {
			return ASoftCurrencyJPY
		}
		if dbCurrencyID == "RMB" {
			return ASoftCurrencyRMB
		}
		if dbCurrencyID == "HKD" {
			return ASoftCurrencyHKD
		}
		if dbCurrencyID == "EUR" {
			return ASoftCurrencyEUR
		}
		return DBCurrencyUSD
	}
}

// PriceInfo là model chung cho dữ liệu giá và tiền tệ để xử lý chuyển đổi
type PriceInfo struct {
	UnitPrice    float64
	CurrencyID   string // Giá trị từ DB (1: VND, 2: USD)
	ExchangeRate float64
}

// NormalizeCurrencies là hàm dùng chung để chuẩn hóa đơn vị tiền tệ.
// Trả về CurrencyID (mã ASoft) cuối cùng cho cả danh sách.
// Nếu có nhiều loại tiền tệ, tất cả sẽ được quy đổi về USD.
func NormalizeCurrencies(items []*PriceInfo) string {
	if len(items) == 0 {
		return ASoftCurrencyVND
	}

	// Kiểm tra xem tất cả có chung 1 loại tiền tệ không (dựa trên mã DB)
	firstCurrency := items[0].CurrencyID
	allSame := true
	for _, item := range items {
		if item.CurrencyID != firstCurrency {
			allSame = false
			break
		}
	}

	if allSame {
		// Nếu tất cả giống nhau, trả về mã ASoft tương ứng
		return MapToASoftCurrency(firstCurrency)
	}

	// Nếu khác nhau, chuẩn hóa tất cả về USD (DBCurrencyUSD = 2)
	for _, item := range items {
		if item.CurrencyID != DBCurrencyUSD {
			// Quy đổi giá về USD bằng cách chia cho tỷ giá (giả định tỷ giá là ngoại tệ/USD)
			if item.ExchangeRate > 0 {
				item.UnitPrice = item.UnitPrice / item.ExchangeRate
			}
			item.CurrencyID = DBCurrencyUSD
			item.ExchangeRate = 1.0
		}
	}

	// Sau khi chuẩn hóa về USD, trả về mã ASoft cho USD (1)
	return ASoftCurrencyUSD
}

// ASoftErrorResponse đại diện cho cấu trúc lỗi trả về từ ASoft API
type ASoftErrorResponse struct {
	Error      ASoftError `json:"error"`
	StatusCode int        `json:"statusCode"`
}

// ASoftError chứa thông tin chi tiết về lỗi
type ASoftError struct {
	StatusCode int            `json:"statusCode"`
	Messages   []ASoftMessage `json:"messages"`
}

// ASoftMessage đại diện cho từng dòng thông báo lỗi
type ASoftMessage struct {
	MessageID   string `json:"messageID"`
	Description string `json:"description"`
}
