package allocation

import "time"

// AllocationRequest 還款分配請求
type AllocationRequest struct {
	CaseID        int       `json:"case_id"`        // 案件ID
	PaymentAmount float64   `json:"payment_amount"` // 入帳金額
	PaymentDate   time.Time `json:"payment_date"`   // 入帳日期
	PaymentID     int       `json:"payment_id"`     // 繳款記錄ID（關聯 payments 表）
}

// AllocationResult 還款分配結果
type AllocationResult struct {
	Allocations      []InvoiceAllocation `json:"allocations"`        // 分配明細
	TotalAllocated   float64             `json:"total_allocated"`    // 總分配金額
	RemainingAmount  float64             `json:"remaining_amount"`   // 剩餘金額（溢繳）
	FullyPaidCount   int                 `json:"fully_paid_count"`   // 完全繳清的期數
	PartialPaidCount int                 `json:"partial_paid_count"` // 部分繳款的期數
}

// InvoiceAllocation 單期分配明細
type InvoiceAllocation struct {
	InvoiceID          int     `json:"invoice_id"`          // 發票ID
	Installment        int     `json:"installment"`         // 期數
	AllocatedAmount    float64 `json:"allocated_amount"`    // 本次分配金額
	PreviousPaid       float64 `json:"previous_paid"`       // 之前已繳
	NewPaidAmount      float64 `json:"new_paid_amount"`     // 新的已繳金額
	AmountDue          float64 `json:"amount_due"`          // 應繳金額
	Status             string  `json:"status"`              // 狀態：paid/partial/overpaid
	InterestAllocated  float64 `json:"interest_allocated"`  // 分配到利息的金額
	PrincipalAllocated float64 `json:"principal_allocated"` // 分配到本金的金額
}

// AllocationStrategy 分配策略
type AllocationStrategy string

const (
	StrategyFIFO          AllocationStrategy = "fifo"           // 先進先出（按期數）
	StrategyInterestFirst AllocationStrategy = "interest_first" // 優先抵利息
	StrategyOverdueFirst  AllocationStrategy = "overdue_first"  // 優先抵欠款
)
