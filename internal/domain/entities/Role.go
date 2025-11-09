package entities

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

type RoleName string

const (
	RoleNameOwner   RoleName = "Owner"
	RoleNameAdmin   RoleName = "Admin"
	RoleNameManager RoleName = "Manager"
	RoleNameStaff   RoleName = "Staff"
	RoleNameVisitor RoleName = "Visitor"
)

// AllRoleNames 所有可用的角色名稱
var AllRoleNames = []RoleName{
	RoleNameOwner,
	RoleNameAdmin,
	RoleNameManager,
	RoleNameStaff,
	RoleNameVisitor,
}

type ActionName string

const (
	RolePermissionCreate       ActionName = "create"
	RolePermissionRead         ActionName = "read"
	RolePermissionUpdate       ActionName = "update"
	RolePermissionDelete       ActionName = "delete"
	RolePermissionAssign       ActionName = "assign"
	RolePermissionApprove      ActionName = "approve"
	RolePermissionDisbursement ActionName = "disbursement"
)

// AllActionNames 所有可用的動作名稱
var AllActionNames = []ActionName{
	RolePermissionCreate,
	RolePermissionRead,
	RolePermissionUpdate,
	RolePermissionDelete,
	RolePermissionAssign,
	RolePermissionApprove,
	RolePermissionDisbursement,
}

type ResourceName string

const (
	ResourceAbac                       ResourceName = "abac"
	ResourceCase                       ResourceName = "case"                         // 案件管理
	ResourceInvoice                    ResourceName = "invoice"                      // 應收帳款管理
	ResourceCasesImport                ResourceName = "cases_import"                 // 案件匯入
	ResourceAccountingInvoices         ResourceName = "accounting_invoices"          // 貸款客戶總表
	ResourceAccountingCases            ResourceName = "accounting_cases"             // 撥款資料
	ResourceAccountingDepartments      ResourceName = "accounting_departments"       // 公司彙整總表
	ResourceAccountingDepartmentsJoint ResourceName = "accounting_departments_joint" // 合資總表
	ResourceAccountingDepartmentsNPL   ResourceName = "accounting_departments_NPL"   // 逾放報表
	ResourceDepartment                 ResourceName = "department"                   // 單位管理
	ResourceCustomer                   ResourceName = "customer"                     // 客戶管理
	ResourceStaff                      ResourceName = "staff"                        // 員工管理
	ResourceProject                    ResourceName = "project"                      // 專案管理
)

// AllResourceNames 所有可用的資源名稱
var AllResourceNames = []ResourceName{
	ResourceAbac,
	ResourceCase,
	ResourceInvoice,
	ResourceCasesImport,
	ResourceAccountingInvoices,
	ResourceAccountingCases,
	ResourceAccountingDepartments,
	ResourceAccountingDepartmentsJoint,
	ResourceAccountingDepartmentsNPL,
	ResourceDepartment,
	ResourceCustomer,
	ResourceStaff,
	ResourceProject,
}

// TargetType 目標類型 (類似 TypeScript: type Target = '*' | 'self' | 'tenant_id')
type TargetType string

const (
	TargetAll      TargetType = "*"
	TargetSelf     TargetType = "self"
	TargetTenantID TargetType = "tenant_id"
)

// AllTargetTypes 所有可用的目標類型
var AllTargetTypes = []TargetType{
	TargetAll,
	TargetSelf,
	TargetTenantID,
}

// =============================================================================
// Union-Style ABAC Policy Definitions (更加 Union 化的設計)
// =============================================================================

// 定義常用的權限組合 (類似 TypeScript 的 Union Types)
type ActionSet []ActionName

// 預定義的權限組合
var (
	FullCRUD     ActionSet = []ActionName{RolePermissionCreate, RolePermissionRead, RolePermissionUpdate, RolePermissionDelete}
	ReadWrite    ActionSet = []ActionName{RolePermissionRead, RolePermissionUpdate}
	CreateRead   ActionSet = []ActionName{RolePermissionCreate, RolePermissionRead}
	ReadOnly     ActionSet = []ActionName{RolePermissionRead}
	AdminActions ActionSet = []ActionName{RolePermissionCreate, RolePermissionRead, RolePermissionUpdate, RolePermissionAssign}
)

