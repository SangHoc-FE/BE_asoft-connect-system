package database

import (
	"asoft-connect-system/internal/model"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

// FetchKoubaiImportData lấy dữ liệu nhập kho từ KOD010 (Koubai)
func (c *Connection) FetchKoubaiImportData(transID string) (*model.ImportData, error) {
	query := `
		SELECT * FROM (
			SELECT      
				CASE 
					WHEN K01.KOD00114 = '1' THEN 'NA' || K01.KOD00142 || '1' || TO_CHAR(K10.KOD01091, 'YYMMDD') || LPAD(K10.KOD01056, 5, '0') || '00'
					WHEN K01.KOD00114 = '2' THEN 'NB' || K01.KOD00142 || '1' || TO_CHAR(K10.KOD01091, 'YYMMDD') || LPAD(K10.KOD01056, 5, '0') || '00'
					WHEN K01.KOD00114 = '3' THEN 'NC' || K01.KOD00142 || '1' || TO_CHAR(K10.KOD01091, 'YYMMDD') || LPAD(K10.KOD01056, 5, '0') || '00'
					WHEN K01.KOD00114 IN ('4', '5', '6', '7') THEN 'ND' || K01.KOD00142 || '1' || TO_CHAR(K10.KOD01091, 'YYMMDD') || LPAD(K10.KOD01056, 5, '0') || '00'
					ELSE 'NK_' || K10.KOD01001
				END AS RECEIPT_NO,
				K01.KOD00110 || '-' || K01.KOD00145 AS PO_NO,
				K01.KOD00110 AS SUPPLIER_CODE,
				K01.KOD00111 AS SUPPLIER_NAME,
				TO_CHAR(K10.KOD01091, 'YYYY-MM-DD HH24:MI:SS') AS RECEIPT_DATE,
				K01.KOD00104 AS MATERIAL_CODE,
				K01.KOD00105 AS MATERIAL_NAME,
				K01.KOD00108 AS UNIT,
				CASE
					WHEN K01.KOD00125 = '0' THEN 'JPY'
					WHEN K01.KOD00125 = '1' THEN 'USD' 
					WHEN K01.KOD00125 = '2' THEN 'RMB' 
					WHEN K01.KOD00114 = '3' THEN 'VND'
					WHEN K01.KOD00114 = '4' THEN 'HKD'
					WHEN K01.KOD00114 = '5' THEN 'EUR'
					ELSE 'VND'
				END AS CURRENCY,
				K10.KOD01051 AS QUANTITY,
				K10.KOD01052 AS UNIT_PRICE,
				K10.KOD01053 AS TOTAL_AMOUNT,
				K10.KOD01008 AS LOT_NO,
				K10.KOD01015 AS INVOICE_NO,
				K03.KOD00305 AS FOC,
				K01.KOD00119 AS SERIAL,
				K01.KOD00128 AS PAYMENT_TERM_ID,
				K01.KOD00116 AS DEPARTMENT_ID,
				K01.KOD00117 AS DEPARTMENT_NAME,
				K10.KOD01004 AS WAREHOUSE,        
				K10.KOD01005 AS RECEIVER,
				K11.KOD01194 AS LIMIT_DATE
			FROM 
				KOD010 K10
				JOIN KOD001 K01 ON K01.KOD00101 = K10.KOD01001
				JOIN KOD011 K11 ON K10.KOD01001 = K11.KOD01101 AND K10.KOD01003 = K11.KOD01103
				LEFT JOIN KOD003 K03 ON K03.KOD00301 = K10.KOD01001
		) WHERE RECEIPT_NO = :1 AND ROWNUM = 1`

	var header struct {
		ReceiptNo      string
		PONo           *string
		SupplierCode   *string
		SupplierName   *string
		ReceiptDate    *string
		MaterialCode   string
		MaterialName   string
		Unit           *string
		Currency       string
		Quantity       float64
		UnitPrice      float64
		TotalAmount    *float64
		LotNo          *string
		InvoiceNo      *string
		FOC            *string
		Serial         *string
		PaymentTermID  *string
		DepartmentID   *string
		DepartmentName *string
		Warehouse      *string
		Receiver       *string
		LimitDate      *string
	}

	err := c.DB.QueryRow(query, transID).Scan(
		&header.ReceiptNo, &header.PONo, &header.SupplierCode, &header.SupplierName, &header.ReceiptDate,
		&header.MaterialCode, &header.MaterialName, &header.Unit, &header.Currency,
		&header.Quantity, &header.UnitPrice, &header.TotalAmount, &header.LotNo,
		&header.InvoiceNo, &header.FOC, &header.Serial, &header.PaymentTermID, &header.DepartmentID,
		&header.DepartmentName, &header.Warehouse, &header.Receiver, &header.LimitDate,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	result := &model.ImportData{
		DivisionID:    "MK",
		VoucherTypeID: "NM",
		VoucherNo:     header.ReceiptNo,
		VoucherDate:   formatToRFC3339(getString(header.ReceiptDate)),
		ObjectID:      getString(header.SupplierCode),
		EmployeeID:    getString(header.Receiver),
		WarehouseID:   getString(header.Warehouse),
		CurrencyID:    model.MapToASoftCurrency(header.Currency),
		PONo:          getString(header.PONo),
		InvoiceNo:     getString(header.InvoiceNo),
		FOC:           getString(header.FOC),
		Serial:        getString(header.Serial),
		PaymentTermID: getString(header.PaymentTermID),
		DepartmentID:  getString(header.DepartmentID),
		Details: []model.ImportNormalDetail{
			{
				InventoryID:    header.MaterialCode,
				InventoryName:  header.MaterialName,
				UnitID:         getString(header.Unit),
				Quantity:       header.Quantity,
				UnitPrice:      header.UnitPrice,
				OriginalAmount: getFloat(header.TotalAmount),
			},
		},
	}

	return result, nil
}

// FetchKoubaiExportData lấy dữ liệu xuất kho từ KOD011 (Koubai)
func (c *Connection) FetchKoubaiExportData(transID string) (*model.ExportData, error) {
	query := `
		SELECT * FROM (
			SELECT 
				CASE 
					WHEN K01.KOD00114 = '1' THEN 'XA' || K01.KOD00142 || '1' || TO_CHAR(K11.KOD01192, 'YYMMDD') || LPAD(K11.KOD01159, 5, '0') || '00'
					WHEN K01.KOD00114 = '2' THEN 'XB' || K01.KOD00142 || '1' || TO_CHAR(K11.KOD01192, 'YYMMDD') || LPAD(K11.KOD01159, 5, '0') || '00'
					WHEN K01.KOD00114 = '3' THEN 'XC' || K01.KOD00142 || '1' || TO_CHAR(K11.KOD01192, 'YYMMDD') || LPAD(K11.KOD01159, 5, '0') || '00'
					WHEN K01.KOD00114 IN ('4', '5', '6', '7') THEN 'XD' || K01.KOD00142 || '1' || TO_CHAR(K11.KOD01192, 'YYMMDD') || LPAD(K11.KOD01159, 5, '0') || '00'
					ELSE 'XK_' || K11.KOD01101
				END AS DISPATCH_NO,
				K01.KOD00110 AS SUPPLIER_CODE,
				K11.KOD01105 AS MATERIAL_CODE,
				K01.KOD00105 AS MATERIAL_NAME,
				K01.KOD00108 AS UNIT,
				CASE
					WHEN K01.KOD00125 = '0' THEN 'JPY'
					WHEN K01.KOD00125 = '1' THEN 'USD' 
					WHEN K01.KOD00125 = '2' THEN 'RMB' 
					WHEN K01.KOD00114 = '3' THEN 'VND'
					WHEN K01.KOD00114 = '4' THEN 'HKD'
					WHEN K01.KOD00114 = '5' THEN 'EUR'
					ELSE 'VND'
				END AS CURRENCY,
				K11.KOD01152 AS QUANTITY,
				K10.KOD01008 AS LOT_NO,
				K10.KOD01004 AS WAREHOUSE,
				K11.KOD01112 AS EXECUTOR,
				K11.KOD01110 AS REQUEST_DEPT_CODE,
				TO_CHAR(K11.KOD01192, 'YYYY-MM-DD HH24:MI:SS') AS ISSUE_DATE,
				K10.KOD01052 AS UNIT_PRICE,
				K11.KOD01194 AS LIMIT_DATE
			FROM 
				KOD011 K11
				JOIN KOD001 K01 ON K01.KOD00101 = K11.KOD01101
				JOIN KOD010 K10 ON K10.KOD01001 = K11.KOD01101 AND K10.KOD01003 = K11.KOD01103
		) WHERE DISPATCH_NO = :1 AND ROWNUM = 1`

	var header struct {
		DispatchNo   string
		SupplierCode *string
		MaterialCode string
		MaterialName string
		Unit         *string
		Currency     string
		Quantity     float64
		LotNo        *string
		Warehouse    *string
		Executor     *string
		DeptCode     *string
		IssueDate    *string
		UnitPrice    float64
	}

	err := c.DB.QueryRow(query, transID).Scan(
		&header.DispatchNo, &header.SupplierCode, &header.MaterialCode, &header.MaterialName, &header.Unit,
		&header.Currency, &header.Quantity, &header.LotNo, &header.Warehouse,
		&header.Executor, &header.DeptCode, &header.IssueDate, &header.UnitPrice,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	result := &model.ExportData{
		DivisionID:    "MK",
		VoucherTypeID: "XS",
		VoucherNo:     header.DispatchNo,
		VoucherDate:   formatToRFC3339(getString(header.IssueDate)),
		ObjectID:      getString(header.SupplierCode),
		EmployeeID:    getString(header.Executor),
		WarehouseID:   getString(header.Warehouse),
		CurrencyID:    model.MapToASoftCurrency(header.Currency),
		Details: []model.ExportNormalDetail{
			{
				InventoryID:    header.MaterialCode,
				UnitID:         getString(header.Unit),
				Quantity:       header.Quantity,
				UnitPrice:      header.UnitPrice,
				OriginalAmount: header.Quantity * header.UnitPrice,
				SourceNo:       getString(header.LotNo),
			},
		},
	}

	return result, nil
}

/*
|--------------------------------------------------------------------------
| DELETE LOGIC SECTION
|--------------------------------------------------------------------------
| Các logic liên quan đến xóa phiếu (Nhập/Xuất) từ Koubai
*/

// FetchKoubaiDeleteData lấy thông tin cần thiết để xóa phiếu từ Koubai
// Lấy metadata từ trường CONTENT trong log (JSON string) để tránh mất dữ liệu khi bản ghi gốc đã bị xóa
func (c *Connection) FetchKoubaiDeleteData(transID string, transCode string, contentPtr *string) (interface{}, error) {
	// Kiểm tra xem transCode có hợp lệ không (001 cho Nhập, 002 cho Xuất)
	if transCode != model.TransCodeKoubaiImport && transCode != model.TransCodeKoubaiExport {
		return nil, fmt.Errorf("xóa phiếu hiện tại chỉ hỗ trợ cho nhập kho (001) hoặc xuất kho (002)")
	}

	if contentPtr == nil || *contentPtr == "" {
		return nil, fmt.Errorf("không có dữ liệu content để lấy thông tin xóa")
	}

	cleanContent := *contentPtr
	// Xử lý lỗi JSON: số có số 0 ở đầu (ví dụ 08) không hợp lệ trong JSON chuẩn.
	// Chúng ta sẽ replace các trường hợp ":0" bằng ":" để bỏ số 0 vô nghĩa.
	// Cách này đơn giản và hiệu quả cho tranMonth.
	for i := 1; i <= 9; i++ {
		oldPart := fmt.Sprintf(":0%d", i)
		newPart := fmt.Sprintf(":%d", i)
		cleanContent = strings.ReplaceAll(cleanContent, oldPart, newPart)
	}

	// Parse JSON từ content đã được làm sạch
	var meta struct {
		TranMonth int    `json:"tranMonth"`
		TranYear  int    `json:"tranYear"`
		UserID    string `json:"userID"`
	}

	if err := json.Unmarshal([]byte(cleanContent), &meta); err != nil {
		// Fallback nếu content vẫn không parse được
		return nil, fmt.Errorf("content không chứa thông tin metadata hợp lệ cho lệnh xóa (JSON error: %v). Content: %s", err, cleanContent)
	}

	// Trả về request tương ứng với loại chứng từ
	if transCode == model.TransCodeKoubaiImport {
		return &model.DeleteImportRequest{
			DivisionID:   "MK",
			VoucherID:    transID,
			UserID:       meta.UserID,
			TranMonth:    meta.TranMonth,
			TranYear:     meta.TranYear,
			DeleteReason: "Xóa từ Koubai System",
		}, nil
	}

	return &model.DeleteExportRequest{
		DivisionID:   "MK",
		VoucherID:    transID,
		UserID:       meta.UserID,
		TranMonth:    meta.TranMonth,
		TranYear:     meta.TranYear,
		DeleteReason: "Xóa từ Koubai System",
	}, nil
}
