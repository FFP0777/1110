package allocation

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// Invoice 對應資料庫 invoice 表
type Invoice struct {
	InvoiceID            int        `gorm:"column:invoice_id;primaryKey"`
	CaseID               int        `gorm:"column:case_id"`
	InvoiceStatus        int        `gorm:"column:invoice_status"` // 0:未繳, 1:已繳
	DepartmentID         int        `gorm:"column:department_id"`
	Installment          int        `gorm:"column:installment"`
	DueDate              time.Time  `gorm:"column:due_date"`
	Principal            int        `gorm:"column:principal"`          // 應繳本金
	Interest             int        `gorm:"column:interest"`           // 應繳利息
	AmountDue            int        `gorm:"column:amount_due"`         // 本期應繳
	AmountReceived       int        `gorm:"column:amount_received"`    // 實收金額
	InterestReceived     int        `gorm:"column:interest_received"`  // 實收利息
	PrincipalReceived    int        `gorm:"column:principal_received"` // 實收本金
	PaymentDate          *time.Time `gorm:"column:payment_date"`
	Overdue              int        `gorm:"column:overdue"`               // 欠繳金額
	Overpaid             int        `gorm:"column:overpaid"`              // 溢繳金額
	LateFee              int        `gorm:"column:late_fee"`              // 滯納金
	OutstandingPrincipal int        `gorm:"column:outstanding_principal"` // 剩餘本金
	InterestRate         float64    // 從 cases 表 JOIN 取得的利率（用於滯納金計算）
	TimeAdded            time.Time  `gorm:"column:time_added"`
	TimeModified         time.Time  `gorm:"column:time_modified"`
}

func (Invoice) TableName() string {
	return "invoice"
}

// InvoiceRepository Invoice 資料庫操作
type InvoiceRepository interface {
	// FindUnpaidByCaseID 查詢案件的未繳清發票（按期數排序）
	FindUnpaidByCaseID(ctx context.Context, caseID int) ([]*Invoice, error)

	// UpdateInvoicePayment 更新發票的繳款資訊
	UpdateInvoicePayment(ctx context.Context, invoice *Invoice) error

	// FindByID 根據ID查詢發票
	FindByID(ctx context.Context, invoiceID int) (*Invoice, error)

	// FindByCaseAndInstallment 根據案件ID和期數查詢
	FindByCaseAndInstallment(ctx context.Context, caseID int, installment int) (*Invoice, error)
}

// invoiceRepository 實作
type invoiceRepository struct {
	db *sql.DB
}

// NewInvoiceRepository 建立 Invoice Repository
func NewInvoiceRepository(db *sql.DB) InvoiceRepository {
	return &invoiceRepository{db: db}
}

// FindUnpaidByCaseID 查詢未繳清的發票
func (r *invoiceRepository) FindUnpaidByCaseID(ctx context.Context, caseID int) ([]*Invoice, error) {
	query := `SELECT i.invoice_id, i.case_id, i.invoice_status, i.department_id, i.installment, i.due_date,
		i.principal, i.interest, i.amount_due, i.amount_received, i.interest_received, i.principal_received,
		i.payment_date, i.overdue, i.overpaid, i.late_fee, i.outstanding_principal, i.time_added, i.time_modified,
		c.interest_rate
		FROM invoice i
		LEFT JOIN cases c ON c.id = i.case_id
		WHERE i.case_id = ? AND i.amount_received < i.amount_due 
		ORDER BY i.installment ASC`

	rows, err := r.db.QueryContext(ctx, query, caseID)
	if err != nil {
		return nil, fmt.Errorf("failed to find unpaid invoices: %w", err)
	}
	defer rows.Close()

	var invoices []*Invoice
	for rows.Next() {
		invoice := &Invoice{}
		var paymentDate sql.NullTime
		err := rows.Scan(
			&invoice.InvoiceID, &invoice.CaseID, &invoice.InvoiceStatus, &invoice.DepartmentID,
			&invoice.Installment, &invoice.DueDate, &invoice.Principal, &invoice.Interest,
			&invoice.AmountDue, &invoice.AmountReceived, &invoice.InterestReceived,
			&invoice.PrincipalReceived, &paymentDate, &invoice.Overdue, &invoice.Overpaid,
			&invoice.LateFee, &invoice.OutstandingPrincipal, &invoice.TimeAdded, &invoice.TimeModified,
			&invoice.InterestRate,
		)
		if err != nil {
			return nil, err
		}
		if paymentDate.Valid {
			invoice.PaymentDate = &paymentDate.Time
		}
		invoices = append(invoices, invoice)
	}

	return invoices, rows.Err()
}

