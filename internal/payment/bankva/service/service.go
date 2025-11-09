package service

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"

	"lightpay-backend/internal/domain/entities"
	"lightpay-backend/internal/payment/bankva/allocation"
	"lightpay-backend/internal/payment/bankva/client"
	"lightpay-backend/internal/payment/bankva/models"
	"lightpay-backend/internal/payment/bankva/repository"
)

// VirtualAccountService 虛擬帳號服務
type VirtualAccountService struct {
	vaRepo            repository.VirtualAccountRepository
	paymentRepo       repository.PaymentRepository
	blockRepo         repository.BlockAmountRepository
	bankClient        *client.Client
	allocationService *allocation.AllocationService // 新增：還款分配服務
}

// NewVirtualAccountService 建立虛擬帳號服務
func NewVirtualAccountService(
	vaRepo repository.VirtualAccountRepository,
	paymentRepo repository.PaymentRepository,
	blockRepo repository.BlockAmountRepository,
	bankClient *client.Client,
	allocationService *allocation.AllocationService,
) *VirtualAccountService {
	return &VirtualAccountService{
		vaRepo:            vaRepo,
		paymentRepo:       paymentRepo,
		blockRepo:         blockRepo,
		bankClient:        bankClient,
		allocationService: allocationService,
	}
}

// RegisterVirtualAccountRequest 註冊虛擬帳號請求
type RegisterVirtualAccountRequest struct {
	ContractID     *int   // 合約 ID
	CaseID         *int   // 案件 ID
	VirtualAccount string // 虛擬帳號（16碼）
	CheckRepeat    string // 是否可重複入帳 (Y/N)
	CheckSingle    string // 是否檢核單筆金額 (Y/N)
	SingleLimit    string // 單筆金額限制
	CheckTotal     string // 是否檢核總金額 (Y/N)
	TotalLimit     string // 總金額限制
	CheckDeadline  string // 是否檢核付款期限 (Y/N)
	Deadline       string // 付款期限 (YYYYMMDDhhmm)
	RecycleDate    string // 虛擬帳號回收日期 (YYYYMMDD)
}

// generateUUID 產生 UUID
func generateUUID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// RegisterVirtualAccount 註冊虛擬帳號
func (s *VirtualAccountService) RegisterVirtualAccount(ctx context.Context, req *RegisterVirtualAccountRequest) (*entities.VirtualAccount, error) {
	// 產生 UUID
	requestUUID := generateUUID()

	// 準備回應資料
	var responseUUID, responseVTACCT string

	// 如果有 bankClient，則呼叫板信 API
	if s.bankClient != nil {
		bankReq := &models.RegisterAccountRequestData{
			UUID:        requestUUID,
			VTACCT:      req.VirtualAccount,
			CHKREPEAT:   req.CheckRepeat,
			CHKSINGLE:   req.CheckSingle,
			SINGLELIMIT: req.SingleLimit,
			CHKTOT:      req.CheckTotal,
			TOTLIMIT:    req.TotalLimit,
			CHKDEADLINE: req.CheckDeadline,
			DEADLINE:    req.Deadline,
			RECYCLEDATE: req.RecycleDate,
		}

		resp, err := s.bankClient.RegisterAccount(ctx, bankReq)
		if err != nil {
			return nil, fmt.Errorf("failed to register virtual account with bank: %w", err)
		}
		responseUUID = resp.UUID
		responseVTACCT = resp.VTACCT
	} else {
		// 測試模式：沒有 bankClient 時使用請求中的資料
		responseUUID = requestUUID
		responseVTACCT = req.VirtualAccount
	}

	// 儲存到資料庫
	va := &entities.VirtualAccount{
		ContractID:      req.ContractID,
		CaseID:          req.CaseID,
		UUID:            responseUUID,
		VirtualAccount:  responseVTACCT,
		CheckRepeat:     req.CheckRepeat,
		CheckSingle:     req.CheckSingle,
		SingleLimit:     req.SingleLimit,
		CheckTotal:      req.CheckTotal,
		TotalLimit:      req.TotalLimit,
		TotalAccumulate: "0",
		CheckDeadline:   req.CheckDeadline,
		Deadline:        req.Deadline,
		RecycleDate:     req.RecycleDate,
		Status:          "active",
		RegisteredAt:    time.Now(),
	}

	if err := s.vaRepo.Create(ctx, va); err != nil {
		return nil, fmt.Errorf("failed to save virtual account to database: %w", err)
	}

	return va, nil
}

// CancelVirtualAccount 註銷虛擬帳號
func (s *VirtualAccountService) CancelVirtualAccount(ctx context.Context, virtualAccount string) error {
	// 查詢虛擬帳號
	va, err := s.vaRepo.FindByVirtualAccount(ctx, virtualAccount)
	if err != nil {
		return fmt.Errorf("virtual account not found: %w", err)
	}

	// 如果有 bankClient，則呼叫板信 API
	if s.bankClient != nil {
		bankReq := &models.CancelAccountRequestData{
			UUID:   va.UUID,
			VTACCT: virtualAccount,
		}

		_, err = s.bankClient.CancelAccount(ctx, bankReq)
		if err != nil {
			return fmt.Errorf("failed to cancel virtual account with bank: %w", err)
		}
	}

	// 更新資料庫狀態
	now := time.Now()
	va.Status = "cancelled"
	va.CancelledAt = &now

	if err := s.vaRepo.Update(ctx, va); err != nil {
		return fmt.Errorf("failed to update virtual account status: %w", err)
	}

	return nil
}

