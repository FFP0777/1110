package bankva

import (
	"database/sql"
	"lightpay-backend/internal/infra/database"
	"lightpay-backend/internal/payment/bankva/allocation"
	"lightpay-backend/internal/payment/bankva/client"
	"lightpay-backend/internal/payment/bankva/handlers"
	"lightpay-backend/internal/payment/bankva/repository"
	"lightpay-backend/internal/payment/bankva/service"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes 註冊虛擬帳號相關路由（使用 database/sql）
func RegisterRoutes(router *gin.Engine, db *sql.DB, bankClient *client.Client) {
	// 初始化 Repository
	vaRepo := repository.NewVirtualAccountRepository(db)
	paymentRepo := repository.NewPaymentRepository(db)
	blockRepo := repository.NewBlockAmountRepository(db)

	// 初始化 Invoice Repository（還款分配用）
	invoiceRepo := allocation.NewInvoiceRepository(db)

	// 初始化 AllocationService（還款分配服務）
	allocationService := allocation.NewAllocationService(invoiceRepo, db)

	// 初始化 Service
	vaService := service.NewVirtualAccountService(vaRepo, paymentRepo, blockRepo, bankClient, allocationService)

	// 初始化 Handler（傳入 db 用於查詢 case_id）
	handler := handlers.NewVirtualAccountHandler(vaService, db)

	// 合約相關路由
	contracts := router.Group("/contracts")
	{
		// 註冊虛擬帳號
		contracts.POST("/:id/virtual-account", handler.RegisterVirtualAccount)

		// 查詢虛擬帳號
		contracts.GET("/:id/virtual-account", handler.GetVirtualAccount)

		// 註銷虛擬帳號
		contracts.DELETE("/:id/virtual-account", handler.CancelVirtualAccount)

		// 查詢繳款記錄
		contracts.GET("/:id/payments", handler.GetPayments)
	}

	// ============ 板信 Webhook 路由（按規格書要求） ============
	// 繳款通知 - 板信規格書路徑: /VTAM/Payment
	router.POST("/VTAM/Payment", handler.HandlePaymentNotification)

	// 圈存通知 - 板信規格書路徑: /VTAM/BlockAmount
	router.POST("/VTAM/BlockAmount", handler.HandleBlockNotification)
}

// RegisterRoutesWithPool 使用 Pool 註冊虛擬帳號相關路由（與專案現有架構一致）
// func RegisterRoutesWithPool(router *gin.Engine, pool *database.Pool, bankClient *client.Client) {
// 	// 從 Pool 取得 *sql.DB
// 	sqlDB := pool.DB()

// 	// 使用 GORM 包裝 *sql.DB
// 	gormDB, err := gorm.Open(mysql.New(mysql.Config{
// 		Conn: sqlDB,
// 	}), &gorm.Config{})

// 	if err != nil {
// 		log.Printf("Warning: Failed to initialize GORM for virtual account: %v", err)
// 		return
// 	}

// 	// 使用標準的 RegisterRoutes
// 	RegisterRoutes(router, gormDB, bankClient)
// }

// RegisterRoutesDirectly 直接在 API 路由組中註冊虛擬帳號路由（與現有架構一致）
func RegisterRoutesDirectly(router *gin.Engine, apiV1 *gin.RouterGroup, pool *database.Pool, bankClient *client.Client, middleware interface{}) {
	// 從 Pool 取得 *sql.DB（不需要 GORM）
	sqlDB := pool.DB()

	// 初始化 Repository（使用 database/sql）
	vaRepo := repository.NewVirtualAccountRepository(sqlDB)
	paymentRepo := repository.NewPaymentRepository(sqlDB)
	blockRepo := repository.NewBlockAmountRepository(sqlDB)

	// 初始化 Invoice Repository（還款分配用）
	invoiceRepo := allocation.NewInvoiceRepository(sqlDB)

	// 初始化 AllocationService（還款分配服務）
	allocationService := allocation.NewAllocationService(invoiceRepo, sqlDB)

	// 初始化 Service
	vaService := service.NewVirtualAccountService(vaRepo, paymentRepo, blockRepo, bankClient, allocationService)

	// 初始化 Handler（傳入 db 用於查詢 case_id）
	handler := handlers.NewVirtualAccountHandler(vaService, sqlDB)
	allocationHandler := handlers.NewAllocationHandler(allocationService)

	// 注入加密工具到 Handler（如果 bankClient 不為 nil）
	if bankClient != nil {
		crypto := bankClient.GetCrypto()
		keySN := bankClient.GetKeySN()
		handler.SetCrypto(crypto, keySN)
	}

	// 需要認證的虛擬帳號路由
	authenticated := apiV1.Group("/contracts/:id")
	// TODO: 如果需要認證，加上 middleware
	// authenticated.Use(middleware.AuthMiddleware())
	{
		authenticated.POST("/virtual-account", handler.RegisterVirtualAccount) // 建立虛擬帳號
		authenticated.GET("/virtual-account", handler.GetVirtualAccount)       // 查詢虛擬帳號
		authenticated.DELETE("/virtual-account", handler.CancelVirtualAccount) // 註銷虛擬帳號
		authenticated.GET("/payments", handler.GetPayments)                    // 查詢繳款記錄
	}

	// 還款分配測試 API
	caseGroup := apiV1.Group("/cases/:case_id")
	{
		caseGroup.POST("/simulate-payment", allocationHandler.SimulatePayment) // 模擬繳款
		caseGroup.GET("/unpaid-invoices", allocationHandler.GetUnpaidInvoices) // 查詢未繳清發票
		caseGroup.GET("/invoice-summary", allocationHandler.GetInvoiceSummary) // 查詢發票摘要
	}

	// ============ 板信 Webhook 路由（按規格書要求，不需要認證） ============
	// 繳款通知 - 板信規格書要求路徑: /VTAM/Payment
	router.POST("/VTAM/Payment", handler.HandlePaymentNotification)

	// 圈存通知 - 板信規格書要求路徑: /VTAM/Block
	router.POST("/VTAM/Block", handler.HandleBlockNotification)
}
