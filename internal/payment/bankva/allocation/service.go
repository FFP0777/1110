package allocation

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"math"
	"time"
)

// AllocationService 還款分配服務
type AllocationService struct {
	invoiceRepo InvoiceRepository
	db          *sql.DB // 用於案件結清查詢
	strategy    AllocationStrategy
}

// NewAllocationService 建立分配服務
func NewAllocationService(invoiceRepo InvoiceRepository, db *sql.DB) *AllocationService {
	return &AllocationService{
		invoiceRepo: invoiceRepo,
		db:          db,
		strategy:    StrategyFIFO, // 預設使用 FIFO 策略
	}
}

// AllocatePayment 自動分配還款到各期發票
func (s *AllocationService) AllocatePayment(ctx context.Context, req *AllocationRequest) (*AllocationResult, error) {
	// 1. 查詢該案件的未繳清發票（按期數排序）
	unpaidInvoices, err := s.invoiceRepo.FindUnpaidByCaseID(ctx, req.CaseID)
	if err != nil {
		return nil, fmt.Errorf("failed to find unpaid invoices: %w", err)
	}

	if len(unpaidInvoices) == 0 {
		return nil, fmt.Errorf("no unpaid invoices found for case %d", req.CaseID)
	}

	// 2. 執行分配邏輯
	result := &AllocationResult{
		Allocations: []InvoiceAllocation{},
	}

	remainingAmount := req.PaymentAmount

	for _, invoice := range unpaidInvoices {
		if remainingAmount <= 0 {
			break
		}

		// 計算該期還需要繳多少
		needed := float64(invoice.AmountDue - invoice.AmountReceived)

		// 決定這期可以分配多少
		allocated := math.Min(needed, remainingAmount)

		// 記錄分配前的狀態
		previousPaid := float64(invoice.AmountReceived)

		// 分配利息和本金
		interestAllocated, principalAllocated := s.allocateInterestAndPrincipal(
			invoice,
			allocated,
		)

		// 更新發票的繳款資訊
		invoice.AmountReceived += int(allocated)
		invoice.InterestReceived += int(interestAllocated)
		invoice.PrincipalReceived += int(principalAllocated)

		// ⭐ 計算滯納金（與舊版一致）
		invoice.LateFee = s.calculateLateFee(invoice, req.PaymentDate)

		// 計算欠繳或溢繳（含容差處理）
		diff := invoice.AmountDue - invoice.AmountReceived

		if diff > 50 {
			// 差額超過 50，算部分繳款
			invoice.Overdue = diff
			invoice.Overpaid = 0
			invoice.InvoiceStatus = 2 // 部分繳款
		} else if diff >= 0 {
			// 差額在 50 元容差內，算繳清，但記錄欠繳金額
			invoice.Overdue = diff
			invoice.Overpaid = 0
			invoice.InvoiceStatus = 1 // 繳清
		} else {
			// 溢繳
			invoice.Overdue = 0
			invoice.Overpaid = -diff
			invoice.InvoiceStatus = 1 // 繳清
		}

		// 更新剩餘本金
		invoice.OutstandingPrincipal = invoice.Principal - invoice.PrincipalReceived

		// 儲存更新
		if err := s.invoiceRepo.UpdateInvoicePayment(ctx, invoice); err != nil {
			log.Printf("Warning: Failed to update invoice %d: %v", invoice.InvoiceID, err)
		}

		// 記錄分配明細
		status := s.determineStatus(float64(invoice.AmountReceived), float64(invoice.AmountDue))
		alloc := InvoiceAllocation{
			InvoiceID:          invoice.InvoiceID,
			Installment:        invoice.Installment,
			AllocatedAmount:    allocated,
			PreviousPaid:       previousPaid,
			NewPaidAmount:      float64(invoice.AmountReceived),
			AmountDue:          float64(invoice.AmountDue),
			Status:             status,
			InterestAllocated:  interestAllocated,
			PrincipalAllocated: principalAllocated,
		}

		result.Allocations = append(result.Allocations, alloc)
		result.TotalAllocated += allocated

		if status == "paid" {
			result.FullyPaidCount++
		} else if status == "partial" {
			result.PartialPaidCount++
		}

		// 扣除已分配的金額
		remainingAmount -= allocated
	}

	// 3. 處理剩餘金額（溢繳）
	result.RemainingAmount = remainingAmount

	if remainingAmount > 0 {
		log.Printf("Warning: Payment has remaining amount %.2f (overpayment)", remainingAmount)
		// TODO: 可以記錄到預繳款表，或者分配到最後一期的 overpaid
	}

	// ⭐ 4. 檢查並結清案件（與舊版一致）
	if err := s.checkAndSettleCase(ctx, req.CaseID); err != nil {
		log.Printf("Warning: Failed to check case settlement: %v", err)
		// 不返回錯誤，因為分配已經成功
	}

	return result, nil
}

