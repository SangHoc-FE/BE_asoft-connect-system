package database

import (
	"asoft-connect-system/internal/model"
	"context"
	"fmt"

	"go.uber.org/zap"
)

// FetchFEExportNormalData lấy dữ liệu xuất kho thường (002) theo cách FE (thực tế FE coi là nhập kho vào kho của họ)
func (c *Connection) FetchFEExportNormalData(
	ctx context.Context,
	transID string,
	logger *zap.Logger,
) (*model.ImportData, error) {

	// Using TransCodeExportNormal ("002") as this is the Export Normal function
	query := fmt.Sprintf(`
		SELECT 
			ft.TRANS_ID,
			ft.TRANS_DATE,
			ftd.USAGE_OBJECT,
			ft.USER_EXECUTE,
			ft.WH_ID,
			ftd.ITEM_ID,
			ftd.QUANTITY,
			fml.ITEM_UNIT 
		FROM %s.FE_TRANS ft
		LEFT JOIN %s.FE_TRANS_DETAIL ftd 
			ON ft.TRANS_ID = ftd.TRANS_ID
		LEFT JOIN %s.FE_MATERIAL_LIST fml ON ftd.ITEM_ID = fml.ITEM_ID
		WHERE ft.TRANS_ID = :1
		  AND ft.TRANS_CODE = '%s'
	`, c.SchemaMESWMS, c.SchemaMESWMS, c.SchemaMESWMS, model.TransCodeExportNormal)

	rows, err := c.DB.QueryContext(ctx, query, transID)
	if err != nil {
		logger.Error("QueryContext error", zap.Error(err))
		return nil, err
	}
	defer rows.Close()

	var result []model.FEExportData

	for rows.Next() {
		var r model.FEExportData
		err := rows.Scan(
			&r.TransID,
			&r.TransDate,
			&r.UsageObject,
			&r.UserID,
			&r.WhID,
			&r.ItemID,
			&r.Quantity,
			&r.ItemUnit,
		)
		if err != nil {
			logger.Error("Scan error", zap.Error(err))
			return nil, err
		}
		result = append(result, r)
	}

	if err := rows.Err(); err != nil {
		logger.Error("Rows error", zap.Error(err))
		return nil, err
	}

	if len(result) == 0 {
		return nil, nil
	}

	// Transform []FEExportData to *model.ImportData
	firstItem := result[0]

	objectID := ""
	if firstItem.UsageObject != nil {
		objectID = *firstItem.UsageObject
	}

	importData := &model.ImportData{
		DivisionID:    "MK",
		VoucherTypeID: "XS", // Defaulting to NK (Nhap Kho) for FE "Export" (Import to Warehouse)
		VoucherNo:     firstItem.TransID,
		VoucherDate:   formatToRFC3339(firstItem.TransDate),
		ObjectID:      objectID,
		EmployeeID:    firstItem.UserID,
		WarehouseID:   firstItem.WhID,
		Details:       make([]model.ImportNormalDetail, 0, len(result)),
	}

	for _, item := range result {
		unit := ""
		if item.ItemUnit != nil {
			unit = *item.ItemUnit
		}

		detail := model.ImportNormalDetail{
			InventoryID:    item.ItemID,
			UnitID:         unit,
			Quantity:       float64(item.Quantity),
			UnitPrice:      0, // FE does not provide price, default to 0
			OriginalAmount: 0,
		}
		importData.Details = append(importData.Details, detail)
	}

	return importData, nil
}

// FetchFEImportNormalData lấy dữ liệu nhập kho thường (001) theo cách FE
func (c *Connection) FetchFEImportNormalData(
	ctx context.Context,
	transID string,
	logger *zap.Logger,
) (*model.ImportData, error) {

	// Using TransCodeImportNormal ("001")
	query := fmt.Sprintf(`
		SELECT 
			ft.TRANS_ID,
			ft.TRANS_DATE,
			ftd.USAGE_OBJECT,
			ft.USER_EXECUTE,
			ft.WH_ID,
			ftd.ITEM_ID,
			ftd.QUANTITY,
			fml.ITEM_UNIT 
		FROM %s.FE_TRANS ft
		LEFT JOIN %s.FE_TRANS_DETAIL ftd 
			ON ft.TRANS_ID = ftd.TRANS_ID
		LEFT JOIN %s.FE_MATERIAL_LIST fml ON ftd.ITEM_ID = fml.ITEM_ID
		WHERE ft.TRANS_ID = :1
		  AND ft.TRANS_CODE = '%s'
	`, c.SchemaMESWMS, c.SchemaMESWMS, c.SchemaMESWMS, model.TransCodeImportNormal)

	rows, err := c.DB.QueryContext(ctx, query, transID)
	if err != nil {
		logger.Error("QueryContext error", zap.Error(err))
		return nil, err
	}
	defer rows.Close()

	var result []model.FEImportData

	for rows.Next() {
		var r model.FEImportData
		err := rows.Scan(
			&r.TransID,
			&r.TransDate,
			&r.UsageObject,
			&r.UserID,
			&r.WhID,
			&r.ItemID,
			&r.Quantity,
			&r.ItemUnit,
		)
		if err != nil {
			logger.Error("Scan error", zap.Error(err))
			return nil, err
		}
		result = append(result, r)
	}

	if err := rows.Err(); err != nil {
		logger.Error("Rows error", zap.Error(err))
		return nil, err
	}

	if len(result) == 0 {
		return nil, nil
	}

	// Transform []FEImportData to *model.ImportData
	firstItem := result[0]

	objectID := ""
	if firstItem.UsageObject != nil {
		objectID = *firstItem.UsageObject
	}

	// FE Import acts as Import (NK)
	importData := &model.ImportData{
		DivisionID:    "MK",
		VoucherTypeID: "NK",
		VoucherNo:     firstItem.TransID,
		VoucherDate:   formatToRFC3339(firstItem.TransDate),
		ObjectID:      objectID,
		EmployeeID:    firstItem.UserID,
		WarehouseID:   firstItem.WhID,
		Details:       make([]model.ImportNormalDetail, 0, len(result)),
	}

	for _, item := range result {
		unit := ""
		if item.ItemUnit != nil {
			unit = *item.ItemUnit
		}

		detail := model.ImportNormalDetail{
			InventoryID:    item.ItemID,
			UnitID:         unit,
			Quantity:       float64(item.Quantity),
			UnitPrice:      0,
			OriginalAmount: 0,
		}
		importData.Details = append(importData.Details, detail)
	}

	return importData, nil
}
