// cmd/migrate/main.go
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"lightpay-backend/migrations"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	// Define flags
	upFlag := flag.Bool("up", false, "Run all pending migrations")
	downFlag := flag.Bool("down", false, "Rollback last migration")
	statusFlag := flag.Bool("status", false, "Show migration status")
	resetFlag := flag.Bool("reset", false, "Reset all migrations (DANGEROUS)")
	flag.Parse()

	// 載入 .env 檔案
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

	// 讀取資料庫配置（支援多種格式）
	var dsn string
	
	// 方法 1：使用 DSN 環境變數（template-a 格式）
	dsn = os.Getenv("DSN")
	
	// 方法 2：使用分開的環境變數（singda-template 格式）
	if dsn == "" {
		dbHost := getEnv("DB_HOST", "localhost")
		dbPort := getEnv("DB_PORT", "3306")
		dbUser := getEnv("DB_USER", "root")
		dbPassword := getEnv("DB_PASSWORD", "")
		dbName := getEnv("DB_NAME", "singda_db")
		
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			dbUser, dbPassword, dbHost, dbPort, dbName)
	}

	if dsn == "" {
		log.Fatal("Database configuration not found. Set DSN or DB_* environment variables")
	}

	log.Printf("Connecting to database...")

	// 連接資料庫
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	log.Println("✓ Database connected successfully")

	// 建立 Migration Manager
	manager := migrations.NewMigrationManager(db)

	// Execute command
	switch {
	case *upFlag:
		log.Println("Running migrations...")
		if err := manager.Up(); err != nil {
			log.Fatalf("Migration failed: %v", err)
		}
		log.Println("✓ All migrations completed successfully!")

	case *downFlag:
		log.Println("Rolling back last migration...")
		if err := manager.Down(); err != nil {
			log.Fatalf("Rollback failed: %v", err)
		}
		log.Println("✓ Rollback completed successfully!")

	case *statusFlag:
		if err := showStatus(db); err != nil {
			log.Fatalf("Failed to show status: %v", err)
		}

	case *resetFlag:
		log.Println("⚠️  WARNING: This will delete all data!")
		log.Println("Resetting all migrations...")
		if err := manager.Reset(); err != nil {
			log.Fatalf("Reset failed: %v", err)
		}
		log.Println("✓ Reset completed successfully!")

	default:
		printUsage()
	}
}

func showStatus(db *gorm.DB) error {
	type MigrationRecord struct {
		Version   string
		Name      string
		AppliedAt string
	}

	var records []MigrationRecord
	result := db.Raw("SELECT version, name, applied_at FROM migrations ORDER BY version").Scan(&records)

	if result.Error != nil {
		// 檢查資料表是否不存在
		if result.Error.Error() == "Error 1146 (42S02): Table 'migrations' doesn't exist" ||
			result.Error.Error() == "Error 1146: Table 'singda_db.migrations' doesn't exist" {
			fmt.Println("\n❌ No migrations have been run yet.")
			fmt.Println("   Run 'go run cmd/migrate/main.go -up' to apply migrations.")
			return nil
		}
		return result.Error
	}

	if len(records) == 0 {
		fmt.Println("\n❌ No migrations have been run yet.")
		fmt.Println("   Run 'go run cmd/migrate/main.go -up' to apply migrations.")
		return nil
	}

	fmt.Println("\n✓ Applied Migrations:")
	fmt.Println("=====================================================================")
	for _, record := range records {
		fmt.Printf("  %-8s | %-40s | %s\n",
			record.Version, record.Name, record.AppliedAt)
	}
	fmt.Printf("\n✓ Total: %d migration(s) applied\n", len(records))

	return nil
}

func printUsage() {
	fmt.Println(`
Migration Tool - 資料庫遷移工具
=====================================

使用方法:
  go run cmd/migrate/main.go [flags]

選項:
  -up       執行所有未執行的 migrations（建立資料表）
  -down     回滾最後一個 migration
  -status   顯示 migration 狀態
  -reset    重置所有 migrations（⚠️  危險！會刪除所有資料）

範例:
  go run cmd/migrate/main.go -up      # 執行 migrations
  go run cmd/migrate/main.go -status  # 查看狀態
  go run cmd/migrate/main.go -down    # 回滾最後一個

環境變數:
  方法 1 - 使用 DSN:
    DSN="user:pass@tcp(host:3306)/dbname?parseTime=true"

  方法 2 - 使用分開的變數:
    DB_HOST=localhost
    DB_PORT=3306
    DB_USER=root
    DB_PASSWORD=your_password
    DB_NAME=singda_db
`)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
