package service

import (
	"context"
	"fmt"
	"lightpay-backend/internal/application/dto"
	"lightpay-backend/internal/domain/repositories"
)

// CaseService 案件服務
type CaseService struct {
	repo repositories.DatabaseRepo
}

// NewCaseService 創建案件服務
func NewCaseService(repo repositories.DatabaseRepo) *CaseService {
	return &CaseService{
		repo: repo,
	}
}

// GetCaseList 獲取案件列表
func (s *CaseService) GetCaseList(offset, size int, filter dto.CaseListFilter, orderBy string) (*dto.CaseListResponse, error) {
	items, total, err := s.repo.QueryCaseList(offset, size, filter, orderBy)
	if err != nil {
		return nil, fmt.Errorf("query case list failed: %w", err)
	}

	// 確保返回空陣列而不是 null
	if items == nil {
		items = []dto.CaseListItem{}
	}

	return &dto.CaseListResponse{
		Total: total,
		Items: items,
	}, nil
}

// GetCaseByID 根據ID獲取案件詳情
func (s *CaseService) GetCaseByID(caseID int) (*dto.CaseDetailResponse, bool, error) {
	return s.repo.QueryCaseByID(caseID)
}

// CreateCase 建立新案件（包含客戶）
func (s *CaseService) CreateCase(req *dto.CreateCaseRequest) error {
	if req == nil {
		return fmt.Errorf("request cannot be nil")
	}

	return s.repo.CreateCaseWithCustomer(req)
}

// UpdateCase 更新案件資訊
func (s *CaseService) UpdateCase(caseID int, req *dto.UpdateCaseRequest) error {
	if req == nil {
		return fmt.Errorf("request cannot be nil")
	}

	return s.repo.UpdateCaseByID(caseID, req)
}

// UpdateCaseStatus 更新案件狀態
func (s *CaseService) UpdateCaseStatus(caseID int, status int) error {
	return s.repo.UpdateCaseStatus(caseID, status)
}

// DeleteCase 刪除案件（包含相關invoice）
func (s *CaseService) DeleteCase(caseSerial string) error {
	if caseSerial == "" {
		return fmt.Errorf("case serial number cannot be empty")
	}

	return s.repo.DeleteCaseByCaseSerial(caseSerial)
}

// DeleteCaseByID 根據案件ID刪除案件及其發票
func (s *CaseService) DeleteCaseByID(caseID int) (bool, error) {
	if caseID <= 0 {
		return false, fmt.Errorf("invalid case ID")
	}

	deleted, err := s.repo.DeleteCaseByID(caseID)
	if err != nil {
		return false, fmt.Errorf("delete case by ID failed: %w", err)
	}

	return deleted, nil
}

// ApproveCase 核准案件（生成案件編號）
func (s *CaseService) ApproveCase(caseID int, contractID int) (string, error) {
	caseSerial, err := s.repo.ApproveCaseWithSerial(caseID, contractID)
	if err != nil {
		return "", fmt.Errorf("approve case failed: %w", err)
	}

	return caseSerial, nil
}

// UpdateDisbursement 更新撥款資料並產生invoice還款表
func (s *CaseService) UpdateDisbursement(caseID int, req *dto.DisbursementRequest) error {
	if req == nil {
		return fmt.Errorf("request cannot be nil")
	}

	return s.repo.UpdateCaseDisbursement(caseID, req)
}

// UpdateDisbursementDataOnly 只更新撥款資料，不產生invoice
func (s *CaseService) UpdateDisbursementDataOnly(caseID int, req *dto.DisbursementRequest) error {
	if req == nil {
		return fmt.Errorf("request cannot be nil")
	}

	return s.repo.UpdateCaseDisbursementDataOnly(caseID, req)
}

// GetRepaymentSchedule 獲取還款表試算
func (s *CaseService) GetRepaymentSchedule(caseID int) (*dto.RepaymentScheduleResponse, error) {
	return s.repo.CalculateRepaymentSchedule(caseID)
}

// GetInvoicesByCase 獲取案件的發票列表
func (s *CaseService) GetInvoicesByCase(caseID int) (*dto.CaseInvoiceListResponse, error) {
	return s.repo.QueryInvoicesByCase(caseID)
}

// CreateApplicationCase 建立申請案件（草稿案件）
func (s *CaseService) CreateApplicationCase(ctx context.Context, req *dto.ApplicationExcelRow) error {
	if req == nil {
		return fmt.Errorf("request cannot be nil")
	}

	return s.repo.CreateApplicationCase(ctx, req)
}
