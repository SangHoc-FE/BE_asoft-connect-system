package worker

import (
	"context"
	"sync"
	"time"

	"asoft-connect-system/config"
	"asoft-connect-system/database"
	"asoft-connect-system/internal/model"

	"go.uber.org/zap"
)

// Worker handles the polling and processing of transactions
// Worker xử lý các giao dịch từ các nguồn
// Worker có thể xử lý từ các nguồn khác nhau (MES, Koubai, FE)
type Worker struct {
	DataContext  *database.DataContext
	Processor    *Processor
	Logger       *zap.Logger
	PollInterval time.Duration
	BatchSize    int
	ctx          context.Context
	cancel       context.CancelFunc
	wg           sync.WaitGroup
}

// Config holds worker configuration
// Config chứa các cấu hình cho worker
type Config struct {
	PollInterval int // in seconds
	BatchSize    int
}

// NewWorker creates a new worker instance
// NewWorker tạo một instance mới của worker
func NewWorker(dataContext *database.DataContext, processor *Processor, logger *zap.Logger, config Config) *Worker {
	ctx, cancel := context.WithCancel(context.Background())

	return &Worker{
		DataContext:  dataContext,
		Processor:    processor,
		Logger:       logger,
		PollInterval: time.Duration(config.PollInterval) * time.Second,
		BatchSize:    config.BatchSize,
		ctx:          ctx,
		cancel:       cancel,
	}
}

// Start begins the worker polling loop
// Start bắt đầu vòng lặp polling của worker
func (w *Worker) Start() {
	w.Logger.Info("Starting worker",
		zap.Duration("pollInterval", w.PollInterval),
		zap.Int("batchSize", w.BatchSize),
	)

	w.wg.Add(1)
	go w.run()
}

// Stop gracefully stops the worker
// Stop ngắt worker một cách an toàn
func (w *Worker) Stop() {
	w.Logger.Info("Stopping worker...")
	w.cancel()
	w.wg.Wait()
	w.Logger.Info("Worker stopped")
}

// run is the main worker loop with catch-up mechanism
func (w *Worker) run() {
	defer w.wg.Done()

	ticker := time.NewTicker(w.PollInterval)
	defer ticker.Stop()

	// Process immediately on start
	processed := w.processBatch()

	for {
		// Cơ chế Catch-up: Nếu có ít nhất 1 nguồn nạp đầy batch (được giả định qua totalProcessed > 0 và logic trong batch)
		// Hoặc đơn giản là nếu vẫn còn dữ liệu xử lý được ở bất kỳ nguồn nào, ta loop tiếp ngay.
		// Ở đây ta dùng logic: nếu tổng số bản ghi xử lý > 0, có khả năng vẫn còn dữ liệu.
		if processed >= int64(w.BatchSize) {
			w.Logger.Info("Dữ liệu còn nhiều, tiếp tục xử lý ngay (Catch-up-mode)...")
			processed = w.processBatch()
			continue
		}

		select {
		case <-w.ctx.Done():
			w.Logger.Info("Worker context cancelled, exiting")
			return
		case <-ticker.C:
			processed = w.processBatch()
		}
	}
}

// SourceConfig định nghĩa cấu hình nguồn dữ liệu log
type SourceConfig struct {
	Name        string
	DB          *database.Connection
	Schema      string
	Table       string
	Action      string // "MES", "FE", "KOUBAI" (Deprecated, use System)
	System      string // "WMS", "FE", "KOUBAI"
	WorkerCount int    // Số lượng xử lý đồng thời
}

// processBatch fetches and processes a batch of transactions from all sources
// processBatch lấy và xử lý một batch giao dịch từ tất cả các nguồn
// processBatch fetches and processes a batch of transactions from all sources in parallel
// processBatch lấy và xử lý một batch giao dịch từ tất cả các nguồn song song
// processBatch fetches and processes a batch of transactions from all sources in parallel
// Trả về tổng số bản ghi đã xử lý để hỗ trợ cơ chế catch-up
func (w *Worker) processBatch() int64 {
	w.Logger.Debug("Processing batch from all sources in parallel")

	var wg sync.WaitGroup
	var totalProcessed int64
	var mu sync.Mutex

	// 1. Xử lý MES WMS (Oracle)
	if w.DataContext.MES != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()
			count := w.processSource(SourceConfig{
				Name:        "MES WMS",
				DB:          w.DataContext.MES,
				Schema:      w.DataContext.MES.SchemaMESWMS,
				Table:       "TRANSACTION_LOG",
				System:      "WMS",
				WorkerCount: 5,
			})
			mu.Lock()
			totalProcessed += count
			mu.Unlock()
		}()
	}

	// 2. Xử lý Koubai (Oracle)
	if w.DataContext.Koubai != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()
			count := w.processSource(SourceConfig{
				Name:        "Koubai",
				DB:          w.DataContext.Koubai,
				Schema:      "",
				Table:       "KOD_TRANSACTION_LOG",
				System:      "KOUBAI",
				WorkerCount: 5,
			})
			mu.Lock()
			totalProcessed += count
			mu.Unlock()
		}()
	}

	// 3. Xử lý MySQL Triggers (MySQL)
	if w.DataContext.MySQL != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()
			count := w.processMySQLTriggers()
			mu.Lock()
			totalProcessed += count
			mu.Unlock()
		}()
	}

	// 4. Xử lý Oracle User Logs (Koubai/Oracle)
	if w.DataContext.Koubai != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()
			count := w.processOracleUserLogs(w.DataContext.Koubai)
			mu.Lock()
			totalProcessed += count
			mu.Unlock()
		}()
	}

	// Đợi tất cả các nguồn hoàn thành
	wg.Wait()
	return totalProcessed
}

