package models

// BaseRequest 所有 API 請求的基礎結構
type BaseRequest struct {
	Data   interface{} `json:"Data"`
	SHA256 string      `json:"SHA-256"`
}

// BaseResponse 所有 API 回應的基礎結構
type BaseResponse struct {
	Data   interface{} `json:"Data"`
	SHA256 string      `json:"SHA-256"`
}

// ================ 虛擬帳號註冊 ================

// RegisterAccountRequestData 虛擬帳號註冊請求
type RegisterAccountRequestData struct {
	UUID        string `json:"UUID"`        // 唯一序號 (XXXXXXXX-XXXX-XXXX-XXXX-XXXXXXXXXXXX)
	VTACCT      string `json:"VTACCT"`      // 虛擬帳號 (16碼)
	CHKREPEAT   string `json:"CHKREPEAT"`   // 是否可重複入帳 (Y/N)
	CHKSINGLE   string `json:"CHKSINGLE"`   // 是否檢核單筆金額 (Y/N)
	SINGLELIMIT string `json:"SINGLELIMIT"` // 單筆金額
	CHKTOT      string `json:"CHKTOT"`      // 是否檢核總金額 (Y/N)
	TOTLIMIT    string `json:"TOTLIMIT"`    // 總金額
	CHKDEADLINE string `json:"CHKDEADLINE"` // 是否檢核付款期限 (Y/N)
	DEADLINE    string `json:"DEADLINE"`    // 付款期限 (YYYYMMDDhhmm)
	RECYCLEDATE string `json:"RECYCLEDATE"` // 虛擬帳號回收日期 (YYYYMMDD)
	Sign        string `json:"Sign"`        // 簽章值 (VTACCT+SINGLELIMIT+TOTLIMIT+DEADLINE)
	KeySN       string `json:"KeySN"`       // KEY 序號
}

// RegisterAccountResponseData 虛擬帳號註冊回應
type RegisterAccountResponseData struct {
	ReturnCode string `json:"ReturnCode"` // 000000 代表成功
	ReturnMsg  string `json:"ReturnMsg"`  // 成功/錯誤訊息
	UUID       string `json:"UUID"`       // 唯一序號
	VTACCT     string `json:"VTACCT"`     // 虛擬帳號
}

// ================ 虛擬帳號註銷 ================

// CancelAccountRequestData 虛擬帳號註銷請求
type CancelAccountRequestData struct {
	UUID   string `json:"UUID"`   // 唯一序號
	VTACCT string `json:"VTACCT"` // 虛擬帳號
	Sign   string `json:"Sign"`   // 簽章值 (VTACCT)
	KeySN  string `json:"KeySN"`  // KEY 序號
}

// CancelAccountResponseData 虛擬帳號註銷回應
type CancelAccountResponseData struct {
	ReturnCode string `json:"ReturnCode"` // 0000 代表成功
	ReturnMsg  string `json:"ReturnMsg"`  // 成功/錯誤訊息
	UUID       string `json:"UUID"`       // 唯一序號
	VTACCT     string `json:"VTACCT"`     // 虛擬帳號
}

// ================ 虛擬帳號取款(撥款) ================

// AppropriationRequestData 虛擬帳號取款請求
type AppropriationRequestData struct {
	UUID        string `json:"UUID"`        // 唯一序號
	VTACCT      string `json:"VTACCT"`      // 虛擬帳號
	TXNDATETIME string `json:"TXNDATETIME"` // 交易日期時間 (yyyyMMddHHmmssSS)
	Status      string `json:"Status"`      // 付款狀態 (1=設定/2=解除)
	Sign        string `json:"Sign"`        // 簽章值 (VTACCT+TXNDATETIME+Status)
	KeySN       string `json:"KeySN"`       // KEY 序號
}

// AppropriationResponseData 虛擬帳號取款回應
type AppropriationResponseData struct {
	ReturnCode string `json:"ReturnCode"` // 0000 代表成功
	ReturnMsg  string `json:"ReturnMsg"`  // 成功/錯誤訊息
	UUID       string `json:"UUID"`       // 唯一序號
	VTACCT     string `json:"VTACCT"`     // 虛擬帳號
}

