package dto

import (
	"database/sql"
	"time"
)

// AccountingInvoiceRequest 會計發票列表查詢請求
type AccountingInvoiceRequest struct {
	Page             int    `form:"page"`
	Size             int    `form:"page_size" binding:"max=200"`
	OrderBy          string `form:"order_by"`           // "asc" or "desc"
	CustomerName     string `form:"customer_name"`      // 模糊
	CaseSerialNumber string `form:"case_serial_number"` // 案件編號
	DueYM            string `form:"due_ym"`             // YYYY-MM
	BillingMonth     string `form:"billing_month"`      // 與 due_ym 相同，兼容舊參數
	PayStart         string `form:"payment_date_start"` // YYYY-MM-DD
	PayEnd           string `form:"payment_date_end"`   // YYYY-MM-DD
	InvoiceStatus    *int   `form:"invoice_status"`
	DepartmentID     *int   `form:"department_id"`
	ProjectID        *int   `form:"project_id"`
}

// AccountingInvoiceItem 會計發票列表項目
type AccountingInvoiceItem struct {
	BillingMonth       string         `json:"billing_month"`
	DepartmentName     string         `json:"dept_name"`
	SelfDisbursement   string         `json:"self_disbursement"`
	StaffName          string         `json:"staff_name"`
	CustomerName       string         `json:"customer_name"`
	CaseSerialNumber   string         `json:"case_serial_number"`
	BankAccount        string         `json:"bank_account"`
	ProjectName        string         `json:"project_name"`
	Installment        int            `json:"installment"`
	DueDate            string         `json:"due_date"`
	RemainingPrincipal int64          `json:"remaining_principal"`
	AmountDue          int64          `json:"amount_due"`
	Principal          int64          `json:"principal"`
	Interest           int64          `json:"interest"`
	LateFee            int64          `json:"late_fee"`
	PaymentDate        sql.NullString `json:"payment_date"`
	AmountReceived     sql.NullInt64  `json:"amount_received"`
	InterestReceived   sql.NullInt64  `json:"interest_received"`
	PrincipalReceived  sql.NullInt64  `json:"principal_received"`
	OverdueDays        int            `json:"overdue_days"`
	PaidOverdueDays    int            `json:"paid_overdue_days"`
}

// AccountingInvoiceResponse 會計發票列表響應
type AccountingInvoiceResponse struct {
	Total int                     `json:"total"`
	Items []AccountingInvoiceItem `json:"items"`
}

// AccountingCaseRequest 會計案件列表查詢請求
type AccountingCaseRequest struct {
	Page         int    `form:"page"`
	Size         int    `form:"page_size" binding:"max=200"`
	CustomerName string `form:"customer_name"`
	CaseSerial   string `form:"case_serial_number"`
	DepartmentID *int   `form:"department_id"`
	DisbStart    string `form:"disbursement_date_start"` // YYYY-MM-DD
	DisbEnd      string `form:"disbursement_date_end"`   // YYYY-MM-DD
	OrderBy      string `form:"order_by"`                // "asc" | "desc"
}

// AccountingCaseItem 會計案件列表項目
// singda-backend
// 注意：JSON tag 必須用 PascalCase，型別用 sql.NullTime/sql.NullString
type AccountingCaseItem struct {
	DisbursementDate       sql.NullTime   `json:"DisbursementDate"`
	SelfDisbursement       string         `json:"SelfDisbursement"`
	DepartmentName         string         `json:"DepartmentName"`
	CustomerName           string         `json:"CustomerName"`
	CaseSerialNumber       sql.NullString `json:"CaseSerialNumber"`
	BankAccount            string         `json:"BankAccount"`
	ProjectName            string         `json:"ProjectName"`
	LoanAmount             int            `json:"LoanAmount"`
	LoanTerm               int            `json:"LoanTerm"`
	PerTotal               int            `json:"PerTotal"`
	PerPrincipal           int            `json:"PerPrincipal"`
	PerInterest            int            `json:"PerInterest"`
	NetDisbursementAmount  int            `json:"NetDisbursementAmount"`
	CMRF                   int            `json:"CMRF"`
	CompanyRevenue         int            `json:"CompanyRevenue"`
	ChannelCommission      int            `json:"ChannelCommission"`
	Payee1                 string         `json:"Payee1"`
	RemittanceAmount1      int            `json:"RemittanceAmount1"`
	RemittanceDate1        sql.NullTime   `json:"RemittanceDate1"`
	Payee2                 string         `json:"Payee2"`
	RemittanceAmount2      int            `json:"RemittanceAmount2"`
	RemittanceDate2        sql.NullTime   `json:"RemittanceDate2"`
	AccountsReceivable     int            `json:"AccountsReceivable"`
	InterestReceivable     int            `json:"InterestReceivable"`
	TotalReceived          int            `json:"TotalReceived"`
	TotalPrincipalReceived int            `json:"TotalPrincipalReceived"`
	TotalInterestReceived  int            `json:"TotalInterestReceived"`
}

