package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"lightpay-backend/internal/application/dto"
	"lightpay-backend/internal/domain/entities"
	"lightpay-backend/internal/domain/repositories"
	"net/http"
	"time"
)

// StaffService 處理員工相關業務邏輯
type StaffService struct {
	repo repositories.DatabaseRepo
}

// NewStaffService creates a new staff service
func NewStaffService(repo repositories.DatabaseRepo) *StaffService {
	return &StaffService{repo: repo}
}

// CreateStaff creates a new staff
func (s *StaffService) CreateStaff(ctx context.Context, req *dto.CreateStaffRequest) (int, error) {
	// Check if staff number already exists
	exists, err := s.repo.StaffExists(ctx, req.StaffNo)
	if err != nil {
		return 0, fmt.Errorf("failed to check staff exists: %w", err)
	}
	if exists {
		return 0, fmt.Errorf("staff number %s already exists", req.StaffNo)
	}

	// Create staff
	staffID, err := s.repo.CreateStaff(ctx, req)
	if err != nil {
		return 0, fmt.Errorf("failed to create staff: %w", err)
	}

	// Assign role if provided
	if req.RoleID != nil {
		if err := s.repo.AssignStaffRole(ctx, staffID, *req.RoleID); err != nil {
			return 0, fmt.Errorf("failed to assign role: %w", err)
		}
	}

	return staffID, nil
}

// GetStaffByID retrieves staff by ID
func (s *StaffService) GetStaffByID(ctx context.Context, staffID int) (*dto.StaffDetailResponse, error) {
	staff, err := s.repo.GetStaffByID(ctx, staffID)
	if err != nil {
		return nil, fmt.Errorf("failed to get staff: %w", err)
	}
	if staff == nil {
		return nil, fmt.Errorf("staff not found")
	}

	return staff, nil
}

// GetStaffByNo retrieves staff by staff number
func (s *StaffService) GetStaffByNo(staffNo string) (*dto.StaffResponse, error) {
	staff, err := s.repo.GetStaffByNo(context.Background(), staffNo)
	if err != nil {
		return nil, fmt.Errorf("failed to get staff by no: %w", err)
	}
	if staff == nil {
		return nil, fmt.Errorf("staff not found")
	}

	return staff, nil
}

// UpdatePassword updates staff password
func (s *StaffService) UpdatePassword(staffNo, passwordHash string) error {
	if err := s.repo.UpdatePassword(context.Background(), staffNo, passwordHash); err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	return nil
}

// QueryStaffList retrieves staff list with pagination
func (s *StaffService) QueryStaffList(ctx context.Context, offset, limit int, roleID *int, deptID *int) (*dto.StaffListResponse, error) {
	return s.repo.QueryStaffList(ctx, offset, limit, roleID, deptID)
}

// UpdateStaff updates staff information
func (s *StaffService) UpdateStaff(ctx context.Context, staffID int, req *dto.UpdateStaffReq) error {
	// Check if staff exists
	_, err := s.repo.GetStaffByID(ctx, staffID)
	if err != nil {
		return fmt.Errorf("failed to get staff: %w", err)
	}

	// Update staff（包括基本資料和角色，完全由 repository 層處理）
	if err := s.repo.UpdateStaff(ctx, staffID, req); err != nil {
		return fmt.Errorf("failed to update staff: %w", err)
	}

	return nil
}

// DeleteStaff deletes a staff
func (s *StaffService) DeleteStaff(ctx context.Context, staffID int) error {
	// Clear staff roles first
	if err := s.repo.ClearStaffRoles(ctx, staffID); err != nil {
		return fmt.Errorf("failed to clear staff roles: %w", err)
	}

	// Delete staff
	if err := s.repo.DeleteStaff(ctx, staffID); err != nil {
		return fmt.Errorf("failed to delete staff: %w", err)
	}

	return nil
}

// RoleService 處理角色相關業務邏輯
type RoleService struct {
	repo repositories.DatabaseRepo
}

// NewRoleService creates a new role service
func NewRoleService(repo repositories.DatabaseRepo) *RoleService {
	return &RoleService{repo: repo}
}

