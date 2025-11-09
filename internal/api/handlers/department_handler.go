package handlers

import (
	"lightpay-backend/internal/application/dto"
	"lightpay-backend/internal/application/service"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type DepartmentHandler struct {
	deptService *service.DepartmentService
}

func NewDepartmentHandler(deptService *service.DepartmentService) *DepartmentHandler {
	return &DepartmentHandler{
		deptService: deptService,
	}
}

// GetDepartmentList 取得部門列表 GET /api/v1/departments
func (h *DepartmentHandler) GetDepartmentList(c *gin.Context) {
	list, err := h.deptService.QueryDepartmentList(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50001,
			Message: "無法取得單位列表",
			Errors:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Code:    200,
		Message: "取得單位詳情成功",
		Data:    list,
	})
}

// CreateDepartment 創建部門 POST /api/v1/departments
func (h *DepartmentHandler) CreateDepartment(c *gin.Context) {
	var req dto.CreateDepartmentReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40001,
			Message: "參數錯誤",
			Errors:  err.Error(),
		})
		return
	}

	deptID, err := h.deptService.CreateDepartment(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50001,
			Message: "創建部門失敗",
			Errors:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"code":    201,
		"message": "單位創建成功",
		"data": gin.H{
			"department_id": deptID,
		},
	})
}

// GetDepartmentDetail 取得部門詳情 GET /api/v1/departments/:deptId
func (h *DepartmentHandler) GetDepartmentDetail(c *gin.Context) {
	deptIDStr := c.Param("deptId")
	deptID, err := strconv.Atoi(deptIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40001,
			Message: "deptId 格式錯誤",
			Errors:  err.Error(),
		})
		return
	}

	dept, err := h.deptService.QueryDepartmentByID(c.Request.Context(), deptID)
	if err != nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Code:    40401,
			Message: "找不到該單位",
			// Errors:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Code:    200,
		Message: "取得單位詳情成功",
		Data:    dept,
	})
}

// UpdateDepartment 更新部門 PUT /api/v1/departments/:deptId
func (h *DepartmentHandler) UpdateDepartment(c *gin.Context) {
	deptIDStr := c.Param("deptId")
	deptID, err := strconv.Atoi(deptIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40001,
			Message: "deptId 格式錯誤",
			Errors:  err.Error(),
		})
		return
	}

	var req dto.UpdateDepartmentReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40002,
			Message: "參數錯誤",
			Errors:  err.Error(),
		})
		return
	}

	if err := h.deptService.UpdateDepartment(c.Request.Context(), deptID, &req); err != nil {
		// 檢查是否為找不到單位的錯誤
		if strings.Contains(err.Error(), "找不到該單位") {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{
				Code:    40401,
				Message: "找不到該單位或無任何變更",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50001,
			Message: "更新部門失敗",
			Errors:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Code:    200,
		Message: "單位更新成功",
		Data:    gin.H{"department_id": deptID},
	})
}

// DeleteDepartment 刪除部門 DELETE /api/v1/departments/:deptId
func (h *DepartmentHandler) DeleteDepartment(c *gin.Context) {
	deptIDStr := c.Param("deptId")
	deptID, err := strconv.Atoi(deptIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40001,
			Message: "deptId 格式錯誤",
			Errors:  err.Error(),
		})
		return
	}

	if err := h.deptService.DeleteDepartment(c.Request.Context(), deptID); err != nil {
		// 檢查是否為外鍵約束錯誤
		if strings.Contains(err.Error(), "此單位仍被其他資料使用") {
			c.JSON(http.StatusConflict, dto.ErrorResponse{
				Code:    40901,
				Message: "此單位仍被其他資料使用，無法刪除",
			})
			return
		}
		// 檢查是否為找不到單位的錯誤
		if strings.Contains(err.Error(), "找不到該單位") {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{
				Code:    40401,
				Message: "找不到該單位",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50001,
			Message: "刪除部門失敗",
			Errors:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Code:    200,
		Message: "單位已刪除",
		Data:    gin.H{"department_id": deptID},
	})
}
