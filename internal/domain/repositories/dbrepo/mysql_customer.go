package dbrepo

import (
	"context"
	"database/sql"
	"fmt"

	"lightpay-backend/internal/application/dto"
	"lightpay-backend/internal/domain/entities"
)

// ==========================================
// Customer Repository Methods
// ==========================================

// GetCustomerByNationalID retrieves customer by national ID (for authentication)
func (m *mysqlDBRepo) GetCustomerByNationalID(ctx context.Context, nationalID string) (*entities.Customer, bool, error) {
	const query = `
		SELECT id, name, national_id_number, mobile_phone, password_hash
		FROM customer
		WHERE national_id_number = ?
		LIMIT 1
	`

	var customer entities.Customer
	var mobilePhone sql.NullString
	var passwordHash []byte

	err := m.DB.QueryRowContext(ctx, query, nationalID).Scan(
		&customer.ID,
		&customer.Name,
		&customer.NationalIDNumber,
		&mobilePhone,
		&passwordHash,
	)

	if err == sql.ErrNoRows {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("failed to get customer by national ID: %w", err)
	}

	if mobilePhone.Valid {
		customer.MobilePhone = &mobilePhone.String
	}
	if len(passwordHash) > 0 {
		customer.PasswordHash = passwordHash
	}

	return &customer, true, nil
}

// UpdateCustomerPassword updates customer password
func (m *mysqlDBRepo) UpdateCustomerPassword(ctx context.Context, nationalID, hash string) error {
	const query = `UPDATE customer SET password_hash = ? WHERE national_id_number = ?`

	_, err := m.DB.ExecContext(ctx, query, hash, nationalID)
	if err != nil {
		return fmt.Errorf("failed to update customer password: %w", err)
	}

	return nil
}