// 定義權限模板 (Policy Templates)
type PolicyTemplate struct {
	Target  TargetType
	Actions ActionSet
}

// 預定義的權限模板
var (
	FullAccess   = PolicyTemplate{Target: TargetAll, Actions: FullCRUD}
	ReadOnlyAll  = PolicyTemplate{Target: TargetAll, Actions: ReadOnly}
	ReadWriteAll = PolicyTemplate{Target: TargetAll, Actions: ReadWrite}
	AdminAccess  = PolicyTemplate{Target: TargetAll, Actions: AdminActions}
	SelfOnly     = PolicyTemplate{Target: TargetSelf, Actions: ReadWrite}
	TenantScoped = PolicyTemplate{Target: TargetTenantID, Actions: ReadOnly}
)

// PolicyBuilder 用於構建策略的建構器 (類似 Builder Pattern)
type PolicyBuilder struct {
	policies TypedAbacPolicies
}

func NewPolicyBuilder() *PolicyBuilder {
	return &PolicyBuilder{
		policies: make(TypedAbacPolicies),
	}
}

// 批量設定多個資源使用相同模板
func (pb *PolicyBuilder) SetResources(template PolicyTemplate, resources ...ResourceName) *PolicyBuilder {
	for _, resource := range resources {
		pb.policies[resource] = TypedPermissionConfig{
			Target:  template.Target,
			Actions: template.Actions,
		}
	}
	return pb
}

// 設定單一資源
func (pb *PolicyBuilder) SetResource(resource ResourceName, template PolicyTemplate) *PolicyBuilder {
	pb.policies[resource] = TypedPermissionConfig{
		Target:  template.Target,
		Actions: template.Actions,
	}
	return pb
}

// 自定義資源權限
func (pb *PolicyBuilder) SetCustom(resource ResourceName, target TargetType, actions ...ActionName) *PolicyBuilder {
	pb.policies[resource] = TypedPermissionConfig{
		Target:  target,
		Actions: actions,
	}
	return pb
}

func (pb *PolicyBuilder) Build() TypedAbacPolicies {
	return pb.policies
}

// =============================================================================
// PermissionConfig 權限配置結構
// =============================================================================

type PermissionConfig struct {
	Target  string   `json:"target"`  // "*" 表示所有，"self" 表示只能操作自己的,"tenant_id" 表示按租戶ID過濾
	Actions []string `json:"actions"` // 允許的動作列表
}

// AbacPolicies ABAC策略類型，使用 map 存儲 resource -> permission 的映射
type AbacPolicies map[string]PermissionConfig

// Value 實現 driver.Valuer 接口，用於存儲到資料庫
func (a AbacPolicies) Value() (driver.Value, error) {
	if a == nil {
		return nil, nil
	}
	return json.Marshal(a)
}

// Scan 實現 sql.Scanner 接口，用於從資料庫讀取
func (a *AbacPolicies) Scan(value interface{}) error {
	if value == nil {
		*a = nil
		return nil
	}

	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("無法將 %T 轉換為 AbacPolicies", value)
	}

	return json.Unmarshal(bytes, a)
}

// =============================================================================
// Type-Safe Permission 結構
// =============================================================================

// TypedPermissionConfig 型別安全的權限配置
type TypedPermissionConfig struct {
	Target  TargetType   `json:"target"`
	Actions []ActionName `json:"actions"`
}

// ToLegacyPermissionConfig 轉換為舊版格式以保持向後兼容
func (tpc TypedPermissionConfig) ToLegacyPermissionConfig() PermissionConfig {
	var actions []string
	for _, action := range tpc.Actions {
		actions = append(actions, string(action))
	}
	return PermissionConfig{
		Target:  string(tpc.Target),
		Actions: actions,
	}
}

