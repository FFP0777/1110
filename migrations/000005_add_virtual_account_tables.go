package migrations

import (
	"gorm.io/gorm"
)

func init() {
	RegisterMigration(Migration{
		Version: "000005",
		Name:    "add_virtual_account_tables",
		Up:      up000005,
		Down:    down000005,
	})
}

func up000005(db *gorm.DB) error {
	// 建立 virtual_accounts 表
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS virtual_accounts (
			id INT AUTO_INCREMENT PRIMARY KEY COMMENT '主鍵',
			contract_id INT DEFAULT NULL COMMENT '關聯的合約 ID',
			case_id INT DEFAULT NULL COMMENT '關聯的案件 ID',
			uuid VARCHAR(36) NOT NULL UNIQUE COMMENT '註冊時的唯一序號',
			virtual_account VARCHAR(16) NOT NULL UNIQUE COMMENT '虛擬帳號',
			check_repeat CHAR(1) DEFAULT 'N' COMMENT '是否可重複入帳 (Y/N)',
			check_single CHAR(1) DEFAULT 'N' COMMENT '是否檢核單筆金額 (Y/N)',
			single_limit VARCHAR(10) COMMENT '單筆金額限制',
			check_total CHAR(1) DEFAULT 'N' COMMENT '是否檢核總金額 (Y/N)',
			total_limit VARCHAR(10) COMMENT '總金額限制',
			total_accumulate VARCHAR(10) DEFAULT '0' COMMENT '已累計金額',
			check_deadline CHAR(1) DEFAULT 'N' COMMENT '是否檢核付款期限 (Y/N)',
			deadline VARCHAR(12) COMMENT '付款期限 (YYYYMMDDhhmm)',
			recycle_date VARCHAR(8) COMMENT '虛擬帳號回收日期 (YYYYMMDD)',
			status VARCHAR(20) DEFAULT 'active' COMMENT '狀態 (active/cancelled/expired)',
			qr_code TEXT COMMENT 'QRCode',
			registered_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '註冊時間',
			cancelled_at DATETIME DEFAULT NULL COMMENT '註銷時間',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '建立時間',
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新時間',
			INDEX idx_contract_id (contract_id),
			INDEX idx_case_id (case_id),
			INDEX idx_virtual_account (virtual_account),
			INDEX idx_status (status)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='虛擬帳號資訊表'
	`).Error; err != nil {
		return err
	}

	// 建立 payments 表
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS payments (
			id INT AUTO_INCREMENT PRIMARY KEY COMMENT '主鍵',
			contract_id INT DEFAULT NULL COMMENT '關聯的合約 ID',
			case_id INT DEFAULT NULL COMMENT '關聯的案件 ID',
			uuid VARCHAR(36) NOT NULL UNIQUE COMMENT '板信回傳的唯一序號',
			virtual_account VARCHAR(16) NOT NULL COMMENT '虛擬帳號',
			amount VARCHAR(10) NOT NULL COMMENT '交易金額',
			payment_datetime VARCHAR(16) NOT NULL COMMENT '入帳日期時間 (yyyymmddHHmmssSS)',
			pay_bank VARCHAR(3) COMMENT '轉出行銀行代碼',
			pay_account VARCHAR(16) COMMENT '轉出帳號',
			transaction_seq_no VARCHAR(6) COMMENT '交易序號 (HOSTTXNSEQNO)',
			key_sn VARCHAR(10) COMMENT '金鑰序號',
			status VARCHAR(20) DEFAULT 'pending' COMMENT '處理狀態 (pending/processed/failed)',
			processed_at DATETIME DEFAULT NULL COMMENT '處理時間',
			error_message TEXT COMMENT '錯誤訊息',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '建立時間',
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新時間',
			INDEX idx_contract_id (contract_id),
			INDEX idx_case_id (case_id),
			INDEX idx_virtual_account (virtual_account),
			INDEX idx_status (status),
			INDEX idx_payment_datetime (payment_datetime)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='虛擬帳號繳款記錄表'
	`).Error; err != nil {
		return err
	}

	// 建立 block_amounts 表
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS block_amounts (
			id INT AUTO_INCREMENT PRIMARY KEY COMMENT '主鍵',
			contract_id INT DEFAULT NULL COMMENT '關聯的合約 ID',
			uuid VARCHAR(36) NOT NULL UNIQUE COMMENT '板信回傳的唯一序號',
			virtual_account VARCHAR(16) NOT NULL COMMENT '虛擬帳號',
			amount VARCHAR(10) NOT NULL COMMENT '金額',
			block_datetime VARCHAR(16) NOT NULL COMMENT '圈存/解圈日期時間',
			hold_code VARCHAR(2) COMMENT '報案來源',
			block_code VARCHAR(2) COMMENT '圈存理由',
			block_remark VARCHAR(2) COMMENT '註記 (01:圈存 02:解圈)',
			txn_datetime VARCHAR(16) COMMENT '交易入帳日時間',
			transaction_seq_no VARCHAR(6) COMMENT '交易序號',
			key_sn VARCHAR(10) COMMENT '金鑰序號',
			status VARCHAR(20) DEFAULT 'pending' COMMENT '處理狀態 (pending/processed/failed)',
			processed_at DATETIME DEFAULT NULL COMMENT '處理時間',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '建立時間',
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新時間',
			INDEX idx_contract_id (contract_id),
			INDEX idx_virtual_account (virtual_account),
			INDEX idx_block_datetime (block_datetime),
			INDEX idx_status (status)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='虛擬帳號圈存記錄表'
	`).Error; err != nil {
		return err
	}

	return nil
}

func down000005(db *gorm.DB) error {
	// 刪除表
	if err := db.Exec("DROP TABLE IF EXISTS block_amounts").Error; err != nil {
		return err
	}
	if err := db.Exec("DROP TABLE IF EXISTS payments").Error; err != nil {
		return err
	}
	if err := db.Exec("DROP TABLE IF EXISTS virtual_accounts").Error; err != nil {
		return err
	}

	return nil
}
