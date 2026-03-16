package model

// ImportNormalData dữ liệu nhập kho thường (001) - từ MES
type ImportData struct {
	DivisionID    string               `json:"divisionID"`
	VoucherTypeID string               `json:"voucherTypeID"`
	VoucherNo     string               `json:"voucherNo"`
	VoucherDate   string               `json:"voucherDate"`
	ObjectID      string               `json:"objectID"`
	EmployeeID    string               `json:"employeeID"`
	WarehouseID   string               `json:"wareHouseID"`
	CurrencyID    string               `json:"currencyID"`
	PONo          string               `json:"poNo"`
	InvoiceNo     string               `json:"invoiceNo"`
	FOC           string               `json:"foc"`
	Serial        string               `json:"serial"`
	PaymentTermID string               `json:"paymentTermID"`
	DepartmentID  string               `json:"departmentID"`
	Details       []ImportNormalDetail `json:"details"`
}

// ExportNormalData dữ liệu xuất kho thường (002) - từ MES
type ExportData struct {
	DivisionID    string               `json:"divisionID"`
	VoucherTypeID string               `json:"voucherTypeID"`
	VoucherNo     string               `json:"voucherNo"`
	VoucherDate   string               `json:"voucherDate"`
	ObjectID      string               `json:"objectID"`
	EmployeeID    string               `json:"employeeID"`
	WarehouseID   string               `json:"wareHouseID"`
	CurrencyID    string               `json:"currencyID"`
	Details       []ExportNormalDetail `json:"details"`
}

// ImportNormalDetail chi tiết nhập kho thường
type ImportNormalDetail struct {
	InventoryID    string  `json:"inventoryID"`
	InventoryName  string  `json:"inventoryName"`
	UnitID         string  `json:"unitID"`
	Quantity       float64 `json:"quantity"`
	UnitPrice      float64 `json:"unitPrice"`
	OriginalAmount float64 `json:"originalAmount"`
	//LotID          string  `json:"sourceNo"` // Map LotID to sourceNo for ASoft
	//Description string `json:"notes"`
}

type ExportNormalDetail struct {
	InventoryID    string  `json:"inventoryID"`
	UnitID         string  `json:"unitID"`
	Quantity       float64 `json:"quantity"`
	UnitPrice      float64 `json:"unitPrice"`
	OriginalAmount float64 `json:"originalAmount"`
	SourceNo       string  `json:"sourceNo"` // Lô nhập, lot_id
	LimitDate      string  `json:"limitDate"`
}

// ExportNormalDataRaw dữ liệu thô xuất kho thường (002) - từ MES (dùng để map từ query)
type ExportNormalDataRaw struct {
	TransID      string
	TransDate    string
	TransCode    string
	ProductID    string
	QtySheet     float64
	Note         *string
	UserID       *string
	InvoiceID    *string
	DeliveryDate *string
	SaleOrderID  *string
	Level1       *string
	Level2       *string
	LotID        *string
	PcsSheet     *string
}

// ReturnImportData dữ liệu nhập trả về (101) - từ MES
type ReturnImportData struct {
	TransID     string
	TransDate   string
	TransCode   string
	ProductID   string
	QtySheet    float64
	Note        *string
	UserID      *string
	CustomerID  *string
	Value1      *string
	TemIDCarton *string
	WHID        *string
}

// InternalExportData dữ liệu xuất nội bộ (102) - từ MES
type InternalExportData struct {
	TransID     string
	TransDate   string
	TransCode   string
	ProductID   string
	QtySheet    float64
	QtyCarton   float64
	Note        *string
	UserID      *string
	Value1      *string // Invoice/Reference ID
	Value2      *string // QTY_PCS
	Value3      *string // User name
	Value4      *string // Staff name
	Value5      *string // Department
	CellID      *string
	WHName      *string
	TemIDCarton *string
}

// ScrapImportData dữ liệu nhập báo phế (121) - từ MES
type ScrapImportData struct {
	TransID     string
	TransDate   string
	TransCode   string
	ProductID   string
	QtySheet    float64
	Note        *string
	UserID      *string
	Value1      *string // Reference ID
	CellID      *string
	WHName      *string
	TemIDCarton *string
	LotID       *string
}
