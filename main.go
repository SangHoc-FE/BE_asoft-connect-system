package main

import (
	"database/sql"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"asoft-connect-system/config"
	"asoft-connect-system/database"
	"asoft-connect-system/logger"
	"asoft-connect-system/worker"

	"go.uber.org/zap"
)

func main() {
	// Parse command-line flags
	testDB := flag.Bool("test-db", false, "Test database connection only")
	flag.Parse()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	if err := logger.Initialize(cfg.Logging.Level, cfg.Logging.LogFile); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	logger.Log.Info("Starting MKVC Warehouse Worker",
		zap.String("version", "1.0.0"),
	)

	// Log configuration securely
	worker.LogStartupConfig(cfg, logger.Log)

	// Log enabled systems
	logger.Log.Info("System Configuration",
		zap.Bool("WMS_enabled", cfg.EnabledSystems.WMS),
		zap.Bool("FE_enabled", cfg.EnabledSystems.FE),
		zap.Bool("KOUBAI_enabled", cfg.EnabledSystems.KOUBAI),
	)

	// Create database connections explicitly
	var mesConn *database.Connection
	var koubaiConn *database.Connection
	var mysqlDB *sql.DB // Raw MySQL connection

	// 1. Initialize MES Connection (if WMS or FE enabled)
	if cfg.EnabledSystems.WMS || cfg.EnabledSystems.FE {
		logger.Log.Info("Initializing MES Oracle connection...")
		mesRawDB, err := database.NewOracleConnection(cfg.Database.MES, logger.Log)
		if err != nil {
			logger.Log.Fatal("Failed to connect to MES Oracle", zap.Error(err))
		}
		// Wrap with metadata for repositories
		mesConn = database.NewConnectionWrapper(mesRawDB, logger.Log, cfg.MESAPI, cfg.Database.Schemas)
	} else {
		logger.Log.Info("MES Oracle connection skipped (WMS/FE disabled)")
	}

	// 2. Initialize Koubai Connection (if KOUBAI enabled)
	if cfg.EnabledSystems.KOUBAI {
		logger.Log.Info("Initializing Koubai Oracle connection...")
		koubaiRawDB, err := database.NewOracleConnection(cfg.Database.Koubai, logger.Log)
		if err != nil {
			// If Koubai is enabled but fails, we might want to fatal or just warn depending on strictness
			// User request implied Koubai is critical for User Sync now.
			logger.Log.Fatal("Failed to connect to Koubai Oracle", zap.Error(err))
		}
		// Wrap with metadata (reusing MES schema config or empty if not applicable)
		// Koubai mainly needs connection for user log updates, doesn't use generic MES schemas much?
		// But Connection wrapper requires them. We can pass same schemas or empty.
		koubaiConn = database.NewConnectionWrapper(koubaiRawDB, logger.Log, cfg.MESAPI, cfg.Database.Schemas)
	} else {
		logger.Log.Info("Koubai Oracle connection skipped (KOUBAI disabled)")
	}

	// 3. Initialize MySQL Connection (Always attempted for User Sync triggers)
	logger.Log.Info("Initializing MySQL connection...")

	mysqlDB, err = database.NewMySQLConnection(cfg.Database.MySQL, logger.Log)
	if err != nil {
		logger.Log.Error("Failed to connect to MySQL", zap.Error(err))
		// Previous code just logged error.
	}

	// 4. Create Unified Data Context
	dataContext := &database.DataContext{
		MES:    mesConn,
		Koubai: koubaiConn,
		MySQL:  mysqlDB,
		Logger: logger.Log,
	}
	defer dataContext.Close()

	// Test connections
	if *testDB {
		if err := dataContext.TestConnections(); err != nil {
			logger.Log.Fatal("Database connection test failed", zap.Error(err))
		}
		logger.Log.Info("All database connections tested successfully")
		return
	}

	// Create processor with DataContext
	proc := worker.NewProcessor(dataContext, logger.Log, worker.APIConfig{
		Endpoint:             cfg.API.Endpoint,
		ImportEndpoint:       cfg.API.ImportEndpoint,
		ExportEndpoint:       cfg.API.ExportEndpoint,
		DeleteImportEndpoint: cfg.API.DeleteImportEndpoint,
		DeleteExportEndpoint: cfg.API.DeleteExportEndpoint,
		ApiKey:               cfg.API.ApiKey,
		Timeout:              cfg.API.Timeout,
		RetryCount:           cfg.API.RetryCount,
		UserUpdateEndpoint:          cfg.API.UserUpdateEndpoint,
		UserUpdateIsUserMES:         cfg.API.UserUpdateIsUserMES,
		RelocationEndpoint:          cfg.API.RelocationEndpoint,
		RelocationSourceWarehouseID: cfg.API.RelocationSourceWarehouseID,
	})

	// Create and start worker with DataContext
	wrk := worker.NewWorker(dataContext, proc, logger.Log, worker.Config{
		PollInterval: cfg.Worker.PollInterval,
		BatchSize:    cfg.Worker.BatchSize,
	})

	// Start HTTP server for manual retry
	go func() {
		http.HandleFunc("/retry", func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				http.Error(w, "Chỉ chấp nhận POST", http.StatusMethodNotAllowed)
				return
			}

			count, err := wrk.TriggerRetry()
			if err != nil {
				http.Error(w, fmt.Sprintf("Lỗi: %v", err), http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"status":"success","message":"Đã kích hoạt retry","reset_count":%d}`, count)
		})

		addr := fmt.Sprintf(":%d", cfg.HTTPPort)
		logger.Log.Info("HTTP Server đang chạy", zap.String("addr", addr))
		if err := http.ListenAndServe(addr, nil); err != nil {
			logger.Log.Error("HTTP Server dừng lỗi", zap.Error(err))
		}
	}()

	wrk.Start()

	// Wait for interrupt signal
	logger.Log.Info("Worker is running. Press Ctrl+C to stop")
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	logger.Log.Info("Received shutdown signal")

	// Graceful shutdown
	wrk.Stop()

	logger.Log.Info("Warehouse worker stopped successfully")
}
