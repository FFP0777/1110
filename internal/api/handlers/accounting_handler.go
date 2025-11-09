package handlers

import (
	"net/http"
	"strings"
	"time"

	"lightpay-backend/internal/application/dto"
	"lightpay-backend/internal/application/service"

	"github.com/gin-gonic/gin"
)

type AccountingHandler struct {
	accountingService *service.AccountingService
}

func NewAccountingHandler(accountingService *service.AccountingService) *AccountingHandler {
	return &AccountingHandler{
		accountingService: accountingService,
	}
}

// GetAccountingInvoiceList 取得會計發票列表
// @Summary 取得會計發票列表
// @Tags Accounting
// @Accept json
// @Produce json
// @Success 200 {object} dto.AccountingInvoiceResponse
// @Router /accounting/invoices [get]
func (h *AccountingHandler) GetAccountingInvoiceList(c *gin.Context) {
	var req dto.AccountingInvoiceRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40001,
			Message: "查詢參數格式錯誤",
			Errors:  err.Error(),
		})
		return
	}

	// 設定預設值
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Size <= 0 {
		req.Size = 100000
	}

	offset := (req.Page - 1) * req.Size

	// 解析 due_ym 或 billing_month
	yearMonthStr := req.BillingMonth
	if yearMonthStr == "" {
		yearMonthStr = req.DueYM
	}

	dueStart, dueEnd, err := parseYearMonthToRange(yearMonthStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40002,
			Message: "due_ym/billing_month 格式需 YYYY-MM 或 YYYY/MM",
			Errors:  err.Error(),
		})
		return
	}

	// 解析 payment_date 起訖
	var payStartPtr, payEndPtr *time.Time
	if strings.TrimSpace(req.PayStart) != "" {
		t, err := time.ParseInLocation("2006-01-02", req.PayStart, time.Local)
		if err != nil {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{
				Code:    40003,
				Message: "payment_date_start 格式需 YYYY-MM-DD",
				Errors:  err.Error(),
			})
			return
		}
		payStartPtr = &t
	}
	if strings.TrimSpace(req.PayEnd) != "" {
		t, err := time.ParseInLocation("2006-01-02", req.PayEnd, time.Local)
		if err != nil {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{
				Code:    40004,
				Message: "payment_date_end 格式需 YYYY-MM-DD",
				Errors:  err.Error(),
			})
			return
		}
		payEndPtr = &t
	}

	orderBy := "DESC"
	if strings.EqualFold(req.OrderBy, "asc") {
		orderBy = "ASC"
	}

	filter := dto.AccountingInvoiceFilter{
		CustomerName:     strings.TrimSpace(req.CustomerName),
		CaseSerialNumber: strings.TrimSpace(req.CaseSerialNumber),
		DepartmentID:     req.DepartmentID,
		ProjectID:        req.ProjectID,
		InvoiceStatus:    req.InvoiceStatus,
		DueStart:         dueStart,
		DueEnd:           dueEnd,
		PayStart:         payStartPtr,
		PayEnd:           payEndPtr,
	}

	result, err := h.accountingService.GetAccountingInvoiceList(offset, req.Size, filter, orderBy)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50001,
			Message: "無法取得帳單列表",
			Errors:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Code: 200,
		Data: result,
	})
}

// GetAccountingCaseList 取得會計案件列表
// @Summary 取得會計案件列表
// @Tags Accounting
// @Accept json
// @Produce json
// @Success 200 {object} dto.AccountingCaseResponse
// @Router /accounting/cases [get]
func (h *AccountingHandler) GetAccountingCaseList(c *gin.Context) {
	var req dto.AccountingCaseRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40001,
			Message: "查詢參數格式錯誤",
			Errors:  err.Error(),
		})
		return
	}

	// 設定預設值
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Size <= 0 {
		req.Size = 100000
	}

	offset := (req.Page - 1) * req.Size

	// 解析日期
	var disbStartPtr, disbEndPtr *time.Time
	if strings.TrimSpace(req.DisbStart) != "" {
		t, err := time.ParseInLocation("2006-01-02", req.DisbStart, time.Local)
		if err != nil {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{
				Code:    40002,
				Message: "disbursement_date_start 格式需 YYYY-MM-DD",
				Errors:  err.Error(),
			})
			return
		}
		disbStartPtr = &t
	}
	if strings.TrimSpace(req.DisbEnd) != "" {
		t, err := time.ParseInLocation("2006-01-02", req.DisbEnd, time.Local)
		if err != nil {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{
				Code:    40003,
				Message: "disbursement_date_end 格式需 YYYY-MM-DD",
				Errors:  err.Error(),
			})
			return
		}
		disbEndPtr = &t
	}

	orderBy := "DESC"
	if strings.EqualFold(req.OrderBy, "asc") {
		orderBy = "ASC"
	}

	filter := dto.AccountingCaseFilter{
		CustomerName: strings.TrimSpace(req.CustomerName),
		CaseSerial:   strings.TrimSpace(req.CaseSerial),
		DepartmentID: req.DepartmentID,
		DisbStart:    disbStartPtr,
		DisbEnd:      disbEndPtr,
	}

	result, err := h.accountingService.GetAccountingCaseList(offset, req.Size, filter, orderBy)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50001,
			Message: "無法取得案件列表",
			Errors:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Code: 200,
		Data: result,
	})
}

