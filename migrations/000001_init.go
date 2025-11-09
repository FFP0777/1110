package migrations

import (
	"gorm.io/gorm"
)

func init() {
	RegisterMigration(Migration{
		Version: "000001",
		Name:    "init_singda_tables",
		Up:      up000001,
		Down:    down000001,
	})
}

func up000001(db *gorm.DB) error {
	// 1. Create roles table
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS roles (
			id INT NOT NULL AUTO_INCREMENT,
			name VARCHAR(100) NOT NULL,
			description TEXT,
			time_added TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
			time_modified TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			abac_policies JSON DEFAULT NULL COMMENT 'ABAC權限策略配置',
			PRIMARY KEY (id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci
	`).Error; err != nil {
		return err
	}

	// 2. Create department table
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS department (
			id INT NOT NULL AUTO_INCREMENT COMMENT '單位編號',
			code VARCHAR(20) NOT NULL COMMENT '單位碼',
			dept_name VARCHAR(100) NOT NULL COMMENT '單位名稱',
			store_name VARCHAR(100) NOT NULL COMMENT '商家名稱',
			store_phone VARCHAR(20) NOT NULL COMMENT '商家電話',
			store_fax VARCHAR(20) NOT NULL COMMENT '商家傳真',
			tax_id VARCHAR(20) NOT NULL COMMENT '統一編號',
			self_disbursement TINYINT(1) NOT NULL DEFAULT '0' COMMENT '是否為自行放款單位',
			time_added DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '建立時間',
			time_modified DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '異動時間',
			PRIMARY KEY (id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci
	`).Error; err != nil {
		return err
	}

	// 3. Create staff table
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS staff (
			id INT NOT NULL AUTO_INCREMENT COMMENT '工作人員編號',
			staff_no VARCHAR(50) DEFAULT NULL,
			staff_name VARCHAR(50) NOT NULL COMMENT '工作人員姓名',
			department_id INT DEFAULT NULL COMMENT '部門ID',
			email VARCHAR(255) DEFAULT NULL COMMENT '信箱',
			phone VARCHAR(20) NOT NULL COMMENT '手機',
			avatar_url VARCHAR(255) DEFAULT NULL COMMENT '工作人員大頭照',
			password_hash VARBINARY(255) DEFAULT NULL COMMENT 'hash',
			time_added DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '建立時間',
			time_modified DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '異動時間',
			PRIMARY KEY (id),
			KEY idx_department_id (department_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci
	`).Error; err != nil {
		return err
	}

	// 4. Create project table
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS project (
			id INT NOT NULL AUTO_INCREMENT COMMENT '專案編號',
			project_name VARCHAR(50) NOT NULL COMMENT '專案名稱',
			time_added DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '建立時間',
			time_modified DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '異動時間',
			PRIMARY KEY (id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci
	`).Error; err != nil {
		return err
	}

	// 5. Create customer table
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS customer (
			id INT NOT NULL AUTO_INCREMENT COMMENT '客戶編號',
			name VARCHAR(10) NOT NULL COMMENT '姓名',
			national_id_number VARCHAR(50) DEFAULT NULL COMMENT '身分證字號',
			email VARCHAR(255) DEFAULT NULL COMMENT '信箱',
			avatar_url VARCHAR(255) DEFAULT NULL COMMENT '客戶大頭照',
			id_type VARCHAR(20) DEFAULT NULL COMMENT '身分證初／補／換發',
			birth_date DATE DEFAULT NULL COMMENT '出生日期',
			mobile_phone VARCHAR(20) DEFAULT NULL COMMENT '行動電話',
			home_phone VARCHAR(20) DEFAULT NULL COMMENT '現住電話',
			household_phone VARCHAR(20) DEFAULT NULL COMMENT '戶籍電話',
			home_address VARCHAR(255) DEFAULT NULL COMMENT '現住地址',
			household_address VARCHAR(255) DEFAULT NULL COMMENT '戶籍地址',
			company_name VARCHAR(100) DEFAULT NULL COMMENT '公司名稱',
			job_title VARCHAR(50) DEFAULT NULL COMMENT '職稱',
			annual_income DECIMAL(12,2) DEFAULT NULL COMMENT '年資 (年薪)',
			monthly_income DECIMAL(12,2) DEFAULT NULL COMMENT '月薪',
			company_phone VARCHAR(20) DEFAULT NULL COMMENT '公司電話',
			company_address VARCHAR(255) DEFAULT NULL COMMENT '公司地址',
			password_hash VARBINARY(255) DEFAULT NULL COMMENT 'hash',
			time_added DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '建立時間',
			time_modified DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '異動時間',
			PRIMARY KEY (id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci
	`).Error; err != nil {
		return err
	}

	// 6. Create cases table
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS cases (
			id INT NOT NULL AUTO_INCREMENT COMMENT '案件編號',
			case_serial_number VARCHAR(50) DEFAULT NULL COMMENT '人工案件編號',
			customer_id INT NOT NULL COMMENT '客戶ID',
			department_id INT NOT NULL COMMENT '所屬部門',
			sales_id INT NOT NULL COMMENT '所屬業務',
			staff_id INT DEFAULT NULL COMMENT '行政負責人',
			project_id INT NOT NULL COMMENT '專案別',
			loan_amount INT DEFAULT NULL COMMENT '申貸金額',
			loan_term INT DEFAULT NULL COMMENT '申貸期數 (期)',
			accounts_receivable INT DEFAULT NULL COMMENT '應收總額',
			interest_rate DECIMAL(5,2) DEFAULT NULL COMMENT '利率 (%)',
			guarantor1_name VARCHAR(100) DEFAULT NULL COMMENT '保人1姓名',
			guarantor1_phone VARCHAR(20) DEFAULT NULL COMMENT '保人1電話',
			guarantor2_name VARCHAR(100) DEFAULT NULL COMMENT '保人2姓名',
			guarantor2_phone VARCHAR(20) DEFAULT NULL COMMENT '保人2電話',
			contact1_name VARCHAR(100) DEFAULT NULL COMMENT '聯絡人1姓名',
			contact1_phone VARCHAR(20) DEFAULT NULL COMMENT '聯絡人1電話',
			contact2_name VARCHAR(100) DEFAULT NULL COMMENT '聯絡人2姓名',
			contact2_phone VARCHAR(20) DEFAULT NULL COMMENT '聯絡人2電話',
			contact3_name VARCHAR(100) DEFAULT NULL COMMENT '聯絡人3姓名',
			contact3_phone VARCHAR(20) DEFAULT NULL COMMENT '聯絡人3電話',
			time_added DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '建立時間',
			time_modified DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '異動時間',
			PRIMARY KEY (id),
			KEY idx_customer_id (customer_id),
			KEY idx_department_id (department_id),
			KEY idx_project_id (project_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci
	`).Error; err != nil {
		return err
	}

	// 7. Create invoice table
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS invoice (
			invoice_id INT NOT NULL AUTO_INCREMENT COMMENT '帳單編號',
			case_id INT NOT NULL COMMENT '案件ID',
			invoice_status TINYINT(1) NOT NULL DEFAULT '0' COMMENT '發票狀態',
			department_id INT NOT NULL COMMENT '所屬單位',
			installment INT NOT NULL COMMENT '期數',
			due_date DATE NOT NULL COMMENT '繳費期限',
			principal INT NOT NULL COMMENT '本期應繳本金',
			interest INT NOT NULL COMMENT '本期應繳利息',
			amount_due INT NOT NULL COMMENT '本期應繳',
			amount_received INT DEFAULT '0' COMMENT '實收金額',
			interest_received INT DEFAULT '0' COMMENT '實收利息',
			principal_received INT DEFAULT '0' COMMENT '實收本金',
			payment_date DATE DEFAULT NULL COMMENT '完成繳費日期',
			overdue INT DEFAULT '0' COMMENT '欠繳金額',
			overpaid INT DEFAULT '0' COMMENT '溢繳金額',
			late_fee INT DEFAULT '0' COMMENT '滯納金',
			outstanding_principal INT DEFAULT '0' COMMENT '剩餘本金',
			time_added DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '建立時間',
			time_modified DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '異動時間',
			PRIMARY KEY (invoice_id),
			KEY idx_case_id (case_id),
			KEY idx_department_id (department_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci
	`).Error; err != nil {
		return err
	}

	// 8. Create contact table
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS contact (
			id INT NOT NULL AUTO_INCREMENT COMMENT '聯絡人編號',
			contract_id INT DEFAULT NULL COMMENT '合約編號',
			contact_name VARCHAR(100) NOT NULL COMMENT '聯絡人 名稱',
			contact_relationship VARCHAR(50) DEFAULT NULL COMMENT '聯絡人 關係',
			contact_current_addr_phone VARCHAR(20) DEFAULT NULL COMMENT '聯絡人 現居電話',
			contact_mobile_phone VARCHAR(20) DEFAULT NULL COMMENT '聯絡人 行動電話',
			time_added DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '建立時間',
			time_modified DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '異動時間',
			PRIMARY KEY (id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='聯絡人資料表'
	`).Error; err != nil {
		return err
	}

	// 9. Create contract table
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS contract (
			id INT NOT NULL AUTO_INCREMENT COMMENT '合約編號',
			is_signed TINYINT(1) NOT NULL DEFAULT '0' COMMENT '是否已簽署（0: 未簽, 1: 已簽）',
			signatory_name VARCHAR(100) NOT NULL COMMENT '簽署人 姓名',
			signatory_national_id_number VARCHAR(50) NOT NULL COMMENT '簽署人 身分證字號',
			signatory_mobile_phone VARCHAR(20) NOT NULL COMMENT '簽署人 行動電話',
			signatory_id_type VARCHAR(50) DEFAULT NULL COMMENT '簽署人 身分證類型',
			signatory_birth_date DATE DEFAULT NULL COMMENT '簽署人 出生日期',
			signatory_registration_address VARCHAR(255) DEFAULT NULL COMMENT '簽署人 註冊地址',
			signatory_current_address VARCHAR(255) DEFAULT NULL COMMENT '簽署人 現居地址',
			signatory_reg_addr_phone VARCHAR(20) DEFAULT NULL COMMENT '簽署人 戶籍電話',
			signatory_current_addr_phone VARCHAR(20) DEFAULT NULL COMMENT '簽署人 現居電話',
			signatory_company_name VARCHAR(100) DEFAULT NULL COMMENT '簽署人 公司名稱',
			signatory_job_title VARCHAR(50) DEFAULT NULL COMMENT '簽署人 職稱',
			signatory_annual_income INT DEFAULT NULL COMMENT '簽署人 年薪',
			signatory_monthly_income INT DEFAULT NULL COMMENT '簽署人 月薪',
			signatory_company_address VARCHAR(255) DEFAULT NULL COMMENT '簽署人 公司地址',
			signatory_company_phone VARCHAR(20) DEFAULT NULL COMMENT '簽署人 公司電話',
			deed_product_name VARCHAR(100) DEFAULT NULL COMMENT '商品名稱',
			deed_store_name VARCHAR(100) DEFAULT NULL COMMENT '店家名稱',
			deed_store_fax VARCHAR(20) DEFAULT NULL COMMENT '店家傳真',
			deed_total_installment INT DEFAULT NULL COMMENT '總期數',
			deed_inst_amount_due INT DEFAULT NULL COMMENT '每期應繳金額',
			deed_store_phone_num VARCHAR(20) DEFAULT NULL COMMENT '店家電話',
			applicant_img VARCHAR(255) DEFAULT NULL COMMENT '申請人',
			co_guarantor_img VARCHAR(255) DEFAULT NULL COMMENT '連帶保證人',
			contract_confirmer_img VARCHAR(255) DEFAULT NULL COMMENT '對保人',
			invoice_issuer_img VARCHAR(255) DEFAULT NULL COMMENT '發票人',
			invoice_guarantor_img VARCHAR(255) DEFAULT NULL COMMENT '發票連帶保證人',
			applicant2_img VARCHAR(255) DEFAULT NULL COMMENT '申請人2',
			co_guarantor2_img VARCHAR(255) DEFAULT NULL COMMENT '連帶保證人2',
			time_added DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '建立時間',
			time_modified DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '異動時間',
			PRIMARY KEY (id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='合約資料表'
	`).Error; err != nil {
		return err
	}

	// 10. Create project_staff_roles table
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS project_staff_roles (
			id INT NOT NULL AUTO_INCREMENT,
			staff_id INT NOT NULL,
			role_id INT NOT NULL,
			time_added TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
			time_modified TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			PRIMARY KEY (id),
			KEY idx_staff_id (staff_id),
			KEY idx_role_id (role_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci
	`).Error; err != nil {
		return err
	}

	// Insert initial data for roles (使用實際的 abac_policies)
	if err := db.Exec(`
		INSERT IGNORE INTO roles (id, name, description, abac_policies) VALUES
		(1, 'Owner', '超級管理員', '{"abac": {"target": "*", "actions": ["read", "update"]}, "case": {"target": "*", "actions": ["read", "create", "update", "approve", "disbursement"]}, "staff": {"target": "*", "actions": ["read", "create", "update", "delete"]}, "invoice": {"target": "*", "actions": ["read", "update"]}, "project": {"target": "*", "actions": ["read", "create", "delete"]}, "customer": {"target": "*", "actions": ["read"]}, "department": {"target": "*", "actions": ["read", "create", "update", "delete"]}, "cases_import": {"target": "*", "actions": ["create"]}, "accounting_cases": {"target": "*", "actions": ["read"]}, "accounting_invoices": {"target": "*", "actions": ["read"]}, "accounting_departments": {"target": "*", "actions": ["read"]}, "accounting_departments_NPL": {"target": "*", "actions": ["read"]}, "accounting_departments_joint": {"target": "*", "actions": ["read"]}}'),
		(2, 'Admin', '管理員', '{"abac": {"target": "*", "actions": ["read"]}, "case": {"target": "*", "actions": ["read", "create", "update", "approve", "disbursement"]}, "staff": {"target": "*", "actions": ["read", "create"]}, "invoice": {"target": "*", "actions": ["read"]}, "project": {"target": "*", "actions": ["read"]}, "customer": {"target": "*", "actions": ["read"]}, "department": {"target": "*", "actions": ["read", "create"]}, "cases_import": {"target": "*", "actions": ["create"]}, "accounting_cases": {"target": "*", "actions": ["read"]}, "accounting_invoices": {"target": "*", "actions": ["read"]}, "accounting_departments": {"target": "*", "actions": ["read"]}, "accounting_departments_NPL": {"target": "*", "actions": ["read"]}, "accounting_departments_joint": {"target": "*", "actions": ["read"]}}'),
		(3, 'Manager', '直營主管', '{"case": {"target": "*", "actions": ["read", "create", "update"]}, "customer": {"target": "*", "actions": ["read"]}, "accounting_invoices": {"target": "*", "actions": ["read"]}}'),
		(4, 'Staff', '經銷商', '{"case": {"target": "*", "actions": ["read", "create", "update"]}, "customer": {"target": "*", "actions": ["read"]}}'),
		(5, 'Customer', '業務(不能登入系統)', '{"case": {"target": "*", "actions": ["read", "create", "update"]}, "invoice": {"target": "*", "actions": ["read"]}, "customer": {"target": "*", "actions": ["read"]}, "accounting_cases": {"target": "*", "actions": ["read"]}, "accounting_invoices": {"target": "*", "actions": ["read"]}, "accounting_departments": {"target": "*", "actions": ["read"]}, "accounting_departments_NPL": {"target": "*", "actions": ["read"]}, "accounting_departments_joint": {"target": "*", "actions": ["read"]}}'),
		(6, 'Visitor', '訪客', '{}')
	`).Error; err != nil {
		return err
	}

	// Insert initial data for project (使用實際資料)
	if err := db.Exec(`
		INSERT IGNORE INTO project (id, project_name) VALUES
		(1, '汽/機 二胎'),
		(3, '1+1'),
		(4, '勞保38'),
		(6, '週轉金'),
		(7, '回娘家'),
		(8, '純機貸')
	`).Error; err != nil {
		return err
	}

	// Insert initial data for department
	if err := db.Exec(`
		INSERT IGNORE INTO department (id, code, dept_name, store_name, store_phone, store_fax, tax_id, self_disbursement) VALUES
		(5, '00', 'B-菁英組', '興達', '0422599393', '0422599393', '12345678', 0)
	`).Error; err != nil {
		return err
	}

	return nil
}

func down000001(db *gorm.DB) error {
	// Drop tables in reverse order of creation (to respect FK constraints)
	tables := []string{
		"project_staff_roles",
		"contract",
		"contact",
		"invoice",
		"cases",
		"customer",
		"project",
		"staff",
		"department",
		"roles",
	}

	for _, table := range tables {
		if err := db.Exec("DROP TABLE IF EXISTS " + table).Error; err != nil {
			return err
		}
	}

	return nil
}
