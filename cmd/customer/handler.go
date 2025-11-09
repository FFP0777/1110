package main

import (
	"context"
	"database/sql"
	"fmt"
	"lightpay-backend/internal/application/dto"
	"net/http"
	"strconv"

	"github.com/alexedwards/argon2id"
	"github.com/gin-gonic/gin"
)

// validateAccount 檢查客戶身分證字號是否存在，以及密碼是否已設定。
func (app *application) validateAccount(c *gin.Context) {
	national_id := c.Query("national_id")
	customer, exists, err := app.Repo.GetCustomerByNationalID(context.Background(), national_id)
	if err != nil {
		// 認證模組下的「後端異常」
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1002,
			"message": "伺服器異常，請通知開發人員",
			"data":    nil,
		})
		return
	}
	if !exists {
		// 認證模組下的「帳號不存在」
		c.JSON(http.StatusNotFound, gin.H{
			"code":    1003,
			"message": "找不到您的客戶編號",
			"data": gin.H{
				"exists": false,
			},
		})
		return
	}

	// 未設定密碼，需發 OTP
	if len(customer.PasswordHash) == 0 {
		phoneNumber, err := app.SendCodeToCustomer(national_id)
		if err != nil {
			// 認證模組下的「OTP 寄送失敗」
			fmt.Println(err.Error())
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    1004,
				"message": "OTP 發送失敗，請稍後再試",
				"data":    nil,
			})
			return
		}
		// 認證模組下的「OTP 已發送成功」
		c.JSON(http.StatusOK, gin.H{
			"code":    0001,
			"message": "OTP 已發送，請留意您的簡訊",
			"data": gin.H{
				"exists":            true,
				"need_verification": true,
				"phone_number":      phoneNumber,
			},
		})
		return
	}

	// 已設定密碼 → 進入輸入密碼流程
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "",
		"data": gin.H{
			"exists":            true,
			"need_verification": false,
		},
	})
}

func (app *application) resendCode(c *gin.Context) {
	// 綁定參數
	var req struct {
		NationalID string `json:"national_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40001,
			Message: "參數錯誤",
			Errors:  err.Error(),
		})
		return
	}

	// 再次呼叫發送驗證碼
	phoneNumber, err := app.SendCodeToCustomer(req.NationalID)
	if err != nil {
		// 可以依照錯誤類型回不同 HTTP Status
		c.AbortWithStatusJSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50001,
			Message: "OTP 發送失敗，請稍後再試",
			Errors:  err.Error(),
		})
		return
	}

	// 成功
	c.JSON(http.StatusOK, dto.SuccessResponse{
		Code:    200,
		Message: "重新寄送驗證碼成功",
		Data:    gin.H{"resend_count": 1, "phone_number": phoneNumber},
	})
}

// verifyCode 處理 POST /auth/verify-code
func (app *application) verifyCode(c *gin.Context) {
	// 1. 參數綁定
	var req struct {
		NationalId string `json:"national_id" binding:"required"`
		Code       string `json:"code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1001,
			"message": "參數錯誤",
			"data":    nil,
		})
		return
	}

	// 2. 查詢客戶並判斷是否存在
	customer, exists, err := app.Repo.GetCustomerByNationalID(context.Background(), req.NationalId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1002,
			"message": "伺服器異常，請通知開發人員",
			"data":    nil,
		})
		return
	}
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    1003,
			"message": "該客戶不存在",
			"data": gin.H{
				"exists": false,
			},
		})
		return
	}

	// 3. 呼叫 Twilio Verify API 檢查 OTP
	if customer.MobilePhone == nil || *customer.MobilePhone == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1007,
			"message": "客戶無手機號碼",
			"data":    nil,
		})
		return
	}

	valid, err := app.SMSClient.CheckVerification(*customer.MobilePhone, req.Code)
	if err != nil {
		// Twilio 或網路錯誤
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1005,
			"message": "驗證服務失敗",
			"data":    nil,
		})
		return
	}

	// 4. 根據結果回傳
	if valid {
		c.JSON(http.StatusOK, gin.H{
			"code":    0,
			"message": "",
			"data": gin.H{
				"valid": true,
			},
		})
	} else {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    1006,
			"message": "驗證碼錯誤",
			"data": gin.H{
				"valid": false,
			},
		})
	}
}

