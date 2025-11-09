package dbrepo

import (
	"context"
	"database/sql"
	"fmt"
	"lightpay-backend/internal/application/dto"
	"time"
)

// QueryContractByID 根據ID查詢合約詳情 - 完全仿照 singda-backend
func (m *mysqlDBRepo) QueryContractByID(contractID int) (*dto.ContractDetailResponse, bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	// 1) 先撈 contract 主表
	const q1 = `
	SELECT
		is_signed,
		signatory_name,
		signatory_national_id_number,
		signatory_mobile_phone,
		signatory_id_type,
		signatory_registration_address,
		signatory_current_address,
		signatory_reg_addr_phone,
		signatory_current_addr_phone,
		signatory_company_name,
		signatory_job_title,
		signatory_annual_income,
		signatory_monthly_income,
		signatory_company_address,
		signatory_company_phone,
		deed_product_name,
		deed_total_installment,
		deed_inst_amount_due
	FROM contract
	WHERE id = ?;
    `
	row := m.DB.QueryRowContext(ctx, q1, contractID)

	// 暫存 Nullable 欄位
	var (
		idType, regAddr, curAddr               sql.NullString
		regPhone, curPhone, compName, jobTitle sql.NullString
		annIncome, monIncome                   sql.NullInt64
		compAddr, compPhone                    sql.NullString
		prodName                               sql.NullString
		totalInst, instDue                     sql.NullInt64
	)

	var c dto.ContractDetailResponse
	var sigName, sigIDNum, sigMobile string

	// Signatory 與 Deed 結構先行掃入
	if err := row.Scan(
		&c.IsSigned,
		&sigName,
		&sigIDNum,
		&sigMobile,
		&idType,
		&regAddr,
		&curAddr,
		&regPhone,
		&curPhone,
		&compName,
		&jobTitle,
		&annIncome,
		&monIncome,
		&compAddr,
		&compPhone,
		&prodName,
		&totalInst,
		&instDue,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, false, nil
		}
		return nil, false, err
	}

	// 2) 組裝 Signatory - 完全仿照 singda 格式
	c.Signatory = dto.SignatoryResponse{
		CustomerID:          0,
		Name:                sigName,
		NationalIDNumber:    sigIDNum,
		IDType:              stringOrEmpty(idType),
		MobilePhone:         sigMobile,
		RegistrationAddress: stringOrEmpty(regAddr),
		CurrentAddress:      stringOrEmpty(curAddr),
		RegAddrPhone:        stringOrEmpty(regPhone),
		CurrentAddrPhone:    stringOrEmpty(curPhone),
		CompanyName:         stringOrEmpty(compName),
		JobTitle:            stringOrEmpty(jobTitle),
		AnnualIncome:        intOrZero(annIncome),
		MonthlyIncome:       intOrZero(monIncome),
		CompanyAddress:      stringOrEmpty(compAddr),
		CompanyPhone:        stringOrEmpty(compPhone),
	}

	// 3) 組裝 Deed - 只包含 singda 格式中的三個字段
	c.Deed = dto.DeedResponse{
		ProductName:      stringOrEmpty(prodName),
		TotalInstallment: intOrZero(totalInst),
		InstAmountDue:    intOrZero(instDue),
	}

	// 4) 組裝 SignatureImages - 空 map
	c.SignatureImages = make(map[string]interface{})

	// 5) Contacts 設為 null
	c.Contacts = nil

	// 6) CaseID 設為 0
	c.CaseID = 0

	return &c, true, nil
}