// FromLegacyPermissionConfig 從舊版格式轉換
func (tpc *TypedPermissionConfig) FromLegacyPermissionConfig(pc PermissionConfig) error {
	tpc.Target = TargetType(pc.Target)
	if !tpc.Target.IsValid() {
		return fmt.Errorf("無效的目標類型: %s", pc.Target)
	}

	tpc.Actions = nil
	for _, action := range pc.Actions {
		actionName := ActionName(action)
		if !actionName.IsValid() {
			return fmt.Errorf("無效的動作名稱: %s", action)
		}
		tpc.Actions = append(tpc.Actions, actionName)
	}

	return nil
}

// TypedAbacPolicies 型別安全的ABAC策略 (類似 TypeScript: Record<ResourceName, TypedPermissionConfig>)
type TypedAbacPolicies map[ResourceName]TypedPermissionConfig

// Value 實現 driver.Valuer 接口
func (tap TypedAbacPolicies) Value() (driver.Value, error) {
	if tap == nil {
		return nil, nil
	}

	// 轉換為舊版格式進行儲存
	legacy := make(map[string]PermissionConfig)
	for resource, permission := range tap {
		legacy[string(resource)] = permission.ToLegacyPermissionConfig()
	}

	return json.Marshal(legacy)
}

// Scan 實現 sql.Scanner 接口
func (tap *TypedAbacPolicies) Scan(value interface{}) error {
	if value == nil {
		*tap = nil
		return nil
	}

	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("無法將 %T 轉換為 TypedAbacPolicies", value)
	}

	// 先解析為舊版格式
	var legacy map[string]PermissionConfig
	if err := json.Unmarshal(bytes, &legacy); err != nil {
		return err
	}

	// 轉換為新版格式
	*tap = make(TypedAbacPolicies)
	for resourceStr, permission := range legacy {
		resource := ResourceName(resourceStr)
		if !resource.IsValid() {
			return fmt.Errorf("無效的資源名稱: %s", resourceStr)
		}

		var typedPermission TypedPermissionConfig
		if err := typedPermission.FromLegacyPermissionConfig(permission); err != nil {
			return fmt.Errorf("轉換資源 %s 的權限配置失敗: %w", resourceStr, err)
		}

		(*tap)[resource] = typedPermission
	}

	return nil
}

// =============================================================================
// Type-Safe Role Policy 定義
// =============================================================================

type TypedDefaultAbacPolicies map[RoleName]TypedAbacPolicies

// =============================================================================
// 基本模型結構
// =============================================================================

// Role 角色模型（更新版本）
type Role struct {
	ID   int    `json:"id" db:"id"`
	Name string `json:"name" db:"name"`
	// ProjectID    int                `json:"project_id" db:"project_id"`
	Description  string             `json:"description,omitempty" db:"description"`
	AbacPolicies AbacPolicies       `json:"abac_policies,omitempty" db:"abac_policies"`
	TimeAdded    time.Time          `json:"time_added" db:"time_added"`
	TimeModified time.Time          `json:"time_modified" db:"time_modified"`
	StaffRoles   []ProjectStaffRole `json:"staff_roles,omitempty"`
}

// ProjectStaffRole 員工角色關聯模型
type ProjectStaffRole struct {
	ID           int       `json:"id" db:"id"`
	StaffID      int       `json:"staff_id" db:"staff_id"`
	RoleID       int       `json:"role_id" db:"role_id"`
	TimeAdded    time.Time `json:"time_added" db:"time_added"`
	TimeModified time.Time `json:"time_modified" db:"time_modified"`

	// 關聯資料
	StaffNo    string `json:"staff_no,omitempty" db:"staff_no"`
	StaffEmail string `json:"staff_email,omitempty" db:"staff_email"`
	StaffPhone string `json:"staff_phone,omitempty" db:"staff_phone"`
	RoleName   string `json:"role_name,omitempty" db:"role_name"`
}

// StaffWithRoles 包含角色信息的員工模型
type StaffWithRoles struct {
	Staff
	Roles   []Role   `json:"roles,omitempty"`
	Project *Project `json:"project,omitempty"`
}

type UserWithRelations struct {
	User
	Roles   *[]Role  `json:"roles,omitempty"`
	Project *Project `json:"project,omitempty"`
}