// ================ 虛擬帳號入帳 (Webhook) ================

// PaymentNotificationData 虛擬帳號入帳通知 (板信推送)
type PaymentNotificationData struct {
	UUID         string `json:"UUID"`         // 唯一序號
	VTACCT       string `json:"VTACCT"`       // 虛擬帳號
	TXNAMOUNT    string `json:"TXNAMOUNT"`    // 交易金額
	TXNDATETIME  string `json:"TXNDATETIME"`  // 入帳日期 (yyyymmddHHmmssSS)
	PAYBANK      string `json:"PAYBANK"`      // 轉出行銀行代碼
	PAYACCT      string `json:"PAYACCT"`      // 轉出帳號
	HOSTTXNSEQNO string `json:"HOSTTXNSEQNO"` // 交易序號
	KeySN        string `json:"KeySN"`        // Key 序號
}

// PaymentNotificationResponse 虛擬帳號入帳回應 (企業回應板信)
type PaymentNotificationResponse struct {
	ReturnCode string `json:"ReturnCode"` // 0000 代表成功
	ReturnMsg  string `json:"ReturnMsg"`  // 成功/錯誤訊息
	UUID       string `json:"UUID"`       // 唯一序號
	VTACCT     string `json:"VTACCT"`     // 虛擬帳號
	Sign       string `json:"Sign"`       // 簽章值 (ReturnCode + UUID + VTACCT)
	KeySN      string `json:"KeySN"`      // KEY 序號
}

// ================ 虛擬帳號圈存 (Webhook) ================

// BlockAmountNotificationData 虛擬帳號圈存通知 (板信推送)
type BlockAmountNotificationData struct {
	UUID          string `json:"UUID"`          // 唯一序號
	VTACCT        string `json:"VTACCT"`        // 虛擬帳號
	Amount        string `json:"Amount"`        // 金額
	BlockDateTime string `json:"BlockDateTime"` // 圈存/解圈日期時間
	HoldCode      string `json:"HoldCode"`      // 報案來源
	BlockCode     string `json:"BlockCode"`     // 圈存理由
	BlockRemark   string `json:"BlockRemark"`   // 註記 (01:圈存/02:解圈)
	TxnDateTime   string `json:"TxnDateTime"`   // 交易入帳日時間
	HOSTTXNSEQNO  string `json:"HOSTTXNSEQNO"`  // 交易序號
	KeySN         string `json:"KeySN"`         // KEY 序號
}

// BlockAmountNotificationResponse 虛擬帳號圈存回應
type BlockAmountNotificationResponse struct {
	ReturnCode string `json:"ReturnCode"` // 0000 代表成功
	ReturnMsg  string `json:"ReturnMsg"`  // 成功/錯誤訊息
	UUID       string `json:"UUID"`       // 唯一序號
	VTACCT     string `json:"VTACCT"`     // 虛擬帳號
	Sign       string `json:"Sign"`       // 簽章值 (ReturnCode+UUID+VTACCT)
	KeySN      string `json:"KeySN"`      // KEY 序號
}

// ================ 虛擬帳號註冊 QRCode ================

// RegisterQRCodeRequestData 虛擬帳號註冊 QRCode 請求
type RegisterQRCodeRequestData struct {
	UUID         string `json:"UUID"`         // 唯一序號
	VTACCT       string `json:"VTACCT"`       // 虛擬帳號
	CHKREPEAT    string `json:"CHKREPEAT"`    // 是否可重複入帳
	CHKSINGLE    string `json:"CHKSINGLE"`    // 是否檢核單筆金額
	SINGLELIMIT  string `json:"SINGLELIMIT"`  // 單筆金額
	CHKTOT       string `json:"CHKTOT"`       // 是否檢核總金額
	TOTLIMIT     string `json:"TOTLIMIT"`     // 總金額
	QRCODEAMOUNT string `json:"QRCODEAMOUNT"` // QRCode 金額
	QRCODENOTE   string `json:"QRCODENOTE"`   // QRCode 備註
	CHKDEADLINE  string `json:"CHKDEADLINE"`  // 是否檢核付款期限
	DEADLINE     string `json:"DEADLINE"`     // 付款期限
	RECYCLEDATE  string `json:"RECYCLEDATE"`  // 虛擬帳號回收日期
	Sign         string `json:"Sign"`         // 簽章值
	KeySN        string `json:"KeySN"`        // KEY 序號
}