// allocateInterestAndPrincipal 分配利息和本金
func (s *AllocationService) allocateInterestAndPrincipal(invoice *Invoice, amount float64) (interest float64, principal float64) {
	// 優先抵利息，剩餘抵本金

	// 計算還需要繳的利息
	remainingInterest := float64(invoice.Interest - invoice.InterestReceived)

	if amount <= remainingInterest {
		// 全部分配給利息
		interest = amount
		principal = 0
	} else {
		// 利息分配完，剩餘分配給本金
		interest = remainingInterest
		principal = amount - interest
	}

	return interest, principal
}

// determineStatus 判斷繳款狀態（加入容差處理，與舊版一致）
// 差額 > 50 才算部分繳款，<= 50 算繳清（但記錄 overdue）
func (s *AllocationService) determineStatus(amountReceived, amountDue float64) string {
	diff := amountDue - amountReceived

	if diff > 50 {
		// 差額超過 50，算部分繳款
		if amountReceived > 0 {
			return "partial"
		}
		return "unpaid"
	} else if diff >= 0 {
		// 差額在 50 元內，容差範圍，算繳清
		return "paid"
	} else {
		// 溢繳
		return "overpaid"
	}
}

// GetUnpaidInvoices 查詢未繳清的發票
func (s *AllocationService) GetUnpaidInvoices(ctx context.Context, caseID int) ([]*Invoice, error) {
	return s.invoiceRepo.FindUnpaidByCaseID(ctx, caseID)
}

// GetInvoiceSummary 取得發票摘要（用於前端顯示）
func (s *AllocationService) GetInvoiceSummary(ctx context.Context, caseID int) (map[string]interface{}, error) {
	invoices, err := s.invoiceRepo.FindUnpaidByCaseID(ctx, caseID)
	if err != nil {
		return nil, err
	}

	totalDue := 0
	totalReceived := 0
	totalOverdue := 0

	for _, inv := range invoices {
		totalDue += inv.AmountDue
		totalReceived += inv.AmountReceived
		totalOverdue += inv.Overdue
	}

	return map[string]interface{}{
		"unpaid_count":    len(invoices),
		"total_due":       totalDue,
		"total_received":  totalReceived,
		"total_overdue":   totalOverdue,
		"total_remaining": totalDue - totalReceived,
	}, nil
}

// calculateLateFee 計算滯納金（與舊版邏輯一致）
// 滯納金公式：應繳金額 * 逾期天數 * 利率 / 10000
// 超過 7 天才計算滯納金
func (s *AllocationService) calculateLateFee(invoice *Invoice, paymentDate time.Time) int {
	if invoice.DueDate.After(paymentDate) {
		return 0 // 未逾期，無滯納金
	}

	daysLate := int(paymentDate.Sub(invoice.DueDate).Hours() / 24)

	if daysLate <= 7 {
		return 0 // 7 天內不計算滯納金
	}

	// 滯納金 = 應繳金額 * 逾期天數 * 利率 / 10000
	lateFee := float64(invoice.AmountDue) * float64(daysLate) * invoice.InterestRate / 10000.0

	return int(lateFee)
}

// checkAndSettleCase 檢查並結清案件（與舊版邏輯一致）
// 若該案件所有 invoice 都已繳清（invoice_status = 1），則更新 case_status = 8（結清）
func (s *AllocationService) checkAndSettleCase(ctx context.Context, caseID int) error {
	// 查詢該 case 是否還有未繳清的 invoice
	query := "SELECT COUNT(*) FROM invoice WHERE case_id = ? AND invoice_status != 1"

	var notPaidCount int
	err := s.db.QueryRowContext(ctx, query, caseID).Scan(&notPaidCount)
	if err != nil {
		return fmt.Errorf("failed to check case settlement: %w", err)
	}

	// 若所有 invoice 都已繳清，更新案件狀態為結清
	if notPaidCount == 0 {
		updateQuery := "UPDATE cases SET case_status = 8 WHERE id = ?"
		_, err = s.db.ExecContext(ctx, updateQuery, caseID)
		if err != nil {
			return fmt.Errorf("failed to settle case: %w", err)
		}
		log.Printf("案件 %d 已結清，更新 case_status = 8", caseID)
	}

	return nil
}