// CreateContract 建立新合約
func (m *mysqlDBRepo) CreateContract(req *dto.CreateContractRequest) (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tx, err := m.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	// 主表 INSERT（不含 contact_* 欄位，與 singda-backend 一致）
	const q1 = `
    INSERT INTO contract (
      signatory_name,
      signatory_national_id_number,
      signatory_mobile_phone,
      signatory_id_type,
      signatory_birth_date,
      signatory_registration_address,
      signatory_current_address,
      signatory_reg_addr_phone,
      signatory_current_addr_phone,
      signatory_company_name,
      signatory_job_title,
      signatory_annual_income,
      signatory_monthly_income,
      signatory_company_address,
      signatory_company_phone,
      deed_product_name,
      deed_store_name,
      deed_store_fax,
      deed_total_installment,
      deed_inst_amount_due,
      deed_store_phone_num
    ) VALUES (
      ?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?
    );
    `
	res, err := tx.ExecContext(ctx, q1,
		req.Signatory.Name,
		req.Signatory.NationalIDNumber,
		req.Signatory.MobilePhone,
		req.Signatory.IDType,
		req.Signatory.BirthDate,
		req.Signatory.RegistrationAddress,
		req.Signatory.CurrentAddress,
		req.Signatory.RegAddrPhone,
		req.Signatory.CurrentAddrPhone,
		req.Signatory.CompanyName,
		req.Signatory.JobTitle,
		req.Signatory.AnnualIncome,
		req.Signatory.MonthlyIncome,
		req.Signatory.CompanyAddress,
		req.Signatory.CompanyPhone,
		req.Deed.ProductName,
		req.Deed.StoreName,
		req.Deed.StoreFax,
		req.Deed.TotalInstallment,
		req.Deed.InstAmountDue,
		req.Deed.StorePhoneNum,
	)
	if err != nil {
		return 0, fmt.Errorf("insert contract: %w", err)
	}

	contractID64, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("get last insert id: %w", err)
	}
	contractID := int(contractID64)

	// 再插入多筆聯絡人到 contact 表
	const q2 = `
    INSERT INTO contact (
      contract_id,
      contact_name,
      contact_relationship,
      contact_current_addr_phone,
      contact_mobile_phone
    ) VALUES (?,?,?,?,?)
    `
	for _, ct := range req.Contacts {
		if _, err := tx.ExecContext(ctx, q2,
			contractID,
			ct.ContactName,
			ct.Relationship,
			ct.CurrentAddrPhone,
			ct.MobilePhone,
		); err != nil {
			return 0, fmt.Errorf("insert contact: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("tx commit: %w", err)
	}
	return contractID, nil
}

// SignContract 簽署合約
func (m *mysqlDBRepo) SignContract(contractID int, req *dto.SignContractRequest) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	const stmt = `
    UPDATE contract SET
      applicant_img          = ?,
      co_guarantor_img       = ?,
      contract_confirmer_img = ?,
      invoice_issuer_img     = ?,
      invoice_guarantor_img  = ?,
      applicant2_img         = ?,
      co_guarantor2_img      = ?,
      is_signed              = 1,
      time_modified          = CURRENT_TIMESTAMP
    WHERE id = ?
    `

	_, err := m.DB.ExecContext(ctx, stmt,
		req.ApplicantImg,
		req.CoGuarantorImg,
		req.ContractConfirmerImg,
		req.InvoiceIssuerImg,
		req.InvoiceGuarantorImg,
		req.Applicant2Img,
		req.CoGuarantor2Img,
		contractID,
	)
	if err != nil {
		return fmt.Errorf("SignContract Exec: %w", err)
	}
	return nil
}

// SignCaseByContractID 根據 contractID 更新對應案件的狀態為已簽約(5)，並生成正式案件編號
// 此方法供 Signit 回調使用
// 流程：核准時先給臨時編號(-YYMMXXX)，簽署時改為正式編號(部門代碼YYMMXXX)
func (m *mysqlDBRepo) SignCaseByContractID(contractID int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tx, err := m.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	// 1. 先查詢該 contract_id 對應的案件資訊（包括部門代碼和臨時編號）
	var caseID int
	var deptCode string
	var tempSerial string
	queryCase := `
		SELECT c.id, d.code, c.case_serial_number
		FROM cases c
		JOIN department d ON c.department_id = d.id
		WHERE c.contract_id = ?
		  AND c.case_status <> 5
		FOR UPDATE
	`
	err = tx.QueryRowContext(ctx, queryCase, contractID).Scan(&caseID, &deptCode, &tempSerial)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("無符合條件的案件可簽約 (contract_id: %d)", contractID)
		}
		return fmt.Errorf("查詢案件資訊失敗: %w", err)
	}

	// 2. 從臨時編號中提取 YYMMXXX 部分（臨時編號格式：-YYMMXXX）
	// 例如：-2510001 → 取 2510001
	yymmxxx := tempSerial
	if len(tempSerial) > 0 && tempSerial[0] == '-' {
		yymmxxx = tempSerial[1:] // 去掉開頭的 -
	}

	// 3. 生成正式編號：部門代碼 + YYMMXXX
	// 例如：01 + 2510001 = 012510001
	formalSerial := deptCode + yymmxxx

	// 4. 更新案件：狀態改為已簽約(5)，並使用正式編號
	updateQuery := `
		UPDATE cases
		SET case_status = 5,
		    case_serial_number = ?,
		    time_modified = CURRENT_TIMESTAMP
		WHERE id = ?
	`
	res, err := tx.ExecContext(ctx, updateQuery, formalSerial, caseID)
	if err != nil {
		return fmt.Errorf("更新案件簽約狀態失敗: %w", err)
	}

	// 5. 提交事務
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	// 檢查是否有案件被更新
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("無符合條件的案件可簽約 (contract_id: %d)", contractID)
	}

	return nil
}

// 輔助函數
func stringOrEmpty(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}

func intOrZero(ni sql.NullInt64) int {
	if ni.Valid {
		return int(ni.Int64)
	}
	return 0
}
