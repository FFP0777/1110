package handlers

import (
	"lightpay-backend/internal/application/dto"
	"lightpay-backend/internal/application/service"
	"lightpay-backend/internal/validator"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// RoleHandler 處理角色相關的 HTTP 請求
type RoleHandler struct {
	roleService *service.RoleService
}

// NewRoleHandler creates a new role handler
func NewRoleHandler(roleService *service.RoleService) *RoleHandler {
	return &RoleHandler{roleService: roleService}
}

// GetAllRoles handles retrieving all roles
// @Summary Get all roles
// @Tags Role
// @Produce json
// @Success 200 {object} dto.SuccessResponse
// @Router /api/roles [get]
func (h *RoleHandler) GetAllRoles(c *gin.Context) {
	roles, err := h.roleService.GetAllRoles(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "Failed to get roles",
			Errors:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Data: roles,
	})
}

// GetRole handles retrieving role by ID
// @Summary Get role
// @Tags Role
// @Produce json
// @Param id path int true "Role ID"
// @Success 200 {object} dto.SuccessResponse
// @Router /api/roles/{id} [get]
func (h *RoleHandler) GetRole(c *gin.Context) {
	roleID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    http.StatusBadRequest,
			Message: "Invalid role ID",
		})
		return
	}

	role, err := h.roleService.GetRoleByID(c.Request.Context(), roleID)
	if err != nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{
			Code:    http.StatusNotFound,
			Message: "Role not found",
			Errors:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Data: role,
	})
}

// CreateRole handles role creation
// @Summary Create role
// @Tags Role
// ==========================================
// 🚫 註釋：new/singda-backend 沒有 CreateRole API
// ==========================================
// // @Accept json
// // @Produce json
// // @Param request body dto.CreateRoleRequest true "Create role request"
// // @Success 200 {object} dto.SuccessResponse
// // @Router /api/roles [post]
// func (h *RoleHandler) CreateRole(c *gin.Context) {
// 	var req dto.CreateRoleRequest
// 	if err := c.ShouldBindJSON(&req); err != nil {
// 		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
// 			Code:    http.StatusBadRequest,
// 			Message: "Invalid request",
// 			Errors:  err.Error(),
// 		})
// 		return
// 	}

// 	roleID, err := h.roleService.CreateRole(c.Request.Context(), &req)
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
// 			Code:    http.StatusInternalServerError,
// 			Message: "Failed to create role",
// 			Errors:  err.Error(),
// 		})
// 		return
// 	}

// 	c.JSON(http.StatusOK, dto.SuccessResponse{
// 		Message: "Role created successfully",
// 		Data:    gin.H{"role_id": roleID},
// 	})
// }

// ==========================================
// 🚫 註釋：new/singda-backend 沒有 UpdateRole API（只有 PATCH policies）
// ==========================================
// // UpdateRole handles role update
// // @Summary Update role
// // @Tags Role
// // @Accept json
// // @Produce json
// // @Param id path int true "Role ID"
// // @Param request body dto.UpdateRoleRequest true "Update role request"
// // @Success 200 {object} dto.SuccessResponse
// // @Router /api/roles/{id} [put]
// func (h *RoleHandler) UpdateRole(c *gin.Context) {
// 	roleID, err := strconv.Atoi(c.Param("id"))
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
// 			Code:    http.StatusBadRequest,
// 			Message: "Invalid role ID",
// 		})
// 		return
// 	}

// 	var req dto.UpdateRoleRequest
// 	if err := c.ShouldBindJSON(&req); err != nil {
// 		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
// 			Code:    http.StatusBadRequest,
// 			Message: "Invalid request",
// 			Errors:  err.Error(),
// 		})
// 		return
// 	}

// 	if err := h.roleService.UpdateRole(c.Request.Context(), roleID, &req); err != nil {
// 		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
// 			Code:    http.StatusInternalServerError,
// 			Message: "Failed to update role",
// 			Errors:  err.Error(),
// 		})
// 		return
// 	}

// 	c.JSON(http.StatusOK, dto.SuccessResponse{
// 		Message: "Role updated successfully",
// 	})
// }

// ==========================================
// 🚫 註釋：new/singda-backend 沒有 DeleteRole API
// ==========================================
// // DeleteRole handles role deletion
// // @Summary Delete role
// // @Tags Role
// // @Produce json
// // @Param id path int true "Role ID"
// // @Success 200 {object} dto.SuccessResponse
// // @Router /api/roles/{id} [delete]
// func (h *RoleHandler) DeleteRole(c *gin.Context) {
// 	roleID, err := strconv.Atoi(c.Param("id"))
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
// 			Code:    http.StatusBadRequest,
// 			Message: "Invalid role ID",
// 		})
// 		return
// 	}

// 	if err := h.roleService.DeleteRole(c.Request.Context(), roleID); err != nil {
// 		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
// 			Code:    http.StatusInternalServerError,
// 			Message: "Failed to delete role",
// 			Errors:  err.Error(),
// 		})
// 		return
// 	}

// 	c.JSON(http.StatusOK, dto.SuccessResponse{
// 		Message: "Role deleted successfully",
// 	})
// }

