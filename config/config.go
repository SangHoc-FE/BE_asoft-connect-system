package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config holds all configuration for the application
type Config struct {
	Database       DatabaseConfig
	Worker         WorkerConfig
	Logging        LoggingConfig
	API            APIConfig
	MESAPI         APIConfig
	HTTPPort       int
	EnabledSystems EnabledSystemsConfig
}

// EnabledSystemsConfig controls which systems are active
type EnabledSystemsConfig struct {
	WMS    bool // Enable MES WMS system
	FE     bool // Enable FE system
	KOUBAI bool // Enable Koubai system
}

// DatabaseConfig holds database connection parameters
type DatabaseConfig struct {
	MES     OracleConfig
	Koubai  OracleConfig
	MySQL   MySQLConfig
	Schemas SchemaConfig
}

type OracleConfig struct {
	Host        string
	Port        int
	ServiceName string
	Username    string
	Password    string
}

type MySQLConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	Database string
}


type SchemaConfig struct {
	MESData string
	MESWMS  string
	MESCore string
}

type WorkerConfig struct {
	PollInterval int
	BatchSize    int
}

type LoggingConfig struct {
	Level   string
	LogFile string
}

type APIConfig struct {
	Endpoint             string
	ImportEndpoint       string
	ExportEndpoint       string
	DeleteImportEndpoint string
	DeleteExportEndpoint        string
	RelocationEndpoint          string
	RelocationSourceWarehouseID string
	ApiKey                      string
	Timeout              int
	RetryCount           int
	UserUpdateEndpoint   string
	UserUpdateIsUserMES  int
}

// ... existing code ...

// Load reads configuration from environment variables
func Load() (*Config, error) {
	// Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		fmt.Println("Warning: .env file not found, using environment variables")
	}

	config := &Config{
		Database: DatabaseConfig{
			MES: OracleConfig{
				Host:        getEnv("DB_HOST", "localhost"),
				Port:        getEnvAsInt("DB_PORT", 1521),
				ServiceName: getEnv("DB_SERVICE_NAME", "ORCL"),
				Username:    getEnv("DB_USERNAME", ""),
				Password:    getEnv("DB_PASSWORD", ""),
			},
			Schemas: SchemaConfig{
				MESData: getEnv("SCHEMA_MES_DATA", "MES_DATA"),
				MESWMS:  getEnv("SCHEMA_MES_WMS", "MES_WMS"),
				MESCore: getEnv("SCHEMA_MES_CORE", "MES_CORE"),
			},
			Koubai: OracleConfig{
				Host:        getEnv("ORACLE_DB_HOST_KOUBAI", ""),
				Port:        getEnvAsInt("ORACLE_DB_PORT_KOUBAI", 1521),
				ServiceName: getEnv("ORACLE_DB_SERVICE_KOUBAI", ""),
				Username:    getEnv("ORACLE_DB_USER_KOUBAI", ""),
				Password:    getEnv("ORACLE_DB_PASSWORD_KOUBAI", ""),
			},
			MySQL: MySQLConfig{
				Host:     getEnv("MYSQL_HOST", "localhost"),
				Port:     getEnvAsInt("MYSQL_PORT", 3306),
				Username: getEnv("MYSQL_USER", ""),
				Password: getEnv("MYSQL_PASSWORD", ""),
				Database: getEnv("MYSQL_DB", "master_core"),
			},
		},
		Worker: WorkerConfig{
			PollInterval: getEnvAsInt("WORKER_POLL_INTERVAL", 5),
			BatchSize:    getEnvAsInt("WORKER_BATCH_SIZE", 100),
		},
		Logging: LoggingConfig{
			Level:   getEnv("LOG_LEVEL", "info"),
			LogFile: getEnv("LOG_FILE", "logs/asoft-connect-system.log"),
		},
		API: APIConfig{
			Endpoint:             getEnv("API_ENDPOINT", ""),
			ImportEndpoint:       getEnv("IMPORT_API_ENDPOINT", ""),
			ExportEndpoint:       getEnv("EXPORT_API_ENDPOINT", ""),
			DeleteImportEndpoint: getEnv("DELETE_IMPORT_API_ENDPOINT", ""),
			DeleteExportEndpoint:        getEnv("DELETE_EXPORT_API_ENDPOINT", ""),
			RelocationEndpoint:          getEnv("RELOCATION_API_ENDPOINT", ""),
			RelocationSourceWarehouseID: getEnv("RELOCATION_SOURCE_WAREHOUSE_ID", "HC003"),
			ApiKey:                      getEnv("API_KEY", ""),
			Timeout:              getEnvAsInt("API_TIMEOUT", 30),
			RetryCount:           getEnvAsInt("API_RETRY_COUNT", 3),
			UserUpdateEndpoint:   getEnv("USER_UPDATE_API_ENDPOINT", "/api/v2/HRM/HRMF2211_AP/UpdateIsUserMES"),
			UserUpdateIsUserMES:  getEnvAsInt("USER_UPDATE_IS_USER_MES", 0),
		},
		MESAPI: APIConfig{
			Endpoint:   getEnv("MES_API_ENDPOINT", ""),
			ApiKey:     getEnv("MES_API_BEARER_TOKEN", "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc3MiOiJta2FjIGl0IHF1eW5oIG5ndXllbiIsInN1YiI6ImFkbWluIiwiaWF0IjoxNzQ2ODY2NzY2NzY2LCJleHAiOjE3NDcxMjU5NjY3NjZ9.aO6h0JH35gVWZe16a_fG8lX9uiQnKzwCAaJPHN0zF3A"),
			Timeout:    getEnvAsInt("MES_API_TIMEOUT", 30),
			RetryCount: getEnvAsInt("MES_API_RETRY_COUNT", 3),
		},
		HTTPPort: getEnvAsInt("HTTP_PORT", 8080),
		EnabledSystems: EnabledSystemsConfig{
			WMS:    getEnvAsBool("ENABLE_SYSTEM_WMS", false),
			FE:     getEnvAsBool("ENABLE_SYSTEM_FE", false),
			KOUBAI: getEnvAsBool("ENABLE_SYSTEM_KOUBAI", true),
		},
	}

	// Validate required fields
	if config.EnabledSystems.WMS || config.EnabledSystems.FE {
		if config.Database.MES.Username == "" {
			return nil, fmt.Errorf("DB_USERNAME is required when WMS or FE system is enabled")
		}
		if config.Database.MES.Password == "" {
			return nil, fmt.Errorf("DB_PASSWORD is required when WMS or FE system is enabled")
		}
	}

	return config, nil
}

// getEnv gets an environment variable with a default value
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// getEnvAsInt gets an environment variable as integer with a default value
func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}

// getEnvAsBool gets an environment variable as boolean with a default value
func getEnvAsBool(key string, defaultValue bool) bool {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.ParseBool(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}



// ... but wait, I can't use "..." in the tool.
// Let's look at the file content again or just re-insert the missing structs.
// The lint errors say they are undefined.
// I will re-add them after DatabaseConfig definition.

// And I also need to fix GetConnectionString at the end of the file.

