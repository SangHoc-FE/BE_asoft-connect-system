package logger

import (
	"os"
	"path/filepath"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var Log *zap.Logger

// Initialize sets up the logger with the specified configuration
func Initialize(level string, logFile string) error {
	// Parse log level
	var zapLevel zapcore.Level
	switch level {
	case "debug":
		zapLevel = zapcore.DebugLevel
	case "info":
		zapLevel = zapcore.InfoLevel
	case "warn":
		zapLevel = zapcore.WarnLevel
	case "error":
		zapLevel = zapcore.ErrorLevel
	default:
		zapLevel = zapcore.InfoLevel
	}

	// Create logs directory if it doesn't exist
	if logFile != "" {
		logDir := filepath.Dir(logFile)
		if err := os.MkdirAll(logDir, 0755); err != nil {
			return err
		}
	}

	// Configure encoder
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.TimeKey = "timestamp"
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder

	// Console encoder (colored)
	consoleEncoder := zapcore.NewConsoleEncoder(encoderConfig)

	// File encoder (JSON)
	fileEncoder := zapcore.NewJSONEncoder(encoderConfig)

	// Console writer
	consoleWriter := zapcore.Lock(os.Stdout)

	// File writer
	var fileWriter zapcore.WriteSyncer
	if logFile != "" {
		file, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return err
		}
		fileWriter = zapcore.AddSync(file)
	}

	// Create core with both console and file output
	var core zapcore.Core
	if logFile != "" {
		core = zapcore.NewTee(
			zapcore.NewCore(consoleEncoder, consoleWriter, zapLevel),
			zapcore.NewCore(fileEncoder, fileWriter, zapLevel),
		)
	} else {
		core = zapcore.NewCore(consoleEncoder, consoleWriter, zapLevel)
	}

	// Create logger
	Log = zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))

	return nil
}

// Sync flushes any buffered log entries
func Sync() {
	if Log != nil {
		_ = Log.Sync()
	}
}
