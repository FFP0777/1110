package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"lightpay-backend/internal/application/dto"
	"lightpay-backend/internal/application/service"

	"github.com/gin-gonic/gin"
)

type InvoiceHandler struct {
	invoiceService *service.InvoiceService
}

func NewInvoiceHandler(invoiceService *service.InvoiceService) *InvoiceHandler {
	return &InvoiceHandler{
		invoiceService: invoiceService,
	}
}

// GetInvoiceList 取得發票列表
// @Summary 取得發票列表
// @Tags Invoice
// @Accept json
// @Produce json
// @Param page query int false "頁碼"
// @Param page_size query int false "每頁筆數"
// @Param order_by query string false "排序方式 (asc/desc)"
// @Success 200 {object} dto.InvoiceListResponse
// @Router /invoices [get]
func (h *InvoiceHandler) GetInvoiceList(c *gin.Context) {
	var req dto.InvoiceListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    40001,
			"message": "查詢參數格式錯誤",
			"errors":  err.Error(),
		})
		return
	}

	// 設置預設值
	var offset, size int
	if req.Page > 0 && req.Size > 0 {
		offset = (req.Page - 1) * req.Size
		size = req.Size
	} else {
		offset = 0
		size = 10000 // 不分頁時取所有資料
	}

	orderBy := "ASC"
	if strings.EqualFold(req.OrderBy, "desc") {
		orderBy = "DESC"
	}

	// 解析日期範圍
	var dueStart, dueEnd *time.Time
	var err error

	if req.DueDateStart != "" || req.DueDateEnd != "" {
		// 處理 due_date_start
		if req.DueDateStart != "" {
			t1, err1 := time.ParseInLocation("2006-01-02", req.DueDateStart, time.Local)
			if err1 != nil {
				c.JSON(http.StatusBadRequest, gin.H{
					"code":    40003,
					"message": "due_date_start 格式需 YYYY-MM-DD",
					"errors":  "start: " + err1.Error(),
				})
				return
			}
			startOfDay := time.Date(t1.Year(), t1.Month(), t1.Day(), 0, 0, 0, 0, time.Local)
			dueStart = &startOfDay
		}

		// 處理 due_date_end
		if req.DueDateEnd != "" {
			t2, err2 := time.ParseInLocation("2006-01-02", req.DueDateEnd, time.Local)
			if err2 != nil {
				c.JSON(http.StatusBadRequest, gin.H{
					"code":    40003,
					"message": "due_date_end 格式需 YYYY-MM-DD",
					"errors":  "end: " + err2.Error(),
				})
				return
			}
			endOfDay := time.Date(t2.Year(), t2.Month(), t2.Day(), 23, 59, 59, 999999999, time.Local)
			dueEnd = &endOfDay
		}
	} else {
		// fallback 用 billing_month
		dueStart, dueEnd, err = parseYearMonthToRange(req.BillingMonth)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":    40002,
				"message": "billing_month 格式需 YYYY-MM 或 YYYY/MM",
				"errors":  err.Error(),
			})
			return
		}
	}

	// 構建過濾條件
	filter := dto.InvoiceListFilter{
		CaseID:        req.CaseID,
		CaseSerial:    strings.TrimSpace(req.CaseSerial),
		CustomerName:  strings.TrimSpace(req.CustomerName),
		ProjectID:     req.ProjectID,
		CaseStatus:    req.CaseStatus,
		DepartmentID:  req.DepartmentID,
		SalesID:       req.SalesID,
		StaffID:       req.StaffID,
		InvoiceStatus: req.InvoiceStatus,
		StatusMode:    req.StatusMode,
		DueStart:      dueStart,
		DueEnd:        dueEnd,
	}

	// 調用服務層
	result, err := h.invoiceService.GetInvoiceList(offset, size, filter, orderBy)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    50001,
			"message": "無法取得帳單列表",
			"errors":  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		// "code": 200,
		"data": result,
	})
}

// GetInvoiceDetail 取得發票詳情
// @Summary 取得發票詳情
// @Tags Invoice
// @Accept json
// @Produce json
// @Param invoiceId path int true "發票ID"
// @Success 200 {object} dto.InvoiceDetailResponse
// @Router /invoices/{invoiceId} [get]
func (h *InvoiceHandler) GetInvoiceDetail(c *gin.Context) {
	idStr := c.Param("invoiceId")
	invoiceID, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    40002,
			"message": "invoiceId 參數錯誤",
			"errors":  err.Error(),
		})
		return
	}

	detail, exists, err := h.invoiceService.GetInvoiceDetail(invoiceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    50002,
			"message": "無法取得帳單詳情",
			"errors":  err.Error(),
		})
		return
	}

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    40402,
			"message": "找不到該筆帳單",
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Code: 200,
		Data: detail,
	})
}

// UpdateInvoicePayment 更新發票付款
// @Summary 更新發票付款
// @Tags Invoice
// @Accept json
// @Produce json
// @Param id path int true "發票ID"
// @Param request body dto.UpdateInvoicePaymentRequest true "付款資訊"
// @Success 200 {object} map[string]interface{}
// @Router /invoices/{id}/payment [put]
func (h *InvoiceHandler) UpdateInvoicePayment(c *gin.Context) {
	idParam := c.Param("id")
	invoiceID, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    40003,
			"message": "無效的帳單 ID",
		})
		return
	}

	var req dto.UpdateInvoicePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    40004,
			"message": "輸入參數錯誤",
			"errors":  err.Error(),
		})
		return
	}

	updated, err := h.invoiceService.UpdateInvoicePayment(invoiceID, req.AmountReceived, req.PaymentDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    50002,
			"message": "更新帳單失敗",
			"errors":  err.Error(),
		})
		return
	}

	if !updated {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    40402,
			"message": "找不到此帳單",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    204,
		"message": "更新成功",
		"data": gin.H{
			"invoice_id": invoiceID,
		},
	})
}

// parseYearMonthToRange 解析年月到時間範圍
// 允許 YYYY-MM 或 YYYY/MM；回傳 [當月1號, 次月1號)
func parseYearMonthToRange(ym string) (*time.Time, *time.Time, error) {
	ym = strings.TrimSpace(ym)
	if ym == "" {
		return nil, nil, nil
	}
	ym = strings.ReplaceAll(ym, "/", "-")
	t, err := time.ParseInLocation("2006-01", ym, time.Local)
	if err != nil {
		return nil, nil, err
	}
	start := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.Local)
	end := start.AddDate(0, 1, 0) // 次月一號（不含）
	return &start, &end, nil
}
