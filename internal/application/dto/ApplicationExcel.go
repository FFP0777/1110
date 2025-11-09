package dto

//現在用這個新增案件

type ApplicationExcelRow struct {
	//申請人基本資料
	ApplicationDate string  `json:"application_date"` //  申請日
	CustomerName    string  `json:"customer_name"`    // 申請人姓名
	NationalID      string  `json:"national_id"`      // 身份證字號
	BirthDate       string  `json:"birth_date"`       // 出生日期
	IDIssueDate     *string `json:"id_issue_date"`    // 身分證補換發日
	IDIssueType     *string `json:"id_issue_type"`    // 初補換發
	IDIssueCity     *string `json:"id_issue_city"`    // 發證縣市
	MaritalStatus   *string `json:"marital_status"`   // 婚姻狀況 非必填
	MobilePhone     *string `json:"mobile_phone"`     // 行動電話
	OtherNote       *string `json:"other_note"`       // 其他備註
	HomeCity        *string `json:"home_city"`        // 戶籍地址
	HomePhone       *string `json:"home_phone"`       // 戶籍電話
	CurrentAddress  *string `json:"current_address"`  // 現住地址
	CurrentPhone    *string `json:"current_phone"`    // 現住電話
	CompanyName     *string `json:"company_name"`     // 公司名稱
	CompanyPhone    *string `json:"company_phone"`    // 電話
	CompanyExt      *string `json:"company_ext"`      // 分機 非必填
	CompanyAddress  *string `json:"company_address"`  // 公司地址
	JobTitle        *string `json:"job_title"`        // 職稱
	MonthlySalary   *string `json:"monthly_salary"`   // 月薪
	SeniorityYear   *string `json:"seniority_year"`   // 年資
	CardInfo        *string `json:"card_info"`        // 信用卡資料僅供參考 非必填
	CardBank        *string `json:"card_bank"`        // 發卡銀行 非必填
	CardExpiry      *string `json:"card_expiry"`      // 有效期限(西元年) 非必填
	// 聯絡人資料
	Contact1Name           string  `json:"contact1_name"`            //  聯絡人1姓名 (必填)
	Contact1Relationship   string  `json:"contact1_relationship"`    //  聯絡人1關係 (必填)
	Contact1Phone          string  `json:"contact1_phone"`           //  聯絡人1行動電話 (必填)
	Contact1IsConfidential *string `json:"contact1_is_confidential"` //  聯絡人1是否保密 (選填)
	Contact2Name           string  `json:"contact2_name"`            //  聯絡人2姓名 (必填)
	Contact2Relationship   string  `json:"contact2_relationship"`    //  聯絡人2關係 (必填)
	Contact2Phone          string  `json:"contact2_phone"`           //  聯絡人2行動電話 (必填)
	Contact2IsConfidential *string `json:"contact2_is_confidential"` //  聯絡人2是否保密 (選填)
	Contact3Name           *string `json:"contact3_name"`            //  聯絡人3姓名 (選填)
	Contact3Relationship   *string `json:"contact3_relationship"`    //  聯絡人3關係 (選填)
	Contact3Phone          *string `json:"contact3_phone"`           //  聯絡人3行動電話 (選填)
	Contact3IsConfidential *string `json:"contact3_is_confidential"` //  聯絡人3是否保密 (選填)
	// 連帶保證人一資料 (全非必填)
	Guarantor1Name           *string `json:"guarantor1_name"`            // C18 連保一姓名
	Guarantor1NationalID     *string `json:"guarantor1_national_id"`     // E18 連保一身份證字號
	Guarantor1Phone          *string `json:"guarantor1_phone"`           // H18 連保一行動電話
	Guarantor1Relationship   *string `json:"guarantor1_relationship"`    // K18 連保一關係
	Guarantor1IDIssueDate    *string `json:"guarantor1_id_issue_date"`   // C19 連保一身分證補換發日
	Guarantor1IDIssueType    *string `json:"guarantor1_id_issue_type"`   // E19 連保一初補換發
	Guarantor1BirthDate      *string `json:"guarantor1_birth_date"`      // J19 連保一出生日期
	Guarantor1IDIssueCity    *string `json:"guarantor1_id_issue_city"`   // C20 連保一發證縣市
	Guarantor1CurrentAddress *string `json:"guarantor1_current_address"` // C21+D21+E21 連保一現住地址
	Guarantor1CurrentPhone   *string `json:"guarantor1_current_phone"`   // J21 連保一現住電話
	Guarantor1HomeCity       *string `json:"guarantor1_home_city"`       // C22+D22+E22 連保一戶籍地址
	Guarantor1HomePhone      *string `json:"guarantor1_home_phone"`      // J22 連保一戶籍電話
	Guarantor1CompanyName    *string `json:"guarantor1_company_name"`    // C23 連保一公司名稱
	Guarantor1JobTitle       *string `json:"guarantor1_job_title"`       // F23 連保一職稱
	Guarantor1SeniorityYear  *string `json:"guarantor1_seniority_year"`  // I23 連保一年資
	Guarantor1CompanyAddress *string `json:"guarantor1_company_address"` // C24 連保一公司地址
	Guarantor1CompanyPhone   *string `json:"guarantor1_company_phone"`   // F24 連保一公司電話
	Guarantor1CompanyExt     *string `json:"guarantor1_company_ext"`     // I24 連保一分機
	Guarantor1MonthlySalary  *string `json:"guarantor1_monthly_salary"`  // K24 連保一月薪
	//連帶保證人二資料 (全非必填)
	Guarantor2Name           *string `json:"guarantor2_name"`            // 連保2姓名
	Guarantor2NationalID     *string `json:"guarantor2_national_id"`     // 連保2身份證字號
	Guarantor2Phone          *string `json:"guarantor2_phone"`           // 連保2行動電話
	Guarantor2Relationship   *string `json:"guarantor2_relationship"`    // 連保2關係
	Guarantor2IDIssueDate    *string `json:"guarantor2_id_issue_date"`   // 連保2身分證補換發日
	Guarantor2IDIssueType    *string `json:"guarantor2_id_issue_type"`   // 連保2初補換發
	Guarantor2BirthDate      *string `json:"guarantor2_birth_date"`      // 連保2出生日期
	Guarantor2IDIssueCity    *string `json:"guarantor2_id_issue_city"`   // 連保2發證縣市
	Guarantor2CurrentAddress *string `json:"guarantor2_current_address"` // 連保2現住地址
	Guarantor2CurrentPhone   *string `json:"guarantor2_current_phone"`   // 連保2現住電話
	Guarantor2HomeCity       *string `json:"guarantor2_home_city"`       // 連保2戶籍地址
	Guarantor2HomePhone      *string `json:"guarantor2_home_phone"`      // 連保2戶籍電話
	Guarantor2CompanyName    *string `json:"guarantor2_company_name"`    // 連保2公司名稱
	Guarantor2JobTitle       *string `json:"guarantor2_job_title"`       // 連保2職稱
	Guarantor2SeniorityYear  *string `json:"guarantor2_seniority_year"`  // 連保2年資
	Guarantor2CompanyAddress *string `json:"guarantor2_company_address"` // 連保2公司地址
	Guarantor2CompanyPhone   *string `json:"guarantor2_company_phone"`   // 連保2公司電話
	Guarantor2CompanyExt     *string `json:"guarantor2_company_ext"`     // 連保2分機
	Guarantor2MonthlySalary  *string `json:"guarantor2_monthly_salary"`  // 連保2月薪
	// 分期付款買賣契約書 (必填)
	ProductName      *string `json:"product_name"`                // C35 商品名稱/型號/規格 (同時作為專案名稱)
	ProductPrice     *int    `json:"loan_amount"`                 // D35 商品總價 (會存入 loan_amount)
	ProductQuantity  *int    `json:"product_quantity"`            // E35 數量
	TotalAmount      *int    `json:"total_amount,omitempty"`      // F35 分期總金額 (會存入 accounts_receivable)
	TotalInstallment *int    `json:"total_installment,omitempty"` // H35 期數
	InstAmountDue    *int    `json:"inst_amount_due"`             // I35 每期應繳金額

	// 系統自動填充欄位
	CustomerID *int `json:"customer_id,omitempty"` // 關聯客戶 ID (系統自動生成)
	CaseID     *int `json:"case_id,omitempty"`     // 關聯案件 ID (系統自動生成)
	ProjectID  *int `json:"project_id,omitempty"`  // 專案 ID (去ProductName 查)

	// 案件關聯欄位 (選填,用於補充舊案件資料)
	CaseSerialNumber *string `json:"case_serial_number,omitempty"` // 案件編號 (可由使用者輸入,用於關聯現有案件) C2

	// 處理錯誤資訊
	ErrorMessage string `json:"error_message,omitempty"` // 處理失敗時的錯誤原因（成功時此欄位為空）
}
