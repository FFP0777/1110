package handlers

import (
	"lightpay-backend/internal/application/dto"
	"lightpay-backend/internal/application/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CustomerHandler struct {
	customerService *service.CustomerService
}

func NewCustomerHandler(customerService *service.CustomerService) *CustomerHandler {
	return &CustomerHandler{
		customerService: customerService,
	}
}

// GetCustomerList 取得客戶列表 GET /api/v1/customers
func (h *CustomerHandler) GetCustomerList(c *gin.Context) {
	var req struct {
		Page int `form:"page" binding:"required"`
		Size int `form:"page_size" binding:"required"`
	}
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40001,
			Message: "查詢參數格式錯誤",
			Errors:  err.Error(),
		})
		return
	}

	offset := (req.Page - 1) * req.Size
	result, err := h.customerService.QueryCustomerList(c.Request.Context(), offset, req.Size)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50001,
			Message: "無法取得客戶列表",
			Errors:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Data: gin.H{
			"total": result.Total,
			"items": result.Items,
		},
	})
}

// GetCustomerDetail 取得客戶詳情 GET /api/v1/customers/:customerId
func (h *CustomerHandler) GetCustomerDetail(c *gin.Context) {
	idStr := c.Param("customerId")
	customerID, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40002,
			Message: "customerId 參數錯誤",
			Errors:  err.Error(),
		})
		return
	}

	detail, err := h.customerService.GetCustomerByID(c.Request.Context(), customerID)
	if err != nil {
		// 檢查是否為找不到客戶的錯誤
		if err.Error() == "customer not found" {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{
				Code:    40402,
				Message: "找不到該客戶",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50002,
			Message: "無法取得客戶詳情",
			Errors:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Code: 200,
		Data: detail,
	})
}

// DeleteCustomer 刪除客戶 DELETE /api/v1/customers/:customerId
func (h *CustomerHandler) DeleteCustomer(c *gin.Context) {
	idStr := c.Param("customerId")
	customerID, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40002,
			Message: "無效的客戶 ID",
		})
		return
	}

	if err := h.customerService.DeleteCustomer(c.Request.Context(), customerID); err != nil {
		// 檢查是否為找不到客戶的錯誤
		if err.Error() == "customer not found" {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{
				Code:    40401,
				Message: "找不到此客戶",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50002,
			Message: "刪除客戶失敗",
			Errors:  err.Error(),
		})
		return
	}

	c.Status(http.StatusNoContent)
}
