package database

import (
	"asoft-connect-system/internal/model"
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
)

// FetchPendingMySQLTriggers lấy các trigger chưa được đồng bộ từ MySQL
func (c *DataContext) FetchPendingMySQLTriggers(batchSize int) ([]model.MySQLTrigger, error) {
	if c.MySQL == nil {
		return nil, fmt.Errorf("MySQL database connection is not initialized")
	}

	query := `
		SELECT 
			Id, Table_SQL, Table_Ora, Event, ` + "`Unique`" + `, Unique_Value, 
			Edit_Date, Create_Date, Loop_count, Status, Synchronize_DB, 
			Sync_Asoft_Response, Sync_Asoft_Status
		FROM triggers
		WHERE Event = 'insert' AND (Sync_Asoft_Status = '' OR Sync_Asoft_Status IS NULL)
		ORDER BY Create_Date ASC
		LIMIT ?
	`

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	rows, err := c.MySQL.QueryContext(ctx, query, batchSize)
	if err != nil {
		c.Logger.Error("Failed to query pending MySQL triggers", zap.Error(err))
		return nil, err
	}
	defer rows.Close()

	var triggers []model.MySQLTrigger
	for rows.Next() {
		var t model.MySQLTrigger
		err := rows.Scan(
			&t.ID,
			&t.TableSQL,
			&t.TableOra,
			&t.Event,
			&t.Unique,
			&t.UniqueValue,
			&t.EditDate,
			&t.CreateDate,
			&t.LoopCount,
			&t.Status,
			&t.SynchronizeDB,
			&t.SyncAsoftResponse,
			&t.SyncAsoftStatus,
		)
		if err != nil {
			c.Logger.Error("Failed to scan MySQL trigger row", zap.Error(err))
			continue
		}
		triggers = append(triggers, t)
	}

	return triggers, nil
}

// UpdateMySQLTriggerStatus cập nhật kết quả đồng bộ Asoft vào bảng triggers
func (c *DataContext) UpdateMySQLTriggerStatus(id int64, response, status string) error {
	if c.MySQL == nil {
		return fmt.Errorf("MySQL database connection is not initialized")
	}

	query := `
		UPDATE triggers 
		SET Sync_Asoft_Response = ?, Sync_Asoft_Status = ?, Edit_Date = NOW()
		WHERE Id = ?
	`

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := c.MySQL.ExecContext(ctx, query, response, status, id)
	if err != nil {
		c.Logger.Error("Failed to update MySQL trigger status",
			zap.Int64("id", id),
			zap.Error(err),
		)
		return err
	}

	return nil
}
