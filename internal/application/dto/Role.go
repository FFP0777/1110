package dto

import (
	"lightpay-backend/internal/domain/entities"
	"time"
)

// AssignRoleRequest 分配角色請求模型
type AssignRoleRequest struct {
	StaffID int `json:"staff_id" validate:"required"`
	RoleID  int `json:"role_id" validate:"required"`
}

// UnassignRoleRequest 取消分配角色請求模型
type UnassignRoleRequest struct {
	StaffID int `json:"staff_id" validate:"required"`
	RoleID  int `json:"role_id" validate:"required"`
}

type CreateCarRequest struct {
	CarType   string `json:"car_type" validate:"required"`
	CarNumber string `json:"car_number" validate:"required"`
}

type CreateStaffRequest struct {
	StaffNo      string             `json:"staff_no"`
	Name         string             `json:"staff_name" validate:"required"`
	DepartmentID *int               `json:"dept_id"`
	Email        string             `json:"email"`
	Phone        string             `json:"phone"`
	RoleID       *int               `json:"role_id,omitempty"`
	ProjectID    *int               `json:"project_id,omitempty"`
	Cars         []CreateCarRequest `json:"cars,omitempty"` // 支援多輛車
}

// BatchAssignRolesRequest 批量分配角色請求模型
type BatchAssignRolesRequest struct {
	StaffID int   `json:"staff_id" validate:"required"`
	RoleIDs []int `json:"role_ids" validate:"required,min=1"`
}

// CreateRoleRequest 創建角色請求
type CreateRoleRequest struct {
	Name         string                `json:"name" validate:"required,max=100"`
	Description  string                `json:"description,omitempty"`
	AbacPolicies entities.AbacPolicies `json:"abac_policies,omitempty"`
}

// UpdateRoleRequest 更新角色請求
type UpdateRoleRequest struct {
	Name         string                `json:"name" validate:"required,max=100"`
	Description  string                `json:"description,omitempty"`
	AbacPolicies entities.AbacPolicies `json:"abac_policies,omitempty"`
}

// UpdateRoleAbacPolicyRequest 更新角色ABAC策略請求
type UpdateRoleAbacPolicyRequest struct {
	AbacPolicies entities.AbacPolicies `json:"abac_policies" validate:"required"`
}

// BatchUpdateRoleAbacPoliciesRequest 批量更新角色ABAC策略請求
type BatchUpdateRoleAbacPoliciesRequest struct {
	Updates []struct {
		RoleID       int                   `json:"role_id" validate:"required"`
		AbacPolicies entities.AbacPolicies `json:"abac_policies" validate:"required"`
	} `json:"updates" validate:"required,min=1"`
}

// RoleAbacPolicyResponse 角色ABAC策略響應
type RoleAbacPolicyResponse struct {
	RoleID       int                   `json:"role_id"`
	RoleName     string                `json:"role_name"`
	Description  string                `json:"description,omitempty"`
	AbacPolicies entities.AbacPolicies `json:"abac_policies"`
	Statistics   PolicyStatistics      `json:"statistics"`
	TimeAdded    time.Time             `json:"time_added"`
	TimeModified time.Time             `json:"time_modified"`
}

// PolicyStatistics 策略統計信息
type PolicyStatistics struct {
	TotalResources   int            `json:"total_resources"`
	TotalActions     int            `json:"total_actions"`
	AvailableTargets []string       `json:"available_targets"`
	ActionSummary    map[string]int `json:"action_summary"`
}

// AbacMetadata ABAC元數據
type AbacMetadata struct {
	AvailableResources   []string          `json:"available_resources"`
	AvailableActions     []string          `json:"available_actions"`
	AvailableTargets     []string          `json:"available_targets"`
	ResourceDescriptions map[string]string `json:"resource_descriptions"`
	ActionDescriptions   map[string]string `json:"action_descriptions"`
	TargetDescriptions   map[string]string `json:"target_descriptions"`
}
