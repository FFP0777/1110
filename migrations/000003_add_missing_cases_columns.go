package migrations

import (
	"gorm.io/gorm"
)

func init() {
	RegisterMigration(Migration{
		Version: "000003",
		Name:    "add_missing_cases_columns",
		Up:      up000003,
		Down:    down000003,
	})
}

func up000003(db *gorm.DB) error {
	// Add missing columns to cases table
	if err := db.Exec(`
		ALTER TABLE cases
		ADD COLUMN disbursement_date DATE DEFAULT NULL COMMENT '撥款日期' AFTER case_serial_number,
		ADD COLUMN approve_date DATE DEFAULT NULL COMMENT '進件日期/核准日期' AFTER disbursement_date,
		ADD COLUMN case_status INT DEFAULT 0 COMMENT '案件狀態' AFTER interest_rate,
		ADD COLUMN cmrf DECIMAL(12,2) DEFAULT NULL COMMENT '動保費' AFTER case_status,
		ADD COLUMN net_disbursement_amount DECIMAL(12,2) DEFAULT NULL COMMENT '內扣金額' AFTER cmrf,
		ADD COLUMN company_revenue DECIMAL(12,2) DEFAULT NULL COMMENT '公司收入' AFTER net_disbursement_amount,
		ADD COLUMN channel_commission DECIMAL(12,2) DEFAULT NULL COMMENT '通路獎金' AFTER company_revenue,
		ADD COLUMN payee1 VARCHAR(100) DEFAULT NULL COMMENT '收款人1' AFTER channel_commission,
		ADD COLUMN remittance_amount1 DECIMAL(12,2) DEFAULT NULL COMMENT '匯款金額1' AFTER payee1,
		ADD COLUMN remittance_date1 DATE DEFAULT NULL COMMENT '匯款日期1' AFTER remittance_amount1,
		ADD COLUMN payee2 VARCHAR(100) DEFAULT NULL COMMENT '收款人2' AFTER remittance_date1,
		ADD COLUMN remittance_amount2 DECIMAL(12,2) DEFAULT NULL COMMENT '匯款金額2' AFTER payee2,
		ADD COLUMN remittance_date2 DATE DEFAULT NULL COMMENT '匯款日期2' AFTER remittance_amount2,
		ADD COLUMN contract_id INT DEFAULT NULL COMMENT '合約ID' AFTER remittance_date2
	`).Error; err != nil {
		return err
	}

	return nil
}

func down000003(db *gorm.DB) error {
	// Remove added columns
	if err := db.Exec(`
		ALTER TABLE cases
		DROP COLUMN disbursement_date,
		DROP COLUMN approve_date,
		DROP COLUMN case_status,
		DROP COLUMN cmrf,
		DROP COLUMN net_disbursement_amount,
		DROP COLUMN company_revenue,
		DROP COLUMN channel_commission,
		DROP COLUMN payee1,
		DROP COLUMN remittance_amount1,
		DROP COLUMN remittance_date1,
		DROP COLUMN payee2,
		DROP COLUMN remittance_amount2,
		DROP COLUMN remittance_date2,
		DROP COLUMN contract_id
	`).Error; err != nil {
		return err
	}

	return nil
}
