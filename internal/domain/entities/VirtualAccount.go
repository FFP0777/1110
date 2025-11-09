package entities

import "time"

// VirtualAccount 虛擬帳號資訊
type VirtualAccount struct {
	ID              int        `gorm:"primaryKey;autoIncrement" json:"id"`
	ContractID      *int       `gorm:"index" json:"contract_id"`                             // 關聯的合約 ID
	CaseID          *int       `gorm:"index" json:"case_id"`                                 // 關聯的案件 ID
	UUID            string     `gorm:"type:varchar(36);uniqueIndex" json:"uuid"`             // 註冊時的唯一序號
	VirtualAccount  string     `gorm:"type:varchar(16);uniqueIndex" json:"virtual_account"`  // 虛擬帳號
	CheckRepeat     string     `gorm:"type:char(1);default:'N'" json:"check_repeat"`         // 是否可重複入帳 (Y/N)
	CheckSingle     string     `gorm:"type:char(1);default:'N'" json:"check_single"`         // 是否檢核單筆金額 (Y/N)
	SingleLimit     string     `gorm:"type:varchar(10)" json:"single_limit"`                 // 單筆金額限制
	CheckTotal      string     `gorm:"type:char(1);default:'N'" json:"check_total"`          // 是否檢核總金額 (Y/N)
	TotalLimit      string     `gorm:"type:varchar(10)" json:"total_limit"`                  // 總金額限制
	TotalAccumulate string     `gorm:"type:varchar(10);default:'0'" json:"total_accumulate"` // 已累計金額
	CheckDeadline   string     `gorm:"type:char(1);default:'N'" json:"check_deadline"`       // 是否檢核付款期限 (Y/N)
	Deadline        string     `gorm:"type:varchar(12)" json:"deadline"`                     // 付款期限 (YYYYMMDDhhmm)
	RecycleDate     string     `gorm:"type:varchar(8)" json:"recycle_date"`                  // 虛擬帳號回收日期 (YYYYMMDD)
	Status          string     `gorm:"type:varchar(20);default:'active'" json:"status"`      // 狀態 (active/cancelled/expired)
	QRCode          string     `gorm:"type:text" json:"qr_code"`                             // QRCode (如果有註冊)
	RegisteredAt    time.Time  `gorm:"autoCreateTime" json:"registered_at"`                  // 註冊時間
	CancelledAt     *time.Time `json:"cancelled_at"`                                         // 註銷時間
	CreatedAt       time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName 指定資料表名稱
func (VirtualAccount) TableName() string {
	return "virtual_accounts"
}
