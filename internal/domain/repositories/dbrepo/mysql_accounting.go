package dbrepo

import (
	"fmt"
	"lightpay-backend/internal/application/dto"
	"strings"
)

// QueryAccountingInvoiceList 查詢會計發票列表
func (m *mysqlDBRepo) QueryAccountingInvoiceList(offset, size int, filter dto.AccountingInvoiceFilter, orderBy string) ([]dto.AccountingInvoiceItem, int, error) {
	var items []dto.AccountingInvoiceItem
	var total int

	// 構建查詢條件
	whereClauses := []string{"1=1"}
	args := []interface{}{}

	if filter.CustomerName != "" {
		whereClauses = append(whereClauses, "cust.name LIKE ?")
		args = append(args, "%"+filter.CustomerName+"%")
	}

	if filter.CaseSerialNumber != "" {
		whereClauses = append(whereClauses, "c.case_serial_number LIKE ?")
		args = append(args, "%"+filter.CaseSerialNumber+"%")
	}

	if filter.DepartmentID != nil {
		whereClauses = append(whereClauses, "c.department_id = ?")
		args = append(args, *filter.DepartmentID)
	}

	if filter.ProjectID != nil {
		whereClauses = append(whereClauses, "c.project_id = ?")
		args = append(args, *filter.ProjectID)
	}

	if filter.InvoiceStatus != nil {
		whereClauses = append(whereClauses, "i.invoice_status = ?")
		args = append(args, *filter.InvoiceStatus)
	}

	if filter.DueStart != nil {
		whereClauses = append(whereClauses, "i.due_date >= ?")
		args = append(args, filter.DueStart.Format("2006-01-02"))
	}

	if filter.DueEnd != nil {
		whereClauses = append(whereClauses, "i.due_date < ?")
		args = append(args, filter.DueEnd.Format("2006-01-02"))
	}

	if filter.PayStart != nil {
		whereClauses = append(whereClauses, "i.payment_date >= ?")
		args = append(args, filter.PayStart.Format("2006-01-02"))
	}

	if filter.PayEnd != nil {
		whereClauses = append(whereClauses, "i.payment_date <= ?")
		args = append(args, filter.PayEnd.Format("2006-01-02"))
	}

	whereSQL := strings.Join(whereClauses, " AND ")

	// 查詢總數 - 使用與 LIST 相同的 JOIN 結構
	countSQL := fmt.Sprintf(`
		WITH paid AS (
			SELECT case_id, SUM(amount_received) AS paid_principal
			FROM invoice
			WHERE invoice_status = 1
			GROUP BY case_id
		)
		SELECT COUNT(*)
		FROM invoice i
		LEFT JOIN cases c ON i.case_id = c.id
		LEFT JOIN paid p ON i.case_id = p.case_id
		LEFT JOIN project pj ON c.project_id = pj.id
		LEFT JOIN customer cust ON c.customer_id = cust.id
		LEFT JOIN department d ON i.department_id = d.id
		LEFT JOIN staff st ON c.sales_id = st.id
		WHERE %s
	`, whereSQL)

	err := m.DB.QueryRow(countSQL, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// 查詢列表 - 使用 singda-backend 的完整實作
	listSQL := fmt.Sprintf(`
		WITH paid AS (
			SELECT case_id, SUM(principal_received) AS paid_principal
			FROM invoice
			WHERE invoice_status = 1
			GROUP BY case_id
		)
		SELECT 
			DATE_FORMAT(i.due_date, '%%Y/%%m') as billing_month,
			IFNULL(d.dept_name, '') as dept_name,
			IFNULL(IF(d.self_disbursement = 1, '是', '否'), '否') as self_disbursement,
			IFNULL(st.staff_name, '') as staff_name,
			IFNULL(cust.name, '') as customer_name,
			IFNULL(c.case_serial_number, '') as case_serial_number,
			IFNULL(CONCAT('90307', c.case_serial_number), '') as bank_account,
			IFNULL(pj.project_name, '') as project_name,
			IFNULL(i.installment, 0),
			DATE_FORMAT(i.due_date, '%%Y-%%m-%%d') as due_date,
			(COALESCE(c.loan_amount, 0) - COALESCE(p.paid_principal, 0)) as remaining_principal,
			IFNULL(i.amount_due, 0) as amount_due,
			IFNULL(i.principal, 0) as principal,
			IFNULL(i.interest, 0) as interest,
			IFNULL(i.late_fee, 0) as late_fee,
			i.payment_date,
			i.amount_received as amount_received,
			i.interest_received as interest_received,
			i.principal_received as principal_received,
			CASE WHEN i.invoice_status = 1 
				THEN 0 
				ELSE GREATEST(DATEDIFF(CURDATE(), i.due_date), 0) 
			END as overdue_days,
			CASE WHEN i.invoice_status = 1 AND i.amount_received >= i.amount_due - 50
				THEN IFNULL(GREATEST(DATEDIFF(i.payment_date, i.due_date), 0), 0)
				ELSE 0
			END as paid_overdue_days
		FROM invoice i
		LEFT JOIN cases c ON i.case_id = c.id
		LEFT JOIN paid p ON i.case_id = p.case_id
		LEFT JOIN project pj ON c.project_id = pj.id
		LEFT JOIN customer cust ON c.customer_id = cust.id
		LEFT JOIN department d ON i.department_id = d.id
		LEFT JOIN staff st ON c.sales_id = st.id
		WHERE %s
		ORDER BY i.due_date %s, i.invoice_id %s
		LIMIT ? OFFSET ?
	`, whereSQL, orderBy, orderBy)

	listArgs := append(args, size, offset)
	rows, err := m.DB.Query(listSQL, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		var item dto.AccountingInvoiceItem
		err := rows.Scan(
			&item.BillingMonth,
			&item.DepartmentName,
			&item.SelfDisbursement,
			&item.StaffName,
			&item.CustomerName,
			&item.CaseSerialNumber,
			&item.BankAccount,
			&item.ProjectName,
			&item.Installment,
			&item.DueDate,
			&item.RemainingPrincipal,
			&item.AmountDue,
			&item.Principal,
			&item.Interest,
			&item.LateFee,
			&item.PaymentDate,
			&item.AmountReceived,
			&item.InterestReceived,
			&item.PrincipalReceived,
			&item.OverdueDays,
			&item.PaidOverdueDays,
		)
		if err != nil {
			return nil, 0, err
		}

		items = append(items, item)
	}

	return items, total, nil
}

// QueryAccountingCaseList 查詢會計案件列表 - 使用 singda-backend 的完整實作
func (m *mysqlDBRepo) QueryAccountingCaseList(offset, size int, filter dto.AccountingCaseFilter, orderBy string) ([]dto.AccountingCaseItem, int, error) {
	var items []dto.AccountingCaseItem
	var total int

	// 構建查詢條件 - 固定只抓已撥款 7/8
	whereClauses := []string{"c.case_status IN (7, 8)"}
	args := []interface{}{}

	if filter.CustomerName != "" {
		whereClauses = append(whereClauses, "cu.name LIKE CONCAT('%', ?, '%')")
		args = append(args, filter.CustomerName)
	}

	if filter.CaseSerial != "" {
		whereClauses = append(whereClauses, "c.case_serial_number LIKE CONCAT('%', ?, '%')")
		args = append(args, filter.CaseSerial)
	}

	if filter.DepartmentID != nil {
		whereClauses = append(whereClauses, "d.id = ?")
		args = append(args, *filter.DepartmentID)
	}

	if filter.DisbStart != nil {
		whereClauses = append(whereClauses, "c.disbursement_date >= ?")
		args = append(args, filter.DisbStart.Format("2006-01-02"))
	}

	if filter.DisbEnd != nil {
		whereClauses = append(whereClauses, "c.disbursement_date <= ?")
		args = append(args, filter.DisbEnd.Format("2006-01-02"))
	}

	whereSQL := strings.Join(whereClauses, " AND ")

	// 查詢總數 - 複製 singda 的 SQL
	countSQL := fmt.Sprintf(`
		SELECT COUNT(*)
		FROM cases c
		LEFT JOIN department d ON c.department_id = d.id
		LEFT JOIN customer  cu ON c.customer_id   = cu.id
		LEFT JOIN project   p  ON c.project_id    = p.id
		WHERE %s
	`, whereSQL)

	err := m.DB.QueryRow(countSQL, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	if total == 0 {
		return []dto.AccountingCaseItem{}, 0, nil
	}

	// 查詢列表 - 完全複製 singda-backend 的 SQL
	listSQL := fmt.Sprintf(`
SELECT
  c.disbursement_date,
  IF(d.self_disbursement = 1, '是', '否')                       AS self_disbursement,
  d.dept_name                                                  AS department_name,
  cu.name                                                      AS customer_name,
  COALESCE(c.case_serial_number, '')                           AS case_serial_number,
  CONCAT('90307', COALESCE(c.case_serial_number, ''))           AS bank_account,
  p.project_name                                               AS project_name,
  c.loan_amount,
  c.loan_term,
	(
		SELECT i.amount_due FROM invoice i WHERE i.case_id = c.id ORDER BY i.installment ASC LIMIT 1
	) AS per_total,
  3000                                                         AS per_principal,
  1500                                                         AS per_interest,
  c.net_disbursement_amount,
  c.CMRF,
  c.company_revenue,
  c.channel_commission,
  c.payee1,
  c.remittance_amount1,
  c.remittance_date1,
  c.payee2,
  c.remittance_amount2,
  c.remittance_date2,
  c.accounts_receivable,
  COALESCE(inv.interest_receivable, 0)                         AS interest_receivable,
  COALESCE(inv.total_received, 0)                              AS total_received,
  COALESCE(inv.total_principal_received, 0)                    AS total_principal_received,
  COALESCE(inv.total_interest_received, 0)                     AS total_interest_received
FROM cases c
LEFT JOIN department d ON c.department_id = d.id
LEFT JOIN customer  cu ON c.customer_id   = cu.id
LEFT JOIN project   p  ON c.project_id    = p.id
LEFT JOIN (
  SELECT
    case_id,
    SUM(interest)           AS interest_receivable,
    SUM(amount_received)    AS total_received,
    SUM(principal_received) AS total_principal_received,
    SUM(interest_received)  AS total_interest_received
  FROM invoice
  GROUP BY case_id
) inv ON inv.case_id = c.id
WHERE %s
ORDER BY c.disbursement_date %s, c.id %s
LIMIT ? OFFSET ?
	`, whereSQL, orderBy, orderBy)

	listArgs := append(args, size, offset)
	rows, err := m.DB.Query(listSQL, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		var item dto.AccountingCaseItem
		err := rows.Scan(
			&item.DisbursementDate,
			&item.SelfDisbursement,
			&item.DepartmentName,
			&item.CustomerName,
			&item.CaseSerialNumber,
			&item.BankAccount,
			&item.ProjectName,
			&item.LoanAmount,
			&item.LoanTerm,
			&item.PerTotal,
			&item.PerPrincipal,
			&item.PerInterest,
			&item.NetDisbursementAmount,
			&item.CMRF,
			&item.CompanyRevenue,
			&item.ChannelCommission,
			&item.Payee1,
			&item.RemittanceAmount1,
			&item.RemittanceDate1,
			&item.Payee2,
			&item.RemittanceAmount2,
			&item.RemittanceDate2,
			&item.AccountsReceivable,
			&item.InterestReceivable,
			&item.TotalReceived,
			&item.TotalPrincipalReceived,
			&item.TotalInterestReceived,
		)
		if err != nil {
			return nil, 0, err
		}

		items = append(items, item)
	}

	return items, total, nil
}

// QueryDepartmentSummary 查詢部門摘要統計 - 使用 singda-backend 的完整實作
func (m *mysqlDBRepo) QueryDepartmentSummary(offset, size int, filter dto.DepartmentSummaryFilter) ([]dto.DepartmentSummaryItem, int, error) {
	var items []dto.DepartmentSummaryItem
	var total int

	// 查詢部門總數
	err := m.DB.QueryRow("SELECT COUNT(*) FROM department").Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// 構建日期條件
	dateClauseCases := ""
	dateClauseInv := ""
	argsCases := make([]interface{}, 0, 2)
	argsInv := make([]interface{}, 0, 2)

	if filter.DisbStart != nil {
		s := filter.DisbStart.Format("2006-01-02")
		dateClauseCases += " AND c1.disbursement_date >= ?"
		argsCases = append(argsCases, s)

		dateClauseInv += " AND c2.disbursement_date >= ?"
		argsInv = append(argsInv, s)
	}
	if filter.DisbEnd != nil {
		e := filter.DisbEnd.Format("2006-01-02")
		dateClauseCases += " AND c1.disbursement_date <= ?"
		argsCases = append(argsCases, e)

		dateClauseInv += " AND c2.disbursement_date <= ?"
		argsInv = append(argsInv, e)
	}

	// 主查詢 - 使用 CAST 將 DECIMAL 轉為 INT
	query := fmt.Sprintf(`
SELECT
  d.dept_name,
  CAST(COALESCE(c.loan_amount, 0) AS SIGNED)                   AS loan_amount,
  CAST(COALESCE(c.quantity, 0) AS SIGNED)                      AS quantity,
  CAST(COALESCE(c.total_net_disbursement_amount, 0) AS SIGNED) AS total_net_disbursement_amount,
  CAST(COALESCE(c.TCMRF, 0) AS SIGNED)                         AS TCMRF,
  CAST(COALESCE(c.total_company_revenue, 0) AS SIGNED)         AS total_company_revenue,
  CAST(COALESCE(c.total_channel_commission, 0) AS SIGNED)      AS total_channel_commission,
  CAST(COALESCE(c.total_accounts_receivable, 0) AS SIGNED)     AS total_accounts_receivable,
  CAST(COALESCE(inv.total_interest, 0) AS SIGNED)              AS total_interest,
  CAST(COALESCE(inv.total_amount_received, 0) AS SIGNED)       AS total_amount_received,
  CAST(COALESCE(inv.total_principal_received, 0) AS SIGNED)    AS total_principal_received,
  CAST(COALESCE(inv.total_interest_received, 0) AS SIGNED)     AS total_interest_received
FROM department d
LEFT JOIN (
  SELECT
    c1.department_id,
    SUM(c1.loan_amount)             AS loan_amount,
    COUNT(*)                        AS quantity,
    SUM(c1.net_disbursement_amount) AS total_net_disbursement_amount,
    SUM(c1.CMRF)                    AS TCMRF,
    SUM(c1.company_revenue)         AS total_company_revenue,
    SUM(c1.channel_commission)      AS total_channel_commission,
    SUM(c1.accounts_receivable)     AS total_accounts_receivable
  FROM cases c1
  WHERE c1.case_status IN (7, 8)
  %s
  GROUP BY c1.department_id
) c ON c.department_id = d.id
LEFT JOIN (
  SELECT
    i.department_id,
    SUM(i.interest)           AS total_interest,
    SUM(i.amount_received)    AS total_amount_received,
    SUM(i.principal_received) AS total_principal_received,
    SUM(i.interest_received)  AS total_interest_received
  FROM invoice i
  JOIN cases c2 ON c2.id = i.case_id
  WHERE c2.case_status IN (7, 8)
  %s
  GROUP BY i.department_id
) inv ON inv.department_id = d.id
ORDER BY d.dept_name
LIMIT ? OFFSET ?`, dateClauseCases, dateClauseInv)

	// 組合參數
	finalArgs := make([]interface{}, 0, len(argsCases)+len(argsInv)+2)
	finalArgs = append(finalArgs, argsCases...)
	finalArgs = append(finalArgs, argsInv...)
	finalArgs = append(finalArgs, size, offset)

	rows, err := m.DB.Query(query, finalArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		var item dto.DepartmentSummaryItem
		err := rows.Scan(
			&item.DeptName,
			&item.LoanAmount,
			&item.Quantity,
			&item.TotalNetDisbursementAmount,
			&item.TCMRF,
			&item.TotalCompanyRevenue,
			&item.TotalChannelCommission,
			&item.TotalAccountsReceivable,
			&item.TotalInterest,
			&item.TotalAmountReceived,
			&item.TotalPrincipalReceived,
			&item.TotalInterestReceived,
		)
		if err != nil {
			return nil, 0, err
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

// QueryDepartmentJointSummary 查詢部門聯合統計 - 使用 singda-backend 的完整實作
func (m *mysqlDBRepo) QueryDepartmentJointSummary(filter dto.DepartmentJointFilter) ([]dto.DepartmentJointItem, error) {
	var items []dto.DepartmentJointItem

	// 動態日期條件
	dateClauseCases := ""
	dateClauseInv := ""
	argsCases := make([]interface{}, 0, 2)
	argsInv := make([]interface{}, 0, 2)

	if filter.DisbStart != nil {
		s := filter.DisbStart.Format("2006-01-02")
		dateClauseCases += " AND c1.disbursement_date >= ?"
		dateClauseInv += " AND c2.disbursement_date >= ?"
		argsCases = append(argsCases, s)
		argsInv = append(argsInv, s)
	}
	if filter.DisbEnd != nil {
		e := filter.DisbEnd.Format("2006-01-02")
		dateClauseCases += " AND c1.disbursement_date <= ?"
		dateClauseInv += " AND c2.disbursement_date <= ?"
		argsCases = append(argsCases, e)
		argsInv = append(argsInv, e)
	}

	// 主查詢 - 使用 CAST 將 DECIMAL 轉為 INT
	query := fmt.Sprintf(`
SELECT
  d.dept_name,
  CAST(COALESCE(c.loan_amount, 0) AS SIGNED)                                AS loan_amount,
  CAST(COALESCE(c.quantity, 0) AS SIGNED)                                   AS quantity,
  CAST(COALESCE(c.total_net_disbursement_amount, 0) AS SIGNED)              AS total_net_disbursement_amount,
  CAST(COALESCE(c.TCMRF, 0) AS SIGNED)                                      AS TCMRF,
  CAST((COALESCE(c.total_net_disbursement_amount, 0)
   + COALESCE(c.TCMRF, 0)) AS SIGNED)                                       AS BPC,
  CAST(COALESCE(inv.total_interest, 0) AS SIGNED)                           AS interest_receivable,
  CAST((COALESCE(c.total_net_disbursement_amount, 0)
   + COALESCE(c.TCMRF, 0)
   + COALESCE(inv.total_interest, 0)) AS SIGNED)                            AS BPCPD,
  CAST(COALESCE(inv.total_principal_received, 0) AS SIGNED)                 AS total_principal_received,
  CAST(COALESCE(inv.total_interest_received, 0) AS SIGNED)                  AS total_interest_received,
  CAST(GREATEST(COALESCE(inv.total_principal, 0)
           - COALESCE(inv.total_principal_received, 0), 0) AS SIGNED)       AS total_unpaid_principal,
  CAST(GREATEST(COALESCE(inv.total_interest, 0)
           - COALESCE(inv.total_interest_received, 0), 0) AS SIGNED)        AS total_unpaid_interest
FROM department d
LEFT JOIN (
  SELECT
    c1.department_id,
    SUM(c1.loan_amount)             AS loan_amount,
    COUNT(*)                        AS quantity,
    SUM(c1.net_disbursement_amount) AS total_net_disbursement_amount,
    SUM(c1.CMRF)                    AS TCMRF
  FROM cases c1
  WHERE c1.case_status IN (7, 8)
  %s
  GROUP BY c1.department_id
) c ON c.department_id = d.id
LEFT JOIN (
  SELECT
    i.department_id,
    SUM(i.principal)           AS total_principal,
    SUM(i.interest)            AS total_interest,
    SUM(i.principal_received)  AS total_principal_received,
    SUM(i.interest_received)   AS total_interest_received
  FROM invoice i
  JOIN cases c2 ON c2.id = i.case_id
  WHERE c2.case_status IN (7, 8)
  %s
  GROUP BY i.department_id
) inv ON inv.department_id = d.id
ORDER BY d.dept_name`, dateClauseCases, dateClauseInv)

	// 組合參數
	args := make([]interface{}, 0, len(argsCases)+len(argsInv))
	args = append(args, argsCases...)
	args = append(args, argsInv...)

	rows, err := m.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var item dto.DepartmentJointItem
		err := rows.Scan(
			&item.DeptName,
			&item.LoanAmount,
			&item.Quantity,
			&item.TotalNetDisbursementAmount,
			&item.TCMRF,
			&item.BPC,
			&item.InterestReceivable,
			&item.BPCPD,
			&item.TotalPrincipalReceived,
			&item.TotalInterestReceived,
			&item.TotalUnpaidPrincipal,
			&item.TotalUnpaidInterest,
		)
		if err != nil {
			return nil, err
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

// QueryDepartmentNPL 查詢部門NPL報表 - 使用 singda-backend 的完整實作
func (m *mysqlDBRepo) QueryDepartmentNPL() ([]dto.DepartmentNPLItem, error) {
	var items []dto.DepartmentNPLItem

	// 完整的NPL計算查詢，包含所有逾期區間
	query := `
SELECT
  d.dept_name,
  COALESCE(c.loan_amount, 0)  AS loan_amount,
  COALESCE(c.total_qty, 0)    AS total_qty,
  COALESCE(ov.loan_overdue,0) AS loan_overdue,

  COALESCE(o.amt_7_13, 0)     AS amt_7_13,
  COALESCE(o.case_7_13, 0)    AS case_7_13,

  COALESCE(o.amt_14_20, 0)    AS amt_14_20,
  COALESCE(o.case_14_20, 0)   AS case_14_20,

  COALESCE(o.amt_21_29, 0)    AS amt_21_29,
  COALESCE(o.case_21_29, 0)   AS case_21_29,

  COALESCE(o.amt_30_59, 0)    AS amt_30_59,
  COALESCE(o.case_30_59, 0)   AS case_30_59,

  COALESCE(o.amt_60_89, 0)    AS amt_60_89,
  COALESCE(o.case_60_89, 0)   AS case_60_89,

  COALESCE(o.amt_90_119, 0)   AS amt_90_119,
  COALESCE(o.case_90_119, 0)  AS case_90_119,

  COALESCE(o.amt_120_149, 0)  AS amt_120_149,
  COALESCE(o.case_120_149, 0) AS case_120_149,

  COALESCE(o.amt_150_179, 0)  AS amt_150_179,
  COALESCE(o.case_150_179, 0) AS case_150_179
FROM department d

-- 放款金額與案件數（只算已撥款/在途：7,8）
LEFT JOIN (
  SELECT department_id,
         SUM(loan_amount) AS loan_amount,
         COUNT(*)         AS total_qty
  FROM cases
  WHERE case_status IN (7,8)
  GROUP BY department_id
) c ON c.department_id = d.id

-- 部門「應收未收」（僅案件狀態 = 7）
LEFT JOIN (
  SELECT c.department_id,
         SUM(GREATEST(i.amount_due - i.amount_received, 0)) AS loan_overdue
  FROM invoice i
  JOIN cases  c ON c.id = i.case_id
  WHERE c.case_status = 7
  GROUP BY c.department_id
) ov ON ov.department_id = d.id

-- 逾期區間（不累計；僅 7,8；排除 <7 與 >=180）
LEFT JOIN (
  SELECT
    c.department_id,

    SUM(CASE WHEN i.invoice_status IN (0,2) AND od BETWEEN  7 AND  13 THEN i.outstanding_principal ELSE 0 END) AS amt_7_13,
    COUNT(DISTINCT CASE WHEN i.invoice_status IN (0,2) AND od BETWEEN  7 AND  13 THEN c.id END)                  AS case_7_13,

    SUM(CASE WHEN i.invoice_status IN (0,2) AND od BETWEEN 14 AND  20 THEN i.outstanding_principal ELSE 0 END) AS amt_14_20,
    COUNT(DISTINCT CASE WHEN i.invoice_status IN (0,2) AND od BETWEEN 14 AND  20 THEN c.id END)                  AS case_14_20,

    SUM(CASE WHEN i.invoice_status IN (0,2) AND od BETWEEN 21 AND  29 THEN i.outstanding_principal ELSE 0 END) AS amt_21_29,
    COUNT(DISTINCT CASE WHEN i.invoice_status IN (0,2) AND od BETWEEN 21 AND  29 THEN c.id END)                  AS case_21_29,

    SUM(CASE WHEN i.invoice_status IN (0,2) AND od BETWEEN 30 AND  59 THEN i.outstanding_principal ELSE 0 END) AS amt_30_59,
    COUNT(DISTINCT CASE WHEN i.invoice_status IN (0,2) AND od BETWEEN 30 AND  59 THEN c.id END)                  AS case_30_59,

    SUM(CASE WHEN i.invoice_status IN (0,2) AND od BETWEEN 60 AND  89 THEN i.outstanding_principal ELSE 0 END) AS amt_60_89,
    COUNT(DISTINCT CASE WHEN i.invoice_status IN (0,2) AND od BETWEEN 60 AND  89 THEN c.id END)                  AS case_60_89,

    SUM(CASE WHEN i.invoice_status IN (0,2) AND od BETWEEN 90 AND 119 THEN i.outstanding_principal ELSE 0 END) AS amt_90_119,
    COUNT(DISTINCT CASE WHEN i.invoice_status IN (0,2) AND od BETWEEN 90 AND 119 THEN c.id END)                  AS case_90_119,

    SUM(CASE WHEN i.invoice_status IN (0,2) AND od BETWEEN 120 AND 149 THEN i.outstanding_principal ELSE 0 END) AS amt_120_149,
    COUNT(DISTINCT CASE WHEN i.invoice_status IN (0,2) AND od BETWEEN 120 AND 149 THEN c.id END)                 AS case_120_149,

    SUM(CASE WHEN i.invoice_status IN (0,2) AND od BETWEEN 150 AND 179 THEN i.outstanding_principal ELSE 0 END) AS amt_150_179,
    COUNT(DISTINCT CASE WHEN i.invoice_status IN (0,2) AND od BETWEEN 150 AND 179 THEN c.id END)                 AS case_150_179

  FROM (
    SELECT case_id, department_id, outstanding_principal, invoice_status,
           DATEDIFF(CURDATE(), due_date) AS od
    FROM invoice
  ) i
  JOIN cases c ON c.id = i.case_id
  WHERE c.case_status IN (7,8)
  GROUP BY c.department_id
) o ON o.department_id = d.id

ORDER BY d.dept_name`

	rows, err := m.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// 計算百分比的輔助函數
	percent := func(num, den int) float64 {
		if den <= 0 || num <= 0 {
			return 0
		}
		return float64(num) / float64(den) * 100.0
	}

	for rows.Next() {
		var (
			dept                           string
			loanAmt, totalQty, loanOverdue int

			amt713, case713       int
			amt1420, case1420     int
			amt2129, case2129     int
			amt3059, case3059     int
			amt6089, case6089     int
			amt90119, case90119   int
			amt120149, case120149 int
			amt150179, case150179 int
		)

		err := rows.Scan(
			&dept, &loanAmt, &totalQty, &loanOverdue,
			&amt713, &case713,
			&amt1420, &case1420,
			&amt2129, &case2129,
			&amt3059, &case3059,
			&amt6089, &case6089,
			&amt90119, &case90119,
			&amt120149, &case120149,
			&amt150179, &case150179,
		)
		if err != nil {
			return nil, err
		}

		item := dto.DepartmentNPLItem{
			DeptName:      dept,
			LoanAmount:    loanAmt,
			LoanOverdue:   loanOverdue,
			TotalQuantity: totalQty,

			Overdue7to13:    dto.OverdueBucket{Amount: amt713, Quantity: case713, NPLRatio: percent(amt713, loanAmt), QuantityNPLRatio: percent(case713, totalQty)},
			Overdue14to20:   dto.OverdueBucket{Amount: amt1420, Quantity: case1420, NPLRatio: percent(amt1420, loanAmt), QuantityNPLRatio: percent(case1420, totalQty)},
			Overdue21to29:   dto.OverdueBucket{Amount: amt2129, Quantity: case2129, NPLRatio: percent(amt2129, loanAmt), QuantityNPLRatio: percent(case2129, totalQty)},
			Overdue30to59:   dto.OverdueBucket{Amount: amt3059, Quantity: case3059, NPLRatio: percent(amt3059, loanAmt), QuantityNPLRatio: percent(case3059, totalQty)},
			Overdue60to89:   dto.OverdueBucket{Amount: amt6089, Quantity: case6089, NPLRatio: percent(amt6089, loanAmt), QuantityNPLRatio: percent(case6089, totalQty)},
			Overdue90to119:  dto.OverdueBucket{Amount: amt90119, Quantity: case90119, NPLRatio: percent(amt90119, loanAmt), QuantityNPLRatio: percent(case90119, totalQty)},
			Overdue120to149: dto.OverdueBucket{Amount: amt120149, Quantity: case120149, NPLRatio: percent(amt120149, loanAmt), QuantityNPLRatio: percent(case120149, totalQty)},
			Overdue150to179: dto.OverdueBucket{Amount: amt150179, Quantity: case150179, NPLRatio: percent(amt150179, loanAmt), QuantityNPLRatio: percent(case150179, totalQty)},
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}