// ProcessPaymentNotification 處理繳款通知
func (s *VirtualAccountService) ProcessPaymentNotification(ctx context.Context, notification *models.PaymentNotificationData) error {
	// 檢查是否已處理過（防止重複）
	existingPayment, err := s.paymentRepo.FindByUUID(ctx, notification.UUID)
	if err == nil && existingPayment != nil {
		return fmt.Errorf("payment already processed: %s", notification.UUID)
	}

	// 查詢虛擬帳號資訊
	va, err := s.vaRepo.FindByVirtualAccount(ctx, notification.VTACCT)
	if err != nil {
		return fmt.Errorf("virtual account not found: %w", err)
	}

	// 建立繳款記錄
	payment := &entities.Payment{
		ContractID:       va.ContractID,
		CaseID:           va.CaseID,
		UUID:             notification.UUID,
		VirtualAccount:   notification.VTACCT,
		Amount:           notification.TXNAMOUNT,
		PaymentDateTime:  notification.TXNDATETIME,
		PayBank:          notification.PAYBANK,
		PayAccount:       notification.PAYACCT,
		TransactionSeqNo: notification.HOSTTXNSEQNO,
		KeySN:            notification.KeySN,
		Status:           "processed",
	}

	now := time.Now()
	payment.ProcessedAt = &now

	if err := s.paymentRepo.Create(ctx, payment); err != nil {
		return fmt.Errorf("failed to save payment record: %w", err)
	}

	// 更新累計金額
	if err := s.vaRepo.UpdateAccumulate(ctx, notification.VTACCT, notification.TXNAMOUNT); err != nil {
		return fmt.Errorf("failed to update accumulated amount: %w", err)
	}

	// ✨ 新增：自動分配還款到各期發票
	if s.allocationService != nil && va.CaseID != nil {
		// 解析金額（字串轉浮點數）
		paymentAmount := parseAmount(notification.TXNAMOUNT)

		allocationReq := &allocation.AllocationRequest{
			CaseID:        *va.CaseID,
			PaymentAmount: paymentAmount,
			PaymentDate:   parseDateTime(notification.TXNDATETIME),
			PaymentID:     payment.ID,
		}

		result, err := s.allocationService.AllocatePayment(ctx, allocationReq)
		if err != nil {
			// 分配失敗不影響繳款記錄，只記錄警告
			fmt.Printf("Warning: Failed to allocate payment: %v\n", err)
		} else {
			fmt.Printf("Payment allocated successfully: %d invoices updated, %.2f allocated, %.2f remaining\n",
				result.FullyPaidCount+result.PartialPaidCount,
				result.TotalAllocated,
				result.RemainingAmount)
		}
	}

	return nil
}

// ProcessBlockNotification 處理圈存通知
func (s *VirtualAccountService) ProcessBlockNotification(ctx context.Context, notification *models.BlockAmountNotificationData) error {
	// 檢查是否已處理過
	existingBlock, err := s.blockRepo.FindByUUID(ctx, notification.UUID)
	if err == nil && existingBlock != nil {
		return fmt.Errorf("block amount already processed: %s", notification.UUID)
	}

	// 查詢虛擬帳號資訊
	va, err := s.vaRepo.FindByVirtualAccount(ctx, notification.VTACCT)
	if err != nil {
		return fmt.Errorf("virtual account not found: %w", err)
	}

	// 建立圈存記錄
	block := &entities.BlockAmount{
		ContractID:       va.ContractID,
		UUID:             notification.UUID,
		VirtualAccount:   notification.VTACCT,
		Amount:           notification.Amount,
		BlockDateTime:    notification.BlockDateTime,
		HoldCode:         notification.HoldCode,
		BlockCode:        notification.BlockCode,
		BlockRemark:      notification.BlockRemark,
		TxnDateTime:      notification.TxnDateTime,
		TransactionSeqNo: notification.HOSTTXNSEQNO,
		KeySN:            notification.KeySN,
		Status:           "processed",
	}

	now := time.Now()
	block.ProcessedAt = &now

	if err := s.blockRepo.Create(ctx, block); err != nil {
		return fmt.Errorf("failed to save block amount record: %w", err)
	}

	return nil
}

// GetVirtualAccountByContract 根據合約 ID 查詢虛擬帳號
func (s *VirtualAccountService) GetVirtualAccountByContract(ctx context.Context, contractID int) (*entities.VirtualAccount, error) {
	return s.vaRepo.FindByContractID(ctx, contractID)
}

// GetPaymentsByContract 根據合約 ID 查詢繳款記錄
func (s *VirtualAccountService) GetPaymentsByContract(ctx context.Context, contractID int) ([]*entities.Payment, error) {
	return s.paymentRepo.FindByContractID(ctx, contractID)
}

// parseAmount 解析金額字串（移除小數點，轉換為浮點數）
func parseAmount(amountStr string) float64 {
	// 假設金額格式為整數字串（例如 "5000" 代表 50.00）
	// 根據實際板信 API 格式調整
	var amount float64
	fmt.Sscanf(amountStr, "%f", &amount)
	return amount
}

// parseDateTime 解析日期時間字串
func parseDateTime(datetimeStr string) time.Time {
	// 假設格式為 "YYYYMMDDHHmmss"
	// 根據實際板信 API 格式調整
	t, err := time.Parse("20060102150405", datetimeStr)
	if err != nil {
		return time.Now()
	}
	return t
}
