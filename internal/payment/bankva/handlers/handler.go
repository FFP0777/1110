package handlers

import (
	"context"
	"database/sql"
	"net/http"
	"strconv"

	"lightpay-backend/internal/payment/bankva/client"
	"lightpay-backend/internal/payment/bankva/models"
	"lightpay-backend/internal/payment/bankva/service"

	"github.com/gin-gonic/gin"
)

// VirtualAccountHandler 虛擬帳號 Handler
type VirtualAccountHandler struct {
	vaService *service.VirtualAccountService
	crypto    client.CryptoInterface // 加密工具（用於 Webhook 回應簽章）
	keySN     string                 // 金鑰序號
	db        *sql.DB                // 資料庫連線（用於查詢 case_id）
}

// NewVirtualAccountHandler 建立 Handler
func NewVirtualAccountHandler(vaService *service.VirtualAccountService, db *sql.DB) *VirtualAccountHandler {
	return &VirtualAccountHandler{
		vaService: vaService,
		crypto:    nil, // 待注入
		keySN:     "",  // 待設定
		db:        db,  // 注入資料庫連線
	}
}

// SetCrypto 設定加密工具（可選）
func (h *VirtualAccountHandler) SetCrypto(crypto client.CryptoInterface, keySN string) {
	h.crypto = crypto
	h.keySN = keySN
}

// getCaseIDByContractID 透過 contract_id 查詢 case_id
func (h *VirtualAccountHandler) getCaseIDByContractID(ctx context.Context, contractID int) (*int, error) {
	var caseID sql.NullInt64
	query := "SELECT id FROM cases WHERE contract_id = ?"

	err := h.db.QueryRowContext(ctx, query, contractID).Scan(&caseID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // 沒找到對應的 case
		}
		return nil, err
	}

	if !caseID.Valid {
		return nil, nil
	}

	id := int(caseID.Int64)
	return &id, nil
}

// RegisterVirtualAccountRequest API 請求結構
type RegisterVirtualAccountRequest struct {
	VirtualAccount string `json:"virtual_account" binding:"required,len=16"`   // 虛擬帳號（16碼）
	CheckRepeat    string `json:"check_repeat" binding:"required,oneof=Y N"`   // 是否可重複入帳
	CheckSingle    string `json:"check_single" binding:"required,oneof=Y N"`   // 是否檢核單筆金額
	SingleLimit    string `json:"single_limit" binding:"required"`             // 單筆金額限制
	CheckTotal     string `json:"check_total" binding:"required,oneof=Y N"`    // 是否檢核總金額
	TotalLimit     string `json:"total_limit" binding:"required"`              // 總金額限制
	CheckDeadline  string `json:"check_deadline" binding:"required,oneof=Y N"` // 是否檢核付款期限
	Deadline       string `json:"deadline" binding:"required,len=12"`          // 付款期限 (YYYYMMDDhhmm)
	RecycleDate    string `json:"recycle_date" binding:"required,len=8"`       // 回收日期 (YYYYMMDD)
}

// RegisterVirtualAccount 註冊虛擬帳號
// POST /contracts/:id/virtual-account
func (h *VirtualAccountHandler) RegisterVirtualAccount(c *gin.Context) {
	// 取得 Contract ID
	contractIDStr := c.Param("id")
	contractID, err := strconv.Atoi(contractIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid contract id"})
		return
	}

	// 解析請求
	var req RegisterVirtualAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// ⭐ 查詢對應的 case_id（方案 2 的核心）
	caseID, err := h.getCaseIDByContractID(c.Request.Context(), contractID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query case_id"})
		return
	}
	// 注意：caseID 可能為 nil（contract 還沒關聯到 case）

	// 呼叫 Service
	serviceReq := &service.RegisterVirtualAccountRequest{
		ContractID:     &contractID,
		CaseID:         caseID, // ⭐ 傳入查詢到的 case_id
		VirtualAccount: req.VirtualAccount,
		CheckRepeat:    req.CheckRepeat,
		CheckSingle:    req.CheckSingle,
		SingleLimit:    req.SingleLimit,
		CheckTotal:     req.CheckTotal,
		TotalLimit:     req.TotalLimit,
		CheckDeadline:  req.CheckDeadline,
		Deadline:       req.Deadline,
		RecycleDate:    req.RecycleDate,
	}

	va, err := h.vaService.RegisterVirtualAccount(c.Request.Context(), serviceReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":         "virtual account registered successfully",
		"virtual_account": va.VirtualAccount,
		"uuid":            va.UUID,
		"status":          va.Status,
		"case_id":         caseID, // ⭐ 回傳 case_id 給前端確認
	})
}

