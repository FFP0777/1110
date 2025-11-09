// Package repositories 定義領域層的 Repository 介面 (DDD 架構)
// 介面定義在 Domain 層,實作在 Infrastructure 層,符合依賴反轉原則
package repositories

import (
	"context"
	"database/sql"
	"lightpay-backend/internal/application/dto"
	"lightpay-backend/internal/domain/entities"
)

// DatabaseRepo 定義資料庫操作介面
type DatabaseRepo interface {
	// Connection management
	Connection() *sql.DB
	HealthCheck(ctx context.Context) error

	// Staff operations
	CreateStaff(ctx context.Context, req *dto.CreateStaffRequest) (int, error)
	GetStaffByID(ctx context.Context, staffID int) (*dto.StaffDetailResponse, error)
	QueryStaffList(ctx context.Context, offset, limit int, roleID *int, deptID *int) (*dto.StaffListResponse, error)
	UpdateStaff(ctx context.Context, staffID int, req *dto.UpdateStaffReq) error
	DeleteStaff(ctx context.Context, staffID int) error
	StaffExists(ctx context.Context, staffNo string) (bool, error)
	GetStaffByNo(ctx context.Context, staffNo string) (*dto.StaffResponse, error)
	GetStaffByName(ctx context.Context, staffName string) (*dto.StaffResponse, bool, error)
	UpdatePassword(ctx context.Context, staffNo, hash string) error

	// Role operations
	GetAllRoles(ctx context.Context) ([]entities.Role, error)
	GetRoleByID(ctx context.Context, roleID int) (*entities.Role, error)
	// 🚫 註釋：new/singda-backend 沒有 CreateRole/UpdateRole/DeleteRole
	// CreateRole(ctx context.Context, name, description string, projectID int, policies entities.AbacPolicies) (int, error)
	// UpdateRole(ctx context.Context, roleID int, name, description string, policies entities.AbacPolicies) error
	// DeleteRole(ctx context.Context, roleID int) error
	UpdateRoleAbacPolicy(ctx context.Context, roleID int, policies entities.AbacPolicies) error

	// Staff-Role operations
	AssignStaffRole(ctx context.Context, staffID, roleID int) error
	UnassignStaffRole(ctx context.Context, staffID, roleID int) error
	BatchAssignStaffRoles(ctx context.Context, staffID int, roleIDs []int) error
	ClearStaffRoles(ctx context.Context, staffID int) error
	GetStaffRoles(ctx context.Context, staffID int) ([]entities.Role, error)
	GetRoleStaffs(ctx context.Context, roleID int) ([]entities.Staff, error)
	GetUserAbacPolicies(ctx context.Context, staffID int) (entities.AbacPolicies, error)

	// Department operations
	CreateDepartment(ctx context.Context, req *dto.CreateDepartmentReq) (int, error)
	QueryDepartmentList(ctx context.Context) (*dto.DepartmentListResponse, error)
	QueryDepartmentByID(ctx context.Context, deptID int) (*dto.DepartmentResponse, error)
	QueryDepartmentByName(ctx context.Context, deptName string) (*dto.DepartmentResponse, bool, error)
	UpdateDepartment(ctx context.Context, deptID int, req *dto.UpdateDepartmentReq) error
	DeleteDepartment(ctx context.Context, deptID int) error
	AssignDepartmentStaff(ctx context.Context, req *dto.AssignDepartmentStaffReq) error

	// Project operations
	CreateProject(ctx context.Context, req *dto.CreateProjectReq) (int, error)
	QueryProjectList(ctx context.Context) (*dto.ProjectListResponse, error)
	GetProjectByID(ctx context.Context, projectID int) (*dto.ProjectResponse, error)
	GetProjectByName(ctx context.Context, projectName string) (*dto.ProjectResponse, bool, error)
	UpdateProject(ctx context.Context, projectID int, req *dto.UpdateProjectReq) error
	DeleteProject(ctx context.Context, projectID int) error

	// Customer operations
	QueryCustomerList(ctx context.Context, offset, limit int) (*dto.CustomerListResponse, error)
	QueryCustomerByID(ctx context.Context, customerID int) (*dto.CustomerResponse, bool, error)
	DeleteCustomer(ctx context.Context, customerID int) (bool, error)
	GetCustomerByNationalID(ctx context.Context, nationalID string) (*entities.Customer, bool, error)
	UpdateCustomerPassword(ctx context.Context, nationalID, hash string) error
	QueryInvoiceListByCustomer(ctx context.Context, customerID int, statusFilter *int, offset, limit int, orderBy string) (*dto.InvoiceListByCustomerResponse, error)

	// Invoice operations
	QueryInvoiceList(offset, size int, filter dto.InvoiceListFilter, orderBy string) ([]dto.InvoiceItemDetail, int, error)
	QueryInvoiceSummary(filter dto.InvoiceListFilter) (*dto.InvoiceSummary, error)
	QueryInvoiceByID(invoiceID int) (*dto.InvoiceDetailResponse, bool, error)
	UpdateInvoicePayment(invoiceID int, amountReceived int, paymentDate string) (bool, error)

	// Accounting operations
	QueryAccountingInvoiceList(offset, size int, filter dto.AccountingInvoiceFilter, orderBy string) ([]dto.AccountingInvoiceItem, int, error)
	QueryAccountingCaseList(offset, size int, filter dto.AccountingCaseFilter, orderBy string) ([]dto.AccountingCaseItem, int, error)
	QueryDepartmentSummary(offset, size int, filter dto.DepartmentSummaryFilter) ([]dto.DepartmentSummaryItem, int, error)
	QueryDepartmentJointSummary(filter dto.DepartmentJointFilter) ([]dto.DepartmentJointItem, error)
	QueryDepartmentNPL() ([]dto.DepartmentNPLItem, error)

	// Contract operations
	QueryContractByID(contractID int) (*dto.ContractDetailResponse, bool, error)
	CreateContract(req *dto.CreateContractRequest) (int, error)
	SignContract(contractID int, req *dto.SignContractRequest) error
	SignCaseByContractID(contractID int) error

	// Case operations
	QueryCaseList(offset, size int, filter dto.CaseListFilter, orderBy string) ([]dto.CaseListItem, int, error)
	QueryCaseByID(caseID int) (*dto.CaseDetailResponse, bool, error)
	CreateCaseWithCustomer(req *dto.CreateCaseRequest) error
	CreateCaseWithCustomerForExcel(ctx context.Context, req *dto.CreateCaseForExcelRequest) error
	PatchCaseAndCustomerForExcel(ctx context.Context, caseSerialNumber string, data *dto.ApplicationExcelRow) (caseID int, customerID int, err error)
	CreateApplicationCase(ctx context.Context, req *dto.ApplicationExcelRow) error
	GetCaseIDByCaseSerial(ctx context.Context, caseSerial string) (int, bool, error)
	UpdateCaseByID(caseID int, req *dto.UpdateCaseRequest) error
	UpdateCaseStatus(caseID int, status int) error
	DeleteCaseByCaseSerial(caseSerial string) error
	DeleteCaseByID(caseID int) (bool, error) // 新增:根據 ID 刪除案件及其發票
	ApproveCaseWithSerial(caseID int, contractID int) (string, error)
	UpdateCaseDisbursement(caseID int, req *dto.DisbursementRequest) error
	UpdateCaseDisbursementDataOnly(caseID int, req *dto.DisbursementRequest) error
	CalculateRepaymentSchedule(caseID int) (*dto.RepaymentScheduleResponse, error)
	QueryInvoicesByCase(caseID int) (*dto.CaseInvoiceListResponse, error)

	// Test operations (僅供測試環境使用)
	ClearTestData(ctx context.Context) (map[string]int64, error)
}