// GetAllRoles retrieves all roles
func (r *RoleService) GetAllRoles(ctx context.Context) ([]entities.Role, error) {
	return r.repo.GetAllRoles(ctx)
}

// GetRoleByID retrieves role by ID
func (r *RoleService) GetRoleByID(ctx context.Context, roleID int) (*entities.Role, error) {
	role, err := r.repo.GetRoleByID(ctx, roleID)
	if err != nil {
		return nil, fmt.Errorf("failed to get role: %w", err)
	}
	if role == nil {
		return nil, fmt.Errorf("role not found")
	}

	return role, nil
}

// GetStaffRoles retrieves all roles for a staff
func (r *RoleService) GetStaffRoles(staffID int) ([]entities.Role, error) {
	roles, err := r.repo.GetStaffRoles(context.Background(), staffID)
	if err != nil {
		return nil, fmt.Errorf("failed to get staff roles: %w", err)
	}

	return roles, nil
}

// ==========================================
// 🚫 註釋：new/singda-backend 沒有 CreateRole 功能
// ==========================================
// // CreateRole creates a new role
// func (r *RoleService) CreateRole(ctx context.Context, req *dto.CreateRoleRequest) (int, error) {
// 	// 驗證角色名稱不為空
// 	if req.Name == "" {
// 		return 0, fmt.Errorf("role name cannot be empty")
// 	}

// 	// 創建角色 (資料庫會處理唯一性約束)
// 	roleID, err := r.repo.CreateRole(ctx, req.Name, req.Description, 0, req.AbacPolicies)
// 	if err != nil {
// 		return 0, fmt.Errorf("failed to create role: %w", err)
// 	}

// 	return roleID, nil
// }

// ==========================================
// 🚫 註釋：new/singda-backend 沒有 UpdateRole 功能（只有 PATCH policies）
// ==========================================
// // UpdateRole updates role information
// func (r *RoleService) UpdateRole(ctx context.Context, roleID int, req *dto.UpdateRoleRequest) error {
// 	// Check if role exists
// 	_, err := r.repo.GetRoleByID(ctx, roleID)
// 	if err != nil {
// 		return fmt.Errorf("failed to get role: %w", err)
// 	}

// 	// Update role
// 	if err := r.repo.UpdateRole(ctx, roleID, req.Name, req.Description, req.AbacPolicies); err != nil {
// 		return fmt.Errorf("failed to update role: %w", err)
// 	}

// 	return nil
// }

// ==========================================
// 🚫 註釋：new/singda-backend 沒有 DeleteRole 功能
// ==========================================
// // DeleteRole deletes a role
// func (r *RoleService) DeleteRole(ctx context.Context, roleID int) error {
// 	// 檢查角色是否存在
// 	_, err := r.repo.GetRoleByID(ctx, roleID)
// 	if err != nil {
// 		return fmt.Errorf("role not found: %w", err)
// 	}

// 	// 檢查是否有員工被指派此角色
// 	// 注意: 如果資料庫有外鍵約束,刪除會自動失敗
// 	// 這裡提供額外的業務邏輯檢查
// 	staffs, err := r.repo.GetRoleStaffs(ctx, roleID)
// 	if err != nil {
// 		return fmt.Errorf("failed to check role assignments: %w", err)
// 	}
// 	if len(staffs) > 0 {
// 		return fmt.Errorf("cannot delete role: %d staff members are assigned to this role", len(staffs))
// 	}

// 	// 刪除角色
// 	if err := r.repo.DeleteRole(ctx, roleID); err != nil {
// 		return fmt.Errorf("failed to delete role: %w", err)
// 	}

// 	return nil
// }

// AssignRole assigns a role to staff
func (r *RoleService) AssignRole(ctx context.Context, req *dto.AssignRoleRequest) error {
	// Validate staff and role exist
	_, err := r.repo.GetStaffByID(ctx, req.StaffID)
	if err != nil {
		return fmt.Errorf("staff not found: %w", err)
	}

	_, err = r.repo.GetRoleByID(ctx, req.RoleID)
	if err != nil {
		return fmt.Errorf("role not found: %w", err)
	}

	// Assign role
	if err := r.repo.AssignStaffRole(ctx, req.StaffID, req.RoleID); err != nil {
		return fmt.Errorf("failed to assign role: %w", err)
	}

	return nil
}