// AccountingCaseResponse 會計案件列表響應
type AccountingCaseResponse struct {
	Total int                  `json:"total"`
	Items []AccountingCaseItem `json:"items"`
}

// DepartmentSummaryRequest 部門摘要查詢請求
type DepartmentSummaryRequest struct {
	Page      int    `form:"page"`
	Size      int    `form:"page_size" binding:"max=200"`
	StartDate string `form:"start_date"` // YYYY-MM-DD
	EndDate   string `form:"end_date"`   // YYYY-MM-DD
}

// DepartmentSummaryItem 部門摘要項目
type DepartmentSummaryItem struct {
	DeptName                   string `json:"dept_name"`
	LoanAmount                 int    `json:"loan_amount"`
	Quantity                   int    `json:"quantity"`
	TotalNetDisbursementAmount int    `json:"total_net_disbursement_amount"`
	TCMRF                      int    `json:"TCMRF"`
	TotalCompanyRevenue        int    `json:"total_company_revenue"`
	TotalChannelCommission     int    `json:"total_channel_commission"`
	TotalAccountsReceivable    int    `json:"total_accounts_receivable"`
	TotalInterest              int    `json:"total_interest"`
	TotalAmountReceived        int    `json:"total_amount_received"`
	TotalPrincipalReceived     int    `json:"total_principal_received"`
	TotalInterestReceived      int    `json:"total_interest_received"`
}

// DepartmentSummaryResponse 部門摘要響應
type DepartmentSummaryResponse struct {
	Total int                     `json:"total"`
	Items []DepartmentSummaryItem `json:"items"`
}

// DepartmentJointRequest 部門聯合統計查詢請求
type DepartmentJointRequest struct {
	StartDate string `form:"start_date"` // YYYY-MM-DD
	EndDate   string `form:"end_date"`   // YYYY-MM-DD
}

// DepartmentJointItem 部門聯合統計項目
type DepartmentJointItem struct {
	DeptName                   string `json:"dept_name"`
	LoanAmount                 int    `json:"loan_amount"`
	Quantity                   int    `json:"quantity"`
	TotalNetDisbursementAmount int    `json:"total_net_disbursement_amount"`
	TCMRF                      int    `json:"TCMRF"`
	BPC                        int    `json:"BPC"`
	InterestReceivable         int    `json:"interest_receivable"`
	BPCPD                      int    `json:"BPCPD"`
	TotalPrincipalReceived     int    `json:"total_principal_received"`
	TotalInterestReceived      int    `json:"total_interest_received"`
	TotalUnpaidPrincipal       int    `json:"total_unpaid_principal"`
	TotalUnpaidInterest        int    `json:"total_unpaid_interest"`
}

// DepartmentJointResponse 部門聯合統計響應
type DepartmentJointResponse struct {
	Items []DepartmentJointItem `json:"items"`
}

// DepartmentNPLItem 部門NPL統計項目
type DepartmentNPLItem struct {
	DeptName        string        `json:"dept_name"`
	LoanAmount      int           `json:"loan_amount"`
	LoanOverdue     int           `json:"loan_overdue"`
	TotalQuantity   int           `json:"total_quantity"`
	Overdue7to13    OverdueBucket `json:"overdue7days"`
	Overdue14to20   OverdueBucket `json:"overdue14days"`
	Overdue21to29   OverdueBucket `json:"overdue21days"`
	Overdue30to59   OverdueBucket `json:"overdue30days"`
	Overdue60to89   OverdueBucket `json:"overdue60days"`
	Overdue90to119  OverdueBucket `json:"overdue90days"`
	Overdue120to149 OverdueBucket `json:"overdue120days"`
	Overdue150to179 OverdueBucket `json:"overdue150days"`
}

// OverdueBucket 逾期區間統計
type OverdueBucket struct {
	Amount           int     `json:"amount"`
	Quantity         int     `json:"quantity"`
	QuantityNPLRatio float64 `json:"Quantity_NPLRatio"`
	NPLRatio         float64 `json:"NPLRatio"`
}

// DepartmentNPLResponse 部門NPL統計響應
type DepartmentNPLResponse struct {
	Items []DepartmentNPLItem `json:"items"`
}

// Filter structures for repository layer
type AccountingInvoiceFilter struct {
	CustomerName     string
	CaseSerialNumber string
	DepartmentID     *int
	ProjectID        *int
	InvoiceStatus    *int
	DueStart         *time.Time
	DueEnd           *time.Time
	PayStart         *time.Time
	PayEnd           *time.Time
}

type AccountingCaseFilter struct {
	CustomerName string
	CaseSerial   string
	DepartmentID *int
	DisbStart    *time.Time
	DisbEnd      *time.Time
}

type DepartmentSummaryFilter struct {
	DisbStart *time.Time
	DisbEnd   *time.Time
}

type DepartmentJointFilter struct {
	DisbStart *time.Time
	DisbEnd   *time.Time
}
