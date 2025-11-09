package migrations

import (
	"gorm.io/gorm"
)

func init() {
	RegisterMigration(Migration{
		Version: "000002",
		Name:    "add_contract_table",
		Up:      up000002,
		Down:    down000002,
	})
}

func up000002(db *gorm.DB) error {
	// Create contract table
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

	return nil
}

func down000002(db *gorm.DB) error {
	// Drop contract table
	if err := db.Exec("DROP TABLE IF EXISTS contract").Error; err != nil {
		return err
	}

	return nil
}
