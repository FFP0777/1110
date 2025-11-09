package entities

import "time"

// Payment 虛擬帳號繳款記錄
type Payment struct {
	ID               int        `gorm:"primaryKey;autoIncrement" json:"id"`
	ContractID       *int       `gorm:"index" json:"contract_id"`                         // 關聯的合約 ID
	CaseID           *int       `gorm:"index" json:"case_id"`                             // 關聯的案件 ID
	UUID             string     `gorm:"type:varchar(36);uniqueIndex" json:"uuid"`         // 板信回傳的唯一序號
	VirtualAccount   string     `gorm:"type:varchar(16);index" json:"virtual_account"`    // 虛擬帳號
	Amount           string     `gorm:"type:varchar(10)" json:"amount"`                   // 交易金額
	PaymentDateTime  string     `gorm:"type:varchar(16)" json:"payment_datetime"`         // 入帳日期時間 (yyyymmddHHmmssSS)
	PayBank          string     `gorm:"type:varchar(3)" json:"pay_bank"`                  // 轉出行銀行代碼
	PayAccount       string     `gorm:"type:varchar(16)" json:"pay_account"`              // 轉出帳號
	TransactionSeqNo string     `gorm:"type:varchar(6)" json:"transaction_seq_no"`        // 交易序號 (HOSTTXNSEQNO)
	KeySN            string     `gorm:"type:varchar(10)" json:"key_sn"`                   // 金鑰序號
	Status           string     `gorm:"type:varchar(20);default:'pending'" json:"status"` // 處理狀態 (pending/processed/failed)
	ProcessedAt      *time.Time `json:"processed_at"`                                     // 處理時間
	ErrorMessage     string     `gorm:"type:text" json:"error_message"`                   // 錯誤訊息
	CreatedAt        time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt        time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName 指定資料表名稱
func (Payment) TableName() string {
	return "payments"
}