// QueryInvoiceListByCustomer retrieves invoice list by customer ID
func (m *mysqlDBRepo) QueryInvoiceListByCustomer(ctx context.Context, customerID int, statusFilter *int, offset, limit int, orderBy string) (*dto.InvoiceListByCustomerResponse, error) {
	// 動態組 WHERE 子句和參數
	where := "cu.id = ?"
	args := []interface{}{customerID}

	if statusFilter != nil {
		switch *statusFilter {
		case 0:
			// 同時顯示 status = 0 或 2
			where += " AND (i.invoice_status = 0 OR i.invoice_status = 2)"
		case 1:
			// 僅顯示 status = 1
			where += " AND i.invoice_status = 1"
		}
	}

	// 組織排序子句
	var orderClause string
	switch orderBy {
	case "asc":
		orderClause = "ORDER BY DATE_FORMAT(i.due_date, '%Y-%m') ASC"
	case "desc":
		orderClause = "ORDER BY DATE_FORMAT(i.due_date, '%Y-%m') DESC"
	default:
		// 預設使用 desc（最新在前）
		orderClause = "ORDER BY DATE_FORMAT(i.due_date, '%Y-%m') DESC"
	}

	// 1. 總筆數
	var total int
	countQ := fmt.Sprintf(`
		SELECT COUNT(*)
		FROM invoice i
		LEFT JOIN cases c ON i.case_id = c.id
		LEFT JOIN customer cu ON c.customer_id = cu.id
		LEFT JOIN department d ON i.department_id = d.id
		WHERE %s
	`, where)

	if err := m.DB.QueryRowContext(ctx, countQ, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("failed to count invoices: %w", err)
	}

	// 2. 分頁資料
	listQ := fmt.Sprintf(`
		SELECT
			i.invoice_id,
			COALESCE(c.case_serial_number, '') AS case_serial_number,
			DATE_FORMAT(i.due_date, '%%Y-%%m') AS billing_month,
			i.invoice_status AS status,
			i.installment AS installment,
			i.principal AS principal,
			i.interest AS interest,
			i.amount_received AS amount_received,
			DATE_FORMAT(i.payment_date, '%%Y-%%m-%%d') AS payment_date,
			i.late_fee AS late_fee,
			cu.name AS customer_name,
			cu.id AS customer_id,
			d.dept_name AS department_name,
			i.amount_due AS amount_due,
			DATE_FORMAT(i.due_date, '%%Y-%%m-%%d') AS due_date,
			COALESCE(s.id, 0) AS staff_id,
			COALESCE(s.staff_name, '') AS staff_name
		FROM invoice i
		LEFT JOIN cases c ON i.case_id = c.id
		LEFT JOIN customer cu ON c.customer_id = cu.id
		LEFT JOIN department d ON i.department_id = d.id
		LEFT JOIN staff s ON c.staff_id = s.id
		WHERE %s
		%s
		LIMIT ? OFFSET ?
	`, where, orderClause)

	// 加入分頁與 offset 參數
	args = append(args, limit, offset)

	rows, err := m.DB.QueryContext(ctx, listQ, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query invoices: %w", err)
	}
	defer rows.Close()

	var items []dto.InvoiceItemDetail
	for rows.Next() {
		var it dto.InvoiceItemDetail
		var paymentDate sql.NullString
		var amountReceived sql.NullInt64
		var lateFee sql.NullInt64

		if err := rows.Scan(
			&it.ID,
			&it.CaseSerialNumber,
			&it.BillingMonth,
			&it.Status,
			&it.Installment,
			&it.Principal,
			&it.Interest,
			&amountReceived,
			&paymentDate,
			&lateFee,
			&it.CustomerName,
			&it.CustomerID,
			&it.DepartmentName,
			&it.AmountDue,
			&it.DueDate,
			&it.StaffID,
			&it.StaffName,
		); err != nil {
			return nil, fmt.Errorf("failed to scan invoice row: %w", err)
		}

		// 處理 nullable 欄位
		if paymentDate.Valid {
			it.PaymentDate = &paymentDate.String
		}
		if amountReceived.Valid {
			v := int(amountReceived.Int64)
			it.AmountReceived = &v
		}
		if lateFee.Valid {
			v := int(lateFee.Int64)
			it.LateFee = &v
		}

		items = append(items, it)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return &dto.InvoiceListByCustomerResponse{
		Total: total,
		Items: items,
	}, nil
}

// QueryCustomerList retrieves customer list with pagination
func (m *mysqlDBRepo) QueryCustomerList(ctx context.Context, offset, limit int) (*dto.CustomerListResponse, error) {
	// 1. Get total count
	var total int
	countQuery := `SELECT COUNT(*) FROM customer`
	if err := m.DB.QueryRowContext(ctx, countQuery).Scan(&total); err != nil {
		return nil, fmt.Errorf("failed to count customers: %w", err)
	}

	// 2. Get customer list
	listQuery := `
		SELECT id, name, national_id_number, id_type, COALESCE(birth_date, ''), 
		       COALESCE(mobile_phone, ''), COALESCE(home_phone, ''), COALESCE(household_phone, ''), COALESCE(home_address, ''), 
		       COALESCE(household_address, ''), COALESCE(email, ''), COALESCE(company_name, ''), COALESCE(job_title, ''), 
		       COALESCE(annual_income, 0), COALESCE(monthly_income, 0), COALESCE(company_phone, ''), COALESCE(company_address, ''), 
		       COALESCE(avatar_url, '')
		FROM customer
		ORDER BY id ASC
		LIMIT ? OFFSET ?
	`
	rows, err := m.DB.QueryContext(ctx, listQuery, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query customers: %w", err)
	}
	defer rows.Close()

	var items []dto.CustomerResponse
	for rows.Next() {
		var c dto.CustomerResponse
		var birthDate, mobilePhone, homePhone, householdPhone string
		var homeAddress, householdAddress, email, companyName string
		var jobTitle, companyPhone, companyAddress, avatarURL string
		var annualIncome, monthlyIncome float64

		err := rows.Scan(
			&c.ID, &c.Name, &c.NationalIDNumber, &c.IDType,
			&birthDate, &mobilePhone, &homePhone, &householdPhone,
			&homeAddress, &householdAddress, &email, &companyName,
			&jobTitle, &annualIncome, &monthlyIncome, &companyPhone,
			&companyAddress, &avatarURL,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan customer row: %w", err)
		}

		// Set all fields unconditionally to match previous behavior (frontend compatibility)
		c.BirthDate = &birthDate
		c.MobilePhone = &mobilePhone
		c.HomePhone = &homePhone
		c.HouseholdPhone = &householdPhone
		c.HomeAddress = &homeAddress
		c.HouseholdAddress = &householdAddress
		c.Email = &email
		c.CompanyName = &companyName
		c.JobTitle = &jobTitle
		c.AnnualIncome = &annualIncome
		c.MonthlyIncome = &monthlyIncome
		c.CompanyPhone = &companyPhone
		c.CompanyAddress = &companyAddress
		c.AvatarURL = &avatarURL

		items = append(items, c)
	}

	return &dto.CustomerListResponse{
		Total: total,
		Items: items,
	}, nil
}

// QueryCustomerByID retrieves customer by ID
func (m *mysqlDBRepo) QueryCustomerByID(ctx context.Context, customerID int) (*dto.CustomerResponse, bool, error) {
	query := `
		SELECT id, name, national_id_number, id_type, COALESCE(birth_date, ''), 
		       COALESCE(mobile_phone, ''), COALESCE(home_phone, ''), COALESCE(household_phone, ''), COALESCE(home_address, ''), 
		       COALESCE(household_address, ''), COALESCE(email, ''), COALESCE(company_name, ''), COALESCE(job_title, ''), 
		       COALESCE(annual_income, 0), COALESCE(monthly_income, 0), COALESCE(company_phone, ''), COALESCE(company_address, ''), 
		       COALESCE(avatar_url, '')
		FROM customer
		WHERE id = ?
		LIMIT 1
	`

	var c dto.CustomerResponse
	var birthDate, mobilePhone, homePhone, householdPhone string
	var homeAddress, householdAddress, email, companyName string
	var jobTitle, companyPhone, companyAddress, avatarURL string
	var annualIncome, monthlyIncome float64

	err := m.DB.QueryRowContext(ctx, query, customerID).Scan(
		&c.ID, &c.Name, &c.NationalIDNumber, &c.IDType,
		&birthDate, &mobilePhone, &homePhone, &householdPhone,
		&homeAddress, &householdAddress, &email, &companyName,
		&jobTitle, &annualIncome, &monthlyIncome, &companyPhone,
		&companyAddress, &avatarURL,
	)

	if err == sql.ErrNoRows {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("failed to get customer: %w", err)
	}

	// Set all fields unconditionally to match previous behavior (frontend compatibility)
	c.BirthDate = &birthDate
	c.MobilePhone = &mobilePhone
	c.HomePhone = &homePhone
	c.HouseholdPhone = &householdPhone
	c.HomeAddress = &homeAddress
	c.HouseholdAddress = &householdAddress
	c.Email = &email
	c.CompanyName = &companyName
	c.JobTitle = &jobTitle
	c.AnnualIncome = &annualIncome
	c.MonthlyIncome = &monthlyIncome
	c.CompanyPhone = &companyPhone
	c.CompanyAddress = &companyAddress
	c.AvatarURL = &avatarURL

	return &c, true, nil
}

// DeleteCustomer deletes a customer
func (m *mysqlDBRepo) DeleteCustomer(ctx context.Context, customerID int) (bool, error) {
	query := `DELETE FROM customer WHERE id = ?`
	result, err := m.DB.ExecContext(ctx, query, customerID)
	if err != nil {
		return false, fmt.Errorf("failed to delete customer: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("failed to get rows affected: %w", err)
	}

	return rows > 0, nil
}
