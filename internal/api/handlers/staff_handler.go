package handlers

import (
	"lightpay-backend/internal/application/dto"
	"lightpay-backend/internal/application/service"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// StaffHandler 處理員工相關的 HTTP 請求
type StaffHandler struct {
	staffService *service.StaffService
}

// NewStaffHandler creates a new staff handler
func NewStaffHandler(staffService *service.StaffService) *StaffHandler {
	return &StaffHandler{staffService: staffService}
}

// CreateStaff handles staff creation
// @Summary Create staff
// @Tags Staff
// @Accept json
// @Produce json
// @Param request body dto.CreateStaffRequest true "Create staff request"
// @Success 200 {object} dto.SuccessResponse
// @Router /api/staffs [post]
func (h *StaffHandler) CreateStaff(c *gin.Context) {
	var req dto.CreateStaffRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40001,
			Message: "請求格式驗證失敗",
			Errors:  err.Error(),
		})
		return
	}

	// Debug log
	log.Printf("[CreateStaff] Request: StaffNo=%s, Name=%s, DeptID=%v, RoleID=%v, Phone=%s, Email=%s",
		req.StaffNo, req.Name, req.DepartmentID, req.RoleID, req.Phone, req.Email)

	staffID, err := h.staffService.CreateStaff(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50000,
			Message: "建立員工失敗",
			Errors:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Code:    201,
		Message: "帳號建立成功",
		Data: gin.H{
			"staff_id": staffID,
			"staff_no": req.StaffNo,
			"phone":    req.Phone,
		},
	})
}

// GetStaff handles retrieving staff by ID
// @Summary Get staff
// @Tags Staff
// @Produce json
// @Param id path int true "Staff ID"
// @Success 200 {object} dto.SuccessResponse
// @Router /api/staffs/{id} [get]
func (h *StaffHandler) GetStaff(c *gin.Context) {
	staffID, err := strconv.Atoi(c.Param("staffId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40001,
			Message: "staffId 格式錯誤",
			Errors:  err.Error(),
		})
		return
	}

	staff, err := h.staffService.GetStaffByID(c.Request.Context(), staffID)
	if err != nil {
		if err.Error() == "staff not found" {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{
				Code:    40401,
				Message: "找不到該員工",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50001,
			Message: "查詢員工失敗",
			Errors:  err.Error(),
		})
		return
	}
	if staff == nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Code:    40401,
			Message: "找不到該員工",
		})
		return
	}
	// items := []interface{}{}
	// if staff != nil {
	// 	items = append(items, staff)
	// }

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Code:    200,
		Message: "取得員工詳情成功",
		Data:    staff,
	})
}

// ListStaffs handles retrieving staff list
// @Summary List staffs
// @Tags Staff
// @Produce json
// @Param offset query int false "Offset"
// @Param limit query int false "Limit"
// @Success 200 {object} dto.SuccessResponse
// @Router /api/staffs [get]
func (h *StaffHandler) ListStaffs(c *gin.Context) {
	offset, err := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40001,
			Message: "查詢參數格式錯誤",
			Errors:  err.Error(),
		})
		return
	}
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40001,
			Message: "查詢參數格式錯誤",
			Errors:  err.Error(),
		})
		return
	}

	staffs, err := h.staffService.QueryStaffList(c.Request.Context(), offset, limit, nil, nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50001,
			Message: "無法取得員工列表",
			Errors:  err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"items": staffs.Items,
			"total": staffs.Total,
		},
	})
}

// UpdateStaff handles staff update
// @Summary Update staff
// @Tags Staff
// @Accept json
// @Produce json
// @Param id path int true "Staff ID"
// @Param request body dto.UpdateStaffReq true "Update staff request"
// @Success 200 {object} dto.SuccessResponse
// @Router /api/staffs/{id} [put]
func (h *StaffHandler) UpdateStaff(c *gin.Context) {
	staffID, err := strconv.Atoi(c.Param("staffId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40001,
			Message: "staffId 格式錯誤",
			Errors:  "invalid staffId",
		})
		return
	}

	var req dto.UpdateStaffReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40002,
			Message: "參數錯誤",
			Errors:  err.Error(),
		})
		return
	}

	if err := h.staffService.UpdateStaff(c.Request.Context(), staffID, &req); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50001,
			Message: "更新員工資料失敗",
			Errors:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Code:    200,
		Message: "員工資料更新成功",
	})
}

// DeleteStaff handles staff deletion
// @Summary Delete staff
// @Tags Staff
// @Produce json
// @Param id path int true "Staff ID"
// @Success 200 {object} dto.SuccessResponse
// @Router /api/staffs/{id} [delete]
func (h *StaffHandler) DeleteStaff(c *gin.Context) {
	staffID, err := strconv.Atoi(c.Param("staffId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40001,
			Message: "staffId 格式錯誤",
			Errors:  err.Error(),
		})
		return
	}

	if err := h.staffService.DeleteStaff(c.Request.Context(), staffID); err != nil {
		if err.Error() == "staff not found" {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{
				Code:    40401,
				Message: "找不到該員工",
				Errors:  err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50001,
			Message: "刪除員工失敗",
			Errors:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusNoContent, dto.SuccessResponse{
		Code:    204,
		Message: "成功刪除",
	})
}
