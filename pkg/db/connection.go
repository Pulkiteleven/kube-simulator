package db

import (
	"fmt"
	initializer "kwok-simulator/init"
	"log"
	"os"
	"strings"

	"kwok-simulator/pkg/logger"

	"github.com/spf13/viper"
	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

var DBConnPool *gorm.DB

func init() {
	logger.Info("Initializing database connection")
	if os.Getenv("TEST_ENV") == "true" {
		logger.Info("Skipping DB migration for testing environment")
		return
	}
	_, err := initializer.LoadConfig(".")
	if err != nil {
		logger.Error("DB INIT: Cannot load config here", zap.Error(err))
		log.Fatal("cannot load config:", err)
	}

	// Build MySQL connection string
	dbHost := viper.GetString("DB_HOST")
	dbPort := viper.GetString("DB_PORT")
	dbUser := viper.GetString("DB_USER")
	dbPassword := viper.GetString("DB_PASSWORD")
	dbName := viper.GetString("DB_NAME")

	var sqlInfo string
	// Use Unix socket for localhost on macOS/Linux if port is standard MySQL port
	if dbHost == "localhost" && dbPort == "3306" {
		// Try Unix socket connection first (common on macOS Homebrew MySQL)
		sqlInfo = fmt.Sprintf("%s:%s@unix(/tmp/mysql.sock)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			dbUser, dbPassword, dbName)
		// Test if socket exists, if not fall back to TCP
		if _, err := os.Stat("/tmp/mysql.sock"); os.IsNotExist(err) {
			// Try common Homebrew MySQL socket locations
			homebrewSocketPaths := []string{
				"/usr/local/var/mysql/mysql.sock",
				"/opt/homebrew/var/mysql/mysql.sock",
				"/var/run/mysqld/mysqld.sock",
			}
			foundSocket := false
			for _, socketPath := range homebrewSocketPaths {
				if _, err := os.Stat(socketPath); err == nil {
					sqlInfo = fmt.Sprintf("%s:%s@unix(%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
						dbUser, dbPassword, socketPath, dbName)
					foundSocket = true
					break
				}
			}
			if !foundSocket {
				// Fall back to TCP
				sqlInfo = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
					dbUser, dbPassword, dbHost, dbPort, dbName)
			}
		}
	} else {
		// Use TCP for remote connections or non-standard ports
		sqlInfo = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			dbUser, dbPassword, dbHost, dbPort, dbName)
	}

	// Configure GORM to silence database logs
	gormConfig := &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	}

	db, err := gorm.Open(mysql.Open(sqlInfo), gormConfig)
	if err != nil {
		logger.Error("Failed to connect to database",
			zap.String("host", dbHost),
			zap.String("port", dbPort),
			zap.String("user", dbUser),
			zap.String("database", dbName),
			zap.Error(err),
		)
		// Provide helpful error message for common MySQL 8.0 auth issues
		errMsg := err.Error()
		if strings.Contains(errMsg, "1698") || strings.Contains(errMsg, "Access denied") {
			logger.Error("MySQL authentication error detected. Common fixes:",
				zap.String("fix1", "Set a password for root: ALTER USER 'root'@'localhost' IDENTIFIED WITH mysql_native_password BY 'your_password';"),
				zap.String("fix2", "Or create a new user: CREATE USER 'kwok'@'localhost' IDENTIFIED BY 'password'; GRANT ALL ON kwok_simulator.* TO 'kwok'@'localhost';"),
			)
		}
	}
	DBConnPool = db
	logger.Info("Successfully connected to database")
}

func DatabaseConnection() *gorm.DB {
	logger.Info("Entered DatabaseConnection:Getting database connection pool")
	connPoolDBProp, err := DBConnPool.DB()
	if err != nil {
		logger.Error("DatabaseConnection: Error occurred while getting database connection pool", zap.Error(err))
	}

	// set number of connections in the idle connection pool
	connPoolDBProp.SetMaxIdleConns(10)

	//set the maximum number of open connections to the database
	connPoolDBProp.SetMaxOpenConns(100)
	logger.Info("Exiting DatabaseConnection: database connection pool")

	return DBConnPool
}

// DBClose closes the database connection
func DBClose() {
	logger.Info("Entered DBClose function")
	sqlDB, err := DBConnPool.DB()
	if err != nil {
		logger.Error("Failed to retrieve sql.DB", zap.Error(err))
		log.Fatalf("Failed to retrieve sql.DB: %+v", err)
		return
	}

	if err := sqlDB.Close(); err != nil {
		logger.Error("Closing MySQL DB connection failed", zap.Error(err))
		log.Fatalf("Closing MySQL DB connection failed: %+v", err)
	}
}