// UnassignRole removes a role from staff
func (r *RoleService) UnassignRole(ctx context.Context, req *dto.UnassignRoleRequest) error {
	if err := r.repo.UnassignStaffRole(ctx, req.StaffID, req.RoleID); err != nil {
		return fmt.Errorf("failed to unassign role: %w", err)
	}

	return nil
}

// BatchAssignRoles assigns multiple roles to staff
func (r *RoleService) BatchAssignRoles(ctx context.Context, req *dto.BatchAssignRolesRequest) error {
	// Validate staff exists
	_, err := r.repo.GetStaffByID(ctx, req.StaffID)
	if err != nil {
		return fmt.Errorf("staff not found: %w", err)
	}

	// Assign roles
	if err := r.repo.BatchAssignStaffRoles(ctx, req.StaffID, req.RoleIDs); err != nil {
		return fmt.Errorf("failed to batch assign roles: %w", err)
	}

	return nil
}

// UpdateRoleAbacPolicy 更新角色的 ABAC 策略
func (r *RoleService) UpdateRoleAbacPolicy(ctx context.Context, roleID int, policies entities.AbacPolicies) error {
	// Check if role exists
	_, err := r.repo.GetRoleByID(ctx, roleID)
	if err != nil {
		return fmt.Errorf("role not found")
	}

	// Update ABAC policies
	if err := r.repo.UpdateRoleAbacPolicy(ctx, roleID, policies); err != nil {
		return fmt.Errorf("failed to update role ABAC policy: %w", err)
	}

	return nil
}

// GetRoleStaffs 取得擁有指定角色的所有員工
func (r *RoleService) GetRoleStaffs(ctx context.Context, roleID int) ([]entities.Staff, error) {
	staffs, err := r.repo.GetRoleStaffs(ctx, roleID)
	if err != nil {
		return nil, fmt.Errorf("failed to get role staffs: %w", err)
	}

	return staffs, nil
}

// ClearStaffRoles 清除員工的所有角色
func (r *RoleService) ClearStaffRoles(ctx context.Context, staffID int) error {
	if err := r.repo.ClearStaffRoles(ctx, staffID); err != nil {
		return fmt.Errorf("failed to clear staff roles: %w", err)
	}

	return nil
}

// DepartmentService 處理部門相關業務邏輯
type DepartmentService struct {
	repo repositories.DatabaseRepo
}

// NewDepartmentService creates a new department service
func NewDepartmentService(repo repositories.DatabaseRepo) *DepartmentService {
	return &DepartmentService{repo: repo}
}

// CreateDepartment creates a new department
func (d *DepartmentService) CreateDepartment(ctx context.Context, req *dto.CreateDepartmentReq) (int, error) {
	deptID, err := d.repo.CreateDepartment(ctx, req)
	if err != nil {
		return 0, fmt.Errorf("failed to create department: %w", err)
	}

	return deptID, nil
}

// QueryDepartmentList retrieves department list
func (d *DepartmentService) QueryDepartmentList(ctx context.Context) (*dto.DepartmentListResponse, error) {
	return d.repo.QueryDepartmentList(ctx)
}

// QueryDepartmentByID retrieves department by ID
func (d *DepartmentService) QueryDepartmentByID(ctx context.Context, deptID int) (*dto.DepartmentResponse, error) {
	dept, err := d.repo.QueryDepartmentByID(ctx, deptID)
	if err != nil {
		return nil, fmt.Errorf("failed to get department: %w", err)
	}
	if dept == nil {
		return nil, fmt.Errorf("department not found")
	}

	return dept, nil
}

// UpdateDepartment updates department information
func (d *DepartmentService) UpdateDepartment(ctx context.Context, deptID int, req *dto.UpdateDepartmentReq) error {
	// Check if department exists
	_, err := d.repo.QueryDepartmentByID(ctx, deptID)
	if err != nil {
		return fmt.Errorf("failed to get department: %w", err)
	}

	// Update department
	if err := d.repo.UpdateDepartment(ctx, deptID, req); err != nil {
		return fmt.Errorf("failed to update department: %w", err)
	}

	return nil
}