// setPassword 設定密碼
func (app *application) setPassword(c *gin.Context) {
	var req struct {
		NationalID string `json:"national_id" binding:"required"`
		Password   string `json:"password" binding:"required,min=8"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1001,
			"message": "參數錯誤",
			"data":    nil,
		})
		return
	}

	hash, err := argon2id.CreateHash(req.Password, argon2id.DefaultParams)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1007, //密碼雜湊失敗
			"message": "伺服器異常，請通知開發人員",
			"data":    nil,
		})
		return
	}

	if err := app.Repo.UpdateCustomerPassword(context.Background(), req.NationalID, hash); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1002,
			"message": "伺服器異常，請通知開發人員",
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "設定密碼成功",
		"data": gin.H{
			"updated": true,
		},
	})
}

// handleLogin 登入
func (app *application) handleLogin(c *gin.Context) {
	var req struct {
		NationalIDNumber string `json:"national_id" binding:"required"`
		Password         string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    1001,
			"message": "參數錯誤",
			"data":    nil,
		})
		return
	}

	// 1. 先取出該客戶
	customer, exists, err := app.Repo.GetCustomerByNationalID(context.Background(), req.NationalIDNumber)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    1008,
			"message": "憑證錯誤",
			"data":    nil,
		})
		return
	}

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    1003,
			"message": "客戶不存在",
			"data":    nil,
		})
		return
	}

	// 2. 比對密碼
	// 檢查密碼 hash 是否為空或格式錯誤
	if len(customer.PasswordHash) == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    1010,
			"message": "密碼尚未設定，請先設定密碼",
			"data":    nil,
		})
		return
	}

	match, err := argon2id.ComparePasswordAndHash(req.Password, string(customer.PasswordHash))
	if err != nil {
		// 比對過程中發生錯誤（hash 格式不正確）
		fmt.Printf("Password hash format error for customer %s: %v\n", req.NationalIDNumber, err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1009,
			"message": "密碼驗證失敗，密碼格式可能不正確。請聯繫管理員重設密碼",
			"data":    nil,
		})
		return
	}
	if !match {
		// 密碼不符
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    1008,
			"message": "帳號或密碼不符",
			"data":    nil,
		})
		return
	}

	// 3. 密碼正確，產生 JWT
	token, err := app.Auth.GenerateToken(uint(customer.ID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    1010,
			"message": "Token 生成失敗",
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "登入成功",
		"data": gin.H{
			"token":    token,
			"customer": customer,
		},
	})
}

func (app *application) getIndexSummary(c *gin.Context) {
	// 1. 從 Context 獲取 customer_id
	cidAny, exists := c.Get("customer_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Code: 401, Message: "請先登入"})
		return
	}
	customerID, ok := cidAny.(int)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Code: 401, Message: "客戶ID格式錯誤"})
		return
	}

	// 2. 查詢該 customer_id 對應的最新案件(case)
	var caseID int
	var caseSerialNumber sql.NullString
	var loanAmount, totalInstallments sql.NullInt64
	caseQuery := `SELECT id, case_serial_number, loan_amount, loan_term FROM cases WHERE customer_id = ? ORDER BY id DESC LIMIT 1`
	err := app.Repo.Connection().QueryRow(caseQuery, customerID).Scan(&caseID, &caseSerialNumber, &loanAmount, &totalInstallments)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Code: 404, Message: "找不到客戶案件記錄"})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Code: 500, Message: "查詢案件失敗", Errors: err.Error()})
		return
	}
	contractID := ""
	if caseSerialNumber.Valid {
		contractID = caseSerialNumber.String
	}

	// 3. 查詢該案件的發票付款資訊
	var amountPaid, installmentsPaid int
	invoiceQuery := `SELECT COALESCE(SUM(amount_received), 0), COUNT(*) FROM invoice WHERE case_id = ? AND invoice_status = 1`
	err = app.Repo.Connection().QueryRow(invoiceQuery, caseID).Scan(&amountPaid, &installmentsPaid)
	if err != nil && err != sql.ErrNoRows {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Code: 500, Message: "查詢發票付款資訊失敗", Errors: err.Error()})
		return
	}

	// 4. 查詢最新未繳款發票ID
	var latestInvoiceID int
	latestInvoiceQuery := `SELECT invoice_id FROM invoice WHERE case_id = ? AND invoice_status != 1 ORDER BY installment ASC LIMIT 1`
	err = app.Repo.Connection().QueryRow(latestInvoiceQuery, caseID).Scan(&latestInvoiceID)
	if err == sql.ErrNoRows {
		latestInvoiceID = 0
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Code: 500, Message: "查詢最新未繳發票失敗", Errors: err.Error()})
		return
	}

	// 5. 計算 credit 信用額度
	var credit interface{}
	if installmentsPaid >= 6 && loanAmount.Valid {
		creditValue := float64(loanAmount.Int64) * 1.5
		if creditValue > 100000 {
			creditValue = 100000
		}
		credit = int(creditValue)
	} else {
		credit = "不適用"
	}

	// 6. 組合回傳資料
	data := gin.H{
		"contract_id":        contractID,
		"amount_paid":        amountPaid,
		"installments_paid":  installmentsPaid,
		"total_installments": totalInstallments.Int64,
		"credit":             credit,
		"latest_invoice_id":  latestInvoiceID,
	}
	c.JSON(http.StatusOK, dto.SuccessResponse{Code: 200, Data: data})
}

func (app *application) getInvoicesSummary(c *gin.Context) {
	// 1. 從 Context 取得 customer_id
	cidAny, exists := c.Get("customer_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Code: 401, Message: "請先登入"})
		return
	}
	customerID, ok := cidAny.(int)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Code: 401, Message: "客戶ID格式錯誤"})
		return
	}

	// 2. 查詢最新案件
	var caseID int
	var caseSerialNumber sql.NullString
	var loanAmount, totalInstallments sql.NullInt64
	caseQuery := `SELECT id, case_serial_number, loan_amount, loan_term FROM cases WHERE customer_id = ? ORDER BY id DESC LIMIT 1`
	err := app.Repo.Connection().QueryRow(caseQuery, customerID).Scan(&caseID, &caseSerialNumber, &loanAmount, &totalInstallments)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Code: 404, Message: "找不到客戶案件記錄"})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Code: 500, Message: "查詢案件失敗", Errors: err.Error()})
		return
	}
	contractID := ""
	if caseSerialNumber.Valid {
		contractID = caseSerialNumber.String
	}

	// 3. 查詢該案件已繳期數
	var paidInstallments int
	invoiceQuery := `SELECT COUNT(*) FROM invoice WHERE case_id = ? AND invoice_status = 1`
	err = app.Repo.Connection().QueryRow(invoiceQuery, caseID).Scan(&paidInstallments)
	if err != nil && err != sql.ErrNoRows {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Code: 500, Message: "查詢已繳期數失敗", Errors: err.Error()})
		return
	}

	// 4. 組合回傳資料
	data := gin.H{
		"contract_id":        contractID,
		"loan_amount":        loanAmount.Int64,
		"paid_installments":  paidInstallments,
		"total_installments": totalInstallments.Int64,
	}
	c.JSON(http.StatusOK, dto.SuccessResponse{Code: 200, Data: data})
}

func (app *application) getInvoiceList(c *gin.Context) {
	// 1. 從 Context 拿 customerID
	cidAny, exists := c.Get("customer_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Code: 401, Message: "請先登入"})
		return
	}
	customerID := cidAny.(int)

	// 2. 綁定分頁參數
	var req struct {
		Page     int    `form:"page" binding:"required,min=1"`
		PageSize int    `form:"page_size" binding:"required,min=1,max=100"`
		Mode     *int   `form:"mode"`     // 可選參數，缺省不過濾
		OrderBy  string `form:"order_by"` // 可選參數，預設 desc
	}
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: 40001, Message: "查詢參數錯誤", Errors: err.Error()})
		return
	}
	offset := (req.Page - 1) * req.PageSize

	// 驗證並設定預設值
	if req.OrderBy == "" {
		req.OrderBy = "desc" // 預設使用降序（最新在前）
	}
	if req.OrderBy != "asc" && req.OrderBy != "desc" {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Code: 40001, Message: "order_by 參數只能是 asc 或 desc"})
		return
	}

	// 3. 呼叫帶 customer 過濾的 Repository
	result, err := app.Repo.QueryInvoiceListByCustomer(context.Background(), customerID, req.Mode, offset, req.PageSize, req.OrderBy)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Code: 50001, Message: "無法取得帳單列表", Errors: err.Error()})
		return
	}

	// 4. 處理 items 欄位補齊
	items := make([]gin.H, 0, len(result.Items))
	for _, it := range result.Items {
		item := gin.H{
			"invoice_id":         it.ID,
			"case_serial_number": it.CaseSerialNumber,
			"billing_month":      it.BillingMonth,
			"status":             it.Status,
			"installment":        it.Installment,
			"principal":          it.Principal,
			"interest":           it.Interest,
			"amount_received":    it.AmountReceived,
			"late_fee":           it.LateFee,
			"customer_name":      it.CustomerName,
			"customer_id":        it.CustomerID,
			"department_name":    it.DepartmentName,
			"amount_due":         it.AmountDue,
			"due_date":           it.DueDate,
			"staff_name":         it.StaffName,
			"staff_id":           it.StaffID,
		}
		if it.PaymentDate != nil {
			item["payment_date"] = *it.PaymentDate
		}
		items = append(items, item)
	}
	c.JSON(http.StatusOK, dto.SuccessResponse{
		Data: gin.H{
			"total": result.Total,
			"items": items,
		},
	})
}

func (app *application) getInvoiceDetail(c *gin.Context) {
	// 1. 讀取 path 參數
	idStr := c.Param("invoiceId")
	invoiceID, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40002,
			Message: "invoiceId 參數錯誤",
			Errors:  err.Error(),
		})
		return
	}

	// 2. 取出單筆資料
	detail, exists, err := app.Repo.QueryInvoiceByID(invoiceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50002,
			Message: "無法取得帳單詳情",
			Errors:  err.Error(),
		})
		return
	}
	if !exists {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Code:    40402,
			Message: "找不到該筆帳單",
		})
		return
	}

	// 3. 回傳
	c.JSON(http.StatusOK, dto.SuccessResponse{
		Code: 200,
		Data: detail,
	})
}
