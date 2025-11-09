package handlers

import (
	"net/http"
	"strconv"
	"time"

	"lightpay-backend/internal/payment/bankva/allocation"

	"github.com/gin-gonic/gin"
)

// AllocationHandler 還款分配處理器
type AllocationHandler struct {
	allocationService *allocation.AllocationService
}

// NewAllocationHandler 建立還款分配處理器
func NewAllocationHandler(allocationService *allocation.AllocationService) *AllocationHandler {
	return &AllocationHandler{
		allocationService: allocationService,
	}
}

// SimulatePayment 模擬繳款並自動分配
// POST /api/v1/cases/:case_id/simulate-payment
func (h *AllocationHandler) SimulatePayment(c *gin.Context) {
	// 取得 Case ID
	caseIDStr := c.Param("case_id")
	caseID, err := strconv.Atoi(caseIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid case id"})
		return
	}

	// 解析請求
	var req struct {
		Amount float64 `json:"amount" binding:"required"` // 繳款金額
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 執行還款分配
	allocationReq := &allocation.AllocationRequest{
		CaseID:        caseID,
		PaymentAmount: req.Amount,
		PaymentDate:   time.Now(),
		PaymentID:     0, // 模擬時不需要 PaymentID
	}

	result, err := h.allocationService.AllocatePayment(c.Request.Context(), allocationReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 回傳分配結果
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Payment allocated successfully",
		"data":    result,
	})
}

// GetUnpaidInvoices 查詢未繳清的發票
// GET /api/v1/cases/:case_id/unpaid-invoices
func (h *AllocationHandler) GetUnpaidInvoices(c *gin.Context) {
	caseIDStr := c.Param("case_id")
	caseID, err := strconv.Atoi(caseIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid case id"})
		return
	}

	invoices, err := h.allocationService.GetUnpaidInvoices(c.Request.Context(), caseID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"count":   len(invoices),
		"data":    invoices,
	})
}

// GetInvoiceSummary 查詢發票摘要
// GET /api/v1/cases/:case_id/invoice-summary
func (h *AllocationHandler) GetInvoiceSummary(c *gin.Context) {
	caseIDStr := c.Param("case_id")
	caseID, err := strconv.Atoi(caseIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid case id"})
		return
	}

	summary, err := h.allocationService.GetInvoiceSummary(c.Request.Context(), caseID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    summary,
	})
}
