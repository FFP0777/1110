package dbrepo

import (
	"database/sql"
	"fmt"
	"lightpay-backend/internal/application/dto"
	"math"
	"time"
)

// QueryInvoiceList retrieves invoice list with filters
// 直接複製自 singda-backend
func (m *mysqlDBRepo) QueryInvoiceList(offset, size int, filter dto.InvoiceListFilter, orderBy string) ([]dto.InvoiceItemDetail, int, error) {
	where := "1=1"
	args := make([]interface{}, 0, 12)

	// 快篩
	if filter.CaseID != nil {
		where += " AND i.case_id = ?"
		args = append(args, *filter.CaseID)
	}

	// 對齊 case 的搜尋條件（都作用在 join 的 cases/customer 等）
	if filter.CaseSerial != "" {
		where += " AND c.case_serial_number LIKE CONCAT('%', ?, '%')"
		args = append(args, filter.CaseSerial)
	}
	if filter.CustomerName != "" {
		where += " AND cu.name LIKE CONCAT('%', ?, '%')"
		args = append(args, filter.CustomerName)
	}
	if filter.ProjectID != nil {
		where += " AND c.project_id = ?"
		args = append(args, *filter.ProjectID)
	}
	if filter.CaseStatus != nil {
		where += " AND c.case_status = ?"
		args = append(args, *filter.CaseStatus)
	}
	if filter.DepartmentID != nil {
		where += " AND c.department_id = ?"
		args = append(args, *filter.DepartmentID)
	}
	if filter.SalesID != nil {
		where += " AND c.sales_id = ?"
		args = append(args, *filter.SalesID)
	}
	if filter.StaffID != nil {
		where += " AND c.staff_id = ?"
		args = append(args, *filter.StaffID)
	}

	// 帳單自身狀態
	if filter.InvoiceStatus != nil {
		where += " AND i.invoice_status = ?"
		args = append(args, *filter.InvoiceStatus)
	} else if filter.StatusMode != nil {
		switch *filter.StatusMode {
		case 0: // 未繳/部分
			where += " AND i.invoice_status IN (0,2)"
		case 1: // 已繳
			where += " AND i.invoice_status = 1"
		}
	}

	// due_date 篩選，可單獨使用 start/end
	if filter.DueStart != nil {
		where += " AND i.due_date >= ?"
		args = append(args, filter.DueStart.Format("2006-01-02 15:04:05"))
	}
	if filter.DueEnd != nil {
		where += " AND i.due_date <= ?"
		args = append(args, filter.DueEnd.Format("2006-01-02 15:04:05"))
	}

	// 1) 總數（同一組 WHERE）
	countQ := fmt.Sprintf(`
		SELECT COUNT(*)
		FROM invoice i
		JOIN cases     c  ON i.case_id       = c.id
		JOIN customer  cu ON c.customer_id   = cu.id
		JOIN department d ON i.department_id = d.id
		LEFT JOIN staff    s ON c.staff_id   = s.id
		LEFT JOIN project  p ON c.project_id = p.id
		WHERE %s
	`, where)

	var total int
	if err := m.DB.QueryRow(countQ, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []dto.InvoiceItemDetail{}, 0, nil
	}

	// 2) 列表資料（欄位順序沿用你原先的 QueryInvoiceList）
	listQ := fmt.Sprintf(`
		SELECT
			i.invoice_id                           AS invoice_id,
			COALESCE(c.case_serial_number, '')     AS case_serial_number,
			DATE_FORMAT(i.due_date, '%%Y-%%m')     AS billing_month,
			i.invoice_status                       AS status,
			i.installment                          AS installment,
			i.principal                            AS principal,
			i.interest                             AS interest,
			cu.name                                AS customer_name,
			c.customer_id                          AS customer_id,
			d.dept_name                            AS department_name,
			i.amount_due                           AS amount_due,
			DATE_FORMAT(i.due_date, '%%Y-%%m-%%d') AS due_date,
			COALESCE(s.staff_name, '')             AS staff_name,
			COALESCE(s.id, 0)                      AS staff_id,
			i.late_fee                             AS late_fee
		FROM invoice i
		JOIN cases     c  ON i.case_id       = c.id
		JOIN customer  cu ON c.customer_id   = cu.id
		JOIN department d ON i.department_id = d.id
		LEFT JOIN staff    s ON c.staff_id   = s.id
		LEFT JOIN project  p ON c.project_id = p.id
		WHERE %s
		ORDER BY i.invoice_id %s
		LIMIT ? OFFSET ?
	`, where, orderBy)

	listArgs := append(append([]interface{}{}, args...), size, offset)

	rows, err := m.DB.Query(listQ, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]dto.InvoiceItemDetail, 0, size)
	for rows.Next() {
		var it dto.InvoiceItemDetail
		if err := rows.Scan(
			&it.ID,
			&it.CaseSerialNumber,
			&it.BillingMonth,
			&it.Status,
			&it.Installment,
			&it.Principal,
			&it.Interest,
			&it.CustomerName,
			&it.CustomerID,
			&it.DepartmentName,
			&it.AmountDue,
			&it.DueDate,
			&it.StaffName,
			&it.StaffID,
			&it.LateFee,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

// QueryInvoiceSummary retrieves invoice summary statistics
// QueryInvoiceSummary retrieves invoice summary statistics
// 直接複製自 singda-backend
func (m *mysqlDBRepo) QueryInvoiceSummary(filter dto.InvoiceListFilter) (*dto.InvoiceSummary, error) {
	// === baseWhere：不含 invoice_status / status_mode ===
	baseWhere := "1=1"
	baseArgs := make([]interface{}, 0, 12)

	if filter.CaseID != nil {
		baseWhere += " AND i.case_id = ?"
		baseArgs = append(baseArgs, *filter.CaseID)
	}
	if filter.CaseSerial != "" {
		baseWhere += " AND c.case_serial_number LIKE CONCAT('%', ?, '%')"
		baseArgs = append(baseArgs, filter.CaseSerial)
	}
	if filter.CustomerName != "" {
		baseWhere += " AND cu.name LIKE CONCAT('%', ?, '%')"
		baseArgs = append(baseArgs, filter.CustomerName)
	}
	if filter.ProjectID != nil {
		baseWhere += " AND c.project_id = ?"
		baseArgs = append(baseArgs, *filter.ProjectID)
	}
	if filter.CaseStatus != nil {
		baseWhere += " AND c.case_status = ?"
		baseArgs = append(baseArgs, *filter.CaseStatus)
	}
	if filter.DepartmentID != nil {
		// 和列表相同，從 cases 的 department_id 套條件
		baseWhere += " AND c.department_id = ?"
		baseArgs = append(baseArgs, *filter.DepartmentID)
	}
	if filter.SalesID != nil {
		baseWhere += " AND c.sales_id = ?"
		baseArgs = append(baseArgs, *filter.SalesID)
	}
	if filter.DueStart != nil && filter.DueEnd != nil {
		baseWhere += " AND i.due_date >= ? AND i.due_date < ?"
		baseArgs = append(baseArgs,
			filter.DueStart.Format("2006-01-02"),
			filter.DueEnd.Format("2006-01-02"),
		)
	}

	// 單一聚合 SQL，把所有 summary 欄位一次算完
	q := fmt.Sprintf(`
		SELECT
			COUNT(*)                                                                                 AS total_invoice,
			COALESCE(SUM(CASE WHEN i.invoice_status = 1 THEN 1 ELSE 0 END), 0)                       AS total_received,
			COALESCE(SUM(CASE WHEN i.invoice_status = 2 THEN 1 ELSE 0 END), 0)                       AS total_partially,
			COALESCE(SUM(i.amount_due), 0)                                                           AS total_amount_due,
			COALESCE(SUM(i.amount_received), 0)                                                      AS total_amount_received
		FROM invoice i
		JOIN cases     c  ON i.case_id       = c.id
		JOIN customer  cu ON c.customer_id   = cu.id
		JOIN department d ON i.department_id = d.id
		LEFT JOIN staff    s ON c.sales_id   = s.id
		LEFT JOIN project  p ON c.project_id = p.id
		WHERE %s
	`, baseWhere)

	var sum dto.InvoiceSummary
	if err := m.DB.QueryRow(q, baseArgs...).Scan(
		&sum.TotalInvoice,
		&sum.TotalReceived,
		&sum.TotalPartially,
		&sum.TotalAmountDue,
		&sum.TotalAmountReceived,
	); err != nil {
		return nil, err
	}
	sum.TotalAmountUnpaid = sum.TotalAmountDue - sum.TotalAmountReceived
	return &sum, nil
}

// QueryInvoiceByID retrieves invoice detail by ID - 使用 singda-backend 的完整實作
func (m *mysqlDBRepo) QueryInvoiceByID(invoiceID int) (*dto.InvoiceDetailResponse, bool, error) {
	const detailQ = `
    SELECT
      i.invoice_id,
      i.case_id,
      c.case_serial_number,
      c.loan_amount,
      c.interest_rate,
      cst.id           AS customer_id,
      cst.name         AS customer_name,
      i.department_id,
      d.dept_name      AS department_name,
      i.principal,
      i.interest,
      i.overdue,
      i.overpaid,
      i.amount_due,
      i.amount_received,
      i.installment,
      c.loan_term,
      DATE_FORMAT(i.due_date,    '%Y-%m-%d') AS due_date,
      DATE_FORMAT(i.payment_date,'%Y-%m-%d') AS payment_date,
      i.invoice_status
    FROM invoice i
    LEFT JOIN cases      c   ON i.case_id       = c.id
    LEFT JOIN customer   cst ON c.customer_id    = cst.id
    LEFT JOIN department d   ON i.department_id = d.id
    WHERE i.invoice_id = ?
    LIMIT 1
    `

	var detail dto.InvoiceDetailResponse

	// 可能為 NULL 的欄位
	var (
		caseID       sql.NullInt64
		caseSerial   sql.NullString
		loanAmt      sql.NullInt64
		interestRate sql.NullFloat64
		custID       sql.NullInt64
		custName     sql.NullString
		amountRec    sql.NullInt64
		installment  sql.NullInt64
		loanTerm     sql.NullInt64
		payDate      sql.NullString
	)

	err := m.DB.QueryRow(detailQ, invoiceID).Scan(
		&detail.InvoiceID,
		&caseID,
		&caseSerial,
		&loanAmt,
		&interestRate,
		&custID,
		&custName,
		&detail.DepartmentID,
		&detail.DepartmentName,
		&detail.Principal,
		&detail.Interest,
		&detail.OverDue,
		&detail.Overpaid,
		&detail.AmountDue,
		&amountRec,
		&installment,
		&loanTerm,
		&detail.DueDate,
		&payDate,
		&detail.Status,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, false, nil
		}
		return nil, false, err
	}

	// 將 Null 轉型
	if caseID.Valid {
		v := int(caseID.Int64)
		detail.CaseID = &v
	}
	if caseSerial.Valid {
		detail.CaseSerialNo = &caseSerial.String
	}
	if loanAmt.Valid {
		v := int(loanAmt.Int64)
		detail.LoanAmount = &v
	}
	if interestRate.Valid {
		detail.InterestRate = &interestRate.Float64
	}
	if custID.Valid {
		v := int(custID.Int64)
		detail.CustomerID = &v
	}
	if custName.Valid {
		detail.CustomerName = &custName.String
	}
	if amountRec.Valid {
		v := int(amountRec.Int64)
		detail.AmountReceived = &v
	}
	if payDate.Valid {
		detail.PaymentDate = &payDate.String
	}
	if installment.Valid {
		detail.Installment = int(installment.Int64)
	}
	if loanTerm.Valid {
		detail.LoanTerm = int(loanTerm.Int64)
	}

	// 是否最後一期（仍保留此資訊）
	detail.IsLast = (detail.Installment == detail.LoanTerm)

	// Bank account
	if detail.CaseSerialNo != nil {
		detail.BankAccount = "90307" + *detail.CaseSerialNo
	} else {
		detail.BankAccount = "90307"
	}

	// ✅ 新規則：不論是不是最後一期，只要有 case_id 就加上「該案所有期數的累計值」
	if detail.CaseID != nil {
		const aggQ = `
        SELECT
          COALESCE(SUM(i.overdue),  0) AS sum_overdue,
          COALESCE(SUM(i.overpaid), 0) AS sum_overpaid,
          COALESCE(SUM(i.late_fee), 0) AS sum_late_fee
        FROM invoice i
        WHERE i.case_id = ?
        `
		var sumOverdue, sumOverpaid, sumLateFee int
		if err := m.DB.QueryRow(aggQ, *detail.CaseID).
			Scan(&sumOverdue, &sumOverpaid, &sumLateFee); err != nil {
			return nil, true, fmt.Errorf("aggregate invoice sums: %w", err)
		}
		// 直接指派,包含 0 也會回傳（不再依賴 NULL）
		detail.AccumuOverDue = &sumOverdue
		detail.AccumulatedOverpaid = &sumOverpaid
		detail.AccumulatedLateFee = &sumLateFee
	}

	return &detail, true, nil
}

// UpdateInvoicePayment updates invoice payment information
// 完整複製自 singda-backend,包含滯納金計算與案件結清邏輯
func (m *mysqlDBRepo) UpdateInvoicePayment(invoiceID int, amountReceived int, paymentDate string) (bool, error) {
	if amountReceived < 0 {
		return false, fmt.Errorf("amountReceived must be >= 0")
	}

	tx, err := m.DB.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	// 1) 讀目前帳單 + 該案利率（加鎖）
	var (
		principal    int
		interest     int
		amountDue    int
		dueDate      time.Time
		interestRate float64 // 例：27.00
	)
	q := `
		SELECT i.principal, i.interest, i.amount_due, i.due_date, COALESCE(c.interest_rate, 0)
		  FROM invoice i
		  JOIN cases   c ON c.id = i.case_id
		 WHERE i.invoice_id = ?
		 FOR UPDATE
	`
	if err := tx.QueryRow(q, invoiceID).Scan(&principal, &interest, &amountDue, &dueDate, &interestRate); err != nil {
		if err == sql.ErrNoRows {
			return false, nil // 沒找到該發票
		}
		return false, fmt.Errorf("select invoice/case: %w", err)
	}

	// 2) 解析付款日期（YYYY-MM-DD）
	payDate, err := time.ParseInLocation("2006-01-02", paymentDate, time.Local)
	if err != nil {
		return false, fmt.Errorf("invalid payment_date: %w", err)
	}

	// 3) 計算狀態/欠繳/溢繳
	diff := amountDue - amountReceived // 正=還欠多少；負=多繳多少
	overdue := 0
	overpaid := 0
	interest_received := 0  //實收利息
	principal_received := 0 // 實收本金
	lateFee := 0            //滯納金
	invoiceStatus := 0      //狀態

	if diff >= 0 {
		if diff > 50 {
			// 根本不算繳完，不會有欠繳與滯納金
			invoiceStatus = 2
			principal_received = 0
			interest_received = 0
		} else {
			// 小於等於50,算有繳完,但會有欠繳金額
			invoiceStatus = 1
			overdue = diff
			if amountReceived >= principal {
				// 如果實收金額大於等於應繳本金
				principal_received = principal
				interest_received = amountReceived - principal_received
			} else {
				// 如果實收金額小於應繳本金
				principal_received = amountReceived
				interest_received = 0
			}

			// 計算滯納金
			// 延期天數 = max(0, payment_date - due_date)
			daysLate := int(payDate.Sub(dueDate).Hours() / 24)
			if daysLate < 0 {
				daysLate = 0
			}
			if daysLate > 7 {
				// 滯納金 = 該期應繳 * 延期天數 * 該案利率 / 10000
				lateFee = int(math.Round(float64(amountDue) * float64(daysLate) * interestRate / 10000.0))
			}
		}

	} else if diff < 0 {
		// 溢繳
		invoiceStatus = 1
		overpaid = -diff
		principal_received = principal
		interest_received = interest
	}

	// 4) 寫回資料（amount_received/payment_date/overdue/overpaid/late_fee/invoice_status）
	upd := `
		UPDATE invoice
		   SET amount_received = ?,
		       interest_received = ?,
			   principal_received = ?,	
		       payment_date    = ?,
		       overdue         = ?,
		       overpaid        = ?,
		       late_fee        = ?,
		       invoice_status  = ?,
		       time_modified   = CURRENT_TIMESTAMP
		 WHERE invoice_id     = ?
	`
	res, err := tx.Exec(upd,
		amountReceived,
		interest_received,
		principal_received,
		payDate.Format("2006-01-02"),
		overdue,
		overpaid,
		lateFee,
		invoiceStatus,
		invoiceID,
	)
	if err != nil {
		return false, fmt.Errorf("update invoice error: %w", err)
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return false, nil
	}

	if err := tx.Commit(); err != nil {
		return false, err
	}

	// --- 結清案件 ---
	// 1. 取得該 invoice 的 case_id
	var caseID int
	err = m.DB.QueryRow("SELECT case_id FROM invoice WHERE invoice_id = ?", invoiceID).Scan(&caseID)
	if err == nil {
		// 2. 檢查該 case 所有分期是否都繳清（invoice_status=1）
		var notPaidCount int
		err = m.DB.QueryRow("SELECT COUNT(*) FROM invoice WHERE case_id = ? AND invoice_status != 1", caseID).Scan(&notPaidCount)
		if err == nil && notPaidCount == 0 {
			// 3. 全部繳清，更新案件狀態為8
			_, _ = m.DB.Exec("UPDATE cases SET case_status = 8 WHERE id = ?", caseID)
		}
	}
	return true, nil
}
