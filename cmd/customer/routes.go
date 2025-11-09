package main

import (
	"github.com/gin-gonic/gin"
)

const path = "api/customer/v1"

func (app *application) routes() *gin.Engine {
	router := gin.Default()
	auth := router.Group(path + "/auth")
	{
		auth.GET("/validate", app.validateAccount)  // 驗證客戶編號
		auth.POST("/resend-code", app.resendCode)   // 重新寄送驗證碼
		auth.POST("/verify-code", app.verifyCode)   // 驗證簡訊碼是否正確
		auth.POST("/set-password", app.setPassword) // 設定/重設密碼
		auth.POST("/login", app.handleLogin)        // 登入
	}

	api := router.Group(path, app.Auth.CustomerAuthMiddleware())
	{
		api.GET("/invoices/summary", app.getInvoicesSummary)
		api.GET("/invoices", app.getInvoiceList)
		api.GET("/invoices/:invoiceId", app.getInvoiceDetail)
		api.GET("/index_summary", app.getIndexSummary)
	}

	return router
}
