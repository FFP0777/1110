package dto

import "time"

// InvoiceListRequest 發票列表查詢請求
type InvoiceListRequest struct {
	Page    int    `form:"page" binding:"omitempty,min=1"`
	Size    int    `form:"page_size" binding:"omitempty,min=1,max=200"`
	OrderBy string `form:"order_by"` // "asc" | "desc"

	// 快篩
	CaseID *int `form:"case_id"`

	// 對齊 case
	CaseSerial   string `form:"case_serial_number"`
	CustomerName string `form:"customer_name"`
	ProjectID    *int   `form:"project_id"`
	CaseStatus   *int   `form:"case_status"`
	DepartmentID *int   `form:"department_id"`
	SalesID      *int   `form:"sales_id"`
	StaffID      *int   `form:"staff_id"`

	// 帳單自身狀態
	InvoiceStatus *int `form:"invoice_status"`
	StatusMode    *int `form:"status_mode"` // 0=>未繳/部分, 1=>已繳

	BillingMonth string `form:"billing_month"` // YYYY-MM 或 YYYY/MM
	DueDateStart string `form:"due_date_start"`
	DueDateEnd   string `form:"due_date_end"`
}

// InvoiceListResponse 發票列表響應
type InvoiceListResponse struct {
	Total   int                 `json:"total"`
	Summary InvoiceSummary      `json:"summary"`
	Items   []InvoiceItemDetail `json:"items"`
}

// InvoiceItemDetail 發票列表項目
type InvoiceItemDetail struct {
	ID               int     `json:"invoice_id"`
	CaseSerialNumber string  `json:"case_serial_number"`
	BillingMonth     string  `json:"billing_month"` // YYYY-MM
	Status           int     `json:"status"`        // invoice_status
	Installment      int     `json:"installment"`
	Principal        int     `json:"principal"`
	Interest         int     `json:"interest"`
	AmountReceived   *int    `json:"amount_received,omitempty"`
	LateFee          *int    `json:"late_fee,omitempty"`
	CustomerName     string  `json:"customer_name"`
	CustomerID       int     `json:"customer_id"`
	DepartmentName   string  `json:"department_name"`
	AmountDue        int     `json:"amount_due"`             // 改為 int，與資料庫一致
	DueDate          string  `json:"due_date"`               // YYYY-MM-DD
	PaymentDate      *string `json:"payment_date,omitempty"` // YYYY-MM-DD
	StaffName        string  `json:"staff_name"`             // 承辦人員姓名
	StaffID          int     `json:"staff_id"`               // 承辦人員ID
}

// InvoiceSummary 發票統計
type InvoiceSummary struct {
	TotalInvoice        int `json:"total_invoice"`
	TotalReceived       int `json:"total_recieved"` // 注意拼寫保持與原系統一致
	TotalPartially      int `json:"total_partially"`
	TotalAmountDue      int `json:"total_amount_due"`
	TotalAmountReceived int `json:"total_amount_received"`
	TotalAmountUnpaid   int `json:"total_amount_unpaid"`
}

// InvoiceDetailResponse 發票詳情響應
type InvoiceDetailResponse struct {
	InvoiceID           int      `json:"invoice_id"`
	CaseID              *int     `json:"case_id,omitempty"`
	CaseSerialNo        *string  `json:"case_serial_number,omitempty"`
	LoanAmount          *int     `json:"loan_amount,omitempty"`
	InterestRate        *float64 `json:"interest_rate,omitempty"`
	CustomerID          *int     `json:"customer_id,omitempty"`
	CustomerName        *string  `json:"customer_name,omitempty"`
	DepartmentID        int      `json:"department_id"`
	DepartmentName      string   `json:"department_name"`
	Principal           int      `json:"principal"`
	Interest            int      `json:"interest"`
	OverDue             int      `json:"overdue"`
	Overpaid            int      `json:"overpaid"`
	AmountDue           int      `json:"amount_due"`
	AmountReceived      *int     `json:"amount_received,omitempty"`
	DueDate             string   `json:"due_date"`
	PaymentDate         *string  `json:"payment_date,omitempty"`
	Status              int      `json:"invoice_status"`
	Installment         int      `json:"installment"`                    // 目前期數
	LoanTerm            int      `json:"loan_term"`                      // 總期數
	IsLast              bool     `json:"is_last"`                        // 是否最後一期
	AccumuOverDue       *int     `json:"accumulated_overdue,omitempty"`  // 累積欠繳
	AccumulatedOverpaid *int     `json:"accumulated_overpaid,omitempty"` // 累積溢繳
	AccumulatedLateFee  *int     `json:"accumulated_late_fee,omitempty"` // 累積滯納金
	BankAccount         string   `json:"bank_account"`                   // 銀行帳號
}

// UpdateInvoicePaymentRequest 更新發票付款請求
type UpdateInvoicePaymentRequest struct {
	AmountReceived int    `json:"amount_received" binding:"required,min=0"`
	PaymentDate    string `json:"payment_date" binding:"required,datetime=2006-01-02"`
}

// InvoiceListFilter 用於 Repository 層的過濾條件
type InvoiceListFilter struct {
	CaseID       *int
	CaseSerial   string
	CustomerName string
	ProjectID    *int
	CaseStatus   *int
	DepartmentID *int
	SalesID      *int
	StaffID      *int

	InvoiceStatus *int
	StatusMode    *int

	DueStart *time.Time
	DueEnd   *time.Time
}

// InvoiceListByCustomerResponse 客戶端發票列表響應
type InvoiceListByCustomerResponse struct {
	Total int                 `json:"total"`
	Items []InvoiceItemDetail `json:"items"`
}
