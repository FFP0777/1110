package dbrepo

import (
	"context"
	"database/sql"
	"fmt"
	"lightpay-backend/internal/application/dto"
	"lightpay-backend/internal/loan"
	"log"
	"strconv"
	"strings"
	"time"
)

// QueryCaseList 查詢案件列表
func (m *mysqlDBRepo) QueryCaseList(offset, size int, filter dto.CaseListFilter, orderBy string) ([]dto.CaseListItem, int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	// 構建查詢條件
	whereClauses := []string{"1=1"}
	args := []interface{}{}

	if filter.CaseSerial != "" {
		whereClauses = append(whereClauses, "c.case_serial_number LIKE ?")
		args = append(args, "%"+filter.CaseSerial+"%")
	}

	if filter.CustomerName != "" {
		whereClauses = append(whereClauses, "cust.name LIKE ?")
		args = append(args, "%"+filter.CustomerName+"%")
	}

	if filter.ProjectID != nil {
		whereClauses = append(whereClauses, "c.project_id = ?")
		args = append(args, *filter.ProjectID)
	}

	if filter.CaseStatus != nil {
		whereClauses = append(whereClauses, "c.case_status = ?")
		args = append(args, *filter.CaseStatus)
	}

	if filter.DepartmentID != nil {
		whereClauses = append(whereClauses, "c.department_id = ?")
		args = append(args, *filter.DepartmentID)
	}

	if filter.SalesID != nil {
		whereClauses = append(whereClauses, "c.sales_id = ?")
		args = append(args, *filter.SalesID)
	}

	whereSQL := strings.Join(whereClauses, " AND ")

	// 查詢總數
	countSQL := fmt.Sprintf(`
		SELECT COUNT(DISTINCT c.id)
		FROM cases c
		LEFT JOIN customer cust ON c.customer_id = cust.id
		LEFT JOIN project p ON c.project_id = p.id
		LEFT JOIN department d ON c.department_id = d.id
		LEFT JOIN staff s ON c.sales_id = s.id
		WHERE %s
	`, whereSQL)

	var total int
	err := m.DB.QueryRowContext(ctx, countSQL, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// 查詢列表 - 只查詢 7 個必要字段
	listSQL := fmt.Sprintf(`
		SELECT 
			c.id,
			COALESCE(c.case_serial_number, '') as case_serial_number,
			COALESCE(s.staff_name, '') as assignee,
			COALESCE(c.case_status, '') as case_status,
			COALESCE(p.project_name, '') as project_name,
			COALESCE(cust.name, '') as customer_name,
			COALESCE(d.dept_name, '') as department
		FROM cases c
		LEFT JOIN customer cust ON c.customer_id = cust.id
		LEFT JOIN project p ON c.project_id = p.id
		LEFT JOIN department d ON c.department_id = d.id
		LEFT JOIN staff s ON c.sales_id = s.id
		WHERE %s
		ORDER BY %s
		LIMIT ? OFFSET ?
	`, whereSQL, orderBy)

	listArgs := append(args, size, offset)
	rows, err := m.DB.QueryContext(ctx, listSQL, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []dto.CaseListItem
	for rows.Next() {
		var item dto.CaseListItem
		err := rows.Scan(
			&item.CaseID,
			&item.CaseSerialNumber,
			&item.Assignee,
			&item.CaseStatus,
			&item.ProjectName,
			&item.CustomerName,
			&item.Department,
		)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}

	return items, total, nil
}

// QueryCaseByID 根據ID查詢案件詳情
func (m *mysqlDBRepo) QueryCaseByID(caseID int) (*dto.CaseDetailResponse, bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
		SELECT 
			c.id,
			IFNULL(c.case_serial_number, '') as case_serial_number,
			IFNULL(c.case_status, 0) as case_status,
			c.department_id,
			IFNULL(d.dept_name, '') as department_name,
			c.sales_id,
			c.staff_id,
			IFNULL(st.staff_name, '') as staff_name,
			c.project_id,
			IFNULL(p.project_name, '') as project_name,
			IFNULL(c.loan_amount, 0) as loan_amount,
			IFNULL(c.loan_term, 0) as loan_term,
			IFNULL(c.interest_rate, 0) as interest_rate,
			DATE_FORMAT(c.approve_date, '%Y-%m-%dT%H:%i:%sZ') as approve_date,
			DATE_FORMAT(c.disbursement_date, '%Y-%m-%dT%H:%i:%sZ') as disbursement_date,
			IFNULL(c.net_disbursement_amount, 0) as net_disbursement_amount,
			IFNULL(c.CMRF, 0) as CMRF,
			IFNULL(c.company_revenue, 0) as company_revenue,
			IFNULL(c.channel_commission, 0) as channel_commission,
			IFNULL(c.payee1, '') as payee1,
			IFNULL(c.remittance_amount1, 0) as remittance_amount1,
			DATE_FORMAT(c.remittance_date1, '%Y-%m-%dT%H:%i:%sZ') as remittance_date1,
			IFNULL(c.payee2, '') as payee2,
			IFNULL(c.remittance_amount2, 0) as remittance_amount2,
			DATE_FORMAT(c.remittance_date2, '%Y-%m-%dT%H:%i:%sZ') as remittance_date2,
			c.contract_id,
			c.customer_id,
			DATE_FORMAT(c.time_added, '%Y-%m-%dT%H:%i:%sZ') as created_at,
			DATE_FORMAT(c.time_modified, '%Y-%m-%dT%H:%i:%sZ') as updated_at,
			-- 申請人基本資料
			IFNULL(c.application_date, '') as application_date,
			IFNULL(c.customer_name, '') as customer_name,
			IFNULL(c.national_id, '') as national_id,
			IFNULL(c.birth_date, '') as birth_date,
			c.id_issue_date,
			c.id_issue_type,
			c.id_issue_city,
			c.marital_status,
			c.mobile_phone,
			c.other_note,
			c.home_city,
			c.home_phone,
			c.current_address,
			c.current_phone,
			c.company_name,
			c.company_phone,
			c.company_ext,
			c.company_address,
			c.job_title,
			c.monthly_salary,
			c.seniority_year,
			c.card_info,
			c.card_bank,
			c.card_expiry,
			-- 聯絡人資料
			IFNULL(c.contact1_name, '') as contact1_name,
			c.contact1_relationship,
			IFNULL(c.contact1_phone, '') as contact1_phone,
			c.contact1_is_confidential,
			IFNULL(c.contact2_name, '') as contact2_name,
			c.contact2_relationship,
			IFNULL(c.contact2_phone, '') as contact2_phone,
			c.contact2_is_confidential,
			c.contact3_name,
			c.contact3_relationship,
			c.contact3_phone,
			c.contact3_is_confidential,
			-- 連帶保證人一資料
			c.guarantor1_name,
			c.guarantor1_national_id,
			IFNULL(c.guarantor1_phone, '') as guarantor1_phone,
			c.guarantor1_relationship,
			c.guarantor1_id_issue_date,
			c.guarantor1_id_issue_type,
			c.guarantor1_birth_date,
			c.guarantor1_id_issue_city,
			c.guarantor1_current_address,
			c.guarantor1_current_phone,
			c.guarantor1_home_address as guarantor1_home_city,
			c.guarantor1_home_phone,
			c.guarantor1_company_name,
			c.guarantor1_job_title,
			c.guarantor1_seniority_year,
			c.guarantor1_company_address,
			c.guarantor1_company_phone,
			c.guarantor1_company_ext,
			c.guarantor1_monthly_salary,
			-- 連帶保證人二資料
			c.guarantor2_name,
			c.guarantor2_national_id,
			IFNULL(c.guarantor2_phone, '') as guarantor2_phone,
			c.guarantor2_relationship,
			c.guarantor2_id_issue_date,
			c.guarantor2_id_issue_type,
			c.guarantor2_birth_date,
			c.guarantor2_id_issue_city,
			c.guarantor2_current_address,
			c.guarantor2_current_phone,
			c.guarantor2_home_address as guarantor2_home_city,
			c.guarantor2_home_phone,
			c.guarantor2_company_name,
			c.guarantor2_job_title,
			c.guarantor2_seniority_year,
			c.guarantor2_company_address,
			c.guarantor2_company_phone,
			c.guarantor2_company_ext,
			c.guarantor2_monthly_salary,
			-- 商品資料
			c.product_price,
			c.product_quantity,
			c.inst_amount_due
		FROM cases c
		LEFT JOIN department d ON c.department_id = d.id
		LEFT JOIN staff s ON c.sales_id = s.id
		LEFT JOIN staff st ON c.staff_id = st.id
		LEFT JOIN project p ON c.project_id = p.id
		WHERE c.id = ?
	`

	var resp dto.CaseDetailResponse
	var customerID int
	err := m.DB.QueryRowContext(ctx, query, caseID).Scan(
		&resp.CaseID,
		&resp.CaseSerialNumber,
		&resp.CaseStatus, &resp.DepartmentID,
		&resp.DepartmentName,
		&resp.SalesID,
		&resp.StaffID,
		&resp.StaffName,
		&resp.ProjectID,
		&resp.ProjectName,
		&resp.LoanAmount,
		&resp.LoanTerm,
		&resp.InterestRate,
		&resp.ApproveDate,
		&resp.DisbursementDate,
		&resp.NetDisbursementAmt,
		&resp.CMRF,
		&resp.CompanyRevenue,
		&resp.ChannelCommission,
		&resp.Payee1,
		&resp.RemittanceAmount1,
		&resp.RemittanceDate1,
		&resp.Payee2,
		&resp.RemittanceAmount2,
		&resp.RemittanceDate2,
		&resp.ContractID,
		&customerID,
		&resp.CreatedAt,
		&resp.UpdatedAt,
		// 申請人基本資料
		&resp.ApplicationDate,
		&resp.CustomerName,
		&resp.NationalID,
		&resp.BirthDate,
		&resp.IDIssueDate,
		&resp.IDIssueType,
		&resp.IDIssueCity,
		&resp.MaritalStatus,
		&resp.MobilePhone,
		&resp.OtherNote,
		&resp.HomeCity,
		&resp.HomePhone,
		&resp.CurrentAddress,
		&resp.CurrentPhone,
		&resp.CompanyName,
		&resp.CompanyPhone,
		&resp.CompanyExt,
		&resp.CompanyAddress,
		&resp.JobTitle,
		&resp.MonthlySalary,
		&resp.SeniorityYear,
		&resp.CardInfo,
		&resp.CardBank,
		&resp.CardExpiry,
		// 聯絡人資料
		&resp.Contact1Name,
		&resp.Contact1Relationship,
		&resp.Contact1Phone,
		&resp.Contact1IsConfidential,
		&resp.Contact2Name,
		&resp.Contact2Relationship,
		&resp.Contact2Phone,
		&resp.Contact2IsConfidential,
		&resp.Contact3Name,
		&resp.Contact3Relationship,
		&resp.Contact3Phone,
		&resp.Contact3IsConfidential,
		// 連帶保證人一資料
		&resp.Guarantor1Name,
		&resp.Guarantor1NationalID,
		&resp.Guarantor1Phone,
		&resp.Guarantor1Relationship,
		&resp.Guarantor1IDIssueDate,
		&resp.Guarantor1IDIssueType,
		&resp.Guarantor1BirthDate,
		&resp.Guarantor1IDIssueCity,
		&resp.Guarantor1CurrentAddress,
		&resp.Guarantor1CurrentPhone,
		&resp.Guarantor1HomeCity,
		&resp.Guarantor1HomePhone,
		&resp.Guarantor1CompanyName,
		&resp.Guarantor1JobTitle,
		&resp.Guarantor1SeniorityYear,
		&resp.Guarantor1CompanyAddress,
		&resp.Guarantor1CompanyPhone,
		&resp.Guarantor1CompanyExt,
		&resp.Guarantor1MonthlySalary,
		// 連帶保證人二資料
		&resp.Guarantor2Name,
		&resp.Guarantor2NationalID,
		&resp.Guarantor2Phone,
		&resp.Guarantor2Relationship,
		&resp.Guarantor2IDIssueDate,
		&resp.Guarantor2IDIssueType,
		&resp.Guarantor2BirthDate,
		&resp.Guarantor2IDIssueCity,
		&resp.Guarantor2CurrentAddress,
		&resp.Guarantor2CurrentPhone,
		&resp.Guarantor2HomeCity,
		&resp.Guarantor2HomePhone,
		&resp.Guarantor2CompanyName,
		&resp.Guarantor2JobTitle,
		&resp.Guarantor2SeniorityYear,
		&resp.Guarantor2CompanyAddress,
		&resp.Guarantor2CompanyPhone,
		&resp.Guarantor2CompanyExt,
		&resp.Guarantor2MonthlySalary,
		// 商品資料
		&resp.ProductPrice,
		&resp.ProductQuantity,
		&resp.InstAmountDue,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, false, nil
		}
		return nil, false, err
	}

	// 查詢客戶資訊
	customer, exists, err := m.QueryCustomerByID(context.Background(), customerID)
	if err == nil && exists {
		resp.Customer = *customer
	}

	return &resp, true, nil
}

// CreateCaseWithCustomer 建立案件（包含客戶）
func (m *mysqlDBRepo) CreateCaseWithCustomer(req *dto.CreateCaseRequest) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tx, err := m.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	// 1. 插入customer表 (與 singda-backend 保持一致)
	customerQuery := `
INSERT INTO customer (
name, national_id_number, email, avatar_url,
id_type, birth_date, mobile_phone, home_phone,
household_phone, home_address, household_address,
company_name, job_title, annual_income, monthly_income,
company_phone, company_address
) VALUES (
?, ?, ?, ?, ?, NULLIF(?, ''), ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
)
`

	result, err := tx.ExecContext(ctx, customerQuery,
		req.Customer.Name,
		req.Customer.NationalIDNumber,
		req.Customer.Email,
		req.Customer.AvatarURL,
		req.Customer.IDType,
		req.Customer.BirthDate,
		req.Customer.MobilePhone,
		req.Customer.HomePhone,
		req.Customer.HouseholdPhone,
		req.Customer.HomeAddress,
		req.Customer.HouseholdAddress,
		req.Customer.CompanyName,
		req.Customer.JobTitle,
		req.Customer.AnnualIncome,
		req.Customer.MonthlyIncome,
		req.Customer.CompanyPhone,
		req.Customer.CompanyAddress,
	)
	if err != nil {
		return fmt.Errorf("插入客戶: %w", err)
	}

	customerID, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("取得客戶ID: %w", err)
	}

	// 2. 插入cases表 (與 singda-backend 保持一致)
	caseQuery := `
INSERT INTO cases (
disbursement_date,
approve_date,
customer_id,
department_id,
sales_id,
project_id,
loan_amount,
loan_term,
interest_rate,
guarantor1_name,
guarantor1_phone,
guarantor2_name,
guarantor2_phone,
contact1_name,
contact1_phone,
contact2_name,
contact2_phone,
contact3_name,
contact3_phone
) VALUES (
NULLIF(?, ''), NULLIF(?, ''), ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
)
`

	_, err = tx.ExecContext(ctx, caseQuery,
		req.DisbursementDate,
		req.ApproveDate,
		customerID,
		req.DepartmentID,
		req.SalesID,
		req.ProjectID,
		req.LoanAmount,
		req.LoanTerm,
		req.InterestRate,
		req.Guarantor1Name,
		req.Guarantor1Phone,
		req.Guarantor2Name,
		req.Guarantor2Phone,
		req.Contact1Name,
		req.Contact1Phone,
		req.Contact2Name,
		req.Contact2Phone,
		req.Contact3Name,
		req.Contact3Phone,
	)
	if err != nil {
		return fmt.Errorf("插入案件: %w", err)
	}

	// 3. 提交事務
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	return nil
}

// UpdateCaseByID 更新案件資訊
func (m *mysqlDBRepo) UpdateCaseByID(caseID int, req *dto.UpdateCaseRequest) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 動態構建UPDATE語句
	setClauses := []string{}
	args := []interface{}{}

	// 基本資訊欄位(required欄位,直接加入)
	setClauses = append(setClauses, "department_id = ?")
	args = append(args, req.DepartmentID)
	setClauses = append(setClauses, "sales_id = ?")
	args = append(args, req.SalesID)
	setClauses = append(setClauses, "project_id = ?")
	args = append(args, req.ProjectID)

	// 可選欄位
	if req.CaseStatus != nil {
		setClauses = append(setClauses, "case_status = ?")
		args = append(args, *req.CaseStatus)
	}
	if req.StaffID != nil {
		setClauses = append(setClauses, "staff_id = ?")
		args = append(args, *req.StaffID)
	}
	if req.ContractID != nil {
		setClauses = append(setClauses, "contract_id = ?")
		args = append(args, *req.ContractID)
	}

	// 貸款相關欄位
	if req.LoanAmount != nil {
		setClauses = append(setClauses, "loan_amount = ?")
		args = append(args, *req.LoanAmount)
	}
	if req.LoanTerm != nil {
		setClauses = append(setClauses, "loan_term = ?")
		args = append(args, *req.LoanTerm)
	}
	if req.InterestRate != nil {
		setClauses = append(setClauses, "interest_rate = ?")
		args = append(args, *req.InterestRate)
	}

	// 擔保人資訊
	if req.Guarantor1Name != nil {
		setClauses = append(setClauses, "guarantor1_name = ?")
		args = append(args, *req.Guarantor1Name)
	}
	if req.Guarantor1Phone != nil {
		setClauses = append(setClauses, "guarantor1_phone = ?")
		args = append(args, *req.Guarantor1Phone)
	}
	if req.Guarantor2Name != nil {
		setClauses = append(setClauses, "guarantor2_name = ?")
		args = append(args, *req.Guarantor2Name)
	}
	if req.Guarantor2Phone != nil {
		setClauses = append(setClauses, "guarantor2_phone = ?")
		args = append(args, *req.Guarantor2Phone)
	}

	// 聯絡人資訊
	if req.Contact1Name != nil {
		setClauses = append(setClauses, "contact1_name = ?")
		args = append(args, *req.Contact1Name)
	}
	if req.Contact1Relationship != nil {
		setClauses = append(setClauses, "contact1_relationship = ?")
		args = append(args, *req.Contact1Relationship)
	}
	if req.Contact1Phone != nil {
		setClauses = append(setClauses, "contact1_phone = ?")
		args = append(args, *req.Contact1Phone)
	}
	if req.Contact1IsConfidential != nil {
		setClauses = append(setClauses, "contact1_is_confidential = ?")
		args = append(args, *req.Contact1IsConfidential)
	}
	if req.Contact2Name != nil {
		setClauses = append(setClauses, "contact2_name = ?")
		args = append(args, *req.Contact2Name)
	}
	if req.Contact2Relationship != nil {
		setClauses = append(setClauses, "contact2_relationship = ?")
		args = append(args, *req.Contact2Relationship)
	}
	if req.Contact2Phone != nil {
		setClauses = append(setClauses, "contact2_phone = ?")
		args = append(args, *req.Contact2Phone)
	}
	if req.Contact2IsConfidential != nil {
		setClauses = append(setClauses, "contact2_is_confidential = ?")
		args = append(args, *req.Contact2IsConfidential)
	}
	if req.Contact3Name != nil {
		setClauses = append(setClauses, "contact3_name = ?")
		args = append(args, *req.Contact3Name)
	}
	if req.Contact3Relationship != nil {
		setClauses = append(setClauses, "contact3_relationship = ?")
		args = append(args, *req.Contact3Relationship)
	}
	if req.Contact3Phone != nil {
		setClauses = append(setClauses, "contact3_phone = ?")
		args = append(args, *req.Contact3Phone)
	}
	if req.Contact3IsConfidential != nil {
		setClauses = append(setClauses, "contact3_is_confidential = ?")
		args = append(args, *req.Contact3IsConfidential)
	}

	// 申請人基本資料
	if req.ApplicationDate != nil {
		setClauses = append(setClauses, "application_date = ?")
		args = append(args, *req.ApplicationDate)
	}
	if req.CustomerName != nil {
		setClauses = append(setClauses, "customer_name = ?")
		args = append(args, *req.CustomerName)
	}
	if req.NationalID != nil {
		setClauses = append(setClauses, "national_id = ?")
		args = append(args, *req.NationalID)
	}
	if req.BirthDate != nil {
		setClauses = append(setClauses, "birth_date = ?")
		args = append(args, *req.BirthDate)
	}
	if req.IDIssueDate != nil {
		setClauses = append(setClauses, "id_issue_date = ?")
		args = append(args, *req.IDIssueDate)
	}
	if req.IDIssueType != nil {
		setClauses = append(setClauses, "id_issue_type = ?")
		args = append(args, *req.IDIssueType)
	}
	if req.IDIssueCity != nil {
		setClauses = append(setClauses, "id_issue_city = ?")
		args = append(args, *req.IDIssueCity)
	}
	if req.MaritalStatus != nil {
		setClauses = append(setClauses, "marital_status = ?")
		args = append(args, *req.MaritalStatus)
	}
	if req.MobilePhone != nil {
		setClauses = append(setClauses, "mobile_phone = ?")
		args = append(args, *req.MobilePhone)
	}
	if req.OtherNote != nil {
		setClauses = append(setClauses, "other_note = ?")
		args = append(args, *req.OtherNote)
	}
	if req.HomeCity != nil {
		setClauses = append(setClauses, "home_city = ?")
		args = append(args, *req.HomeCity)
	}
	if req.HomePhone != nil {
		setClauses = append(setClauses, "home_phone = ?")
		args = append(args, *req.HomePhone)
	}
	if req.CurrentAddress != nil {
		setClauses = append(setClauses, "current_address = ?")
		args = append(args, *req.CurrentAddress)
	}
	if req.CurrentPhone != nil {
		setClauses = append(setClauses, "current_phone = ?")
		args = append(args, *req.CurrentPhone)
	}
	if req.CompanyName != nil {
		setClauses = append(setClauses, "company_name = ?")
		args = append(args, *req.CompanyName)
	}
	if req.CompanyPhone != nil {
		setClauses = append(setClauses, "company_phone = ?")
		args = append(args, *req.CompanyPhone)
	}
	if req.CompanyExt != nil {
		setClauses = append(setClauses, "company_ext = ?")
		args = append(args, *req.CompanyExt)
	}
	if req.CompanyAddress != nil {
		setClauses = append(setClauses, "company_address = ?")
		args = append(args, *req.CompanyAddress)
	}
	if req.JobTitle != nil {
		setClauses = append(setClauses, "job_title = ?")
		args = append(args, *req.JobTitle)
	}
	if req.MonthlySalary != nil {
		setClauses = append(setClauses, "monthly_salary = ?")
		args = append(args, *req.MonthlySalary)
	}
	if req.SeniorityYear != nil {
		setClauses = append(setClauses, "seniority_year = ?")
		args = append(args, *req.SeniorityYear)
	}
	if req.CardInfo != nil {
		setClauses = append(setClauses, "card_info = ?")
		args = append(args, *req.CardInfo)
	}
	if req.CardBank != nil {
		setClauses = append(setClauses, "card_bank = ?")
		args = append(args, *req.CardBank)
	}
	if req.CardExpiry != nil {
		setClauses = append(setClauses, "card_expiry = ?")
		args = append(args, *req.CardExpiry)
	}

	// 保證人1擴充資訊
	if req.Guarantor1NationalID != nil {
		setClauses = append(setClauses, "guarantor1_national_id = ?")
		args = append(args, *req.Guarantor1NationalID)
	}
	if req.Guarantor1Relationship != nil {
		setClauses = append(setClauses, "guarantor1_relationship = ?")
		args = append(args, *req.Guarantor1Relationship)
	}
	if req.Guarantor1IDIssueDate != nil {
		setClauses = append(setClauses, "guarantor1_id_issue_date = ?")
		args = append(args, *req.Guarantor1IDIssueDate)
	}
	if req.Guarantor1IDIssueType != nil {
		setClauses = append(setClauses, "guarantor1_id_issue_type = ?")
		args = append(args, *req.Guarantor1IDIssueType)
	}
	if req.Guarantor1BirthDate != nil {
		setClauses = append(setClauses, "guarantor1_birth_date = ?")
		args = append(args, *req.Guarantor1BirthDate)
	}
	if req.Guarantor1IDIssueCity != nil {
		setClauses = append(setClauses, "guarantor1_id_issue_city = ?")
		args = append(args, *req.Guarantor1IDIssueCity)
	}
	if req.Guarantor1CurrentAddress != nil {
		setClauses = append(setClauses, "guarantor1_current_address = ?")
		args = append(args, *req.Guarantor1CurrentAddress)
	}
	if req.Guarantor1CurrentPhone != nil {
		setClauses = append(setClauses, "guarantor1_current_phone = ?")
		args = append(args, *req.Guarantor1CurrentPhone)
	}
	if req.Guarantor1HomeCity != nil {
		setClauses = append(setClauses, "guarantor1_home_address = ?")
		args = append(args, *req.Guarantor1HomeCity)
	}
	if req.Guarantor1HomePhone != nil {
		setClauses = append(setClauses, "guarantor1_home_phone = ?")
		args = append(args, *req.Guarantor1HomePhone)
	}
	if req.Guarantor1CompanyName != nil {
		setClauses = append(setClauses, "guarantor1_company_name = ?")
		args = append(args, *req.Guarantor1CompanyName)
	}
	if req.Guarantor1JobTitle != nil {
		setClauses = append(setClauses, "guarantor1_job_title = ?")
		args = append(args, *req.Guarantor1JobTitle)
	}
	if req.Guarantor1SeniorityYear != nil {
		setClauses = append(setClauses, "guarantor1_seniority_year = ?")
		args = append(args, *req.Guarantor1SeniorityYear)
	}
	if req.Guarantor1CompanyAddress != nil {
		setClauses = append(setClauses, "guarantor1_company_address = ?")
		args = append(args, *req.Guarantor1CompanyAddress)
	}
	if req.Guarantor1CompanyPhone != nil {
		setClauses = append(setClauses, "guarantor1_company_phone = ?")
		args = append(args, *req.Guarantor1CompanyPhone)
	}
	if req.Guarantor1CompanyExt != nil {
		setClauses = append(setClauses, "guarantor1_company_ext = ?")
		args = append(args, *req.Guarantor1CompanyExt)
	}
	if req.Guarantor1MonthlySalary != nil {
		setClauses = append(setClauses, "guarantor1_monthly_salary = ?")
		args = append(args, *req.Guarantor1MonthlySalary)
	}

	// 保證人2擴充資訊
	if req.Guarantor2NationalID != nil {
		setClauses = append(setClauses, "guarantor2_national_id = ?")
		args = append(args, *req.Guarantor2NationalID)
	}
	if req.Guarantor2Relationship != nil {
		setClauses = append(setClauses, "guarantor2_relationship = ?")
		args = append(args, *req.Guarantor2Relationship)
	}
	if req.Guarantor2IDIssueDate != nil {
		setClauses = append(setClauses, "guarantor2_id_issue_date = ?")
		args = append(args, *req.Guarantor2IDIssueDate)
	}
	if req.Guarantor2IDIssueType != nil {
		setClauses = append(setClauses, "guarantor2_id_issue_type = ?")
		args = append(args, *req.Guarantor2IDIssueType)
	}
	if req.Guarantor2BirthDate != nil {
		setClauses = append(setClauses, "guarantor2_birth_date = ?")
		args = append(args, *req.Guarantor2BirthDate)
	}
	if req.Guarantor2IDIssueCity != nil {
		setClauses = append(setClauses, "guarantor2_id_issue_city = ?")
		args = append(args, *req.Guarantor2IDIssueCity)
	}
	if req.Guarantor2CurrentAddress != nil {
		setClauses = append(setClauses, "guarantor2_current_address = ?")
		args = append(args, *req.Guarantor2CurrentAddress)
	}
	if req.Guarantor2CurrentPhone != nil {
		setClauses = append(setClauses, "guarantor2_current_phone = ?")
		args = append(args, *req.Guarantor2CurrentPhone)
	}
	if req.Guarantor2HomeCity != nil {
		setClauses = append(setClauses, "guarantor2_home_address = ?")
		args = append(args, *req.Guarantor2HomeCity)
	}
	if req.Guarantor2HomePhone != nil {
		setClauses = append(setClauses, "guarantor2_home_phone = ?")
		args = append(args, *req.Guarantor2HomePhone)
	}
	if req.Guarantor2CompanyName != nil {
		setClauses = append(setClauses, "guarantor2_company_name = ?")
		args = append(args, *req.Guarantor2CompanyName)
	}
	if req.Guarantor2JobTitle != nil {
		setClauses = append(setClauses, "guarantor2_job_title = ?")
		args = append(args, *req.Guarantor2JobTitle)
	}
	if req.Guarantor2SeniorityYear != nil {
		setClauses = append(setClauses, "guarantor2_seniority_year = ?")
		args = append(args, *req.Guarantor2SeniorityYear)
	}
	if req.Guarantor2CompanyAddress != nil {
		setClauses = append(setClauses, "guarantor2_company_address = ?")
		args = append(args, *req.Guarantor2CompanyAddress)
	}
	if req.Guarantor2CompanyPhone != nil {
		setClauses = append(setClauses, "guarantor2_company_phone = ?")
		args = append(args, *req.Guarantor2CompanyPhone)
	}
	if req.Guarantor2CompanyExt != nil {
		setClauses = append(setClauses, "guarantor2_company_ext = ?")
		args = append(args, *req.Guarantor2CompanyExt)
	}
	if req.Guarantor2MonthlySalary != nil {
		setClauses = append(setClauses, "guarantor2_monthly_salary = ?")
		args = append(args, *req.Guarantor2MonthlySalary)
	}

	// 商品資料
	if req.ProductPrice != nil {
		setClauses = append(setClauses, "product_price = ?")
		args = append(args, *req.ProductPrice)
	}
	if req.ProductQuantity != nil {
		setClauses = append(setClauses, "product_quantity = ?")
		args = append(args, *req.ProductQuantity)
	}
	if req.InstAmountDue != nil {
		setClauses = append(setClauses, "inst_amount_due = ?")
		args = append(args, *req.InstAmountDue)
	}

	// 撥款相關欄位
	if req.ApproveDate != nil {
		setClauses = append(setClauses, "approve_date = ?")
		args = append(args, *req.ApproveDate)
	}
	if req.DisbursementDate != nil {
		setClauses = append(setClauses, "disbursement_date = ?")
		args = append(args, *req.DisbursementDate)
	}
	if req.NetDisbursementAmount != nil {
		setClauses = append(setClauses, "net_disbursement_amount = ?")
		args = append(args, *req.NetDisbursementAmount)
	}
	if req.CMRF != nil {
		setClauses = append(setClauses, "CMRF = ?")
		args = append(args, *req.CMRF)
	}
	if req.ChannelCommission != nil {
		setClauses = append(setClauses, "channel_commission = ?")
		args = append(args, *req.ChannelCommission)
	}
	if req.CompanyRevenue != nil {
		setClauses = append(setClauses, "company_revenue = ?")
		args = append(args, *req.CompanyRevenue)
	}
	if req.Payee1 != nil {
		setClauses = append(setClauses, "payee1 = ?")
		args = append(args, *req.Payee1)
	}
	if req.RemittanceAmount1 != nil {
		setClauses = append(setClauses, "remittance_amount1 = ?")
		args = append(args, *req.RemittanceAmount1)
	}
	if req.RemittanceDate1 != nil {
		setClauses = append(setClauses, "remittance_date1 = ?")
		args = append(args, *req.RemittanceDate1)
	}
	if req.Payee2 != nil {
		setClauses = append(setClauses, "payee2 = ?")
		args = append(args, *req.Payee2)
	}
	if req.RemittanceAmount2 != nil {
		setClauses = append(setClauses, "remittance_amount2 = ?")
		args = append(args, *req.RemittanceAmount2)
	}
	if req.RemittanceDate2 != nil {
		setClauses = append(setClauses, "remittance_date2 = ?")
		args = append(args, *req.RemittanceDate2)
	}

	// 加上time_modified
	setClauses = append(setClauses, "time_modified = CURRENT_TIMESTAMP")

	// 組合SQL
	query := "UPDATE cases SET " + strings.Join(setClauses, ", ") + " WHERE id = ?"
	args = append(args, caseID)

	// 開始事務
	tx, err := m.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("開始事務失敗: %w", err)
	}
	defer tx.Rollback()

	// 執行更新 cases 表
	result, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("更新案件: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("檢查影響行數: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("案件 %d 不存在", caseID)
	}

	// 如果有 customer 資料，同時更新 customer 表
	if req.Customer != nil {
		// 先查詢案件的 customer_id
		var customerID int
		queryCustomerID := "SELECT customer_id FROM cases WHERE id = ?"
		err = tx.QueryRowContext(ctx, queryCustomerID, caseID).Scan(&customerID)
		if err != nil {
			return fmt.Errorf("查詢客戶ID失敗: %w", err)
		}

		// 動態構建 customer UPDATE 語句
		customerSetClauses := []string{}
		customerArgs := []interface{}{}

		if req.Customer.Name != "" {
			customerSetClauses = append(customerSetClauses, "name = ?")
			customerArgs = append(customerArgs, req.Customer.Name)
		}
		if req.Customer.NationalIDNumber != "" {
			customerSetClauses = append(customerSetClauses, "national_id_number = ?")
			customerArgs = append(customerArgs, req.Customer.NationalIDNumber)
		}
		if req.Customer.IDType != "" {
			customerSetClauses = append(customerSetClauses, "id_type = ?")
			customerArgs = append(customerArgs, req.Customer.IDType)
		}
		if req.Customer.BirthDate != nil {
			customerSetClauses = append(customerSetClauses, "birth_date = ?")
			customerArgs = append(customerArgs, *req.Customer.BirthDate)
		}
		if req.Customer.MobilePhone != nil {
			customerSetClauses = append(customerSetClauses, "mobile_phone = ?")
			customerArgs = append(customerArgs, *req.Customer.MobilePhone)
		}
		if req.Customer.HomePhone != nil {
			customerSetClauses = append(customerSetClauses, "home_phone = ?")
			customerArgs = append(customerArgs, *req.Customer.HomePhone)
		}
		if req.Customer.HouseholdPhone != nil {
			customerSetClauses = append(customerSetClauses, "household_phone = ?")
			customerArgs = append(customerArgs, *req.Customer.HouseholdPhone)
		}
		if req.Customer.HomeAddress != nil {
			customerSetClauses = append(customerSetClauses, "home_address = ?")
			customerArgs = append(customerArgs, *req.Customer.HomeAddress)
		}
		if req.Customer.HouseholdAddress != nil {
			customerSetClauses = append(customerSetClauses, "household_address = ?")
			customerArgs = append(customerArgs, *req.Customer.HouseholdAddress)
		}
		if req.Customer.Email != nil {
			customerSetClauses = append(customerSetClauses, "email = ?")
			customerArgs = append(customerArgs, *req.Customer.Email)
		}
		if req.Customer.CompanyName != nil {
			customerSetClauses = append(customerSetClauses, "company_name = ?")
			customerArgs = append(customerArgs, *req.Customer.CompanyName)
		}
		if req.Customer.JobTitle != nil {
			customerSetClauses = append(customerSetClauses, "job_title = ?")
			customerArgs = append(customerArgs, *req.Customer.JobTitle)
		}
		if req.Customer.AnnualIncome != nil {
			customerSetClauses = append(customerSetClauses, "annual_income = ?")
			customerArgs = append(customerArgs, *req.Customer.AnnualIncome)
		}
		if req.Customer.MonthlyIncome != nil {
			customerSetClauses = append(customerSetClauses, "monthly_income = ?")
			customerArgs = append(customerArgs, *req.Customer.MonthlyIncome)
		}
		if req.Customer.CompanyPhone != nil {
			customerSetClauses = append(customerSetClauses, "company_phone = ?")
			customerArgs = append(customerArgs, *req.Customer.CompanyPhone)
		}
		if req.Customer.CompanyAddress != nil {
			customerSetClauses = append(customerSetClauses, "company_address = ?")
			customerArgs = append(customerArgs, *req.Customer.CompanyAddress)
		}
		if req.Customer.AvatarURL != nil {
			customerSetClauses = append(customerSetClauses, "avatar_url = ?")
			customerArgs = append(customerArgs, *req.Customer.AvatarURL)
		}

		// 如果有需要更新的客戶欄位，執行更新
		if len(customerSetClauses) > 0 {
			customerQuery := "UPDATE customer SET " + strings.Join(customerSetClauses, ", ") + " WHERE id = ?"
			customerArgs = append(customerArgs, customerID)

			_, err = tx.ExecContext(ctx, customerQuery, customerArgs...)
			if err != nil {
				return fmt.Errorf("更新客戶資料: %w", err)
			}
		}
	}

	// 提交事務
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("提交事務失敗: %w", err)
	}

	return nil
}

// UpdateCaseStatus 更新案件狀態
func (m *mysqlDBRepo) UpdateCaseStatus(caseID int, status int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `UPDATE cases SET case_status = ?, time_modified = CURRENT_TIMESTAMP WHERE id = ?`
	_, err := m.DB.ExecContext(ctx, query, status, caseID)
	return err
}

// DeleteCaseByCaseSerial 根據案件編號刪除案件
func (m *mysqlDBRepo) DeleteCaseByCaseSerial(caseSerial string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tx, err := m.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	// 1. 先查詢case_id
	var caseID int
	err = tx.QueryRowContext(ctx, "SELECT id FROM cases WHERE case_serial_number = ?", caseSerial).Scan(&caseID)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("案件編號 %s 不存在", caseSerial)
		}
		return fmt.Errorf("查詢案件: %w", err)
	}

	// 2. 刪除相關的invoice記錄
	_, err = tx.ExecContext(ctx, "DELETE FROM invoice WHERE case_id = ?", caseID)
	if err != nil {
		return fmt.Errorf("刪除invoice: %w", err)
	}

	// 3. 刪除案件
	_, err = tx.ExecContext(ctx, "DELETE FROM cases WHERE id = ?", caseID)
	if err != nil {
		return fmt.Errorf("刪除案件: %w", err)
	}

	// 4. 提交事務
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	return nil
}

// ApproveCaseWithSerial 核准案件並生成案件編號
func (m *mysqlDBRepo) ApproveCaseWithSerial(caseID int, contractID int) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tx, err := m.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	// 1. 查詢案件狀態和部門代碼(使用FOR UPDATE鎖定)
	var deptCode string
	var caseStatus int
	query := `
		SELECT d.code, c.case_status
		FROM cases c
		JOIN department d ON c.department_id = d.id
		WHERE c.id = ?
		FOR UPDATE
	`
	err = tx.QueryRowContext(ctx, query, caseID).Scan(&deptCode, &caseStatus)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("案件 %d 不存在", caseID)
		}
		return "", fmt.Errorf("查詢案件: %w", err)
	}

	// 2. 檢查案件狀態是否為待審核(status=3)
	if caseStatus != 3 {
		return "", fmt.Errorf("案件 %d 不在審核中 (status=3), 當前狀態為 %d", caseID, caseStatus)
	}

	// 3. 生成案件編號: 先給臨時編號 -{YY}{MM}{序號}（類似 singda 流程）
	now := time.Now()
	year := now.Year() % 100
	month := int(now.Month())

	// 4. 查詢當月已有的案件數量（用於序號計算）
	var count int
	countQuery := `SELECT COUNT(*) FROM cases WHERE case_serial_number LIKE ?`
	// 查詢格式為 -YYMM% 或 部門代碼YYMM% 的記錄
	err = tx.QueryRowContext(ctx, countQuery, fmt.Sprintf("%%%02d%02d%%", year, month)).Scan(&count)
	if err != nil {
		return "", fmt.Errorf("統計案件序號: %w", err)
	}

	// 5. 生成臨時案件編號 -{YY}{MM}{序號}（未簽署時使用）
	// 類似 singda：核准時先給臨時編號，簽署後才改為正式編號
	serialNumber := fmt.Sprintf("-%02d%02d%03d", year, month, count+1)

	// 6. 更新案件:狀態改為4(待簽約),設置核准日期、案件編號、合約ID
	updateQuery := `
		UPDATE cases 
		SET case_status = 4,
		    approve_date = CURRENT_DATE(),
		    case_serial_number = ?,
		    contract_id = ?,
		    time_modified = CURRENT_TIMESTAMP
		WHERE id = ?
	`
	_, err = tx.ExecContext(ctx, updateQuery, serialNumber, contractID, caseID)
	if err != nil {
		return "", fmt.Errorf("更新案件: %w", err)
	}

	// 7. 提交事務
	if err = tx.Commit(); err != nil {
		return "", fmt.Errorf("commit tx: %w", err)
	}

	return serialNumber, nil
}

// UpdateCaseDisbursement 更新撥款資料並產生invoice
func (m *mysqlDBRepo) UpdateCaseDisbursement(caseID int, req *dto.DisbursementRequest) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	tx, err := m.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	// 1. 查詢案件的貸款參數(使用FOR UPDATE鎖定)
	var loanAmount, loanTerm int
	var interestRate float64
	var deptID int
	query := `
		SELECT loan_amount, loan_term, interest_rate, department_id
		FROM cases
		WHERE id = ?
		FOR UPDATE
	`
	err = tx.QueryRowContext(ctx, query, caseID).Scan(&loanAmount, &loanTerm, &interestRate, &deptID)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("案件 %d 不存在", caseID)
		}
		return fmt.Errorf("查詢案件: %w", err)
	}

	// 2. 驗證貸款參數
	if loanAmount <= 0 || loanTerm <= 0 || interestRate < 0 {
		return fmt.Errorf("貸款參數無效: amount=%d, term=%d, rate=%f", loanAmount, loanTerm, interestRate)
	}

	// 3. 解析撥款日期
	baseDate, err := time.Parse("2006-01-02", req.DisbursementDate)
	if err != nil {
		return fmt.Errorf("撥款日期格式錯誤: %w", err)
	}

	// 4. 檢查是否已經產生過invoice(防止重複生成)
	var invTotal int
	checkQuery := `SELECT COUNT(*) FROM invoice WHERE case_id = ? FOR UPDATE`
	err = tx.QueryRowContext(ctx, checkQuery, caseID).Scan(&invTotal)
	if err != nil {
		return fmt.Errorf("檢查invoice: %w", err)
	}
	if invTotal > 0 {
		return fmt.Errorf("案件 %d 已經產生過發票，不可重複生成", caseID)
	}

	// 5. 使用loan套件產生等額本息還款表
	schedule := loan.BuildScheduleAnchored(loanAmount, loanTerm, interestRate, baseDate)
	if len(schedule) == 0 {
		return fmt.Errorf("無法生成還款表")
	}

	// 6. 計算應收帳款總額
	accountsReceivable := loan.SumAmount(schedule)

	// 7. 批量插入invoice記錄
	insertInvQuery := `
		INSERT INTO invoice (
			case_id, installment, principal, interest, amount_due, 
			due_date, department_id, outstanding_principal, invoice_status
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, 0)
	`
	for _, it := range schedule {
		_, err = tx.ExecContext(ctx, insertInvQuery,
			caseID,
			it.Period,
			it.Principal,
			it.Interest,
			it.Amount,
			it.DueDate,
			deptID,
			it.OutstandingPrincipal,
		)
		if err != nil {
			return fmt.Errorf("插入invoice期數%d失敗: %w", it.Period, err)
		}
	}

	// 8. 更新cases表的撥款資料和狀態
	updateQuery := `
		UPDATE cases
		SET disbursement_date = ?,
		    net_disbursement_amount = ?,
		    CMRF = ?,
		    channel_commission = ?,
		    company_revenue = ?,
		    payee1 = ?,
		    remittance_amount1 = ?,
		    remittance_date1 = ?,
		    payee2 = ?,
		    remittance_amount2 = ?,
		    remittance_date2 = ?,
		    accounts_receivable = ?,
		    case_status = 7,
		    time_modified = CURRENT_TIMESTAMP
		WHERE id = ?
	`
	_, err = tx.ExecContext(ctx, updateQuery,
		req.DisbursementDate,
		req.NetDisbursementAmt,
		req.CMRF,
		req.ChannelCommission,
		req.CompanyRevenue,
		req.Payee1,
		req.RemittanceAmount1,
		nullableDate(req.RemittanceDate1), // 使用 nullableDate 處理空字串
		req.Payee2,
		req.RemittanceAmount2,
		nullableDate(req.RemittanceDate2), // 使用 nullableDate 處理空字串
		accountsReceivable,
		caseID,
	)
	if err != nil {
		return fmt.Errorf("更新撥款資料: %w", err)
	}

	// 9. 提交事務
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	return nil
}

// UpdateCaseDisbursementDataOnly 只更新撥款資料,不產生invoice
func (m *mysqlDBRepo) UpdateCaseDisbursementDataOnly(caseID int, req *dto.DisbursementRequest) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 更新撥款資料,但不改變case_status也不產生invoice
	updateQuery := `
		UPDATE cases
		SET disbursement_date = ?,
		    net_disbursement_amount = ?,
		    CMRF = ?,
		    channel_commission = ?,
		    company_revenue = ?,
		    payee1 = ?,
		    remittance_amount1 = ?,
		    remittance_date1 = ?,
		    payee2 = ?,
		    remittance_amount2 = ?,
		    remittance_date2 = ?,
		    time_modified = CURRENT_TIMESTAMP
		WHERE id = ?
	`

	_, err := m.DB.ExecContext(ctx, updateQuery,
		req.DisbursementDate,
		req.NetDisbursementAmt,
		req.CMRF,
		req.ChannelCommission,
		req.CompanyRevenue,
		req.Payee1,
		req.RemittanceAmount1,
		nullableDate(req.RemittanceDate1), // 使用 nullableDate 處理空字串
		req.Payee2,
		req.RemittanceAmount2,
		nullableDate(req.RemittanceDate2), // 使用 nullableDate 處理空字串
		caseID,
	)
	if err != nil {
		return fmt.Errorf("更新撥款資料: %w", err)
	}

	return nil
}

// CalculateRepaymentSchedule 計算還款表(試算,不寫入資料庫)
func (m *mysqlDBRepo) CalculateRepaymentSchedule(caseID int) (*dto.RepaymentScheduleResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	// 查詢案件的貸款參數
	var loanAmount, loanTerm int
	var interestRate float64
	var caseSerial sql.NullString
	var disbursementDate sql.NullString

	query := `
		SELECT 
			loan_amount, loan_term, interest_rate, 
			case_serial_number, disbursement_date
		FROM cases 
		WHERE id = ?
	`
	err := m.DB.QueryRowContext(ctx, query, caseID).Scan(
		&loanAmount, &loanTerm, &interestRate,
		&caseSerial, &disbursementDate,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("案件 %d 不存在", caseID)
		}
		return nil, fmt.Errorf("查詢案件: %w", err)
	}

	// 驗證參數
	if loanAmount <= 0 || loanTerm <= 0 {
		return nil, fmt.Errorf("貸款參數無效")
	}

	// 決定基準日期:如果有撥款日期就用撥款日期,否則用今天
	var baseDate time.Time
	if disbursementDate.Valid && disbursementDate.String != "" {
		baseDate, err = time.Parse("2006-01-02", disbursementDate.String)
		if err != nil {
			baseDate = time.Now()
		}
	} else {
		baseDate = time.Now()
	}

	// 生成還款表
	schedule := loan.BuildScheduleAnchored(loanAmount, loanTerm, interestRate, baseDate)

	// 轉換為DTO格式
	items := make([]dto.RepaymentScheduleItem, 0, len(schedule))
	totalPrincipal := 0
	totalInterest := 0
	totalAmount := 0

	for _, it := range schedule {
		items = append(items, dto.RepaymentScheduleItem{
			Installment:        it.Period,
			DueDate:            it.DueDate.Format("2006-01-02"),
			RemainingPrincipal: it.OutstandingPrincipal,
			AmountDue:          it.Amount,
			Principal:          it.Principal,
			Interest:           it.Interest,
			LateFee:            0,
		})
		totalPrincipal += it.Principal
		totalInterest += it.Interest
		totalAmount += it.Amount
	}

	serialNum := ""
	if caseSerial.Valid {
		serialNum = caseSerial.String
	}

	return &dto.RepaymentScheduleResponse{
		CaseSerialNumber: serialNum,
		TotalAmount:      totalAmount,
		TotalPrincipal:   totalPrincipal,
		TotalInterest:    totalInterest,
		Items:            items,
	}, nil
}

// QueryInvoicesByCase 查詢案件的發票列表
func (m *mysqlDBRepo) QueryInvoicesByCase(caseID int) (*dto.CaseInvoiceListResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	// 先取得case_serial_number
	var caseSerial string
	err := m.DB.QueryRowContext(ctx, "SELECT IFNULL(case_serial_number, '') FROM cases WHERE id = ?", caseID).Scan(&caseSerial)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("case not found")
		}
		return nil, err
	}

	// 查詢invoice列表 - 完全對齊 singda-backend
	query := `
		SELECT
			i.invoice_id,
			COALESCE(c.case_serial_number, '') AS case_serial_number,
			DATE_FORMAT(i.due_date, '%Y-%m') AS billing_month,
			i.invoice_status AS status,
			i.installment,
			i.principal,
			i.interest,
			i.amount_received,
			i.late_fee,
			cu.name AS customer_name,
			c.customer_id,
			d.dept_name AS department_name,
			i.amount_due,
			DATE_FORMAT(i.due_date, '%Y-%m-%d') AS due_date,
			COALESCE(s.staff_name, '') AS staff_name,
			c.staff_id,
			DATE_FORMAT(i.payment_date, '%Y-%m-%d') AS payment_date
		FROM invoice i
		LEFT JOIN cases c ON i.case_id = c.id
		LEFT JOIN customer cu ON c.customer_id = cu.id
		LEFT JOIN department d ON i.department_id = d.id
		LEFT JOIN staff s ON c.staff_id = s.id
		WHERE i.case_id = ?
		ORDER BY i.invoice_id ASC
	`

	rows, err := m.DB.QueryContext(ctx, query, caseID)
	if err != nil {
		return nil, fmt.Errorf("查詢invoice: %w", err)
	}
	defer rows.Close()

	items := []dto.InvoiceItemDetail{}
	for rows.Next() {
		var item dto.InvoiceItemDetail
		var dueDate, paymentDate sql.NullString
		var amountReceived, lateFee sql.NullInt64

		err = rows.Scan(
			&item.ID,
			&item.CaseSerialNumber,
			&item.BillingMonth,
			&item.Status,
			&item.Installment,
			&item.Principal,
			&item.Interest,
			&amountReceived,
			&lateFee,
			&item.CustomerName,
			&item.CustomerID,
			&item.DepartmentName,
			&item.AmountDue,
			&dueDate,
			&item.StaffName,
			&item.StaffID,
			&paymentDate,
		)
		if err != nil {
			return nil, fmt.Errorf("掃描invoice: %w", err)
		}

		// 處理日期
		if dueDate.Valid {
			item.DueDate = dueDate.String
		}
		if paymentDate.Valid {
			item.PaymentDate = &paymentDate.String
		}

		// 處理金額
		if amountReceived.Valid {
			v := int(amountReceived.Int64)
			item.AmountReceived = &v
		}
		if lateFee.Valid {
			v := int(lateFee.Int64)
			item.LateFee = &v
		}

		items = append(items, item)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return &dto.CaseInvoiceListResponse{
		CaseSerialNumber: caseSerial,
		Total:            len(items),
		Items:            items,
	}, nil
}

// DeleteCaseByID 根據案件ID刪除案件及其關聯的所有發票
// 使用事務確保資料一致性
func (m *mysqlDBRepo) DeleteCaseByID(caseID int) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 開始事務
	tx, err := m.DB.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// 1. 先刪除該案件的所有發票
	_, err = tx.ExecContext(ctx, "DELETE FROM invoice WHERE case_id = ?", caseID)
	if err != nil {
		return false, fmt.Errorf("delete invoices: %w", err)
	}

	// 2. 刪除案件
	res, err := tx.ExecContext(ctx, "DELETE FROM cases WHERE id = ?", caseID)
	if err != nil {
		return false, fmt.Errorf("delete case: %w", err)
	}

	// 檢查是否真的刪除了案件
	affected, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("get rows affected: %w", err)
	}
	if affected == 0 {
		// 沒有找到該案件
		return false, nil
	}

	// 3. 提交事務
	if err = tx.Commit(); err != nil {
		return false, fmt.Errorf("commit transaction: %w", err)
	}

	return true, nil
}

// nullableDate 輔助函式:將空字串轉換為nil,避免MySQL日期欄位錯誤
// 對齊 singda-backend 的做法
func nullableDate(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// CreateApplicationCase 建立申請案件（草稿案件）
// 1. 檢查並插入 application_excel_staging 表（如果存在）
// 2. 自動建立 customer 記錄
// 3. 自動建立 case 記錄
func (m *mysqlDBRepo) CreateApplicationCase(ctx context.Context, req *dto.ApplicationExcelRow) error {
	tx, err := m.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	// 檢查 application_excel_staging 表是否存在
	var stagingTableExists bool
	checkTableSQL := "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = 'application_excel_staging'"
	var tableCount int
	err = m.DB.QueryRowContext(ctx, checkTableSQL).Scan(&tableCount)
	if err == nil && tableCount > 0 {
		stagingTableExists = true
		log.Printf("[INFO] application_excel_staging 表存在，將寫入匯入日誌\n")
	} else {
		stagingTableExists = false
		log.Printf("[INFO] application_excel_staging 表不存在，跳過寫入匯入日誌\n")
	}

	var stagingID int64 = 0

	// Step 1: 插入 application_excel_staging（如果表存在）
	if stagingTableExists {
		insertStaging := `
		INSERT INTO application_excel_staging (
			application_date, customer_name, customer_id, national_id, birth_date,
			id_issue_date, id_issue_type, id_issue_city, marital_status,
			mobile_phone, other_note, home_city, home_phone, current_address,
			current_phone, company_name, company_phone, company_ext, company_address,
			job_title, monthly_salary, seniority_year, card_info, card_bank,
			card_expiry, contact1_name, contact1_relationship, contact1_phone,
			contact1_is_confidential, contact2_name, contact2_relationship, contact2_phone,
			contact2_is_confidential, contact3_name, contact3_relationship, contact3_phone,
			contact3_is_confidential, guarantor1_name, guarantor1_national_id, guarantor1_phone,
			guarantor1_relationship, guarantor1_id_issue_date, guarantor1_id_issue_type, guarantor1_birth_date,
			guarantor1_id_issue_city, guarantor1_current_address, guarantor1_current_phone, guarantor1_home_city,
			guarantor1_home_phone, guarantor1_company_name, guarantor1_job_title, guarantor1_seniority_year,
			guarantor1_company_address, guarantor1_company_phone, guarantor1_company_ext, guarantor1_monthly_salary,
			guarantor2_name, guarantor2_national_id, guarantor2_phone, guarantor2_relationship,
			guarantor2_id_issue_date, guarantor2_id_issue_type, guarantor2_birth_date, guarantor2_id_issue_city,
			guarantor2_current_address, guarantor2_current_phone, guarantor2_home_city, guarantor2_home_phone,
			guarantor2_company_name, guarantor2_job_title, guarantor2_seniority_year, guarantor2_company_address,
			guarantor2_company_phone, guarantor2_company_ext, guarantor2_monthly_salary,
			product_name, product_price, product_quantity, total_amount, total_installment, inst_amount_due, status
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

		result, err := tx.ExecContext(ctx, insertStaging,
			req.ApplicationDate, req.CustomerName, nil, req.NationalID, req.BirthDate,
			req.IDIssueDate, req.IDIssueType, req.IDIssueCity, req.MaritalStatus,
			req.MobilePhone, req.OtherNote, req.HomeCity, req.HomePhone, req.CurrentAddress,
			req.CurrentPhone, req.CompanyName, req.CompanyPhone, req.CompanyExt, req.CompanyAddress,
			req.JobTitle, req.MonthlySalary, req.SeniorityYear, req.CardInfo, req.CardBank,
			req.CardExpiry, req.Contact1Name, req.Contact1Relationship, req.Contact1Phone,
			req.Contact1IsConfidential, req.Contact2Name, req.Contact2Relationship, req.Contact2Phone,
			req.Contact2IsConfidential, req.Contact3Name, req.Contact3Relationship, req.Contact3Phone,
			req.Contact3IsConfidential, req.Guarantor1Name, req.Guarantor1NationalID, req.Guarantor1Phone,
			req.Guarantor1Relationship, req.Guarantor1IDIssueDate, req.Guarantor1IDIssueType, req.Guarantor1BirthDate,
			req.Guarantor1IDIssueCity, req.Guarantor1CurrentAddress, req.Guarantor1CurrentPhone, req.Guarantor1HomeCity,
			req.Guarantor1HomePhone, req.Guarantor1CompanyName, req.Guarantor1JobTitle, req.Guarantor1SeniorityYear,
			req.Guarantor1CompanyAddress, req.Guarantor1CompanyPhone, req.Guarantor1CompanyExt, req.Guarantor1MonthlySalary,
			req.Guarantor2Name, req.Guarantor2NationalID, req.Guarantor2Phone, req.Guarantor2Relationship,
			req.Guarantor2IDIssueDate, req.Guarantor2IDIssueType, req.Guarantor2BirthDate, req.Guarantor2IDIssueCity,
			req.Guarantor2CurrentAddress, req.Guarantor2CurrentPhone, req.Guarantor2HomeCity, req.Guarantor2HomePhone,
			req.Guarantor2CompanyName, req.Guarantor2JobTitle, req.Guarantor2SeniorityYear, req.Guarantor2CompanyAddress,
			req.Guarantor2CompanyPhone, req.Guarantor2CompanyExt, req.Guarantor2MonthlySalary,
			req.ProductName, req.ProductPrice, req.ProductQuantity, req.TotalAmount, req.TotalInstallment, req.InstAmountDue, 0)

		if err != nil {
			return fmt.Errorf("insert application_excel_staging: %w", err)
		}

		stagingID, err = result.LastInsertId()
		if err != nil {
			return fmt.Errorf("get staging last insert id: %w", err)
		}
	} // 結束 if stagingTableExists

	// Step 2: 自動建立 customer 記錄
	// 轉換 monthly_salary 為 monthly_income (float64)
	var monthlyIncome *float64
	if req.MonthlySalary != nil {
		salaryStr := strings.TrimSpace(*req.MonthlySalary)
		if salaryStr != "" && salaryStr != "無" {
			// 移除千分位逗號
			salaryStr = strings.ReplaceAll(salaryStr, ",", "")
			if val, parseErr := strconv.ParseFloat(salaryStr, 64); parseErr == nil {
				monthlyIncome = &val
			}
		}
	}

	insertCustomer := `
		INSERT INTO customer (
			name, national_id_number, id_type, birth_date, mobile_phone, home_phone, 
			home_address, household_address, company_name, job_title, monthly_income, 
			company_phone, company_address, time_added, time_modified
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())
	`

	customerResult, err := tx.ExecContext(ctx, insertCustomer,
		req.CustomerName,   // name
		req.NationalID,     // national_id_number
		req.IDIssueType,    // id_type（初補換發）
		req.BirthDate,      // birth_date
		req.MobilePhone,    // mobile_phone
		req.HomePhone,      // home_phone
		req.CurrentAddress, // home_address（現住地址）
		req.HomeCity,       // household_address（戶籍地址）
		req.CompanyName,    // company_name
		req.JobTitle,       // job_title
		monthlyIncome,      // monthly_income
		req.CompanyPhone,   // company_phone
		req.CompanyAddress, // company_address
	)

	if err != nil {
		return fmt.Errorf("insert customer: %w", err)
	}

	customerID, err := customerResult.LastInsertId()
	if err != nil {
		return fmt.Errorf("get customer last insert id: %w", err)
	}

	// Step 3: 更新 staging 表的 customer_id（如果表存在）
	if stagingTableExists && stagingID > 0 {
		updateSQL := "UPDATE application_excel_staging SET customer_id = ? WHERE id = ?"
		_, err = tx.ExecContext(ctx, updateSQL, customerID, stagingID)
		if err != nil {
			return fmt.Errorf("update staging customer_id: %w", err)
		}
	}

	// Step 4: 自動建立 cases 記錄 (草稿狀態)
	caseID, err := m.CreateCaseFromApplicationStaging(ctx, tx, stagingID, customerID, req)
	if err != nil {
		return fmt.Errorf("create case from staging: %w", err)
	}

	// Step 5: 回寫 case_id 到 staging 表（如果表存在）
	if stagingTableExists && stagingID > 0 {
		updateCaseSQL := "UPDATE application_excel_staging SET case_id = ? WHERE id = ?"
		_, err = tx.ExecContext(ctx, updateCaseSQL, caseID, stagingID)
		if err != nil {
			return fmt.Errorf("update staging case_id: %w", err)
		}
	}

	// 更新 req 中的 CustomerID，方便 handler 層返回
	customerIDInt := int(customerID)
	req.CustomerID = &customerIDInt

	// 記錄 log
	log.Printf("[INFO] Created case ID %d from application staging ID %d for customer ID %d", caseID, stagingID, customerID)

	// Commit transaction
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

// CreateCaseFromApplicationStaging 根據申請表資料建立 cases 記錄
// 用於 POST /application_case 和 Excel 匯入後自動建立案件
func (m *mysqlDBRepo) CreateCaseFromApplicationStaging(
	ctx context.Context,
	tx *sql.Tx,
	stagingID int64,
	customerID int64,
	applicationData *dto.ApplicationExcelRow,
) (caseID int64, err error) {

	// 建立 cases 記錄 (草稿狀態) - 包含完整的 79 個欄位

	// 注意: department_id, sales_id, project_id 是 NOT NULL 欄位,使用預設值 1
	insertCase := `
		INSERT INTO cases (
			case_serial_number, case_status, customer_id, department_id, sales_id, project_id,
			application_date, customer_name, national_id, birth_date,
			id_issue_date, id_issue_type, id_issue_city, marital_status,
			mobile_phone, other_note,
			home_city, home_phone, current_address, current_phone,
			company_name, company_phone, company_ext, company_address,
			job_title, monthly_salary, seniority_year,
			card_info, card_bank, card_expiry,
			contact1_name, contact1_phone, contact1_relationship, contact1_is_confidential,
			contact2_name, contact2_phone, contact2_relationship, contact2_is_confidential,
			contact3_name, contact3_phone, contact3_relationship, contact3_is_confidential,
			guarantor1_name, guarantor1_national_id, guarantor1_phone, guarantor1_relationship,
			guarantor1_id_issue_date, guarantor1_id_issue_type, guarantor1_birth_date, guarantor1_id_issue_city,
			guarantor1_current_address, guarantor1_current_phone, guarantor1_home_address, guarantor1_home_phone,
			guarantor1_company_name, guarantor1_job_title, guarantor1_seniority_year, guarantor1_company_address,
			guarantor1_company_phone, guarantor1_company_ext, guarantor1_monthly_salary,
			guarantor2_name, guarantor2_national_id, guarantor2_phone, guarantor2_relationship,
			guarantor2_id_issue_date, guarantor2_id_issue_type, guarantor2_birth_date, guarantor2_id_issue_city,
			guarantor2_current_address, guarantor2_current_phone, guarantor2_home_address, guarantor2_home_phone,
			guarantor2_company_name, guarantor2_job_title, guarantor2_seniority_year, guarantor2_company_address,
			guarantor2_company_phone, guarantor2_company_ext, guarantor2_monthly_salary,
			product_price, product_quantity, inst_amount_due,
			loan_amount, loan_term, accounts_receivable
		) VALUES (
			NULL, 0, ?, 1, 1, 1,
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?,
			?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?,
			?, ?, ?,
			?, ?, ?
		)
	`

	// loan_amount 從 ProductPrice (D35 商品總價) 取得
	var loanAmount *int
	if applicationData.ProductPrice != nil {
		loanAmount = applicationData.ProductPrice
	}

	// loan_term 從 TotalInstallment (H35 期數) 取得
	var loanTerm *int
	if applicationData.TotalInstallment != nil {
		loanTerm = applicationData.TotalInstallment
	}

	// accounts_receivable 從 TotalAmount (F35 分期總金額) 取得
	var accountsReceivable *int
	if applicationData.TotalAmount != nil {
		accountsReceivable = applicationData.TotalAmount
	}

	result, err := tx.ExecContext(ctx, insertCase,
		customerID, // customer_id
		// 申請人基本資料 (24個欄位)
		applicationData.ApplicationDate, // application_date
		applicationData.CustomerName,    // customer_name
		applicationData.NationalID,      // national_id
		applicationData.BirthDate,       // birth_date
		applicationData.IDIssueDate,     // id_issue_date
		applicationData.IDIssueType,     // id_issue_type
		applicationData.IDIssueCity,     // id_issue_city
		applicationData.MaritalStatus,   // marital_status
		applicationData.MobilePhone,     // mobile_phone
		applicationData.OtherNote,       // other_note
		applicationData.HomeCity,        // home_city
		applicationData.HomePhone,       // home_phone
		applicationData.CurrentAddress,  // current_address
		applicationData.CurrentPhone,    // current_phone
		applicationData.CompanyName,     // company_name
		applicationData.CompanyPhone,    // company_phone
		applicationData.CompanyExt,      // company_ext
		applicationData.CompanyAddress,  // company_address
		applicationData.JobTitle,        // job_title
		applicationData.MonthlySalary,   // monthly_salary
		applicationData.SeniorityYear,   // seniority_year
		applicationData.CardInfo,        // card_info
		applicationData.CardBank,        // card_bank
		applicationData.CardExpiry,      // card_expiry
		// 聯絡人資料 (12個欄位)
		applicationData.Contact1Name,           // contact1_name
		applicationData.Contact1Phone,          // contact1_phone
		applicationData.Contact1Relationship,   // contact1_relationship
		applicationData.Contact1IsConfidential, // contact1_is_confidential
		applicationData.Contact2Name,           // contact2_name
		applicationData.Contact2Phone,          // contact2_phone
		applicationData.Contact2Relationship,   // contact2_relationship
		applicationData.Contact2IsConfidential, // contact2_is_confidential
		applicationData.Contact3Name,           // contact3_name
		applicationData.Contact3Phone,          // contact3_phone
		applicationData.Contact3Relationship,   // contact3_relationship
		applicationData.Contact3IsConfidential, // contact3_is_confidential
		// 保證人1資料 (17個欄位)
		applicationData.Guarantor1Name,           // guarantor1_name
		applicationData.Guarantor1NationalID,     // guarantor1_national_id
		applicationData.Guarantor1Phone,          // guarantor1_phone
		applicationData.Guarantor1Relationship,   // guarantor1_relationship
		applicationData.Guarantor1IDIssueDate,    // guarantor1_id_issue_date
		applicationData.Guarantor1IDIssueType,    // guarantor1_id_issue_type
		applicationData.Guarantor1BirthDate,      // guarantor1_birth_date
		applicationData.Guarantor1IDIssueCity,    // guarantor1_id_issue_city
		applicationData.Guarantor1CurrentAddress, // guarantor1_current_address
		applicationData.Guarantor1CurrentPhone,   // guarantor1_current_phone
		applicationData.Guarantor1HomeCity,       // guarantor1_home_address (對應 HomeCity)
		applicationData.Guarantor1HomePhone,      // guarantor1_home_phone
		applicationData.Guarantor1CompanyName,    // guarantor1_company_name
		applicationData.Guarantor1JobTitle,       // guarantor1_job_title
		applicationData.Guarantor1SeniorityYear,  // guarantor1_seniority_year
		applicationData.Guarantor1CompanyAddress, // guarantor1_company_address
		applicationData.Guarantor1CompanyPhone,   // guarantor1_company_phone
		applicationData.Guarantor1CompanyExt,     // guarantor1_company_ext
		applicationData.Guarantor1MonthlySalary,  // guarantor1_monthly_salary
		// 保證人2資料 (17個欄位)
		applicationData.Guarantor2Name,           // guarantor2_name
		applicationData.Guarantor2NationalID,     // guarantor2_national_id
		applicationData.Guarantor2Phone,          // guarantor2_phone
		applicationData.Guarantor2Relationship,   // guarantor2_relationship
		applicationData.Guarantor2IDIssueDate,    // guarantor2_id_issue_date
		applicationData.Guarantor2IDIssueType,    // guarantor2_id_issue_type
		applicationData.Guarantor2BirthDate,      // guarantor2_birth_date
		applicationData.Guarantor2IDIssueCity,    // guarantor2_id_issue_city
		applicationData.Guarantor2CurrentAddress, // guarantor2_current_address
		applicationData.Guarantor2CurrentPhone,   // guarantor2_current_phone
		applicationData.Guarantor2HomeCity,       // guarantor2_home_address (對應 HomeCity)
		applicationData.Guarantor2HomePhone,      // guarantor2_home_phone
		applicationData.Guarantor2CompanyName,    // guarantor2_company_name
		applicationData.Guarantor2JobTitle,       // guarantor2_job_title
		applicationData.Guarantor2SeniorityYear,  // guarantor2_seniority_year
		applicationData.Guarantor2CompanyAddress, // guarantor2_company_address
		applicationData.Guarantor2CompanyPhone,   // guarantor2_company_phone
		applicationData.Guarantor2CompanyExt,     // guarantor2_company_ext
		applicationData.Guarantor2MonthlySalary,  // guarantor2_monthly_salary
		// 商品和申貸資料 (6個欄位)
		nil,                             // product_price (不再使用，保留欄位相容性)
		applicationData.ProductQuantity, // product_quantity (E35 數量)
		applicationData.InstAmountDue,   // inst_amount_due (I35 每期應繳金額)
		loanAmount,                      // loan_amount (D35 商品總價/申貸金額)
		loanTerm,                        // loan_term (H35 期數)
		accountsReceivable,              // accounts_receivable (F35 分期總金額)
	)

	if err != nil {
		return 0, fmt.Errorf("create case from application staging: %w", err)
	}

	caseID, err = result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("get case last insert id: %w", err)
	}

	return caseID, nil
}