// CancelVirtualAccount 註銷虛擬帳號
// DELETE /contracts/:id/virtual-account
func (h *VirtualAccountHandler) CancelVirtualAccount(c *gin.Context) {
	// 取得 Contract ID
	contractIDStr := c.Param("id")
	contractID, err := strconv.Atoi(contractIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid contract id"})
		return
	}

	// 查詢虛擬帳號
	va, err := h.vaService.GetVirtualAccountByContract(c.Request.Context(), contractID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "virtual account not found"})
		return
	}

	// 註銷
	if err := h.vaService.CancelVirtualAccount(c.Request.Context(), va.VirtualAccount); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "virtual account cancelled successfully",
	})
}

// GetVirtualAccount 查詢虛擬帳號
// GET /contracts/:id/virtual-account
func (h *VirtualAccountHandler) GetVirtualAccount(c *gin.Context) {
	// 取得 Contract ID
	contractIDStr := c.Param("id")
	contractID, err := strconv.Atoi(contractIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid contract id"})
		return
	}

	// 查詢虛擬帳號
	va, err := h.vaService.GetVirtualAccountByContract(c.Request.Context(), contractID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "virtual account not found"})
		return
	}

	c.JSON(http.StatusOK, va)
}

// GetPayments 查詢繳款記錄
// GET /contracts/:id/payments
func (h *VirtualAccountHandler) GetPayments(c *gin.Context) {
	// 取得 Contract ID
	contractIDStr := c.Param("id")
	contractID, err := strconv.Atoi(contractIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid contract id"})
		return
	}

	// 查詢繳款記錄
	payments, err := h.vaService.GetPaymentsByContract(c.Request.Context(), contractID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"payments": payments,
		"count":    len(payments),
	})
}

// HandlePaymentNotification 處理繳款通知 Webhook
// POST /webhooks/bankva/payment
func (h *VirtualAccountHandler) HandlePaymentNotification(c *gin.Context) {
	// 直接解析繳款通知資料（測試環境不使用 BaseRequest 包裝）
	var notification models.PaymentNotificationData
	if err := c.ShouldBindJSON(&notification); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid notification data", "details": err.Error()})
		return
	}

	// TODO: 驗證板信發來的 SHA-256 和簽章（需要加密工具）

	// 處理繳款通知
	if err := h.vaService.ProcessPaymentNotification(c.Request.Context(), &notification); err != nil {
		// 回應失敗（但仍回傳 200，避免板信重試）
		response := models.PaymentNotificationResponse{
			ReturnCode: "9999",
			ReturnMsg:  err.Error(),
			UUID:       notification.UUID,
			VTACCT:     notification.VTACCT,
			KeySN:      h.keySN,
		}

		// 計算簽章和 SHA-256
		h.signPaymentResponse(&response)

		c.JSON(http.StatusOK, models.BaseResponse{
			Data:   response,
			SHA256: h.computePaymentResponseSHA256(&response),
		})
		return
	}

	// 回應成功
	response := models.PaymentNotificationResponse{
		ReturnCode: "0000",
		ReturnMsg:  "成功",
		UUID:       notification.UUID,
		VTACCT:     notification.VTACCT,
		KeySN:      h.keySN,
	}

	// 計算簽章和 SHA-256
	h.signPaymentResponse(&response)

	c.JSON(http.StatusOK, models.BaseResponse{
		Data:   response,
		SHA256: h.computePaymentResponseSHA256(&response),
	})
}