// processTransaction processes a single transaction
// processTransaction xử lý một giao dịch đơn
func (w *Worker) processTransaction(tx model.TransactionLog, src SourceConfig) {
	// Gắn System từ nguồn nếu login log chưa có (để processor biết route vào đâu)
	if tx.System == "" && src.System != "" {
		tx.System = src.System
	}

	// Nếu nguồn có cấu hình Action cụ thể, ghi đè lên Action trong log (ví dụ KOUBAI thay vì INSERT)
	// Lưu ý: Koubai hiện tại không dùng override này để lấy action gốc (INSERT/DELETE)
	if src.Action != "" {
		tx.Action = src.Action
	}

	// Mark as processing
	if err := src.DB.MarkAsProcessing(tx.ID, src.Schema, src.Table); err != nil {
		w.Logger.Error("Failed to mark transaction as processing",
			zap.Int64("id", tx.ID),
			zap.String("source", src.Name),
			zap.Error(err),
		)
		return
	}

	// Process the transaction
	// Xử lý giao dịch
	msg, err := w.Processor.Process(tx)

	// Update status based on result
	// Cập nhật trạng thái dựa trên kết quả
	if err != nil {
		w.Logger.Error("Transaction processing failed",
			zap.Int64("id", tx.ID),
			zap.String("transactionId", tx.TransactionID),
			zap.String("source", src.Name),
			zap.Error(err),
		)

		if updateErr := src.DB.MarkAsFailed(tx.ID, err.Error(), src.Schema, src.Table); updateErr != nil {
			w.Logger.Error("Failed to mark transaction as failed",
				zap.Int64("id", tx.ID),
				zap.Error(updateErr),
			)
		}
	} else {
		w.Logger.Info("Transaction processed successfully",
			zap.Int64("id", tx.ID),
			zap.String("transactionId", tx.TransactionID),
			zap.String("source", src.Name),
		)

		// Pass msg to MarkAsCompleted
		if updateErr := src.DB.MarkAsCompleted(tx.ID, msg, src.Schema, src.Table); updateErr != nil {
			w.Logger.Error("Failed to mark transaction as completed",
				zap.Int64("id", tx.ID),
				zap.Error(updateErr),
			)
		}
	}
}

// TriggerRetry thủ công reset lại các giao dịch failed và chạy xử lý ngay lập tức
func (w *Worker) TriggerRetry() (int64, error) {
	w.Logger.Info("Bắt đầu kích hoạt retry thủ công...")

	var totalReset int64

	// 1. Reset cho MES WMS
	if w.DataContext.MES != nil {
		count, err := w.DataContext.MES.ResetFailedToPending(w.DataContext.MES.SchemaMESWMS, "TRANSACTION_LOG")
		if err != nil {
			w.Logger.Error("Lỗi khi reset log MES", zap.Error(err))
		} else {
			totalReset += count
		}
	}

	// 2. Reset cho Koubai nếu có
	if w.DataContext.Koubai != nil {
		count, err := w.DataContext.Koubai.ResetFailedToPending("", "KOD_TRANSACTION_LOG")
		if err != nil {
			w.Logger.Error("Lỗi khi reset log Koubai", zap.Error(err))
		} else {
			totalReset += count
		}
	}

	// 3. Reset cho MySQL User Triggers
	if w.DataContext.MySQL != nil {
		w.Logger.Info("Đang reset MySQL triggers...")
		query := "UPDATE triggers SET Sync_Asoft_Status = NULL, Sync_Asoft_Response = NULL WHERE Event = 'insert' AND Sync_Asoft_Status = 'FAILED'"
		res, err := w.DataContext.MySQL.ExecContext(context.Background(), query)
		if err != nil {
			w.Logger.Error("Lỗi khi reset MySQL triggers", zap.Error(err))
		} else {
			count, _ := res.RowsAffected()
			totalReset += count
		}
	}

	// 4. Kích hoạt xử lý ngay lập tức
	go w.processBatch()

	return totalReset, nil
}