// GetDepartmentSummary 取得部門摘要統計
// @Summary 取得部門摘要統計
// @Tags Accounting
// @Accept json
// @Produce json
// @Success 200 {object} dto.DepartmentSummaryResponse
// @Router /accounting/departments [get]
func (h *AccountingHandler) GetDepartmentSummary(c *gin.Context) {
	var req dto.DepartmentSummaryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40001,
			Message: "查詢參數格式錯誤",
			Errors:  err.Error(),
		})
		return
	}

	// 設定預設值
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Size <= 0 {
		req.Size = 100000
	}

	offset := (req.Page - 1) * req.Size

	var startPtr, endPtr *time.Time
	if strings.TrimSpace(req.StartDate) != "" {
		t, err := time.ParseInLocation("2006-01-02", req.StartDate, time.Local)
		if err != nil {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{
				Code:    40002,
				Message: "start_date 格式需 YYYY-MM-DD",
				Errors:  err.Error(),
			})
			return
		}
		startPtr = &t
	}
	if strings.TrimSpace(req.EndDate) != "" {
		t, err := time.ParseInLocation("2006-01-02", req.EndDate, time.Local)
		if err != nil {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{
				Code:    40003,
				Message: "end_date 格式需 YYYY-MM-DD",
				Errors:  err.Error(),
			})
			return
		}
		endPtr = &t
	}

	filter := dto.DepartmentSummaryFilter{
		DisbStart: startPtr,
		DisbEnd:   endPtr,
	}

	result, err := h.accountingService.GetDepartmentSummary(offset, req.Size, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50001,
			Message: "無法取得部門摘要",
			Errors:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Code: 200,
		Data: result,
	})
}

// GetDepartmentJointSummary 取得部門聯合統計
// @Summary 取得部門聯合統計
// @Tags Accounting
// @Accept json
// @Produce json
// @Success 200 {object} dto.DepartmentJointResponse
// @Router /accounting/departments/joint [get]
func (h *AccountingHandler) GetDepartmentJointSummary(c *gin.Context) {
	var req dto.DepartmentJointRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40001,
			Message: "查詢參數格式錯誤",
			Errors:  err.Error(),
		})
		return
	}

	var startPtr, endPtr *time.Time
	if strings.TrimSpace(req.StartDate) != "" {
		t, err := time.ParseInLocation("2006-01-02", req.StartDate, time.Local)
		if err != nil {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{
				Code:    40002,
				Message: "start_date 格式需 YYYY-MM-DD",
				Errors:  err.Error(),
			})
			return
		}
		startPtr = &t
	}
	if strings.TrimSpace(req.EndDate) != "" {
		t, err := time.ParseInLocation("2006-01-02", req.EndDate, time.Local)
		if err != nil {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{
				Code:    40003,
				Message: "end_date 格式需 YYYY-MM-DD",
				Errors:  err.Error(),
			})
			return
		}
		endPtr = &t
	}

	filter := dto.DepartmentJointFilter{
		DisbStart: startPtr,
		DisbEnd:   endPtr,
	}

	items, err := h.accountingService.GetDepartmentJointSummary(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50001,
			Message: "無法取得部門聯合統計",
			Errors:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Code: 200,
		Data: gin.H{
			"items": items, // 不做分頁，全部回傳
		},
	})
}

// GetDepartmentNPL 取得部門NPL報表
// @Summary 取得部門NPL報表
// @Tags Accounting
// @Accept json
// @Produce json
// @Success 200 {object} dto.DepartmentNPLResponse
// @Router /accounting/departments/NPL [get]
func (h *AccountingHandler) GetDepartmentNPL(c *gin.Context) {
	result, err := h.accountingService.GetDepartmentNPL()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50001,
			Message: "無法取得部門 NPL 報表",
			Errors:  err.Error(),
		})
		return
	}
	if result.Items == nil {
		result.Items = []dto.DepartmentNPLItem{}
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Code: 200,
		Data: gin.H{
			"items": result.Items,
		},
	})
}
