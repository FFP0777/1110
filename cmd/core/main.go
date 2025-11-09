package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"lightpay-backend/internal/application/service"
	"lightpay-backend/internal/domain/repositories"
	"lightpay-backend/internal/infra/database"
	"lightpay-backend/internal/sms"

	"github.com/joho/godotenv"
)

type application struct {
	DSN          string
	CookieDomain string
	Domain       string
	Pool         *database.Pool
	Repo         repositories.DatabaseRepo
	SMSClient    sms.VerifyClient
}

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

	// Initialize application
	app := &application{
		CookieDomain: getEnv("COOKIE_DOMAIN", "localhost"),
		Domain:       getEnv("DOMAIN", "singda.com.tw"),
	}

	// Get database configuration
	// 優先使用 DSN（完整連線字串），否則用分開的環境變數
	dsn := os.Getenv("DSN")
	if dsn == "" {
		dbHost := getEnv("DB_HOST", "localhost")
		dbPort := getEnv("DB_PORT", "3306")
		dbUser := getEnv("DB_USER", "root")
		dbPassword := getEnv("DB_PASSWORD", "")
		dbName := getEnv("DB_NAME", "singda_db")

		// Build DSN
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4",
			dbUser, dbPassword, dbHost, dbPort, dbName)
	}

	app.DSN = strings.Replace(dsn, "&loc=Asia%2FTaipei", "", 1)

	log.Printf("Connecting to database with DSN: %s", maskPassword(dsn))

	// Connect to database
	if err := app.connectToDB(); err != nil {
		log.Fatal("Database connection failed:", err)
	}
	defer app.shutdown()

	// Initialize services
	staffService := service.NewStaffService(app.Repo)
	roleService := service.NewRoleService(app.Repo)
	deptService := service.NewDepartmentService(app.Repo)
	projectService := service.NewProjectService(app.Repo)
	customerService := service.NewCustomerService(app.Repo)
	invoiceService := service.NewInvoiceService(app.Repo)
	accountingService := service.NewAccountingService(app.Repo)

	// Contract service with external service URL
	contractServiceURL := getEnv("CONTRACT_SERVICE_URL", "")
	contractService := service.NewContractService(app.Repo, contractServiceURL)

	// Case service
	caseService := service.NewCaseService(app.Repo)

	// SMS service - Twilio Verify (可選)
	var smsClient sms.VerifyClient
	twilioAccountSID := os.Getenv("TWILIO_ACCOUNT_SID")
	twilioAuthToken := os.Getenv("TWILIO_AUTH_TOKEN")
	twilioVerifySID := os.Getenv("TWILIO_VERIFY_SID")

	if twilioAccountSID != "" && twilioAuthToken != "" && twilioVerifySID != "" {
		smsClient = sms.NewTwilioVerifyClient(twilioAccountSID, twilioAuthToken, twilioVerifySID)
		log.Println("✓ Twilio SMS service initialized")
	} else {
		log.Println("⚠ Twilio SMS service not configured (auth endpoints will not send SMS)")
	}

	// Setup router
	router := SetupRouter(staffService, roleService, deptService, projectService, customerService, invoiceService, accountingService, contractService, caseService, app.Repo, smsClient, app.Pool)

	// Get server configuration
	serverPort := getEnv("SERVER_PORT", "8080")
	serverAddr := fmt.Sprintf(":%s", serverPort)

	// Create HTTP server
	srv := &http.Server{
		Addr:    serverAddr,
		Handler: router,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Starting server on %s", serverAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited successfully")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// maskPassword 隱藏 DSN 中的密碼，用於日誌輸出
func maskPassword(dsn string) string {
	// DSN 格式: user:password@tcp(host:port)/dbname?params
	if idx := strings.Index(dsn, ":"); idx != -1 {
		if idx2 := strings.Index(dsn[idx:], "@"); idx2 != -1 {
			return dsn[:idx+1] + "****" + dsn[idx+idx2:]
		}
	}
	return dsn
}

// clearTestData 清空測試資料，僅供測試環境使用
// DELETE /api/v1/operate1
func (app *application) clearTestData(c interface{}) {
	// 這是一個占位符方法，用於路由註冊
	// 實際實現應該在 handlers 中
}
