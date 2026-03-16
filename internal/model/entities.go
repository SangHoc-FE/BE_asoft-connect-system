package model

import "time"

// Transaction Codes
const (
	TransCodeImportNormal              = "001"
	TransCodeExportNormal              = "002"
	TransCodeReturnImport              = "101"
	TransCodeImportReturnedRepair      = "111"
	TransCodeFixedExport               = "112" // Xuất hàng trả về đã sửa
	TransCodeInternalExport            = "102"
	TransCodeScrapImport               = "121"
	TransCodeScrapExport               = "122"
	TransCodeExpiredExport             = "222"
	TransCodeInternalSplitExport       = "302" // Xuất hàng nội bộ tách lẻ
	TransCodeImportInventoryAdditional = "031"
	TransCodeExportInventoryAdditional = "032"
	TransCodePWExportReturn            = "022"
	TransCodeKoubaiImport              = "001"
	TransCodeKoubaiExport              = "002"
)

// Transaction Status
const (
	StatusPending    = "PENDING"
	StatusProcessing = "PROCESSING"
	StatusCompleted  = "COMPLETED"
	StatusFailed     = "FAILED"
)

// TransactionLog represents a record from MES_WMS.TRANSACTION_LOG
type TransactionLog struct {
	ID            int64      `db:"ID"`
	TransactionID string     `db:"TRANSACTION_ID"`
	TransCode     string     `db:"TRANS_CODE"`
	Action        string     `db:"ACTION"`
	System        string     `db:"SYSTEM"` // WMS, FE, KOUBAI
	Content       *string    `db:"CONTENT"` // Có thể NULL
	Status        string     `db:"STATUS"`
	CreatedAt     time.Time  `db:"CREATED_AT"`
	ProcessedAt   *time.Time `db:"PROCESSED_AT"` // Có thể NULL
	ErrorMessage  *string    `db:"ERROR_MESSAGE"`
}