// DeleteDepartment deletes a department
func (d *DepartmentService) DeleteDepartment(ctx context.Context, deptID int) error {
	if err := d.repo.DeleteDepartment(ctx, deptID); err != nil {
		return fmt.Errorf("failed to delete department: %w", err)
	}

	return nil
}

// ProjectService 處理專案相關業務邏輯
type ProjectService struct {
	repo repositories.DatabaseRepo
}

// NewProjectService creates a new project service
func NewProjectService(repo repositories.DatabaseRepo) *ProjectService {
	return &ProjectService{repo: repo}
}

// CreateProject creates a new project
func (p *ProjectService) CreateProject(ctx context.Context, req *dto.CreateProjectReq) (int, error) {
	projID, err := p.repo.CreateProject(ctx, req)
	if err != nil {
		return 0, fmt.Errorf("failed to create project: %w", err)
	}

	return projID, nil
}

// QueryProjectList retrieves project list
func (p *ProjectService) QueryProjectList(ctx context.Context) (*dto.ProjectListResponse, error) {
	return p.repo.QueryProjectList(ctx)
}

// GetProjectByID retrieves project by ID
func (p *ProjectService) GetProjectByID(ctx context.Context, projectID int) (*dto.ProjectResponse, error) {
	proj, err := p.repo.GetProjectByID(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to get project: %w", err)
	}
	if proj == nil {
		return nil, fmt.Errorf("project not found")
	}

	return proj, nil
}

// UpdateProject updates project information
func (p *ProjectService) UpdateProject(ctx context.Context, projectID int, req *dto.UpdateProjectReq) error {
	// Check if project exists
	_, err := p.repo.GetProjectByID(ctx, projectID)
	if err != nil {
		return fmt.Errorf("failed to get project: %w", err)
	}

	// Update project
	if err := p.repo.UpdateProject(ctx, projectID, req); err != nil {
		return fmt.Errorf("failed to update project: %w", err)
	}

	return nil
}

// DeleteProject deletes a project
func (p *ProjectService) DeleteProject(ctx context.Context, projectID int) error {
	if err := p.repo.DeleteProject(ctx, projectID); err != nil {
		return fmt.Errorf("failed to delete project: %w", err)
	}

	return nil
}

// CustomerService 處理客戶相關業務邏輯
type CustomerService struct {
	repo repositories.DatabaseRepo
}

// NewCustomerService creates a new customer service
func NewCustomerService(repo repositories.DatabaseRepo) *CustomerService {
	return &CustomerService{repo: repo}
}

// QueryCustomerList retrieves customer list with pagination
func (s *CustomerService) QueryCustomerList(ctx context.Context, offset, limit int) (*dto.CustomerListResponse, error) {
	return s.repo.QueryCustomerList(ctx, offset, limit)
}

// GetCustomerByID retrieves customer by ID
func (s *CustomerService) GetCustomerByID(ctx context.Context, customerID int) (*dto.CustomerResponse, error) {
	customer, exists, err := s.repo.QueryCustomerByID(ctx, customerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get customer: %w", err)
	}
	if !exists {
		return nil, fmt.Errorf("customer not found")
	}

	return customer, nil
}

// DeleteCustomer deletes a customer
func (s *CustomerService) DeleteCustomer(ctx context.Context, customerID int) error {
	deleted, err := s.repo.DeleteCustomer(ctx, customerID)
	if err != nil {
		return fmt.Errorf("failed to delete customer: %w", err)
	}
	if !deleted {
		return fmt.Errorf("customer not found")
	}

	return nil
}

// InvoiceService 處理發票相關業務邏輯
type InvoiceService struct {
	repo repositories.DatabaseRepo
}

// NewInvoiceService creates a new invoice service
func NewInvoiceService(repo repositories.DatabaseRepo) *InvoiceService {
	return &InvoiceService{repo: repo}
}

