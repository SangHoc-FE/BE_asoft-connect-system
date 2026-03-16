package database

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"asoft-connect-system/internal/model"

	"go.uber.org/zap"
)

// CODE 001
// FetchImportNormalData lấy dữ liệu nhập kho thường (001) theo cách MES
func (c *Connection) FetchImportNormalData(transID string, logger *zap.Logger) (*model.ImportData, error) {
	// 1. Lấy dữ liệu bảng fgw_transaction để link data có được từ api với transaction_id
	// Tạo model queryTransactionList
	type TransactionList struct {
		TransID     string `db:"TRANS_ID"`
		RelateID    string `db:"RELATE_ID"`
		TransCode   string `db:"TRANS_CODE"`
		TransDate   string `db:"TRANS_DATE"`
		TemIdCarton string `db:"TEM_ID_CARTON"`
		WhId        string `db:"WH_ID"`
	}

	queryTransactionList := fmt.Sprintf(`
	SELECT
		FT.TRANS_ID,
		FT.RELATE_ID,
		FT.TRANS_CODE,
		FT.TRANS_DATE,
		ftd.TEM_ID_CARTON,
		fcc.WH_ID
	FROM %s.FGW_TRANSACTION FT
	LEFT JOIN %s.FGW_TRANSACTION_DETAIL ftd ON ft.TRANS_ID = ftd.TRANS_ID
	LEFT JOIN %s.FGW_CURRENT_CARTON fcc ON ftd.TEM_ID_CARTON = fcc.TEM_ID_CARTON 
	WHERE FT.TRANS_ID = :1
	AND FT.TRANS_CODE = '%s'`, c.SchemaMESWMS, c.SchemaMESWMS, c.SchemaMESWMS, model.TransCodeImportNormal)

	var txList TransactionList
	// Dùng query row luôn lấy 1 dòng đầu, vì trong cú pháp left join sẽ có thể lấy nhiều tem id nhưng kho thì vẫn sẽ là kho đó
	err := c.DB.QueryRow(queryTransactionList, transID).Scan(
		&txList.TransID,
		&txList.RelateID,
		&txList.TransCode,
		&txList.TransDate,
		&txList.TemIdCarton,
		&txList.WhId,
	)
	if err != nil {
		logger.Error("Không thể lấy dữ liệu transaction từ DB", zap.String("trans_id", transID), zap.Error(err))
		return nil, err
	}

	// Mỗi transaction chỉ có 1 directive_id, dùng mã này để lấy dữ liệu directive
	var directiveID string = ""
	if txList.RelateID != "" {
		directiveID = txList.RelateID
	}

	if directiveID == "" {
		return nil, fmt.Errorf("không tìm thấy RelateID/DirectiveID cho TransID: %s", transID)
	}

	// 2. Gọi đến api để lấy dữ liệu nhập kho
	apiEndpoint := c.MESAPIEndpoint
	if apiEndpoint == "" {
		return nil, fmt.Errorf("MES API endpoint chưa được cấu hình")
	}

	// Payload request
	type APIRequestData struct {
		Offset      int    `json:"Offset"`
		Limit       int    `json:"Limit"`
		DirectiveId string `json:"Directive_Id"`
		ProductId   string `json:"Product_Id"`
		WhId        string `json:"Wh_Id"`
	}
	type APIRequest struct {
		ActionName string         `json:"Action_Name"`
		Data       APIRequestData `json:"Data"`
	}

	reqPayload := APIRequest{
		ActionName: "MES_FGW_P_RECEIVING_GET_LIST_HISTORY",
		Data: APIRequestData{
			Offset:      0,
			Limit:       50,
			DirectiveId: directiveID,
			ProductId:   "",
			WhId:        "",
		},
	}

	jsonData, err := json.Marshal(reqPayload)
	if err != nil {
		return nil, fmt.Errorf("lỗi marshal request payload: %w", err)
	}

	req, err := http.NewRequest("POST", apiEndpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("lỗi tạo request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if c.MESAPIBearerToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.MESAPIBearerToken)
	}

	// Use a client with timeout
	timeout := 30
	if c.MESAPITimeout > 0 {
		timeout = c.MESAPITimeout
	}
	client := &http.Client{Timeout: time.Duration(timeout) * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("lỗi gọi API MES: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("lỗi đọc response: %w", err)
	}

	// 3. Dữ liệu trả về từ 2 sẽ có dạng
	// { "Tem_Id_Directive": "...", ... }
	type APIResponseItem struct {
		TemIdDirective string   `json:"Tem_Id_Directive"`
		QtyCarton      string   `json:"Qty_Carton"`
		ProductId      string   `json:"Product_Id"`
		CustomerName   string   `json:"Customer_Name"`
		QtySheet       float64  `json:"Qty_Sheet"`
		LotId          []string `json:"Lot_Id"`
		TransDate      string   `json:"Trans_Date"`
		UserId         string   `json:"User_Id"`
		EditDate       string   `json:"Edit_Date"`
		Tab            bool     `json:"Tab"`
	}

	// Assuming wrapper
	type APIResponse struct {
		Status  int               `json:"Status"`
		Message string            `json:"Message"`
		Data    []APIResponseItem `json:"Data"`
	}

	var apiResp APIResponse
	if err := json.Unmarshal(bodyBytes, &apiResp); err != nil {
		logger.Error("Lỗi unmarshal response API", zap.String("body", string(bodyBytes)), zap.Error(err))
		return nil, fmt.Errorf("lỗi unmarshal response API: %w", err)
	}

	if len(apiResp.Data) == 0 {
		return nil, fmt.Errorf("API trả về không có dữ liệu cho DirectiveId: %s", directiveID)
	}

	// Initialize result with header info from first item
	firstItem := apiResp.Data[0]
	result := &model.ImportData{
		DivisionID:    "MK",
		VoucherTypeID: "NK",
		VoucherNo:     transID,
		VoucherDate:   formatToRFC3339(txList.TransDate),
		ObjectID:      firstItem.CustomerName,
		EmployeeID:    firstItem.UserId,
		WarehouseID:   txList.WhId,
		Details:       make([]model.ImportNormalDetail, 0),
	}

	// Iterate over all items to build details
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(c.MESAPITimeout)*time.Second)
	defer cancel()

	// Temporary structure to hold data with currency info
	type internalDetail struct {
		InventoryID string
		UnitID      string
		Quantity    float64
		Price       *model.PriceInfo
	}

	var tempDetails []internalDetail
	var priceItems []*model.PriceInfo

	for _, item := range apiResp.Data {
		var price float64 = 0
		var currency string
		var exchangeRate float64
		var lotIDStr string

		if len(item.LotId) > 0 {
			lotIDStr = strings.Join(item.LotId, ",")

			// Build placeholders for IN clause
			placeholders := make([]string, len(item.LotId))
			args := make([]interface{}, len(item.LotId))
			for i, id := range item.LotId {
				placeholders[i] = fmt.Sprintf(":%d", i+1)
				args[i] = id
			}

			queryPrice := fmt.Sprintf(`
				SELECT 
					COALESCE(
						CASE 
							WHEN ssm.PRICE_UNIT = '1' THEN (ssm.QTY_PCS/ssm.QTY_SHEET)*ssm.PRICE
							WHEN ssm.PRICE_UNIT = '2' THEN ssm.PRICE
							WHEN ssm.PRICE_UNIT = '3' THEN (ssm.QTY_M2/ssm.QTY_SHEET)*ssm.PRICE
							ELSE 0
						END, 0) AS PRICE,
					ssm.CURRENCY,
					ssm.EXCHANGE_RATE
				FROM %s.M_LOT ml
				LEFT JOIN %s.SLM_SO_DETAIL ssd 
					ON ml.SALE_ORDER_ID = ssd.SUB_SO_NO
				LEFT JOIN %s.SLM_SO_MANAGE ssm 
					ON ssm.SO_NO = ssd.SO_NO
				WHERE ml.LOT_ID IN (%s)
				AND ROWNUM = 1`, c.SchemaMESData, c.SchemaMESData, c.SchemaMESData, strings.Join(placeholders, ","))

			err = c.DB.QueryRowContext(ctx, queryPrice, args...).Scan(&price, &currency, &exchangeRate)
			if err != nil {
				if err != sql.ErrNoRows {
					logger.Warn("Không thể lấy giá từ M_LOT", zap.String("lots", lotIDStr), zap.Error(err))
				}
			}
		}

		pInfo := &model.PriceInfo{
			UnitPrice:    price,
			CurrencyID:   currency,
			ExchangeRate: exchangeRate,
		}

		tempDetails = append(tempDetails, internalDetail{
			InventoryID: item.ProductId,
			UnitID:      "SHEET",
			Quantity:    item.QtySheet,
			Price:       pInfo,
		})
		priceItems = append(priceItems, pInfo)
	}

	// Chuẩn hóa tiền tệ sử dụng hàm chung
	finalCurrency := model.NormalizeCurrencies(priceItems)

	result.CurrencyID = finalCurrency

	// Map to result.Details
	for _, d := range tempDetails {
		result.Details = append(result.Details, model.ImportNormalDetail{
			InventoryID:    d.InventoryID,
			UnitID:         d.UnitID,
			Quantity:       d.Quantity,
			UnitPrice:      d.Price.UnitPrice,
			OriginalAmount: d.Quantity * d.Price.UnitPrice,
		})
	}

	logger.Info("Đã lấy dữ liệu nhập kho 001 từ API & DB",
		zap.String("trans_id", transID),
		zap.Int("details_count", len(result.Details)))

	return result, nil
}

// CODE 002
// FetchExportNormalData lấy dữ liệu xuất kho thường (002) theo cách MES
func (c *Connection) FetchExportNormalData(transID string, logger *zap.Logger) (*model.ExportData, error) {
	// 1. Get Transaction Data
	query := fmt.Sprintf(`
		SELECT
			FT.TRANS_ID,
			FT.TRANS_DATE,
			FT.TRANS_CODE,
			FT.PRODUCT_ID,
			mp.CUSTOMER_ID,
			FT.QTY_SHEET,
		FT.USER_ID,
		FT.RELATE_ID,
		PTDP.LOT_ID,
		PTDP.QTY_SHEET AS LOT_QTY_SHEET,
		fcc.WH_ID
	FROM %s.FGW_TRANSACTION FT
	JOIN %s.FGW_TRANSACTION_DETAIL FTD 
		ON FTD.TRANS_ID = FT.TRANS_ID
	LEFT JOIN %s.PK_TEM_CARTON_PACK PTCP 
		ON PTCP.TEM_ID_CARTON = FTD.TEM_ID_CARTON
	LEFT JOIN %s.FGW_CURRENT_CARTON fcc ON ftd.TEM_ID_CARTON = fcc.TEM_ID_CARTON
	LEFT JOIN %s.PK_TEM_DETAIL_PACK PTDP 
		ON PTDP.TEM_ID_PACK = PTCP.TEM_ID_PACK
	LEFT JOIN %s.M_PRODUCT mp ON mp.PRODUCT_ID = ft.PRODUCT_ID 
		WHERE FT.TRANS_ID = :1
		AND FT.TRANS_CODE = '%s'`, c.SchemaMESWMS, c.SchemaMESWMS, c.SchemaMESWMS, c.SchemaMESWMS, c.SchemaMESWMS, c.SchemaMESData, model.TransCodeExportNormal)

	rows, err := c.DB.Query(query, transID)
	if err != nil {
		logger.Error("Không thể lấy dữ liệu xuất kho 002",
			zap.String("trans_id", transID),
			zap.Error(err))
		return nil, err
	}
	defer rows.Close()

	type RowData struct {
		TransID     string         `db:"TRANS_ID"`
		TransDate   string         `db:"TRANS_DATE"`
		TransCode   string         `db:"TRANS_CODE"`
		ProductID   string         `db:"PRODUCT_ID"`
		CustomerID  string         `db:"CUSTOMER_ID"`
		QtySheet    float64        `db:"QTY_SHEET"` // Total Qty
		UserID      string         `db:"USER_ID"`
		RelateID    sql.NullString `db:"RELATE_ID"` // InvoiceID
		LotID       sql.NullString `db:"LOT_ID"`
		LotQtySheet float64        `db:"LOT_QTY_SHEET"`
		WHID        sql.NullString `db:"WH_ID"`
	}

	var rowDataList []RowData

	// Collect all rows
	for rows.Next() {
		var r RowData
		err := rows.Scan(
			&r.TransID,
			&r.TransDate,
			&r.TransCode,
			&r.ProductID,
			&r.CustomerID,
			&r.QtySheet,
			&r.UserID,
			&r.RelateID,
			&r.LotID,
			&r.LotQtySheet,
			&r.WHID,
		)
		if err != nil {
			logger.Error("Lỗi scan dòng dữ liệu xuất kho 002", zap.Error(err))
			return nil, err
		}
		rowDataList = append(rowDataList, r)
	}

	if len(rowDataList) == 0 {
		return nil, fmt.Errorf("không tìm thấy dữ liệu cho transID: %s", transID)
	}

	// Initialize result with header info from the first row
	firstRow := rowDataList[0]
	result := &model.ExportData{
		DivisionID:    "MK",
		VoucherTypeID: "XA",
		VoucherNo:     transID,
		VoucherDate:   formatToRFC3339(firstRow.TransDate),
		ObjectID:      firstRow.CustomerID,
		EmployeeID:    firstRow.UserID,
		WarehouseID:   firstRow.WHID.String,
		Details:       make([]model.ExportNormalDetail, 0),
	}

	// 2. Enrich with Sale/Invoice Data (Price) - Assuming same Invoice for all items in Trans
	var priceItems []*model.PriceInfo
	if firstRow.RelateID.Valid {
		invoiceID := firstRow.RelateID.String

		queryPrice := fmt.Sprintf(`
		SELECT 	
			COALESCE(
			CASE 
				WHEN ssm.PRICE_UNIT = '1' THEN (ssm.QTY_PCS/ssm.QTY_SHEET)*ssm.PRICE
				WHEN ssm.PRICE_UNIT = '2' THEN ssm.PRICE
				WHEN ssm.PRICE_UNIT = '3' THEN (ssm.QTY_M2/ssm.QTY_SHEET)*ssm.PRICE
				ELSE 0
			END, 0) AS PRICE,
			ssm.CURRENCY,
			ssm.EXCHANGE_RATE
		FROM %s.S_OE_EXPORT_REQUIRE_PRODUCT soerp 
		LEFT JOIN %s.SLM_SO_DETAIL ssd 
			ON soerp.SALE_ORDER_ID = ssd.SO_NO
		LEFT JOIN %s.SLM_SO_MANAGE ssm 
			ON ssm.SO_NO = ssd.SO_NO
		WHERE soerp.INVOICE_ID = :1`, c.SchemaMESData, c.SchemaMESData, c.SchemaMESData)

		var price float64
		var currency string
		var exchangeRate float64

		err = c.DB.QueryRow(queryPrice, invoiceID).Scan(&price, &currency, &exchangeRate)
		if err != nil {
			if err != sql.ErrNoRows {
				logger.Warn("Không thể lấy giá xuất kho từ Invoice",
					zap.String("invoice_id", invoiceID),
					zap.Error(err))
			}
		} else {
			priceItems = append(priceItems, &model.PriceInfo{
				UnitPrice:    price,
				CurrencyID:   currency,
				ExchangeRate: exchangeRate,
			})
		}
	}

	// Chuẩn hóa tiền tệ
	finalCurrency := model.NormalizeCurrencies(priceItems)
	result.CurrencyID = finalCurrency

	// Lấy giá sau chuẩn hóa (nếu có)
	var finalPrice float64 = 0
	if len(priceItems) > 0 {
		finalPrice = priceItems[0].UnitPrice
	}

	// 3. Build Details with Aggregation by LotID
	detailsMap := make(map[string]int) // Key: LotID, Value: index in result.Details

	for _, r := range rowDataList {
		lotID := r.LotID.String
		if idx, exists := detailsMap[lotID]; exists {
			// Update existing detail
			result.Details[idx].Quantity += r.LotQtySheet
			result.Details[idx].OriginalAmount += r.LotQtySheet * finalPrice
		} else {
			// Create new detail
			detail := model.ExportNormalDetail{
				InventoryID:    r.ProductID,
				SourceNo:       lotID,
				UnitID:         "SHEET",
				Quantity:       r.LotQtySheet,
				UnitPrice:      finalPrice,
				OriginalAmount: r.LotQtySheet * finalPrice,
			}
			result.Details = append(result.Details, detail)
			detailsMap[lotID] = len(result.Details) - 1
		}
	}

	logger.Info("Đã lấy dữ liệu xuất kho 002 (Multi-row)",
		zap.String("trans_id", transID),
		zap.Int("details_count", len(result.Details)))

	return result, nil
}

// CODE 031
// FetchImportInventoryAdditionalData lấy dữ liệu nhập bổ sung kiểm kê (031)
func (c *Connection) FetchImportInventoryAdditionalData(transID string, logger *zap.Logger) (*model.ImportData, error) {
	query := fmt.Sprintf(`
		SELECT 
			FT.TRANS_ID,
			FT.TRANS_DATE,
			FT.TRANS_CODE,
			FT.PRODUCT_ID,
			FT.QTY_SHEET,
			FT.USER_ID,
			FT.RELATE_ID,
			fcc.WH_ID
		FROM %s.FGW_TRANSACTION FT
		LEFT JOIN %s.FGW_TRANSACTION_DETAIL FTD 
			ON FTD.TRANS_ID = FT.TRANS_ID
		LEFT JOIN %s.FGW_CURRENT_CARTON fcc ON ftd.TEM_ID_CARTON = fcc.TEM_ID_CARTON
		WHERE FT.TRANS_ID = :1
		AND FT.TRANS_CODE = '%s'`, c.SchemaMESWMS, c.SchemaMESWMS, c.SchemaMESWMS, model.TransCodeImportInventoryAdditional)

	rows, err := c.DB.Query(query, transID)
	if err != nil {
		logger.Error("Không thể lấy dữ liệu nhập bổ sung kiểm kê 031",
			zap.String("trans_id", transID),
			zap.Error(err))
		return nil, err
	}
	defer rows.Close()

	type RowData struct {
		TransID   string         `db:"TRANS_ID"`
		TransDate string         `db:"TRANS_DATE"`
		TransCode string         `db:"TRANS_CODE"`
		ProductID string         `db:"PRODUCT_ID"`
		QtySheet  float64        `db:"QTY_SHEET"` // Total Qty
		UserID    string         `db:"USER_ID"`
		RelateID  sql.NullString `db:"RELATE_ID"` // InventoryID
		WHID      sql.NullString `db:"WH_ID"`
	}

	var rowDataList []RowData
	for rows.Next() {
		var r RowData
		err := rows.Scan(
			&r.TransID,
			&r.TransDate,
			&r.TransCode,
			&r.ProductID,
			&r.QtySheet,
			&r.UserID,
			&r.RelateID,
			&r.WHID,
		)
		if err != nil {
			logger.Error("Lỗi scan dòng dữ liệu nhập bổ sung kiểm kê 031", zap.Error(err))
			return nil, err
		}
		rowDataList = append(rowDataList, r)
	}

	if len(rowDataList) == 0 {
		return nil, fmt.Errorf("không tìm thấy dữ liệu cho transID: %s", transID)
	}

	firstRow := rowDataList[0]
	inventoryID := ""
	if firstRow.RelateID.Valid {
		inventoryID = firstRow.RelateID.String
	}

	result := &model.ImportData{
		DivisionID:    "MK",
		VoucherTypeID: "ND",
		VoucherNo:     transID,
		VoucherDate:   formatToRFC3339(firstRow.TransDate),
		ObjectID:      inventoryID,
		EmployeeID:    firstRow.UserID,
		WarehouseID:   firstRow.WHID.String,
		Details:       make([]model.ImportNormalDetail, 0),
	}

	var priceItems []*model.PriceInfo
	// Hiện tại chưa lấy giá cho 031, sử dụng mặc định
	finalCurrency := model.NormalizeCurrencies(priceItems)
	result.CurrencyID = finalCurrency

	var finalPrice float64 = 0

	detail := model.ImportNormalDetail{
		InventoryID:    firstRow.ProductID,
		UnitID:         "SHEET",
		Quantity:       firstRow.QtySheet,
		UnitPrice:      finalPrice,
		OriginalAmount: firstRow.QtySheet * finalPrice,
	}
	result.Details = append(result.Details, detail)

	return result, nil
}

// CODE 032
// FetchExportInventoryAdditionalData lấy dữ liệu xuất bổ sung kiểm kê (032)
func (c *Connection) FetchExportInventoryAdditionalData(transID string, logger *zap.Logger) (*model.ExportData, error) {
	query := fmt.Sprintf(`
		SELECT 
			FT.TRANS_ID,
			FT.TRANS_DATE,
			FT.TRANS_CODE,
			FT.PRODUCT_ID,
			FT.QTY_SHEET,
			FT.USER_ID,
			FT.RELATE_ID,
			fcc.WH_ID,
			ptdc.LOT_ID
		FROM %s.FGW_TRANSACTION FT
		LEFT JOIN %s.FGW_TRANSACTION_DETAIL FTD 
			ON FTD.TRANS_ID = FT.TRANS_ID
		LEFT JOIN %s.FGW_CURRENT_CARTON fcc 
			ON ftd.TEM_ID_CARTON = fcc.TEM_ID_CARTON
		LEFT JOIN %s.PK_TEM_DETAIL_CARTON ptdc
			ON ptdc.TEM_ID_CARTON = ftd.TEM_ID_CARTON
		WHERE FT.TRANS_ID = :1
		AND FT.TRANS_CODE = '%s'`, c.SchemaMESWMS, c.SchemaMESWMS, c.SchemaMESWMS, c.SchemaMESWMS, model.TransCodeExportInventoryAdditional)

	rows, err := c.DB.Query(query, transID)
	if err != nil {
		logger.Error("Không thể lấy dữ liệu xuất bổ sung kiểm kê 032",
			zap.String("trans_id", transID),
			zap.Error(err))
		return nil, err
	}
	defer rows.Close()

	type RowData struct {
		TransID   string         `db:"TRANS_ID"`
		TransDate string         `db:"TRANS_DATE"`
		TransCode string         `db:"TRANS_CODE"`
		ProductID string         `db:"PRODUCT_ID"`
		QtySheet  float64        `db:"QTY_SHEET"`
		UserID    string         `db:"USER_ID"`
		RelateID  sql.NullString `db:"RELATE_ID"`
		WHID      sql.NullString `db:"WH_ID"`
		LotID     sql.NullString `db:"LOT_ID"`
	}

	var rowDataList []RowData
	for rows.Next() {
		var r RowData
		err := rows.Scan(
			&r.TransID,
			&r.TransDate,
			&r.TransCode,
			&r.ProductID,
			&r.QtySheet,
			&r.UserID,
			&r.RelateID,
			&r.WHID,
			&r.LotID,
		)
		if err != nil {
			logger.Error("Lỗi scan dòng dữ liệu xuất bổ sung kiểm kê 032", zap.Error(err))
			return nil, err
		}
		rowDataList = append(rowDataList, r)
	}

	if len(rowDataList) == 0 {
		return nil, fmt.Errorf("không tìm thấy dữ liệu cho transID: %s", transID)
	}

	firstRow := rowDataList[0]
	inventoryID := ""
	if firstRow.RelateID.Valid {
		inventoryID = firstRow.RelateID.String
	}

	result := &model.ExportData{
		DivisionID:    "MK",
		VoucherTypeID: "XA",
		VoucherNo:     transID,
		VoucherDate:   formatToRFC3339(firstRow.TransDate),
		ObjectID:      inventoryID,
		EmployeeID:    firstRow.UserID,
		WarehouseID:   firstRow.WHID.String,
		Details:       make([]model.ExportNormalDetail, 0),
	}

	var priceItems []*model.PriceInfo
	// Hiện tại chưa lấy giá cho 032, sử dụng mặc định
	finalCurrency := model.NormalizeCurrencies(priceItems)
	result.CurrencyID = finalCurrency

	var finalPrice float64 = 0

	for _, r := range rowDataList {
		detail := model.ExportNormalDetail{
			InventoryID:    r.ProductID,
			SourceNo:       r.LotID.String,
			UnitID:         "SHEET",
			Quantity:       r.QtySheet,
			UnitPrice:      finalPrice,
			OriginalAmount: r.QtySheet * finalPrice,
		}

		result.Details = append(result.Details, detail)
	}

	return result, nil
}

// CODE 101
// FetchReturnImportData lấy dữ liệu nhập hàng trả lại (101) theo cách MES
func (c *Connection) FetchReturnImportData(transID string, logger *zap.Logger) (*model.ImportData, error) {
	// Query header and basic detail info
	query := fmt.Sprintf(`
	SELECT 	
		ft.TRANS_ID, 
		ft.PRODUCT_ID, 
		mp.CUSTOMER_ID,
		ft.QTY_SHEET, 
		ft.TRANS_CODE,
		ft.USER_ID, 
		ft.VALUE_1,
		ftd.TEM_ID_CARTON,
		fcc.WH_ID,
		ft.TRANS_DATE
	FROM %s.FGW_TRANSACTION ft 
	LEFT JOIN %s.FGW_TRANSACTION_DETAIL ftd ON ft.TRANS_ID = ftd.TRANS_ID
	LEFT JOIN %s.FGW_CURRENT_CARTON fcc ON ftd.TEM_ID_CARTON = fcc.TEM_ID_CARTON 
	LEFT JOIN %s.M_PRODUCT mp ON mp.PRODUCT_ID = ft.PRODUCT_ID 
	WHERE ft.TRANS_CODE = '%s'
	AND ft.TRANS_ID = :1`, c.SchemaMESWMS, c.SchemaMESWMS, c.SchemaMESWMS, c.SchemaMESData, model.TransCodeReturnImport)

	var data struct {
		TransID     string         `db:"TRANS_ID"`
		ProductID   string         `db:"PRODUCT_ID"`
		CustomerID  string         `db:"CUSTOMER_ID"`
		QtySheet    float64        `db:"QTY_SHEET"`
		TransCode   string         `db:"TRANS_CODE"`
		UserID      string         `db:"USER_ID"`
		Value1      sql.NullString `db:"VALUE_1"` // InvoiceID
		TemIDCarton sql.NullString `db:"TEM_ID_CARTON"`
		WHID        sql.NullString `db:"WH_ID"`
		TransDate   string         `db:"TRANS_DATE"`
	}

	err := c.DB.QueryRow(query, transID).Scan(
		&data.TransID,
		&data.ProductID,
		&data.CustomerID,
		&data.QtySheet,
		&data.TransCode,
		&data.UserID,
		&data.Value1,
		&data.TemIDCarton,
		&data.WHID,
		&data.TransDate,
	)

	if err != nil {
		logger.Error("Không thể lấy dữ liệu nhập trả về 101",
			zap.String("trans_id", transID),
			zap.Error(err))
		return nil, err
	}

	// Initialize result with header info
	result := &model.ImportData{
		DivisionID:    "MK",
		VoucherTypeID: "NT",
		VoucherNo:     transID,
		VoucherDate:   formatToRFC3339(data.TransDate),
		ObjectID:      data.CustomerID,
		EmployeeID:    data.UserID,
		WarehouseID:   data.WHID.String,
		Details:       make([]model.ImportNormalDetail, 0),
	}

	// Get Price from InvoiceID (Value1)
	var priceItems []*model.PriceInfo
	var invoiceId string
	if data.Value1.Valid {
		invoiceId = data.Value1.String

		queryInvoiceInfo := fmt.Sprintf(`
		SELECT 	
			COALESCE(
			CASE 
				WHEN ssm.PRICE_UNIT = '1' THEN (ssm.QTY_PCS/ssm.QTY_SHEET)*ssm.PRICE
				WHEN ssm.PRICE_UNIT = '2' THEN ssm.PRICE
				WHEN ssm.PRICE_UNIT = '3' THEN (ssm.QTY_M2/ssm.QTY_SHEET)*ssm.PRICE
				ELSE 0
			END, 0) AS PRICE,
			ssm.CURRENCY,
			ssm.EXCHANGE_RATE
		FROM %s.S_OE_EXPORT_REQUIRE_PRODUCT soerp 
		LEFT JOIN %s.SLM_SO_DETAIL ssd ON soerp.SALE_ORDER_ID = ssd.SO_NO
		LEFT JOIN %s.SLM_SO_MANAGE ssm ON ssd.SO_NO = ssm.SO_NO 
		WHERE soerp.INVOICE_ID = :1`, c.SchemaMESData, c.SchemaMESData, c.SchemaMESData)

		var price float64
		var currency string
		var exchangeRate float64

		err = c.DB.QueryRow(queryInvoiceInfo, invoiceId).Scan(&price, &currency, &exchangeRate)
		if err != nil {
			if err != sql.ErrNoRows {
				logger.Warn("Không thể lấy giá từ S_OE_EXPORT_REQUIRE_PRODUCT", zap.String("invoice_id", invoiceId), zap.Error(err))
			}
		} else {
			priceItems = append(priceItems, &model.PriceInfo{
				UnitPrice:    price,
				CurrencyID:   currency,
				ExchangeRate: exchangeRate,
			})
		}
	}

	// Chuẩn hóa tiền tệ
	finalCurrency := model.NormalizeCurrencies(priceItems)
	result.CurrencyID = finalCurrency

	// Lấy giá sau chuẩn hóa
	var finalPrice float64 = 0
	if len(priceItems) > 0 {
		finalPrice = priceItems[0].UnitPrice
	}

	detail := model.ImportNormalDetail{
		InventoryID:    data.ProductID,
		UnitID:         "SHEET",
		Quantity:       data.QtySheet,
		UnitPrice:      finalPrice,
		OriginalAmount: data.QtySheet * finalPrice,
	}
	result.Details = append(result.Details, detail)

	logger.Info("Đã lấy dữ liệu nhập trả về 101",
		zap.String("trans_id", data.TransID),
		zap.String("product_id", data.ProductID),
		zap.Float64("price", finalPrice))

	return result, nil
}

// CODE 102
// FetchInternalExportData lấy dữ liệu xuất nội bộ (102) theo cách MES
// Xuất hàng nhưng mà k thể lấy mã lot bởi khi nhập hàng khách trả về cũng k có thông tin về mã lot
func (c *Connection) FetchInternalExportData(transID string, logger *zap.Logger) (*model.ExportData, error) {
	query := fmt.Sprintf(`
	SELECT 	
		ft.TRANS_ID, 
		ft.PRODUCT_ID,
		mp.CUSTOMER_ID, 
		ft.QTY_SHEET, 
		ft.TRANS_CODE,
		ft.USER_ID, 
		ft.VALUE_1,
		fcc.WH_ID,
		ft.TRANS_DATE
	FROM %s.FGW_TRANSACTION ft 
	LEFT JOIN %s.FGW_TRANSACTION_DETAIL ftd ON ft.TRANS_ID = ftd.TRANS_ID
	LEFT JOIN %s.FGW_CURRENT_CARTON fcc ON ftd.TEM_ID_CARTON = fcc.TEM_ID_CARTON
	LEFT JOIN %s.M_PRODUCT mp ON ft.PRODUCT_ID = mp.PRODUCT_ID 
	WHERE ft.TRANS_CODE = '%s'
	AND ft.TRANS_ID = :1
	AND ROWNUM = 1`, c.SchemaMESWMS, c.SchemaMESWMS, c.SchemaMESWMS, c.SchemaMESData, model.TransCodeInternalExport)

	var data struct {
		TransID    string         `db:"TRANS_ID"`
		ProductID  string         `db:"PRODUCT_ID"`
		CustomerID *string        `db:"CUSTOMER_ID"`
		QtySheet   float64        `db:"QTY_SHEET"`
		TransCode  string         `db:"TRANS_CODE"`
		UserID     string         `db:"USER_ID"`
		Value1     sql.NullString `db:"VALUE_1"` // InvoiceID
		WHID       sql.NullString `db:"WH_ID"`
		TransDate  string         `db:"TRANS_DATE"`
	}

	err := c.DB.QueryRow(query, transID).Scan(
		&data.TransID,
		&data.ProductID,
		&data.CustomerID,
		&data.QtySheet,
		&data.TransCode,
		&data.UserID,
		&data.Value1,
		&data.WHID,
		&data.TransDate,
	)

	if err != nil {
		logger.Error("Không thể lấy dữ liệu xuất nội bộ 102",
			zap.String("trans_id", transID),
			zap.Error(err))
		return nil, err
	}

	// Initialize result
	result := &model.ExportData{
		DivisionID:    "MK",
		VoucherTypeID: "XA", // Xuất kho thành phẩm
		VoucherNo:     transID,
		VoucherDate:   formatToRFC3339(data.TransDate),
		ObjectID:      *data.CustomerID,
		EmployeeID:    data.UserID,
		WarehouseID:   data.WHID.String,
		Details:       make([]model.ExportNormalDetail, 0),
	}

	var priceItems []*model.PriceInfo
	if data.Value1.Valid {
		invoiceId := data.Value1.String

		// Lấy giá từ Invoice gốc (logic tương tự nhập trả về)
		queryPrice := fmt.Sprintf(`
		SELECT 	
			COALESCE(
			CASE 
				WHEN ssm.PRICE_UNIT = '1' THEN (ssm.QTY_PCS/ssm.QTY_SHEET)*ssm.PRICE
				WHEN ssm.PRICE_UNIT = '2' THEN ssm.PRICE
				WHEN ssm.PRICE_UNIT = '3' THEN (ssm.QTY_M2/ssm.QTY_SHEET)*ssm.PRICE
				ELSE 0
			END, 0) AS PRICE,
			ssm.CURRENCY,
			ssm.EXCHANGE_RATE
		FROM %s.S_OE_EXPORT_REQUIRE_PRODUCT soerp 
		LEFT JOIN %s.SLM_SO_DETAIL ssd ON soerp.SALE_ORDER_ID = ssd.SO_NO
		LEFT JOIN %s.SLM_SO_MANAGE ssm ON ssd.SO_NO = ssm.SO_NO 
		WHERE soerp.INVOICE_ID = :1`, c.SchemaMESData, c.SchemaMESData, c.SchemaMESData)

		var price float64
		var currency string
		var exchangeRate float64

		err = c.DB.QueryRow(queryPrice, invoiceId).Scan(&price, &currency, &exchangeRate)
		if err != nil && err != sql.ErrNoRows {
			logger.Warn("Không thể lấy giá xuất nội bộ", zap.String("invoice_id", invoiceId), zap.Error(err))
		} else if err == nil {
			priceItems = append(priceItems, &model.PriceInfo{
				UnitPrice:    price,
				CurrencyID:   currency,
				ExchangeRate: exchangeRate,
			})
		}
	}

	// Chuẩn hóa tiền tệ
	finalCurrency := model.NormalizeCurrencies(priceItems)
	result.CurrencyID = finalCurrency

	// Lấy giá sau chuẩn hóa
	var finalPrice float64 = 0
	if len(priceItems) > 0 {
		finalPrice = priceItems[0].UnitPrice
	}

	detail := model.ExportNormalDetail{
		InventoryID:    data.ProductID,
		SourceNo:       "", // Không yêu cầu LotID cụ thể
		UnitID:         "SHEET",
		Quantity:       data.QtySheet,
		UnitPrice:      finalPrice,
		OriginalAmount: data.QtySheet * finalPrice,
	}
	result.Details = append(result.Details, detail)

	logger.Info("Đã lấy dữ liệu xuất nội bộ 102",
		zap.String("trans_id", data.TransID),
		zap.String("product_id", data.ProductID))

	return result, nil
}

// CODE 121
// FetchScrapImportData lấy dữ liệu nhập báo phế (121) theo cách MES
func (c *Connection) FetchScrapImportData(transID string, logger *zap.Logger) (*model.ImportData, error) {
	// Query header and basic detail info
	query := fmt.Sprintf(`
	SELECT 	
		ft.TRANS_ID, 
		ft.PRODUCT_ID, 
		mp.CUSTOMER_ID,
		ft.QTY_SHEET, 
		ft.TRANS_CODE,
		ft.USER_ID, 
		ft.VALUE_1,
		fcc.WH_ID,
		ft.TRANS_DATE
	FROM %s.FGW_TRANSACTION ft 
	LEFT JOIN %s.FGW_TRANSACTION_DETAIL ftd ON ft.TRANS_ID = ftd.TRANS_ID
	LEFT JOIN %s.FGW_CURRENT_CARTON fcc ON ftd.TEM_ID_CARTON = fcc.TEM_ID_CARTON 
	LEFT JOIN %s.M_PRODUCT mp ON mp.PRODUCT_ID = ft.PRODUCT_ID 
	WHERE ft.TRANS_CODE = '%s'
	AND ft.TRANS_ID = :1
	AND ROWNUM = 1`, c.SchemaMESWMS, c.SchemaMESWMS, c.SchemaMESWMS, c.SchemaMESData, model.TransCodeScrapImport)

	var data struct {
		TransID    string         `db:"TRANS_ID"`
		ProductID  string         `db:"PRODUCT_ID"`
		CustomerID string         `db:"CUSTOMER_ID"`
		QtySheet   float64        `db:"QTY_SHEET"`
		TransCode  string         `db:"TRANS_CODE"`
		UserID     string         `db:"USER_ID"`
		Value1     sql.NullString `db:"VALUE_1"`
		WHID       sql.NullString `db:"WH_ID"`
		TransDate  string         `db:"TRANS_DATE"`
	}

	err := c.DB.QueryRow(query, transID).Scan(
		&data.TransID,
		&data.ProductID,
		&data.CustomerID,
		&data.QtySheet,
		&data.TransCode,
		&data.UserID,
		&data.Value1,
		&data.WHID,
		&data.TransDate,
	)

	if err != nil {
		logger.Error("Không thể lấy dữ liệu nhập báo phế 121",
			zap.String("trans_id", transID),
			zap.Error(err))
		return nil, err
	}

	result := &model.ImportData{
		DivisionID:    "MK",
		VoucherTypeID: "NT", // Nhập Hư/Phế (Cần xác nhận lại, tạm để NH)
		VoucherNo:     transID,
		VoucherDate:   formatToRFC3339(data.TransDate),
		ObjectID:      data.CustomerID,
		EmployeeID:    data.UserID,
		WarehouseID:   data.WHID.String,
		Details:       make([]model.ImportNormalDetail, 0),
	}

	var priceItems []*model.PriceInfo
	if data.Value1.Valid {
		invoiceID := data.Value1.String

		queryPrice := fmt.Sprintf(`
		SELECT 	
			COALESCE(
			CASE 
				WHEN ssm.PRICE_UNIT = '1' THEN (ssm.QTY_PCS/ssm.QTY_SHEET)*ssm.PRICE
				WHEN ssm.PRICE_UNIT = '2' THEN ssm.PRICE
				WHEN ssm.PRICE_UNIT = '3' THEN (ssm.QTY_M2/ssm.QTY_SHEET)*ssm.PRICE
				ELSE 0
			END, 0) AS PRICE,
			ssm.CURRENCY,
			ssm.EXCHANGE_RATE
		FROM %s.S_OE_EXPORT_REQUIRE_PRODUCT soerp 
		LEFT JOIN %s.SLM_SO_DETAIL ssd ON soerp.SALE_ORDER_ID = ssd.SO_NO
		LEFT JOIN %s.SLM_SO_MANAGE ssm ON ssd.SO_NO = ssm.SO_NO 
		WHERE soerp.INVOICE_ID = :1`, c.SchemaMESData, c.SchemaMESData, c.SchemaMESData)

		var price float64
		var currency string
		var exchangeRate float64

		err = c.DB.QueryRow(queryPrice, invoiceID).Scan(&price, &currency, &exchangeRate)
		if err != nil && err != sql.ErrNoRows {
			logger.Warn("Không thể lấy giá nhập báo phế", zap.String("invoice_id", invoiceID), zap.Error(err))
		} else if err == nil {
			priceItems = append(priceItems, &model.PriceInfo{
				UnitPrice:    price,
				CurrencyID:   currency,
				ExchangeRate: exchangeRate,
			})
		}
	}

	// Chuẩn hóa tiền tệ
	finalCurrency := model.NormalizeCurrencies(priceItems)
	result.CurrencyID = finalCurrency

	// Lấy giá sau chuẩn hóa
	var finalPrice float64 = 0
	if len(priceItems) > 0 {
		finalPrice = priceItems[0].UnitPrice
	}

	detail := model.ImportNormalDetail{
		InventoryID:    data.ProductID,
		UnitID:         "SHEET",
		Quantity:       data.QtySheet,
		UnitPrice:      finalPrice,
		OriginalAmount: data.QtySheet * finalPrice,
	}
	result.Details = append(result.Details, detail)

	logger.Info("Đã lấy dữ liệu nhập báo phế 121",
		zap.String("trans_id", data.TransID),
		zap.String("product_id", data.ProductID))

	return result, nil
}

// CODE 111
// FetchImportReturnedRepairData lấy dữ liệu nhập hàng trả về đã sửa (111) theo cách MES
func (c *Connection) FetchImportReturnedRepairData(transID string, logger *zap.Logger) (*model.ImportData, error) {
	// Query header and basic detail info
	query := fmt.Sprintf(`
	SELECT 	
		ft.TRANS_ID, 
		ft.PRODUCT_ID, 
		mp.CUSTOMER_ID,
		ft.QTY_SHEET, 
		ft.TRANS_CODE,
		ft.USER_ID, 
		ft.VALUE_1,
		fcc.WH_ID,
		ft.TRANS_DATE
	FROM %s.FGW_TRANSACTION ft 
	LEFT JOIN %s.FGW_TRANSACTION_DETAIL ftd ON ft.TRANS_ID = ftd.TRANS_ID
	LEFT JOIN %s.FGW_CURRENT_CARTON fcc ON ftd.TEM_ID_CARTON = fcc.TEM_ID_CARTON 
	LEFT JOIN %s.M_PRODUCT mp ON mp.PRODUCT_ID = ft.PRODUCT_ID 
	WHERE ft.TRANS_CODE = '%s'
	AND ft.TRANS_ID = :1
	AND ROWNUM = 1`, c.SchemaMESWMS, c.SchemaMESWMS, c.SchemaMESWMS, c.SchemaMESData, model.TransCodeImportReturnedRepair)

	var data struct {
		TransID    string         `db:"TRANS_ID"`
		ProductID  string         `db:"PRODUCT_ID"`
		CustomerID sql.NullString `db:"CUSTOMER_ID"`
		QtySheet   float64        `db:"QTY_SHEET"`
		TransCode  string         `db:"TRANS_CODE"`
		UserID     string         `db:"USER_ID"`
		Value1     sql.NullString `db:"VALUE_1"`
		WHID       sql.NullString `db:"WH_ID"`
		TransDate  string         `db:"TRANS_DATE"`
	}

	err := c.DB.QueryRow(query, transID).Scan(
		&data.TransID,
		&data.ProductID,
		&data.CustomerID,
		&data.QtySheet,
		&data.TransCode,
		&data.UserID,
		&data.Value1,
		&data.WHID,
		&data.TransDate,
	)

	if err != nil {
		logger.Error("Không thể lấy dữ liệu nhập hàng trả về đã sửa 111",
			zap.String("trans_id", transID),
			zap.Error(err))
		return nil, err
	}

	result := &model.ImportData{
		DivisionID:    "MK",
		VoucherTypeID: "NT", // Nhập Trả Sửa vào kho
		VoucherNo:     transID,
		VoucherDate:   formatToRFC3339(data.TransDate),
		ObjectID:      data.CustomerID.String,
		EmployeeID:    data.UserID,
		WarehouseID:   data.WHID.String,
		Details:       make([]model.ImportNormalDetail, 0),
	}

	var priceItems []*model.PriceInfo
	if data.Value1.Valid {
		invoiceID := data.Value1.String

		queryPrice := fmt.Sprintf(`
		SELECT 	
			COALESCE(
			CASE 
				WHEN ssm.PRICE_UNIT = '1' THEN (ssm.QTY_PCS/ssm.QTY_SHEET)*ssm.PRICE
				WHEN ssm.PRICE_UNIT = '2' THEN ssm.PRICE
				WHEN ssm.PRICE_UNIT = '3' THEN (ssm.QTY_M2/ssm.QTY_SHEET)*ssm.PRICE
				ELSE 0
			END, 0) AS PRICE,
			ssm.CURRENCY,
			ssm.EXCHANGE_RATE
		FROM %s.S_OE_EXPORT_REQUIRE_PRODUCT soerp 
		LEFT JOIN %s.SLM_SO_DETAIL ssd ON soerp.SALE_ORDER_ID = ssd.SO_NO
		LEFT JOIN %s.SLM_SO_MANAGE ssm ON ssd.SO_NO = ssm.SO_NO 
		WHERE soerp.INVOICE_ID = :1`, c.SchemaMESData, c.SchemaMESData, c.SchemaMESData)

		var price float64
		var currency string
		var exchangeRate float64

		err = c.DB.QueryRow(queryPrice, invoiceID).Scan(&price, &currency, &exchangeRate)
		if err != nil && err != sql.ErrNoRows {
			logger.Warn("Không thể lấy giá nhập trả về đã sửa", zap.String("invoice_id", invoiceID), zap.Error(err))
		} else if err == nil {
			priceItems = append(priceItems, &model.PriceInfo{
				UnitPrice:    price,
				CurrencyID:   currency,
				ExchangeRate: exchangeRate,
			})
		}
	}

	// Chuẩn hóa tiền tệ
	finalCurrency := model.NormalizeCurrencies(priceItems)
	result.CurrencyID = finalCurrency

	// Lấy giá sau chuẩn hóa
	var finalPrice float64 = 0
	if len(priceItems) > 0 {
		finalPrice = priceItems[0].UnitPrice
	}

	detail := model.ImportNormalDetail{
		InventoryID:    data.ProductID,
		UnitID:         "SHEET",
		Quantity:       data.QtySheet,
		UnitPrice:      finalPrice,
		OriginalAmount: data.QtySheet * finalPrice,
	}
	result.Details = append(result.Details, detail)

	logger.Info("Đã lấy dữ liệu nhập về đã sửa 111",
		zap.String("trans_id", data.TransID),
		zap.String("product_id", data.ProductID))

	return result, nil
}

// CODE 122
// FetchScrapExportData lấy dữ liệu xuất hàng trả về báo phế (122) theo cách MES
// Hàng trả về từ khách hàng k có thông tin lot nên k có mã lot
func (c *Connection) FetchScrapExportData(transID string, logger *zap.Logger) (*model.ExportData, error) {
	// Query header and basic detail info
	query := fmt.Sprintf(`
	SELECT 	
		ft.TRANS_ID, 
		ft.PRODUCT_ID, 
		mp.CUSTOMER_ID,
		ft.QTY_SHEET, 
		ft.TRANS_CODE,
		ft.USER_ID, 
		ft.VALUE_1,
		fcc.WH_ID,
		ft.TRANS_DATE
	FROM %s.FGW_TRANSACTION ft 
	LEFT JOIN %s.FGW_TRANSACTION_DETAIL ftd ON ft.TRANS_ID = ftd.TRANS_ID
	LEFT JOIN %s.FGW_CURRENT_CARTON fcc ON ftd.TEM_ID_CARTON = fcc.TEM_ID_CARTON 
	LEFT JOIN %s.M_PRODUCT mp ON mp.PRODUCT_ID = ft.PRODUCT_ID 
	WHERE ft.TRANS_CODE = '%s'
	AND ft.TRANS_ID = :1
	AND ROWNUM = 1`, c.SchemaMESWMS, c.SchemaMESWMS, c.SchemaMESWMS, c.SchemaMESData, model.TransCodeScrapExport)

	var data struct {
		TransID    string         `db:"TRANS_ID"`
		ProductID  string         `db:"PRODUCT_ID"`
		CustomerID string         `db:"CUSTOMER_ID"`
		QtySheet   float64        `db:"QTY_SHEET"`
		TransCode  string         `db:"TRANS_CODE"`
		UserID     string         `db:"USER_ID"`
		Value1     sql.NullString `db:"VALUE_1"`
		WHID       sql.NullString `db:"WH_ID"`
		TransDate  string         `db:"TRANS_DATE"`
	}

	err := c.DB.QueryRow(query, transID).Scan(
		&data.TransID,
		&data.ProductID,
		&data.CustomerID,
		&data.QtySheet,
		&data.TransCode,
		&data.UserID,
		&data.Value1,
		&data.WHID,
		&data.TransDate,
	)

	if err != nil {
		logger.Error("Không thể lấy dữ liệu xuất báo phế 122",
			zap.String("trans_id", transID),
			zap.Error(err))
		return nil, err
	}

	result := &model.ExportData{
		DivisionID:    "MK",
		VoucherTypeID: "XH", // Xuất Hủy/Phế
		VoucherNo:     transID,
		VoucherDate:   formatToRFC3339(data.TransDate),
		ObjectID:      data.CustomerID,
		EmployeeID:    data.UserID,
		WarehouseID:   data.WHID.String,
		Details:       make([]model.ExportNormalDetail, 0),
	}

	var priceItems []*model.PriceInfo
	if data.Value1.Valid {
		invoiceID := data.Value1.String

		queryPrice := fmt.Sprintf(`
		SELECT 	
			COALESCE(
			CASE 
				WHEN ssm.PRICE_UNIT = '1' THEN (ssm.QTY_PCS/ssm.QTY_SHEET)*ssm.PRICE
				WHEN ssm.PRICE_UNIT = '2' THEN ssm.PRICE
				WHEN ssm.PRICE_UNIT = '3' THEN (ssm.QTY_M2/ssm.QTY_SHEET)*ssm.PRICE
				ELSE 0
			END, 0) AS PRICE,
			ssm.CURRENCY,
			ssm.EXCHANGE_RATE
		FROM %s.S_OE_EXPORT_REQUIRE_PRODUCT soerp 
		LEFT JOIN %s.SLM_SO_DETAIL ssd ON soerp.SALE_ORDER_ID = ssd.SO_NO
		LEFT JOIN %s.SLM_SO_MANAGE ssm ON ssd.SO_NO = ssm.SO_NO 
		WHERE soerp.INVOICE_ID = :1`, c.SchemaMESData, c.SchemaMESData, c.SchemaMESData)

		var price float64
		var currency string
		var exchangeRate float64

		err = c.DB.QueryRow(queryPrice, invoiceID).Scan(&price, &currency, &exchangeRate)
		if err != nil && err != sql.ErrNoRows {
			logger.Warn("Không thể lấy giá xuất báo phế", zap.String("invoice_id", invoiceID), zap.Error(err))
		} else if err == nil {
			priceItems = append(priceItems, &model.PriceInfo{
				UnitPrice:    price,
				CurrencyID:   currency,
				ExchangeRate: exchangeRate,
			})
		}
	}

	// Chuẩn hóa tiền tệ
	finalCurrency := model.NormalizeCurrencies(priceItems)
	result.CurrencyID = finalCurrency

	// Lấy giá sau chuẩn hóa
	var finalPrice float64 = 0
	if len(priceItems) > 0 {
		finalPrice = priceItems[0].UnitPrice
	}

	detail := model.ExportNormalDetail{
		InventoryID:    data.ProductID,
		UnitID:         "SHEET",
		Quantity:       data.QtySheet,
		UnitPrice:      finalPrice,
		OriginalAmount: data.QtySheet * finalPrice,
	}
	result.Details = append(result.Details, detail)

	logger.Info("Đã lấy dữ liệu xuất báo phế 122",
		zap.String("trans_id", data.TransID),
		zap.String("product_id", data.ProductID))

	return result, nil
}

// CODE 112
// FetchFixedExportData lấy dữ liệu xuất hàng trả về đã sửa (112) theo cách MES
// Tham khảo từ C# ListItemFixedExport - ImExportHandle.cs
func (c *Connection) FetchFixedExportData(transID string, logger *zap.Logger) (*model.ExportData, error) {
	// Query header and basic detail info
	// Dựa theo C#: Lấy dữ liệu từ FGW_TRANSACTION với TRANS_CODE = '112'
	// RELATE_ID chứa InvoiceID để liên kết lấy giá
	query := fmt.Sprintf(`
	SELECT 	
		ft.TRANS_ID, 
		ft.PRODUCT_ID, 
		mp.CUSTOMER_ID,
		ft.QTY_SHEET, 
		ft.TRANS_CODE,
		ft.USER_ID, 
		ft.RELATE_ID,
		fcc.WH_ID,
		ft.TRANS_DATE,
		ft.NOTE
	FROM %s.FGW_TRANSACTION ft 
	LEFT JOIN %s.FGW_TRANSACTION_DETAIL ftd ON ft.TRANS_ID = ftd.TRANS_ID
	LEFT JOIN %s.FGW_CURRENT_CARTON fcc ON ftd.TEM_ID_CARTON = fcc.TEM_ID_CARTON 
	LEFT JOIN %s.M_PRODUCT mp ON mp.PRODUCT_ID = ft.PRODUCT_ID 
	WHERE ft.TRANS_CODE = '%s'
	AND ft.TRANS_ID = :1
	AND FT.TRANS_STATUS = '2'
	AND ROWNUM = 1`, c.SchemaMESWMS, c.SchemaMESWMS, c.SchemaMESWMS, c.SchemaMESData, model.TransCodeFixedExport)

	var data struct {
		TransID    string         `db:"TRANS_ID"`
		ProductID  string         `db:"PRODUCT_ID"`
		CustomerID string         `db:"CUSTOMER_ID"`
		QtySheet   float64        `db:"QTY_SHEET"`
		TransCode  string         `db:"TRANS_CODE"`
		UserID     string         `db:"USER_ID"`
		RelateID   sql.NullString `db:"RELATE_ID"` // InvoiceID
		WHID       sql.NullString `db:"WH_ID"`
		TransDate  string         `db:"TRANS_DATE"`
		Note       sql.NullString `db:"NOTE"`
	}

	err := c.DB.QueryRow(query, transID).Scan(
		&data.TransID,
		&data.ProductID,
		&data.CustomerID,
		&data.QtySheet,
		&data.TransCode,
		&data.UserID,
		&data.RelateID,
		&data.WHID,
		&data.TransDate,
		&data.Note,
	)

	if err != nil {
		logger.Error("Không thể lấy dữ liệu xuất hàng trả về đã sửa 112",
			zap.String("trans_id", transID),
			zap.Error(err))
		return nil, err
	}

	// Initialize result - VoucherTypeID = "XA" (Xuất Hàng)
	result := &model.ExportData{
		DivisionID:    "MK",
		VoucherTypeID: "XA", // Xuất hàng trả về đã sửa
		VoucherNo:     transID,
		VoucherDate:   formatToRFC3339(data.TransDate),
		ObjectID:      data.CustomerID,
		EmployeeID:    data.UserID,
		WarehouseID:   data.WHID.String,
		Details:       make([]model.ExportNormalDetail, 0),
	}

	var priceItems []*model.PriceInfo
	if data.RelateID.Valid {
		result.ObjectID = data.RelateID.String

		// Lấy giá từ Invoice gốc
		queryPrice := fmt.Sprintf(`
		SELECT 	
			COALESCE(
			CASE 
				WHEN ssm.PRICE_UNIT = '1' THEN (ssm.QTY_PCS/ssm.QTY_SHEET)*ssm.PRICE
				WHEN ssm.PRICE_UNIT = '2' THEN ssm.PRICE
				WHEN ssm.PRICE_UNIT = '3' THEN (ssm.QTY_M2/ssm.QTY_SHEET)*ssm.PRICE
				ELSE 0
			END, 0) AS PRICE,
			ssm.CURRENCY,
			ssm.EXCHANGE_RATE
		FROM %s.S_OE_EXPORT_REQUIRE_PRODUCT soerp 
		LEFT JOIN %s.SLM_SO_DETAIL ssd ON soerp.SALE_ORDER_ID = ssd.SO_NO
		LEFT JOIN %s.SLM_SO_MANAGE ssm ON ssd.SO_NO = ssm.SO_NO 
		WHERE soerp.INVOICE_ID = :1`, c.SchemaMESData, c.SchemaMESData, c.SchemaMESData)

		var price float64
		var currency string
		var exchangeRate float64

		err = c.DB.QueryRow(queryPrice, data.RelateID.String).Scan(&price, &currency, &exchangeRate)
		if err != nil && err != sql.ErrNoRows {
			logger.Warn("Không thể lấy giá xuất hàng trả về đã sửa", zap.String("invoice_id", data.RelateID.String), zap.Error(err))
		} else if err == nil {
			priceItems = append(priceItems, &model.PriceInfo{
				UnitPrice:    price,
				CurrencyID:   currency,
				ExchangeRate: exchangeRate,
			})
		}
	}

	// Chuẩn hóa tiền tệ
	finalCurrency := model.NormalizeCurrencies(priceItems)
	result.CurrencyID = finalCurrency

	// Lấy giá sau chuẩn hóa
	var finalPrice float64 = 0
	if len(priceItems) > 0 {
		finalPrice = priceItems[0].UnitPrice
	}

	detail := model.ExportNormalDetail{
		InventoryID:    data.ProductID,
		SourceNo:       "", // Không yêu cầu LotID cụ thể
		UnitID:         "SHEET",
		Quantity:       data.QtySheet,
		UnitPrice:      finalPrice,
		OriginalAmount: data.QtySheet * finalPrice,
	}
	result.Details = append(result.Details, detail)

	logger.Info("Đã lấy dữ liệu xuất hàng trả về đã sửa 112",
		zap.String("trans_id", data.TransID),
		zap.String("product_id", data.ProductID),
		zap.Float64("qty_sheet", data.QtySheet),
		zap.Float64("price", finalPrice))

	return result, nil
}

// CODE 302
// FetchInternalSplitExportData lấy dữ liệu xuất hàng nội bộ tách lẻ (302) theo cách MES
// Tham khảo từ C# - PeriodicImportExportHandle.cs
func (c *Connection) FetchInternalSplitExportData(transID string, logger *zap.Logger) (*model.ExportData, error) {
	// Query header and basic detail info
	// Dựa theo C#: TRANS_CODE = '302' - xuất hàng nội bộ tách lẻ
	// Tương tự xuất thường nhưng dành cho tách lẻ nội bộ
	query := fmt.Sprintf(`
	SELECT 	
		ft.TRANS_ID, 
		ft.PRODUCT_ID, 
		mp.CUSTOMER_ID,
		ft.QTY_SHEET, 
		ft.TRANS_CODE,
		ft.USER_ID, 
		ft.RELATE_ID,
		fcc.WH_ID,
		ft.TRANS_DATE,
		ft.NOTE,
		ptdc.LOT_ID
	FROM %s.FGW_TRANSACTION ft 
	LEFT JOIN %s.FGW_TRANSACTION_DETAIL ftd ON ft.TRANS_ID = ftd.TRANS_ID
	LEFT JOIN %s.FGW_CURRENT_CARTON fcc ON ftd.TEM_ID_CARTON = fcc.TEM_ID_CARTON
	LEFT JOIN %s.PK_TEM_DETAIL_CARTON ptdc ON ptdc.TEM_ID_CARTON = ftd.TEM_ID_CARTON
	LEFT JOIN %s.M_PRODUCT mp ON mp.PRODUCT_ID = ft.PRODUCT_ID 
	WHERE ft.TRANS_CODE = '%s'
	AND ft.TRANS_ID = :1
	AND ft.TRANS_STATUS = '2'`, c.SchemaMESWMS, c.SchemaMESWMS, c.SchemaMESWMS, c.SchemaMESWMS, c.SchemaMESData, model.TransCodeExportNormal)

	rows, err := c.DB.Query(query, transID)
	if err != nil {
		logger.Error("Không thể lấy dữ liệu xuất nội bộ tách lẻ 302",
			zap.String("trans_id", transID),
			zap.Error(err))
		return nil, err
	}
	defer rows.Close()

	type RowData struct {
		TransID    string         `db:"TRANS_ID"`
		ProductID  string         `db:"PRODUCT_ID"`
		CustomerID string         `db:"CUSTOMER_ID"`
		QtySheet   float64        `db:"QTY_SHEET"`
		TransCode  string         `db:"TRANS_CODE"`
		UserID     string         `db:"USER_ID"`
		RelateID   sql.NullString `db:"RELATE_ID"` // Reference/Invoice ID
		WHID       sql.NullString `db:"WH_ID"`
		TransDate  string         `db:"TRANS_DATE"`
		Note       sql.NullString `db:"NOTE"`
		LotID      sql.NullString `db:"LOT_ID"`
	}

	var rowDataList []RowData
	for rows.Next() {
		var r RowData
		err := rows.Scan(
			&r.TransID,
			&r.ProductID,
			&r.CustomerID,
			&r.QtySheet,
			&r.TransCode,
			&r.UserID,
			&r.RelateID,
			&r.WHID,
			&r.TransDate,
			&r.Note,
			&r.LotID,
		)
		if err != nil {
			logger.Error("Lỗi scan dòng dữ liệu xuất nội bộ tách lẻ 302", zap.Error(err))
			return nil, err
		}
		rowDataList = append(rowDataList, r)
	}

	if len(rowDataList) == 0 {
		return nil, fmt.Errorf("không tìm thấy dữ liệu cho transID: %s", transID)
	}

	// Initialize result with header info from the first row
	firstRow := rowDataList[0]
	result := &model.ExportData{
		DivisionID:    "MK",
		VoucherTypeID: "XA", // Xuất Nội bộ tách lẻ
		VoucherNo:     transID,
		VoucherDate:   formatToRFC3339(firstRow.TransDate),
		ObjectID:      firstRow.CustomerID,
		EmployeeID:    firstRow.UserID,
		WarehouseID:   firstRow.WHID.String,
		Details:       make([]model.ExportNormalDetail, 0),
	}

	// Get Price - nếu có RelateID thì lấy giá từ Invoice
	var priceItems []*model.PriceInfo
	if firstRow.RelateID.Valid {
		invoiceID := firstRow.RelateID.String

		queryPrice := fmt.Sprintf(`
		SELECT 	
			COALESCE(
			CASE 
				WHEN ssm.PRICE_UNIT = '1' THEN (ssm.QTY_PCS/ssm.QTY_SHEET)*ssm.PRICE
				WHEN ssm.PRICE_UNIT = '2' THEN ssm.PRICE
				WHEN ssm.PRICE_UNIT = '3' THEN (ssm.QTY_M2/ssm.QTY_SHEET)*ssm.PRICE
				ELSE 0
			END, 0) AS PRICE,
			ssm.CURRENCY,
			ssm.EXCHANGE_RATE
		FROM %s.S_OE_EXPORT_REQUIRE_PRODUCT soerp 
		LEFT JOIN %s.SLM_SO_DETAIL ssd ON soerp.SALE_ORDER_ID = ssd.SO_NO
		LEFT JOIN %s.SLM_SO_MANAGE ssm ON ssd.SO_NO = ssm.SO_NO 
		WHERE soerp.INVOICE_ID = :1`, c.SchemaMESData, c.SchemaMESData, c.SchemaMESData)

		var price float64
		var currency string
		var exchangeRate float64

		err = c.DB.QueryRow(queryPrice, invoiceID).Scan(&price, &currency, &exchangeRate)
		if err != nil && err != sql.ErrNoRows {
			logger.Warn("Không thể lấy giá xuất nội bộ tách lẻ", zap.String("invoice_id", invoiceID), zap.Error(err))
		} else if err == nil {
			priceItems = append(priceItems, &model.PriceInfo{
				UnitPrice:    price,
				CurrencyID:   currency,
				ExchangeRate: exchangeRate,
			})
		}
	}

	// Chuẩn hóa tiền tệ
	finalCurrency := model.NormalizeCurrencies(priceItems)
	result.CurrencyID = finalCurrency

	// Lấy giá sau chuẩn hóa
	var finalPrice float64 = 0
	if len(priceItems) > 0 {
		finalPrice = priceItems[0].UnitPrice
	}

	// Build Details with Aggregation by LotID (tương tự FetchExportNormalData)
	detailsMap := make(map[string]int) // Key: LotID, Value: index in result.Details

	for _, r := range rowDataList {
		lotID := r.LotID.String
		if idx, exists := detailsMap[lotID]; exists {
			// Update existing detail - aggregate quantity
			result.Details[idx].Quantity += r.QtySheet
			result.Details[idx].OriginalAmount += r.QtySheet * finalPrice
		} else {
			// Create new detail
			detail := model.ExportNormalDetail{
				InventoryID:    r.ProductID,
				SourceNo:       lotID,
				UnitID:         "SHEET",
				Quantity:       r.QtySheet,
				UnitPrice:      finalPrice,
				OriginalAmount: r.QtySheet * finalPrice,
			}
			result.Details = append(result.Details, detail)
			detailsMap[lotID] = len(result.Details) - 1
		}
	}

	logger.Info("Đã lấy dữ liệu xuất nội bộ tách lẻ 302",
		zap.String("trans_id", transID),
		zap.Int("details_count", len(result.Details)))

	return result, nil
}