// processOracleUserLogs xử lý các bản ghi từ bảng MAS999_USER_LOG của Oracle sử dụng Worker Pool
func (w *Worker) processOracleUserLogs(db *database.Connection) int64 {
	logs, err := db.FetchPendingOracleUserLogs(w.BatchSize)
	if err != nil {
		w.Logger.Error("Không thể lấy Oracle user logs", zap.Error(err))
		return 0
	}

	if len(logs) == 0 {
		return 0
	}

	w.Logger.Info("Tìm thấy Oracle user logs mới", zap.Int("count", len(logs)))

	// Worker Pool cho Oracle User Logs
	workerCount := 5
	jobs := make(chan model.OracleUserLog, len(logs))
	var wg sync.WaitGroup

	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for log := range jobs {
				select {
				case <-w.ctx.Done():
					return
				default:
					if err := w.Processor.ProcessOracleUserLog(log); err != nil {
						// Lỗi đã được log trong ProcessOracleUserLog
						continue
					}
				}
			}
		}()
	}

	for _, log := range logs {
		jobs <- log
	}
	close(jobs)
	wg.Wait()
	return int64(len(logs))
}

// processSource xử lý log từ một nguồn cụ thể và trả về số lượng
func (w *Worker) processSource(src SourceConfig) int64 {
	if src.DB == nil {
		return 0
	}

	// Kiểm tra kết nối database
	if err := src.DB.DB.Ping(); err != nil {
		w.Logger.Error("Database connection lost", zap.String("source", src.Name), zap.Error(err))
		return 0
	}

	// Lấy giao dịch chờ xử lý
	transactions, err := src.DB.FetchPendingTransactions(w.BatchSize, src.Schema, src.Table)
	if err != nil {
		w.Logger.Error("Failed to fetch transactions", zap.String("source", src.Name), zap.Error(err))
		return 0
	}

	if len(transactions) == 0 {
		return 0
	}

	w.Logger.Info("Found pending transactions", zap.String("source", src.Name), zap.Int("count", len(transactions)))

	// Thiết lập Worker Pool
	workerCount := src.WorkerCount
	if workerCount <= 0 {
		workerCount = 1
	}

	jobs := make(chan model.TransactionLog, len(transactions))
	var wg sync.WaitGroup

	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for tx := range jobs {
				select {
				case <-w.ctx.Done():
					return
				default:
					w.processTransaction(tx, src)
				}
			}
		}(i)
	}

	for _, tx := range transactions {
		jobs <- tx
	}
	close(jobs)
	wg.Wait()
	return int64(len(transactions))
}

// processMySQLTriggers xử lý và trả về số lượng
func (w *Worker) processMySQLTriggers() int64 {
	triggers, err := w.DataContext.FetchPendingMySQLTriggers(w.BatchSize)
	if err != nil {
		w.Logger.Error("Không thể lấy triggers từ MySQL", zap.Error(err))
		return 0
	}

	if len(triggers) == 0 {
		return 0
	}

	w.Logger.Info("Tìm thấy triggers mới từ MySQL", zap.Int("count", len(triggers)))

	workerCount := 15
	jobs := make(chan model.MySQLTrigger, len(triggers))
	var wg sync.WaitGroup

	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for t := range jobs {
				select {
				case <-w.ctx.Done():
					return
				default:
					if err := w.Processor.ProcessUserTrigger(t); err != nil {
						continue
					}
				}
			}
		}()
	}

	for _, t := range triggers {
		jobs <- t
	}
	close(jobs)
	wg.Wait()
	return int64(len(triggers))
}

// LogStartupConfig logs the startup configuration with masked secrets
// LogStartupConfig ghi log cấu hình khởi động với các thông tin bí mật được che giấu
func LogStartupConfig(cfg *config.Config, logger *zap.Logger) {
	logger.Info("Startup Configuration",
		zap.String("DB_HOST", cfg.Database.MES.Host),
		zap.Int("DB_PORT", cfg.Database.MES.Port),
		zap.String("DB_SERVICE_NAME", cfg.Database.MES.ServiceName),
		zap.String("DB_USERNAME", cfg.Database.MES.Username),
		zap.String("DB_PASSWORD", "******"), // Masked
		zap.Int("WORKER_POLL_INTERVAL", cfg.Worker.PollInterval),
		zap.Int("WORKER_BATCH_SIZE", cfg.Worker.BatchSize),
		zap.String("API_ENDPOINT", cfg.API.Endpoint),
		zap.String("MES_API_ENDPOINT", cfg.MESAPI.Endpoint),
		zap.String("MES_API_BEARER_TOKEN", "******"), // Masked
		zap.String("MYSQL_HOST", cfg.Database.MySQL.Host),
		zap.String("MYSQL_DB", cfg.Database.MySQL.Database),
	)
}