// GetInvoiceList retrieves invoice list with filters
func (s *InvoiceService) GetInvoiceList(offset, size int, filter dto.InvoiceListFilter, orderBy string) (*dto.InvoiceListResponse, error) {
	// 獲取列表
	items, total, err := s.repo.QueryInvoiceList(offset, size, filter, orderBy)
	if err != nil {
		return nil, fmt.Errorf("failed to query invoice list: %w", err)
	}

	if items == nil {
		items = []dto.InvoiceItemDetail{}
	}

	// 獲取統計
	summary, err := s.repo.QueryInvoiceSummary(filter)
	if err != nil {
		return nil, fmt.Errorf("failed to query invoice summary: %w", err)
	}

	return &dto.InvoiceListResponse{
		Total:   total,
		Summary: *summary,
		Items:   items,
	}, nil
}

// GetInvoiceDetail retrieves invoice detail by ID
func (s *InvoiceService) GetInvoiceDetail(invoiceID int) (*dto.InvoiceDetailResponse, bool, error) {
	detail, exists, err := s.repo.QueryInvoiceByID(invoiceID)
	if err != nil {
		return nil, false, fmt.Errorf("failed to query invoice: %w", err)
	}

	return detail, exists, nil
}

// UpdateInvoicePayment updates invoice payment information
func (s *InvoiceService) UpdateInvoicePayment(invoiceID int, amountReceived int, paymentDate string) (bool, error) {
	updated, err := s.repo.UpdateInvoicePayment(invoiceID, amountReceived, paymentDate)
	if err != nil {
		return false, fmt.Errorf("failed to update invoice payment: %w", err)
	}

	return updated, nil
}

// AccountingService 處理會計報表相關業務邏輯
type AccountingService struct {
	repo repositories.DatabaseRepo
}

// NewAccountingService creates a new accounting service
func NewAccountingService(repo repositories.DatabaseRepo) *AccountingService {
	return &AccountingService{repo: repo}
}

// GetAccountingInvoiceList retrieves accounting invoice list
func (s *AccountingService) GetAccountingInvoiceList(offset, size int, filter dto.AccountingInvoiceFilter, orderBy string) (*dto.AccountingInvoiceResponse, error) {
	items, total, err := s.repo.QueryAccountingInvoiceList(offset, size, filter, orderBy)
	if err != nil {
		return nil, fmt.Errorf("failed to query accounting invoice list: %w", err)
	}

	if items == nil {
		items = []dto.AccountingInvoiceItem{}
	}

	return &dto.AccountingInvoiceResponse{
		Total: total,
		Items: items,
	}, nil
}

// GetAccountingCaseList retrieves accounting case list
func (s *AccountingService) GetAccountingCaseList(offset, size int, filter dto.AccountingCaseFilter, orderBy string) (*dto.AccountingCaseResponse, error) {
	items, total, err := s.repo.QueryAccountingCaseList(offset, size, filter, orderBy)
	if err != nil {
		return nil, fmt.Errorf("failed to query accounting case list: %w", err)
	}

	if items == nil {
		items = []dto.AccountingCaseItem{}
	}

	return &dto.AccountingCaseResponse{
		Total: total,
		Items: items,
	}, nil
}

// GetDepartmentSummary retrieves department summary
func (s *AccountingService) GetDepartmentSummary(offset, size int, filter dto.DepartmentSummaryFilter) (*dto.DepartmentSummaryResponse, error) {
	items, total, err := s.repo.QueryDepartmentSummary(offset, size, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to query department summary: %w", err)
	}

	return &dto.DepartmentSummaryResponse{
		Total: total,
		Items: items,
	}, nil
}

// GetDepartmentJointSummary retrieves department joint summary
func (s *AccountingService) GetDepartmentJointSummary(filter dto.DepartmentJointFilter) ([]dto.DepartmentJointItem, error) {
	items, err := s.repo.QueryDepartmentJointSummary(filter)
	if err != nil {
		return nil, fmt.Errorf("failed to query department joint summary: %w", err)
	}

	return items, nil
}