// RegisterQRCodeResponseData 虛擬帳號註冊 QRCode 回應
type RegisterQRCodeResponseData struct {
	ReturnCode string `json:"ReturnCode"` // 000000 代表成功
	ReturnMsg  string `json:"ReturnMsg"`  // 成功/錯誤訊息
	UUID       string `json:"UUID"`       // 唯一序號
	VTACCT     string `json:"VTACCT"`     // 虛擬帳號
	QRCode     string `json:"QRCode"`     // QRCode
}

// ================ 更換金鑰 ================

// ChangeKeyRequestData 更換金鑰請求
type ChangeKeyRequestData struct {
	CompanyNumber string `json:"CompanyNumber"` // 企業統一編號 (RSA 加密)
	Account       string `json:"Account"`       // 公司虛擬帳號 (前5碼)
	Sign          string `json:"Sign"`          // 簽章值 (CompanyNumber未加密 + Account)
	KeySN         string `json:"KeySN"`         // KEY 序號
}

// ChangeKeyResponseData 更換金鑰回應
type ChangeKeyResponseData struct {
	ReturnCode    string `json:"ReturnCode"`    // 0000 代表成功
	ReturnMsg     string `json:"ReturnMsg"`     // 成功/錯誤訊息
	CompanyNumber string `json:"CompanyNumber"` // 企業統一編號
	Account       string `json:"Account"`       // 虛擬帳號
	Key           string `json:"Key"`           // 加密過的新私鑰
	TempKey       string `json:"TempKey"`       // 臨時性 AES 金鑰
	KeyCreateDay  string `json:"KeyCreateDay"`  // 私鑰建立時間
	KeyActiveDay  string `json:"KeyActiveDay"`  // 私鑰啟用時間
	KeyEndDay     string `json:"KeyEndDay"`     // 私鑰到期日
	KeySN         string `json:"KeySN"`         // 私鑰序號
}

// ================ 啟用金鑰 ================

// ConfirmKeyRequestData 啟用金鑰請求
type ConfirmKeyRequestData struct {
	CompanyNumber string `json:"CompanyNumber"` // 企業統一編號 (RSA 加密)
	Account       string `json:"Account"`       // 虛擬帳號
	KeyCreateDay  string `json:"KeyCreateDay"`  // 私鑰建立時間
	KeyActiveDay  string `json:"KeyActiveDay"`  // 私鑰啟用時間
	KeyEndDay     string `json:"KeyEndDay"`     // 私鑰到期日
	Sign          string `json:"Sign"`          // 簽章值
	KeySN         string `json:"KeySN"`         // KEY 序號
}

// ConfirmKeyResponseData 啟用金鑰回應
type ConfirmKeyResponseData struct {
	ReturnCode    string `json:"ReturnCode"`    // 0000 代表成功
	ReturnMsg     string `json:"ReturnMsg"`     // 成功/錯誤訊息
	CompanyNumber string `json:"CompanyNumber"` // 企業統一編號
	Account       string `json:"Account"`       // 虛擬帳號
	KeyCreateDay  string `json:"KeyCreateDay"`  // 私鑰建立時間
	KeyActiveDay  string `json:"KeyActiveDay"`  // 私鑰啟用時間
	KeyEndDay     string `json:"KeyEndDay"`     // 私鑰到期日
	KeySN         string `json:"KeySN"`         // 私鑰序號
	Status        string `json:"Status"`        // 私鑰狀態
}
