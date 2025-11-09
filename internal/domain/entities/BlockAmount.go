package entities

import "time"

// BlockAmount 虛擬帳號圈存記錄
type BlockAmount struct {
	ID               int        `gorm:"primaryKey;autoIncrement" json:"id"`
	ContractID       *int       `gorm:"index" json:"contract_id"`                         // 關聯的合約 ID
	UUID             string     `gorm:"type:varchar(36);uniqueIndex" json:"uuid"`         // 板信回傳的唯一序號
	VirtualAccount   string     `gorm:"type:varchar(16);index" json:"virtual_account"`    // 虛擬帳號
	Amount           string     `gorm:"type:varchar(10)" json:"amount"`                   // 金額
	BlockDateTime    string     `gorm:"type:varchar(16)" json:"block_datetime"`           // 圈存/解圈日期時間
	HoldCode         string     `gorm:"type:varchar(2)" json:"hold_code"`                 // 報案來源 (01:本行 02:165反詐騙 等)
	BlockCode        string     `gorm:"type:varchar(2)" json:"block_code"`                // 圈存理由 (01:法務扣押 02:自行扣押 等)
	BlockRemark      string     `gorm:"type:varchar(2)" json:"block_remark"`              // 註記 (01:圈存 02:解圈)
	TxnDateTime      string     `gorm:"type:varchar(16)" json:"txn_datetime"`             // 交易入帳日時間
	TransactionSeqNo string     `gorm:"type:varchar(6)" json:"transaction_seq_no"`        // 交易序號
	KeySN            string     `gorm:"type:varchar(10)" json:"key_sn"`                   // 金鑰序號
	Status           string     `gorm:"type:varchar(20);default:'pending'" json:"status"` // 處理狀態
	ProcessedAt      *time.Time `json:"processed_at"`                                     // 處理時間
	CreatedAt        time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt        time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName 指定資料表名稱
func (BlockAmount) TableName() string {
	return "block_amounts"
}
