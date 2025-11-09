package migrations

import (
	"gorm.io/gorm"
)

func init() {
	RegisterMigration(Migration{
		Version: "000004",
		Name:    "add_customer_id_to_application_excel_staging",
		Up:      up000004,
		Down:    down000004,
	})
}

func up000004(db *gorm.DB) error {
	// Add customer_id column to application_excel_staging table
	if err := db.Exec(`
		ALTER TABLE application_excel_staging
		ADD COLUMN customer_id INT DEFAULT NULL COMMENT '關聯客戶 ID' AFTER customer_name
	`).Error; err != nil {
		return err
	}

	return nil
}

func down000004(db *gorm.DB) error {
	// Remove customer_id column
	if err := db.Exec(`
		ALTER TABLE application_excel_staging
		DROP COLUMN customer_id
	`).Error; err != nil {
		return err
	}

	return nil
}
