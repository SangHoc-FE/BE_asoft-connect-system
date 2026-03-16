package database

import (
	"asoft-connect-system/internal/model"
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
)

// FetchPendingOracleUserLogs lấy các user log PENDING từ Oracle MAS999_USER_LOG
func (c *Connection) FetchPendingOracleUserLogs(batchSize int) ([]model.OracleUserLog, error) {
	if c.DB == nil {
		return nil, fmt.Errorf("Oracle database connection is not initialized")
	}

	// Query records where STATUS = 'PENDING'
	query := `
		SELECT *
		FROM (
			SELECT 
				ID, USER_ID, VALUE_1, ACTION, STATUS, 
				CREATED_AT, PROCESSED_AT, ERROR_MESSAGE, CONTENT, SYSTEM
			FROM MKHC.MAS999_USER_LOG
			WHERE STATUS = 'PENDING'
			ORDER BY CREATED_AT ASC
		)
	WHERE ROWNUM <= :1
	`

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	rows, err := c.DB.QueryContext(ctx, query, batchSize)
	if err != nil {
		c.Logger.Error("Failed to query pending Oracle user logs", zap.Error(err))
		return nil, err
	}
	defer rows.Close()

	var logs []model.OracleUserLog
	for rows.Next() {
		var log model.OracleUserLog
		err := rows.Scan(
			&log.ID,
			&log.UserID,
			&log.Value1,
			&log.Action,
			&log.Status,
			&log.CreatedAt,
			&log.ProcessedAt,
			&log.ErrorMessage,
			&log.Content,
			&log.System,
		)
		if err != nil {
			c.Logger.Error("Failed to scan Oracle user log row", zap.Error(err))
			continue
		}
		logs = append(logs, log)
	}

	return logs, nil
}

// UpdateOracleUserLogStatus cập nhật trạng thái và kết quả xử lý vào MAS999_USER_LOG
func (c *Connection) UpdateOracleUserLogStatus(id int64, response, status string) error {
	if c.DB == nil {
		return fmt.Errorf("Oracle database connection is not initialized")
	}

	query := `
		UPDATE MKHC.MAS999_USER_LOG 
		SET ERROR_MESSAGE = :1, 
		    STATUS = :2, 
		    PROCESSED_AT = SYSTIMESTAMP
		WHERE ID = :3
	`

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := c.DB.ExecContext(ctx, query, response, status, id)
	if err != nil {
		c.Logger.Error("Failed to update Oracle user log status",
			zap.Int64("id", id),
			zap.Error(err),
		)
		return err
	}

	return nil
}
