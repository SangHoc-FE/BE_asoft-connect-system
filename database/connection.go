package database

import (
	"asoft-connect-system/config"
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/go-sql-driver/mysql"
	_ "github.com/sijms/go-ora/v2"
	"go.uber.org/zap"
)

// DataContext holds all active database connections
type DataContext struct {
	MES    *Connection
	Koubai *Connection
	MySQL  *sql.DB
	Logger *zap.Logger
}

// Connection holds a specific Oracle connection and its related config
type Connection struct {
	DB                *sql.DB
	Logger            *zap.Logger
	MESAPIEndpoint    string
	MESAPIBearerToken string
	MESAPITimeout     int
	SchemaMESData     string
	SchemaMESWMS      string
	SchemaMESCore     string
}

// NewOracleConnection creates a raw Oracle DB connection
func NewOracleConnection(cfg config.OracleConfig, logger *zap.Logger) (*sql.DB, error) {
	if cfg.Host == "" || cfg.Username == "" {
		return nil, fmt.Errorf("missing Oracle configuration (Host or Username)")
	}

	connStr := fmt.Sprintf("oracle://%s:%s@%s:%d/%s",
		cfg.Username,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.ServiceName,
	)

	logger.Info("Attempting Oracle connection",
		zap.String("host", cfg.Host),
		zap.String("service", cfg.ServiceName),
	)

	db, err := sql.Open("oracle", connStr)
	if err != nil {
		return nil, err
	}

	// Configure pool
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping failed: %w", err)
	}

	return db, nil
}

// NewMySQLConnection creates a raw MySQL DB connection
func NewMySQLConnection(cfg config.MySQLConfig, logger *zap.Logger) (*sql.DB, error) {
	if cfg.Host == "" {
		return nil, fmt.Errorf("missing MySQL configuration (Host)")
	}

	conf := mysql.Config{
		User:                 cfg.Username,
		Passwd:               cfg.Password,
		Net:                  "tcp",
		Addr:                 fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		DBName:               cfg.Database,
		ParseTime:            true,
		AllowNativePasswords: true,
	}

	logger.Info("Attempting MySQL connection",
		zap.String("host", cfg.Host),
		zap.String("database", cfg.Database),
	)

	db, err := sql.Open("mysql", conf.FormatDSN())
	if err != nil {
		return nil, err
	}

	// Configure pool
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping failed: %w", err)
	}

	return db, nil
}

// NewConnectionWrapper wraps an active sql.DB with legacy config for repository methods
func NewConnectionWrapper(db *sql.DB, logger *zap.Logger, apiCfg config.APIConfig, schemaCfg config.SchemaConfig) *Connection {
	return &Connection{
		DB:                db,
		Logger:            logger,
		MESAPIEndpoint:    apiCfg.Endpoint, // Note: reusing this mapping logic
		MESAPIBearerToken: apiCfg.ApiKey,   // Note: reusing this mapping logic
		MESAPITimeout:     apiCfg.Timeout,
		SchemaMESData:     schemaCfg.MESData,
		SchemaMESWMS:      schemaCfg.MESWMS,
		SchemaMESCore:     schemaCfg.MESCore,
	}
}

// Close closes all connections in the context
func (ctx *DataContext) Close() {
	if ctx.MES != nil && ctx.MES.DB != nil {
		ctx.MES.DB.Close()
	}
	if ctx.Koubai != nil && ctx.Koubai.DB != nil {
		ctx.Koubai.DB.Close()
	}
	if ctx.MySQL != nil {
		ctx.MySQL.Close()
	}
}

// TestConnections runs a ping test on all active connections
func (ctx *DataContext) TestConnections() error {
	ctx.Logger.Info("Testing database connections...")

	timeout := 5 * time.Second

	if ctx.MES != nil && ctx.MES.DB != nil {
		c, cancel := context.WithTimeout(context.Background(), timeout)
		if err := ctx.MES.DB.PingContext(c); err != nil {
			cancel()
			return fmt.Errorf("MES Oracle ping failed: %w", err)
		}
		cancel()
		ctx.Logger.Info("MES Oracle connection OK")
	}

	if ctx.Koubai != nil && ctx.Koubai.DB != nil {
		c, cancel := context.WithTimeout(context.Background(), timeout)
		if err := ctx.Koubai.DB.PingContext(c); err != nil {
			cancel()
			return fmt.Errorf("Koubai Oracle ping failed: %w", err)
		}
		cancel()
		ctx.Logger.Info("Koubai Oracle connection OK")
	}

	if ctx.MySQL != nil {
		c, cancel := context.WithTimeout(context.Background(), timeout)
		if err := ctx.MySQL.PingContext(c); err != nil {
			cancel()
			return fmt.Errorf("MySQL ping failed: %w", err)
		}
		cancel()
		ctx.Logger.Info("MySQL connection OK")
	}

	return nil
}
