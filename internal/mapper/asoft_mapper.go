package mapper

import (
	"time"

	"asoft-connect-system/internal/model"
)

// MapImportToASoft chuyển đổi dữ liệu Domain Import sang payload ASoft Import API
func MapImportToASoft(data *model.ImportData) *model.ASoftImportWarehouse {
	if data == nil {
		return nil
	}

	// Parse VoucherDate để lấy Month và Year
	t, _ := time.Parse(time.RFC3339, data.VoucherDate)

	payload := &model.ASoftImportWarehouse{
		DivisionID:      data.DivisionID,
		VoucherTypeID:   data.VoucherTypeID,
		VoucherNo:       data.VoucherNo,
		VoucherDate:     data.VoucherDate,
		ObjectID:        data.ObjectID,
		EmployeeID:      data.EmployeeID,
		WareHouseID:     data.WarehouseID,
		CurrencyID:      data.CurrencyID,
		InventoryTypeID: "%",
		TranMonth:       int(t.Month()),
		TranYear:        t.Year(),
		PONo:            data.PONo,
		InvoiceNo:       data.InvoiceNo,
		FOC:             data.FOC,
		Serial:          data.Serial,
		PaymentTermID:   data.PaymentTermID,
		DepartmentID:    data.DepartmentID,
		Details:         []model.ASoftImportWarehouseDetail{},
	}

	for _, d := range data.Details {
		payload.Details = append(payload.Details, model.ASoftImportWarehouseDetail{
			Orders:         len(payload.Details) + 1,
			InventoryID:    d.InventoryID,
			InventoryName:  d.InventoryName,
			UnitID:         d.UnitID,
			Quantity:       d.Quantity,
			UnitPrice:      d.UnitPrice,
			OriginalAmount: d.OriginalAmount,
			//SourceNo:       d.LotID,
			//Notes: d.Description,
		})
	}

	return payload
}

// MapExportToASoft chuyển đổi dữ liệu Domain Export sang payload ASoft Export API
func MapExportToASoft(data *model.ExportData) *model.ASoftExportWarehouse {
	if data == nil {
		return nil
	}

	// Parse VoucherDate để lấy Month và Year
	t, _ := time.Parse(time.RFC3339, data.VoucherDate)

	payload := &model.ASoftExportWarehouse{
		DivisionID:      data.DivisionID,
		VoucherTypeID:   data.VoucherTypeID,
		VoucherNo:       data.VoucherNo,
		VoucherDate:     data.VoucherDate,
		ObjectID:        data.ObjectID,
		EmployeeID:      data.EmployeeID,
		WareHouseID:     data.WarehouseID,
		CurrencyID:      data.CurrencyID,
		InventoryTypeID: "%",
		TranMonth:       int(t.Month()),
		TranYear:        t.Year(),
		Details:         []model.ASoftExportWarehouseDetail{},
	}

	for _, d := range data.Details {
		payload.Details = append(payload.Details, model.ASoftExportWarehouseDetail{
			Orders:         len(payload.Details) + 1,
			InventoryID:    d.InventoryID,
			UnitID:         d.UnitID,
			Quantity:       d.Quantity,
			UnitPrice:      d.UnitPrice,
			OriginalAmount: d.OriginalAmount,
			SourceNo:       d.SourceNo,
			//Notes:          "",
		})
	}

	return payload
}

// MapExportToRelocation chuyển đổi dữ liệu Domain Export sang payload ASoft Relocation API (Chuyển kho)
func MapExportToRelocation(data *model.ExportData, sourceWarehouseID string) *model.ASoftRelocationWarehouse {
	if data == nil {
		return nil
	}

	payload := &model.ASoftRelocationWarehouse{
		DivisionID:      "MK",
		VoucherTypeID:   data.VoucherTypeID,
		VoucherNo:       data.VoucherNo,
		VoucherDate:     data.VoucherDate,
		EmployeeID:      data.EmployeeID,
		WareHouseID2:    sourceWarehouseID, // Kho xuất (Source) - Lấy từ config
		WareHouseID:     data.WarehouseID,  // Kho nhập (Dest) - Lấy từ dữ liệu Koubai
		InventoryTypeID: "%",
		Details:         []model.ASoftRelocationDetail{},
	}

	for _, d := range data.Details {
		payload.Details = append(payload.Details, model.ASoftRelocationDetail{
			InventoryID:    d.InventoryID,
			UnitID:         d.UnitID,
			Quantity:       d.Quantity,
			UnitPrice:      d.UnitPrice,
			OriginalAmount: d.OriginalAmount,
			SourceNo:       d.SourceNo,
			ReVoucherNo:    "",          // User yêu cầu để rỗng nếu chưa có
			LimitDate:      d.LimitDate, // Lấy từ dữ liệu Koubai
		})
	}

	return payload
}
