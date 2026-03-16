package model

type FEExportData struct {
	TransID     string  `db:"TRANS_ID"`
	TransDate   string  `db:"TRANS_DATE"`
	UsageObject *string `db:"USAGE_OBJECT"` // Dùng cho dữ liệu test chưa chuẩn
	UserID      string  `db:"USER_EXECUTE"`
	WhID        string  `db:"WH_ID"`
	ItemID      string  `db:"ITEM_ID"`
	Quantity    int     `db:"QUANTITY"`
	ItemUnit    *string `db:"ITEM_UNIT"`
}

type FEExportDataResponse struct {
	DivisionID    string // 	Mặc định là MK
	VoucherTypeID string //	NM, NT, ND, NK
	VoucherNo     string //	Số chứng từ (Transaction)
	VoucherDate   string //	Ngày hoạch toán: lấy theo ngày đẩy dữ liệu
	ObjectID      string //	Đối tượng: Khách hàng
	EmployeeID    string //	Mã nhân viên
	WarehouseID   string //	Mã kho
	Details       []FEExportDataResponseDetail
}

type FEExportDataResponseDetail struct {
	InventoryID    string
	UnitID         string
	Quantity       float64
	UnitPrice      *float64
	OriginalAmount *float64
	SourceNo       *string // Lô nhập, lot_id
}

type FEImportData struct {
	TransID     string  `db:"TRANS_ID"`
	TransDate   string  `db:"TRANS_DATE"`
	UsageObject *string `db:"USAGE_OBJECT"` // Dùng cho dữ liệu test chưa chuẩn
	UserID      string  `db:"USER_EXECUTE"`
	WhID        string  `db:"WH_ID"`
	ItemID      string  `db:"ITEM_ID"`
	Quantity    int     `db:"QUANTITY"`
	ItemUnit    *string `db:"ITEM_UNIT"`
}

type FEImportDataResponse struct {
	DivisionID    string // 	Mặc định là MK
	VoucherTypeID string //	NM, NT, ND, NK
	VoucherNo     string //	Số chứng từ (Transaction)
	VoucherDate   string //	Ngày hoạch toán: lấy theo ngày đẩy dữ liệu
	ObjectID      string //	Đối tượng: Khách hàng
	EmployeeID    string //	Mã nhân viên
	WarehouseID   string //	Mã kho
	Details       []FEImportDataResponseDetail
}

type FEImportDataResponseDetail struct {
	InventoryID    string
	UnitID         string
	Quantity       float64
	UnitPrice      *float64
	OriginalAmount *float64
}
