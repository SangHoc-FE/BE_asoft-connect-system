package database

import (
	"context"
	"fmt"
	"time"

	"asoft-connect-system/internal/model"

	"go.uber.org/zap"
)

// FetchPendingTransactions lấy các giao dịch chưa xử lý từ bảng log được chỉ định
func (c *Connection) FetchPendingTransactions(batchSize int, schema, table string) ([]model.TransactionLog, error) {
	if c.DB == nil {
		return nil, fmt.Errorf("Oracle database connection is not initialized")
	}
	targetTable := table
	if schema != "" {
		targetTable = fmt.Sprintf("%s.%s", schema, table)
	}

	query := fmt.Sprintf(`
		SELECT * FROM (
			SELECT 
				ID, 
				TRANSACTION_ID, 
				TRANS_CODE, 
				ACTION, 
				CONTENT, 
				STATUS, 
				CREATED_AT,
				PROCESSED_AT,
				ERROR_MESSAGE
			FROM %s
			WHERE STATUS = :1
			ORDER BY CREATED_AT ASC
		) WHERE ROWNUM <= :2
	`, targetTable)

	c.Logger.Debug("Thực thi query",
		zap.String("status", model.StatusPending),
		zap.Int("limit", batchSize))

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	rows, err := c.DB.QueryContext(ctx, query, model.StatusPending, batchSize)
	if err != nil {
		c.Logger.Error("Không thể query giao dịch pending", zap.Error(err))
		return nil, err
	}
	defer rows.Close()

	var transactions []model.TransactionLog
	rowCount := 0

	for rows.Next() {
		rowCount++
		var t model.TransactionLog
		err := rows.Scan(
			&t.ID,
			&t.TransactionID,
			&t.TransCode,
			&t.Action,
			&t.Content,
			&t.Status,
			&t.CreatedAt,
			&t.ProcessedAt,
			&t.ErrorMessage,
		)
		if err != nil {
			c.Logger.Error("Không thể scan dòng giao dịch", zap.Error(err))
			continue
		}

		transactions = append(transactions, t)
	}

	if err = rows.Err(); err != nil {
		c.Logger.Error("Lỗi khi duyệt các dòng giao dịch", zap.Error(err))
		return nil, err
	}

	// c.Logger.Info("Đã lấy giao dịch",
	// 	zap.Int("rowsScanned", rowCount),
	// 	zap.Int("transactionsReturned", len(transactions)))

	return transactions, nil
}

// UpdateTransactionStatus cập nhật trạng thái của một giao dịch trong bảng log được chỉ định
func (c *Connection) UpdateTransactionStatus(id int64, status, errorMsg, schema, table string) error {
	if c.DB == nil {
		return fmt.Errorf("Oracle database connection is not initialized")
	}
	c.Logger.Debug("Đang cập nhật trạng thái giao dịch",
		zap.Int64("id", id),
		zap.String("status", status),
		zap.String("table", table),
		zap.String("error", errorMsg),
	)

	targetTable := table
	if schema != "" {
		targetTable = fmt.Sprintf("%s.%s", schema, table)
	}

	query := fmt.Sprintf(`
		UPDATE %s
		SET STATUS = :1, PROCESSED_AT = :2, ERROR_MESSAGE = :3
		WHERE ID = :4
	`, targetTable)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Sử dụng logic: nếu có errorMsg thì ghi, nếu không (chuỗi rỗng) thì set NULL
	var errorVal interface{}
	if errorMsg != "" {
		errorVal = errorMsg
	} else {
		errorVal = nil
	}

	_, err := c.DB.ExecContext(ctx, query, status, time.Now(), errorVal, id)
	if err != nil {
		c.Logger.Error("Không thể cập nhật trạng thái giao dịch",
			zap.Int64("id", id),
			zap.String("status", status),
			zap.Error(err),
		)
		return err
	}

	c.Logger.Debug("Đã cập nhật trạng thái giao dịch thành công",
		zap.Int64("id", id),
		zap.String("status", status),
	)
	return nil
}

// MarkAsProcessing đánh dấu giao dịch đang được xử lý
func (c *Connection) MarkAsProcessing(id int64, schema, table string) error {
	// Khi bắt đầu xử lý thì clear error cũ
	return c.UpdateTransactionStatus(id, model.StatusProcessing, "", schema, table)
}

// MarkAsCompleted đánh dấu giao dịch đã hoàn thành
func (c *Connection) MarkAsCompleted(id int64, message, schema, table string) error {
	// Khi hoàn thành thì clear error
	return c.UpdateTransactionStatus(id, model.StatusCompleted, message, schema, table)
}

// MarkAsFailed đánh dấu giao dịch thất bại và ghi lỗi
func (c *Connection) MarkAsFailed(id int64, errorMsg, schema, table string) error {
	return c.UpdateTransactionStatus(id, model.StatusFailed, errorMsg, schema, table)
}

// ResetFailedToPending chuyển các giao dịch thất bại về trạng thái pending để thử lại
func (c *Connection) ResetFailedToPending(schema, table string) (int64, error) {
	targetTable := table
	if schema != "" {
		targetTable = fmt.Sprintf("%s.%s", schema, table)
	}

	query := fmt.Sprintf(`
		UPDATE %s
		SET STATUS = :1, ERROR_MESSAGE = NULL
		WHERE STATUS = :2
	`, targetTable)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	result, err := c.DB.ExecContext(ctx, query, model.StatusPending, model.StatusFailed)
	if err != nil {
		c.Logger.Error("Không thể reset giao dịch failed", zap.Error(err))
		return 0, err
	}

	rowsAffected, _ := result.RowsAffected()
	c.Logger.Info("Đã reset giao dịch failed về pending",
		zap.String("table", targetTable),
		zap.Int64("rowsAffected", rowsAffected),
	)
	return rowsAffected, nil
}