// GetDepartmentNPL retrieves department NPL report
func (s *AccountingService) GetDepartmentNPL() (*dto.DepartmentNPLResponse, error) {
	items, err := s.repo.QueryDepartmentNPL()
	if err != nil {
		return nil, fmt.Errorf("failed to query department NPL: %w", err)
	}

	if items == nil {
		items = []dto.DepartmentNPLItem{}
	}

	return &dto.DepartmentNPLResponse{
		Items: items,
	}, nil
}

// ==================== Contract Service ====================

type ContractService struct {
	repo               repositories.DatabaseRepo
	contractServiceURL string
}

func NewContractService(repo repositories.DatabaseRepo, contractServiceURL string) *ContractService {
	return &ContractService{
		repo:               repo,
		contractServiceURL: contractServiceURL,
	}
}

// GetContractURL 生成合約查看 URL
func (s *ContractService) GetContractURL(contractID int) string {
	if s.contractServiceURL == "" {
		return ""
	}
	return fmt.Sprintf("%s/#/%d", s.contractServiceURL, contractID)
}

// GetContractByID 根據ID獲取合約詳情
func (s *ContractService) GetContractByID(contractID int) (*dto.ContractDetailResponse, bool, error) {
	return s.repo.QueryContractByID(contractID)
}

// CreateContract 建立新合約
func (s *ContractService) CreateContract(req *dto.CreateContractRequest) (int, error) {
	if req == nil {
		return 0, fmt.Errorf("request cannot be nil")
	}

	return s.repo.CreateContract(req)
}

// SignContract 簽署合約並呼叫外部服務
func (s *ContractService) SignContract(contractID int, req *dto.SignContractRequest, authHeader string) error {
	if req == nil {
		return fmt.Errorf("sign request cannot be nil")
	}

	// 1. 更新本地數據庫的簽名圖片和狀態
	err := s.repo.SignContract(contractID, req)
	if err != nil {
		return fmt.Errorf("failed to sign contract in database: %w", err)
	}

	// 2. 呼叫外部合約服務（如果有配置URL）
	if s.contractServiceURL != "" {
		err = s.callExternalContractService(contractID, authHeader)
		if err != nil {
			// 外部服務呼叫失敗記錄錯誤，但不回滾本地更新
			return fmt.Errorf("contract signed locally but external service call failed: %w", err)
		}
	}

	return nil
}

// callExternalContractService 呼叫外部合約服務
func (s *ContractService) callExternalContractService(contractID int, authHeader string) error {
	// 組 payload 呼叫合約服務
	payload := map[string]interface{}{
		"status": 5,
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	url := fmt.Sprintf("%s/api/v1/contracts/%d/sign", s.contractServiceURL, contractID)
	fmt.Printf("[DEBUG] 準備呼叫外部合約服務 URL: %s\n", url)
	fmt.Printf("[DEBUG] Payload: %s\n", string(bodyBytes))

	req, err := http.NewRequest(http.MethodPut, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
		fmt.Printf("[DEBUG] Authorization header 已設定: %s\n", authHeader[:20]+"...")
	} else {
		fmt.Println("[DEBUG] 警告: Authorization header 為空")
	}

	fmt.Println("[DEBUG] 正在發送請求...")
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("[DEBUG] 請求失敗: %v\n", err)
		return fmt.Errorf("failed to call external service: %w", err)
	}
	defer resp.Body.Close()

	fmt.Printf("[DEBUG] 外部服務回應狀態碼: %d\n", resp.StatusCode)

	// 讀取回應內容以便 debug
	bodyResponse, _ := io.ReadAll(resp.Body)
	fmt.Printf("[DEBUG] 外部服務回應內容: %s\n", string(bodyResponse))

	if resp.StatusCode >= 400 {
		return fmt.Errorf("external service returned error status: %d, body: %s", resp.StatusCode, string(bodyResponse))
	}

	fmt.Println("[DEBUG] 外部服務呼叫成功")
	return nil
}

// SignCaseByContractID 根據 contractID 更新對應案件的狀態為已簽約
// 此方法供 Signit 回調使用
func (s *ContractService) SignCaseByContractID(contractID int) error {
	return s.repo.SignCaseByContractID(contractID)
}