// signPaymentResponse 計算 Payment 回應的簽章
// 規格書：Sign = SHA256withRSA(ReturnCode + UUID + VTACCT)
func (h *VirtualAccountHandler) signPaymentResponse(resp *models.PaymentNotificationResponse) {
	if h.crypto == nil {
		resp.Sign = "" // 加密工具未注入
		return
	}

	// 按規格書固定順序：ReturnCode + UUID + VTACCT
	message := resp.ReturnCode + resp.UUID + resp.VTACCT
	sign, err := h.crypto.SignRSA(message)
	if err != nil {
		resp.Sign = ""
		return
	}
	resp.Sign = sign
}

// computePaymentResponseSHA256 計算 Payment 回應的 SHA-256
// 規格書：SHA-256 = HmacSHA256(ReturnCode + ReturnMsg + UUID + VTACCT + KeySN)
// 注意：不包含 Sign 欄位
func (h *VirtualAccountHandler) computePaymentResponseSHA256(resp *models.PaymentNotificationResponse) string {
	if h.crypto == nil {
		return "" // 加密工具未注入
	}

	// 按規格書固定順序：ReturnCode + ReturnMsg + UUID + VTACCT + KeySN
	message := resp.ReturnCode + resp.ReturnMsg + resp.UUID + resp.VTACCT + resp.KeySN
	return h.crypto.ComputeHmacSHA256(message)
}

// HandleBlockNotification 處理圈存通知 Webhook
// POST /webhooks/bankva/block
func (h *VirtualAccountHandler) HandleBlockNotification(c *gin.Context) {
	// 解析板信推送的資料
	var baseReq models.BaseRequest
	if err := c.ShouldBindJSON(&baseReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request format"})
		return
	}

	// 解析 Data
	var notification models.BlockAmountNotificationData
	if err := c.ShouldBindJSON(&notification); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid notification data"})
		return
	}

	// TODO: 驗證 SHA-256 和簽章（需要加密工具）

	// 處理圈存通知
	if err := h.vaService.ProcessBlockNotification(c.Request.Context(), &notification); err != nil {
		// 回應失敗（但仍回傳 200，避免板信重試）
		response := models.BlockAmountNotificationResponse{
			ReturnCode: "9999",
			ReturnMsg:  err.Error(),
			UUID:       notification.UUID,
			VTACCT:     notification.VTACCT,
			KeySN:      h.keySN,
		}

		// 計算簽章和 SHA-256
		h.signBlockResponse(&response)

		c.JSON(http.StatusOK, models.BaseResponse{
			Data:   response,
			SHA256: h.computeBlockResponseSHA256(&response),
		})
		return
	}

	// 回應成功
	response := models.BlockAmountNotificationResponse{
		ReturnCode: "0000",
		ReturnMsg:  "成功",
		UUID:       notification.UUID,
		VTACCT:     notification.VTACCT,
		KeySN:      h.keySN,
	}

	// 計算簽章和 SHA-256
	h.signBlockResponse(&response)

	c.JSON(http.StatusOK, models.BaseResponse{
		Data:   response,
		SHA256: h.computeBlockResponseSHA256(&response),
	})
}

// signBlockResponse 計算 Block 回應的簽章
// 規格書：Sign = SHA256withRSA(ReturnCode + UUID + VTACCT)
func (h *VirtualAccountHandler) signBlockResponse(resp *models.BlockAmountNotificationResponse) {
	if h.crypto == nil {
		resp.Sign = "" // 加密工具未注入
		return
	}

	// 按規格書固定順序：ReturnCode + UUID + VTACCT
	message := resp.ReturnCode + resp.UUID + resp.VTACCT
	sign, err := h.crypto.SignRSA(message)
	if err != nil {
		resp.Sign = ""
		return
	}
	resp.Sign = sign
}

// computeBlockResponseSHA256 計算 Block 回應的 SHA-256
// 規格書：SHA-256 = HmacSHA256(ReturnCode + ReturnMsg + UUID + VTACCT + KeySN)
// 注意：不包含 Sign 欄位
func (h *VirtualAccountHandler) computeBlockResponseSHA256(resp *models.BlockAmountNotificationResponse) string {
	if h.crypto == nil {
		return "" // 加密工具未注入
	}

	// 按規格書固定順序：ReturnCode + ReturnMsg + UUID + VTACCT + KeySN
	message := resp.ReturnCode + resp.ReturnMsg + resp.UUID + resp.VTACCT + resp.KeySN
	return h.crypto.ComputeHmacSHA256(message)
}