// AssignRole handles role assignment
// @Summary Assign role to staff
// @Tags Role
// @Accept json
// @Produce json
// @Param request body dto.AssignRoleRequest true "Assign role request"
// @Success 200 {object} dto.SuccessResponse
// @Router /api/roles/assign [post]
func (h *RoleHandler) AssignRole(c *gin.Context) {
	var req dto.AssignRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    http.StatusBadRequest,
			Message: "Invalid request",
			Errors:  err.Error(),
		})
		return
	}

	if err := h.roleService.AssignRole(c.Request.Context(), &req); err != nil {
		// 檢查是否為重複分配錯誤
		errMsg := err.Error()
		if strings.Contains(errMsg, "已經擁有角色") {
			c.JSON(http.StatusConflict, dto.ErrorResponse{
				Code:    http.StatusConflict,
				Message: "Role already assigned",
				Errors:  errMsg,
			})
			return
		}

		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "Failed to assign role",
			Errors:  errMsg,
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Message: "角色分配成功",
		Data: gin.H{
			"staff_id": req.StaffID,
			"role_id":  req.RoleID,
		},
	})
}

// UnassignRole handles role unassignment
// @Summary Unassign role from staff
// @Tags Role
// @Accept json
// @Produce json
// @Param request body dto.UnassignRoleRequest true "Unassign role request"
// @Success 200 {object} dto.SuccessResponse
// @Router /api/roles/unassign [post]
func (h *RoleHandler) UnassignRole(c *gin.Context) {
	var req dto.UnassignRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    http.StatusBadRequest,
			Message: "Invalid request",
			Errors:  err.Error(),
		})
		return
	}

	if err := h.roleService.UnassignRole(c.Request.Context(), &req); err != nil {
		// 檢查是否為角色不存在錯誤
		errMsg := err.Error()
		if strings.Contains(errMsg, "沒有角色") {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{
				Code:    http.StatusNotFound,
				Message: "Role not found",
				Errors:  errMsg,
			})
			return
		}

		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "Failed to unassign role",
			Errors:  errMsg,
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Message: "角色取消分配成功",
		Data: gin.H{
			"staff_id": req.StaffID,
			"role_id":  req.RoleID,
		},
	})
}

// BatchAssignRoles handles batch role assignment
// @Summary Batch assign roles to staff
// @Tags Role
// @Accept json
// @Produce json
// @Param request body dto.BatchAssignRolesRequest true "Batch assign roles request"
// @Success 200 {object} dto.SuccessResponse
// @Router /api/roles/batch-assign [post]
func (h *RoleHandler) BatchAssignRoles(c *gin.Context) {
	var req dto.BatchAssignRolesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    http.StatusBadRequest,
			Message: "Invalid request",
			Errors:  err.Error(),
		})
		return
	}

	if err := h.roleService.BatchAssignRoles(c.Request.Context(), &req); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "Failed to batch assign roles",
			Errors:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Message: "批量分配角色成功",
		Data: gin.H{
			"staff_id": req.StaffID,
			"role_ids": req.RoleIDs,
		},
	})
}

// PatchRoleAbacPolicy 更新角色的 ABAC 策略 PATCH /api/v1/roles/:id/policies
func (h *RoleHandler) PatchRoleAbacPolicy(c *gin.Context) {
	idStr := c.Param("id")
	roleID, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40001,
			Message: "無效的角色編號",
			Errors:  err.Error(),
		})
		return
	}

	var req dto.UpdateRoleAbacPolicyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40002,
			Message: "參數錯誤",
			Errors:  err.Error(),
		})
		return
	}

	// 驗證 ABAC 策略格式
	if err := validator.ValidateAbacPolicies(req.AbacPolicies); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40003,
			Message: "ABAC策略格式錯誤",
			Errors:  err.Error(),
		})
		return
	}

	if err := h.roleService.UpdateRoleAbacPolicy(c.Request.Context(), roleID, req.AbacPolicies); err != nil {
		if err.Error() == "role not found" {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{
				Code:    40401,
				Message: "角色不存在",
				Errors:  err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50001,
			Message: "更新 ABAC 策略失敗",
			Errors:  err.Error(),
		})
		return
	}

	// 取得更新後的完整角色資訊
	updatedRole, err := h.roleService.GetRoleByID(c.Request.Context(), roleID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50001,
			Message: "取得更新後角色資訊失敗",
			Errors:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Message: "部分更新角色ABAC策略成功",
		Data:    updatedRole,
	})
}

// GetRoleStaffs 取得擁有指定角色的所有員工 GET /api/v1/roles/:id/staffs
func (h *RoleHandler) GetRoleStaffs(c *gin.Context) {
	idStr := c.Param("id")
	roleID, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40001,
			Message: "無效的角色編號",
			Errors:  err.Error(),
		})
		return
	}

	staffs, err := h.roleService.GetRoleStaffs(c.Request.Context(), roleID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50001,
			Message: "取得角色員工失敗",
			Errors:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Message: "取得角色員工成功",
		Data:    staffs,
	})
}

// GetStaffRoles 取得員工的所有角色 GET /api/v1/staff-roles/staff/:staff_id
func (h *RoleHandler) GetStaffRoles(c *gin.Context) {
	idStr := c.Param("staff_id")
	staffID, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40001,
			Message: "無效的員工編號",
			Errors:  err.Error(),
		})
		return
	}

	roles, err := h.roleService.GetStaffRoles(staffID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50001,
			Message: "取得員工角色失敗",
			Errors:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Message: "取得員工角色成功",
		Data:    roles,
	})
}

// ClearStaffRoles 清除員工的所有角色 DELETE /api/v1/staff-roles/staff/:staff_id
func (h *RoleHandler) ClearStaffRoles(c *gin.Context) {
	idStr := c.Param("staff_id")
	staffID, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40001,
			Message: "無效的員工編號",
			Errors:  err.Error(),
		})
		return
	}

	if err := h.roleService.ClearStaffRoles(c.Request.Context(), staffID); err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50001,
			Message: "清除員工角色失敗",
			Errors:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Message: "清除員工角色成功",
		Data: gin.H{
			"staff_id": staffID,
		},
	})
}