// =============================================================================
// 驗證方法
// =============================================================================

// IsValid 檢查角色名稱是否有效
func (r RoleName) IsValid() bool {
	for _, name := range AllRoleNames {
		if r == name {
			return true
		}
	}
	return false
}

// IsValid 檢查資源名稱是否有效
func (r ResourceName) IsValid() bool {
	for _, name := range AllResourceNames {
		if r == name {
			return true
		}
	}
	return false
}

// IsValid 檢查動作名稱是否有效
func (a ActionName) IsValid() bool {
	for _, name := range AllActionNames {
		if a == name {
			return true
		}
	}
	return false
}

// IsValid 檢查目標類型是否有效
func (t TargetType) IsValid() bool {
	for _, target := range AllTargetTypes {
		if t == target {
			return true
		}
	}
	return false
}

// =============================================================================
// 工具函數
// =============================================================================

// GetTypedAbacMetadata 取得型別安全的ABAC元資料
func GetTypedAbacMetadata() struct {
	AvailableRoles       []RoleName              `json:"available_roles"`
	AvailableResources   []ResourceName          `json:"available_resources"`
	AvailableActions     []ActionName            `json:"available_actions"`
	AvailableTargets     []TargetType            `json:"available_targets"`
	RoleDescriptions     map[RoleName]string     `json:"role_descriptions"`
	ResourceDescriptions map[ResourceName]string `json:"resource_descriptions"`
	ActionDescriptions   map[ActionName]string   `json:"action_descriptions"`
	TargetDescriptions   map[TargetType]string   `json:"target_descriptions"`
} {
	return struct {
		AvailableRoles       []RoleName              `json:"available_roles"`
		AvailableResources   []ResourceName          `json:"available_resources"`
		AvailableActions     []ActionName            `json:"available_actions"`
		AvailableTargets     []TargetType            `json:"available_targets"`
		RoleDescriptions     map[RoleName]string     `json:"role_descriptions"`
		ResourceDescriptions map[ResourceName]string `json:"resource_descriptions"`
		ActionDescriptions   map[ActionName]string   `json:"action_descriptions"`
		TargetDescriptions   map[TargetType]string   `json:"target_descriptions"`
	}{
		AvailableRoles:     AllRoleNames,
		AvailableResources: AllResourceNames,
		AvailableActions:   AllActionNames,
		AvailableTargets:   AllTargetTypes,
		RoleDescriptions: map[RoleName]string{
			RoleNameOwner:   "物業擁有者",
			RoleNameAdmin:   "系統管理員",
			RoleNameManager: "主管",
			RoleNameStaff:   "工作人員",
			RoleNameVisitor: "訪客",
		},
		ResourceDescriptions: map[ResourceName]string{
			ResourceAbac:                       "ABAC策略管理",
			ResourceCase:                       "案件管理",
			ResourceInvoice:                    "應收帳款管理",
			ResourceCasesImport:                "案件匯入",
			ResourceAccountingInvoices:         "貸款客戶總表",
			ResourceAccountingCases:            "撥款資料",
			ResourceAccountingDepartments:      "公司彙整總表",
			ResourceAccountingDepartmentsJoint: "合資報表",
			ResourceAccountingDepartmentsNPL:   "逾放報表",
			ResourceDepartment:                 "單位管理",
			ResourceCustomer:                   "客戶管理",
			ResourceStaff:                      "員工管理",
			ResourceProject:                    "專案管理",
		},
		ActionDescriptions: map[ActionName]string{
			RolePermissionCreate:       "新增",
			RolePermissionRead:         "讀取",
			RolePermissionUpdate:       "更新",
			RolePermissionDelete:       "刪除",
			RolePermissionAssign:       "分配",
			RolePermissionApprove:      "核准",
			RolePermissionDisbursement: "撥款",
		},
		TargetDescriptions: map[TargetType]string{
			TargetAll:      "所有目標",
			TargetSelf:     "僅限自己",
			TargetTenantID: "按租戶ID過濾",
		},
	}
}
