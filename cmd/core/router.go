package main

import (
	"lightpay-backend/internal/api/handlers"
	"lightpay-backend/internal/application/service"
	"lightpay-backend/internal/domain/repositories"
	"lightpay-backend/internal/infra/database"
	"lightpay-backend/internal/payment/bankva"
	"lightpay-backend/internal/sms"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

// SetupRouter 設定路由
func SetupRouter(
	staffService *service.StaffService,
	roleService *service.RoleService,
	deptService *service.DepartmentService,
	projectService *service.ProjectService,
	customerService *service.CustomerService,
	invoiceService *service.InvoiceService,
	accountingService *service.AccountingService,
	contractService *service.ContractService,
	caseService *service.CaseService,
	repo repositories.DatabaseRepo,
	smsClient sms.VerifyClient,
	pool *database.Pool,
) *gin.Engine {
	router := gin.Default()

	// 設定多檔上傳的記憶體限制 (預設 32 MB)
	// 設定為 100 MB 以支援批量上傳多個 Excel 檔案
	// router.MaxMultipartMemory = 100 << 20 // 100 MB = 100 * 1024 * 1024

	// JWT 配置 - 從環境變數讀取
	jwtSecret := os.Getenv("JWT_SECRET")
	// 注意：保持與 singda-backend 一致，使用空字串作為 secret (如果未設定環境變數)
	// if jwtSecret == "" {
	// 	jwtSecret = "your-secret-key-here" // fallback for development
	// }

	jwtConfig := &handlers.JWTConfig{
		Issuer:        "singda-template",
		Audience:      "singda-template-users",
		Secret:        jwtSecret, // 與舊架構保持一致，使用空字串
		TokenExpiry:   2 * time.Hour,
		RefreshExpiry: 24 * time.Hour,
	}

	// 創建 handlers
	// SMS service - 從 main.go 注入 Twilio client (如果有配置的話)
	authHandler := handlers.NewAuthHandler(staffService, roleService, jwtConfig, smsClient)
	staffHandler := handlers.NewStaffHandler(staffService)
	roleHandler := handlers.NewRoleHandler(roleService)
	deptHandler := handlers.NewDepartmentHandler(deptService)
	projectHandler := handlers.NewProjectHandler(projectService)
	customerHandler := handlers.NewCustomerHandler(customerService)
	invoiceHandler := handlers.NewInvoiceHandler(invoiceService)
	accountingHandler := handlers.NewAccountingHandler(accountingService)
	contractHandler := handlers.NewContractHandler(contractService)
	testHandler := handlers.NewTestHandler(repo)

	// 創建 RBAC 和 ABAC 中間件
	rbacMiddleware := NewRBACMiddleware()
	abacMiddleware := NewABACMiddleware(repo)
	caseHandler := handlers.NewCaseHandler(caseService, contractService, repo)

	// 檔案上傳處理器
	uploadHandler := handlers.NewFileUploadHandler(
		"/app/images/contract",                  // 儲存目錄
		"https://singda.com.tw/images/contract", // 公開URL
		repo,                                    // repository for database operations
	)

	// 創建中介軟體
	middleware := NewMiddleware(jwtConfig, repo)

	// API 路由組
	apiV1 := router.Group("/api/v1")
	{
		// 認證路由（無需認證）
		apiV1.POST("/login", authHandler.HandleLogin)
		apiV1.GET("/auth/validate", authHandler.ValidateAccount)
		apiV1.POST("/auth/resend-code", authHandler.ResendCode)
		apiV1.POST("/auth/verify-code", authHandler.VerifyCode)
		apiV1.POST("/auth/set-password", authHandler.SetPassword)
		apiV1.POST("/auth/login", authHandler.HandleLogin) // 與 singda-backend 保持一致：兩個 login 端點
		// 檔案上傳（無需認證 - 根據原始設計）
		apiV1.POST("/upload-image", uploadHandler.UploadImage)
		apiV1.POST("/upload-excel", uploadHandler.ParseExcel)
		apiV1.POST("/upload-application-excel", uploadHandler.ParseApplicationExcel)

		// 測試 API - 特殊操作 API，僅供測試使用
		apiV1.POST("/operate1", testHandler.ClearTestData())

		// 需要認證的路由
		authenticated := apiV1.Group("")
		authenticated.Use(middleware.AuthMiddleware())
		{
			// 員工管理
			authenticated.POST("/admin/staff", staffHandler.CreateStaff)       //OK
			authenticated.GET("/staffs", staffHandler.ListStaffs)              //OK
			authenticated.GET("/staffs/:staffId", staffHandler.GetStaff)       //OK
			authenticated.PUT("/staffs/:staffId", staffHandler.UpdateStaff)    //OK
			authenticated.DELETE("/staffs/:staffId", staffHandler.DeleteStaff) //OK

			// 角色管理 - 使用 RBAC + ABAC 控制
			// GET /api/v1/roles - 取得所有角色 (Admin+)
			authenticated.GET("/roles", rbacMiddleware.RequireRbacAllPermissions("Admin"), abacMiddleware.RequireAbacAllPermissions("abac", "read"), roleHandler.GetAllRoles)
			// GET /api/v1/roles/:id - 根據ID取得角色 (只需 ABAC)
			authenticated.GET("/roles/:id", abacMiddleware.RequireAbacAllPermissions("abac", "read"), roleHandler.GetRole)

			// ==========================================
			// 以下 3 個 CRUD API 在 new/singda-backend 中不存在
			// singda-backend 只有 GET + PATCH policies，沒有 POST/PUT/DELETE 角色
			// ==========================================
			// authenticated.POST("/roles", rbacMiddleware.RequireRbacAllPermissions("Admin"), abacMiddleware.RequireAbacAllPermissions("abac", "create"), roleHandler.CreateRole)
			// authenticated.PUT("/roles/:id", rbacMiddleware.RequireRbacAllPermissions("Owner"), abacMiddleware.RequireAbacAllPermissions("abac", "update"), roleHandler.UpdateRole)
			// authenticated.DELETE("/roles/:id", rbacMiddleware.RequireRbacAllPermissions("Owner"), abacMiddleware.RequireAbacAllPermissions("abac", "delete"), roleHandler.DeleteRole)
			// ==========================================

			// ===== Staff-Role 分配 API - 權限配置已對齊 singda-backend =====
			// new/singda-backend 使用: Admin + ABAC(staff, read, create/delete)
			authenticated.POST("/staff-roles/assign", rbacMiddleware.RequireRbacAllPermissions("Admin"), abacMiddleware.RequireAbacAllPermissions("staff", "read", "create"), roleHandler.AssignRole)
			authenticated.POST("/staff-roles/unassign", rbacMiddleware.RequireRbacAllPermissions("Admin"), abacMiddleware.RequireAbacAllPermissions("staff", "read", "delete"), roleHandler.UnassignRole)
			authenticated.POST("/staff-roles/batch-assign", rbacMiddleware.RequireRbacAllPermissions("Admin"), abacMiddleware.RequireAbacAllPermissions("staff", "read", "create"), roleHandler.BatchAssignRoles)
			// PATCH /api/v1/roles/:id/policies - 更新角色的ABAC策略 (Admin+)
			authenticated.PATCH("/roles/:id/policies", rbacMiddleware.RequireRbacAllPermissions("Admin"), abacMiddleware.RequireAbacAllPermissions("abac", "read", "update"), roleHandler.PatchRoleAbacPolicy)
			// GET /api/v1/roles/:id/staffs - 取得擁有指定角色的所有員工 (Admin+)
			authenticated.GET("/roles/:id/staffs", rbacMiddleware.RequireRbacAllPermissions("Admin"), abacMiddleware.RequireAbacAllPermissions("abac", "read"), roleHandler.GetRoleStaffs)
			authenticated.GET("/staff-roles/staff/:staff_id", rbacMiddleware.RequireRbacAllPermissions("Admin"), abacMiddleware.RequireAbacAllPermissions("staff", "read"), roleHandler.GetStaffRoles)
			authenticated.DELETE("/staff-roles/staff/:staff_id", rbacMiddleware.RequireRbacAllPermissions("Admin"), abacMiddleware.RequireAbacAllPermissions("staff", "delete"), roleHandler.ClearStaffRoles) // 部門管理

			//部門管理
			authenticated.GET("/departments", deptHandler.GetDepartmentList)           //OK
			authenticated.POST("/departments", deptHandler.CreateDepartment)           //OK
			authenticated.GET("/departments/:deptId", deptHandler.GetDepartmentDetail) //OK
			authenticated.PUT("/departments/:deptId", deptHandler.UpdateDepartment)    //OK
			authenticated.DELETE("/departments/:deptId", deptHandler.DeleteDepartment) //OK

			// 專案管理
			authenticated.GET("/projects", projectHandler.GetProjectList)           //OK
			authenticated.POST("/projects", projectHandler.CreateProject)           //OK
			authenticated.DELETE("/projects/:projId", projectHandler.DeleteProject) //OK

			// 客戶管理
			authenticated.GET("/customers", customerHandler.GetCustomerList)               //OK
			authenticated.GET("/customers/:customerId", customerHandler.GetCustomerDetail) //OK
			authenticated.DELETE("/customers/:customerId", customerHandler.DeleteCustomer) //OK

			// 發票管理
			authenticated.GET("/invoices", invoiceHandler.GetInvoiceList)                   //OK
			authenticated.GET("/invoices/:invoiceId", invoiceHandler.GetInvoiceDetail)      //OK
			authenticated.PUT("/invoices/:id/payment", invoiceHandler.UpdateInvoicePayment) //OK

			// 會計報表
			authenticated.GET("/accounting/invoices", accountingHandler.GetAccountingInvoiceList)           //OK
			authenticated.GET("/accounting/cases", accountingHandler.GetAccountingCaseList)                 //OK
			authenticated.GET("/accounting/departments", accountingHandler.GetDepartmentSummary)            //OK
			authenticated.GET("/accounting/departments/joint", accountingHandler.GetDepartmentJointSummary) //OK
			authenticated.GET("/accounting/departments/NPL", accountingHandler.GetDepartmentNPL)            //OK

			// 合約管理
			authenticated.PUT("/contracts/:contractId/sign", contractHandler.SignCaseHandler) //OK
			authenticated.GET("/contract/:contractId", contractHandler.GetContractDetail)     //OK
			authenticated.POST("/contract/:contractId/sign", contractHandler.SignContract)    //OK
			authenticated.POST("/contract", contractHandler.CreateContract)                   //OK

			// 案件管理
			authenticated.GET("/cases", caseHandler.GetCaseList)                                       //OK
			authenticated.POST("/cases", caseHandler.CreateCase)                                       //OK
			authenticated.GET("/cases/:case_id", caseHandler.GetCaseById)                              //OK
			authenticated.PATCH("/cases/:case_id", caseHandler.UpdateCaseStatus)                       //OK
			authenticated.PUT("/cases/:case_id", caseHandler.UpdateCase)                               //OK
			authenticated.DELETE("/cases/:case_id", caseHandler.DeleteCaseByID)                        //OK
			authenticated.GET("/cases/:case_id/invoices", caseHandler.GetInvoicesByCase)               //OK
			authenticated.PUT("/cases/:case_id/approve", caseHandler.ApproveCase)                      //OK
			authenticated.GET("/cases/:case_id/repayment_schedule", caseHandler.GetRepaymentSchedule)  //OK
			authenticated.PUT("/cases/:case_id/disbursement", caseHandler.UpdateDisbursement)          //OK
			authenticated.PUT("/cases/:case_id/disbursement_data", caseHandler.UpdateDisbursementData) //OK
			authenticated.DELETE("/cases/delete/:case_id", caseHandler.DeleteCaseByID)
			// authenticated.DELETE("/cases/delete/:case_serial_number", caseHandler.DeleteCase)
		}

		// 虛擬帳號管理（Webhook 不需要認證，所以放在外面）
		if pool != nil {
			bankva.RegisterRoutesDirectly(router, apiV1, pool, nil, middleware)
		}
	}

	return router
}