// UpdateInvoicePayment 更新發票繳款資訊
func (r *invoiceRepository) UpdateInvoicePayment(ctx context.Context, invoice *Invoice) error {
	// 更新時間
	invoice.TimeModified = time.Now()

	// 判斷繳款狀態
	if invoice.AmountReceived >= invoice.AmountDue {
		invoice.InvoiceStatus = 1 // 已繳清
		if invoice.PaymentDate == nil {
			now := time.Now()
			invoice.PaymentDate = &now
		}
	} else if invoice.AmountReceived > 0 {
		invoice.InvoiceStatus = 2 // 部分繳款
	} else {
		invoice.InvoiceStatus = 0 // 未繳
	}

	query := `UPDATE invoice SET 
		invoice_status = ?, amount_received = ?, interest_received = ?, principal_received = ?,
		payment_date = ?, overdue = ?, overpaid = ?, time_modified = ?
		WHERE invoice_id = ?`

	_, err := r.db.ExecContext(ctx, query,
		invoice.InvoiceStatus, invoice.AmountReceived, invoice.InterestReceived, invoice.PrincipalReceived,
		invoice.PaymentDate, invoice.Overdue, invoice.Overpaid, invoice.TimeModified, invoice.InvoiceID,
	)
	if err != nil {
		return fmt.Errorf("failed to update invoice: %w", err)
	}

	return nil
}

// FindByID 根據ID查詢發票
func (r *invoiceRepository) FindByID(ctx context.Context, invoiceID int) (*Invoice, error) {
	invoice := &Invoice{}
	query := `SELECT invoice_id, case_id, invoice_status, department_id, installment, due_date,
		principal, interest, amount_due, amount_received, interest_received, principal_received,
		payment_date, overdue, overpaid, late_fee, outstanding_principal, time_added, time_modified
		FROM invoice WHERE invoice_id = ?`

	var paymentDate sql.NullTime
	err := r.db.QueryRowContext(ctx, query, invoiceID).Scan(
		&invoice.InvoiceID, &invoice.CaseID, &invoice.InvoiceStatus, &invoice.DepartmentID,
		&invoice.Installment, &invoice.DueDate, &invoice.Principal, &invoice.Interest,
		&invoice.AmountDue, &invoice.AmountReceived, &invoice.InterestReceived,
		&invoice.PrincipalReceived, &paymentDate, &invoice.Overdue, &invoice.Overpaid,
		&invoice.LateFee, &invoice.OutstandingPrincipal, &invoice.TimeAdded, &invoice.TimeModified,
	)
	if err != nil {
		return nil, fmt.Errorf("invoice not found: %w", err)
	}
	if paymentDate.Valid {
		invoice.PaymentDate = &paymentDate.Time
	}

	return invoice, nil
}

// FindByCaseAndInstallment 根據案件ID和期數查詢
func (r *invoiceRepository) FindByCaseAndInstallment(ctx context.Context, caseID int, installment int) (*Invoice, error) {
	invoice := &Invoice{}
	query := `SELECT invoice_id, case_id, invoice_status, department_id, installment, due_date,
		principal, interest, amount_due, amount_received, interest_received, principal_received,
		payment_date, overdue, overpaid, late_fee, outstanding_principal, time_added, time_modified
		FROM invoice WHERE case_id = ? AND installment = ?`

	var paymentDate sql.NullTime
	err := r.db.QueryRowContext(ctx, query, caseID, installment).Scan(
		&invoice.InvoiceID, &invoice.CaseID, &invoice.InvoiceStatus, &invoice.DepartmentID,
		&invoice.Installment, &invoice.DueDate, &invoice.Principal, &invoice.Interest,
		&invoice.AmountDue, &invoice.AmountReceived, &invoice.InterestReceived,
		&invoice.PrincipalReceived, &paymentDate, &invoice.Overdue, &invoice.Overpaid,
		&invoice.LateFee, &invoice.OutstandingPrincipal, &invoice.TimeAdded, &invoice.TimeModified,
	)
	if err != nil {
		return nil, fmt.Errorf("invoice not found: %w", err)
	}
	if paymentDate.Valid {
		invoice.PaymentDate = &paymentDate.Time
	}

	return invoice, nil
}
