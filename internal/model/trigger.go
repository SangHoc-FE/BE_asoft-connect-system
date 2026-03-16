package model

import "time"

// MySQLTrigger đại diện cho một dòng trong bảng triggers của MySQL
type MySQLTrigger struct {
	ID                int64      `db:"Id"`
	TableSQL          string     `db:"Table_SQL"`
	TableOra          string     `db:"Table_Ora"`
	Event             string     `db:"Event"`
	Unique            string     `db:"Unique"`
	UniqueValue       string     `db:"Unique_Value"`
	EditDate          *time.Time `db:"Edit_Date"`
	CreateDate        *time.Time `db:"Create_Date"`
	LoopCount         string     `db:"Loop_count"`
	Status            string     `db:"Status"`
	SynchronizeDB     *string    `db:"Synchronize_DB"`
	SyncAsoftResponse *string    `db:"Sync_Asoft_Response"`
	SyncAsoftStatus   *string    `db:"Sync_Asoft_Status"`
}

// OracleUserLog đại diện cho một dòng trong bảng MAS999_USER_LOG của Oracle
type OracleUserLog struct {
	ID           int64      `db:"ID"`
	UserID       string     `db:"USER_ID"`
	Value1       *string    `db:"VALUE_1"`
	Action       string     `db:"ACTION"`
	Status       string     `db:"STATUS"`
	CreatedAt    *time.Time `db:"CREATED_AT"`
	ProcessedAt  *time.Time `db:"PROCESSED_AT"`
	ErrorMessage *string    `db:"ERROR_MESSAGE"`
	Content      *string    `db:"CONTENT"`
	System       *string    `db:"SYSTEM"`
}

const (
	EventInsert = "insert"
	StatusDone   = "DONE"
	// StatusFailed is already defined in entities.go
)
