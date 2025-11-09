package dto

//舊得新增案件

// CaseListItem 案件列表項目
type CaseListItem struct {
	CaseID           int    `json:"case_id,string"`
	CaseSerialNumber string `json:"case_serial_number"`
	CaseStatus       string `json:"case_status"`
	CustomerName     string `json:"customer_name"`
	ProjectName      string `json:"project_name"`
	Assignee         string `json:"assignee"`
	Department       string `json:"department"`
}

// CaseListResponse 案件列表回應
type CaseListResponse struct {
	Total int            `json:"total"`
	Items []CaseListItem `json:"items"`
}

// CaseListFilter 案件列表篩選條件
type CaseListFilter struct {
	CaseSerial   string // 案件編號（模糊搜尋）
	CustomerName string // 客戶姓名（模糊搜尋）
	ProjectID    *int   // 專案ID
	CaseStatus   *int   // 案件狀態
	DepartmentID *int   // 部門ID
	SalesID      *int   // 業務ID
}

// CaseDetailResponse 案件詳情回應
type CaseDetailResponse struct {
	// 案件基本資訊
	CaseID           int    `json:"case_id"`
	CaseSerialNumber string `json:"case_serial_number"`
	CaseStatus       int    `json:"case_status"`
	DepartmentID     int    `json:"department_id"`
	DepartmentName   string `json:"department_name"`
	SalesID          int    `json:"sales_id"`
	SalesName        string `json:"-"`
	StaffID          *int   `json:"staff_id"`
	StaffName        string `json:"staff_name"`
	ProjectID        int    `json:"project_id"`
	ProjectName      string `json:"project_name"`
	ContractID       *int   `json:"contract_id"`
	CreatedAt        string `json:"created_at"`
	UpdatedAt        string `json:"updated_at"`

	// 融資資訊
	LoanAmount         int     `json:"loan_amount"`
	LoanTerm           int     `json:"loan_term"`
	InterestRate       float64 `json:"interest_rate"`
	ApproveDate        *string `json:"approve_date"`
	DisbursementDate   *string `json:"disbursement_date"`
	NetDisbursementAmt float64 `json:"net_disbursement_amount"`
	CMRF               float64 `json:"cmrf"`
	CompanyRevenue     float64 `json:"company_revenue"`
	ChannelCommission  float64 `json:"channel_commission"`

	// 匯款資訊
	Payee1            string  `json:"payee1"`
	RemittanceAmount1 float64 `json:"remittance_amount1"`
	RemittanceDate1   *string `json:"remittance_date1"`
	Payee2            string  `json:"payee2"`
	RemittanceAmount2 float64 `json:"remittance_amount2"`
	RemittanceDate2   *string `json:"remittance_date2"`

	// 申請人基本資料
	ApplicationDate string  `json:"application_date"`
	CustomerName    string  `json:"customer_name"`
	NationalID      string  `json:"national_id"`
	BirthDate       string  `json:"birth_date"`
	IDIssueDate     *string `json:"id_issue_date"`
	IDIssueType     *string `json:"id_issue_type"`
	IDIssueCity     *string `json:"id_issue_city"`
	MaritalStatus   *string `json:"marital_status"`
	MobilePhone     *string `json:"mobile_phone"`
	OtherNote       *string `json:"other_note"`
	HomeCity        *string `json:"home_city"`
	HomePhone       *string `json:"home_phone"`
	CurrentAddress  *string `json:"current_address"`
	CurrentPhone    *string `json:"current_phone"`
	CompanyName     *string `json:"company_name"`
	CompanyPhone    *string `json:"company_phone"`
	CompanyExt      *string `json:"company_ext"`
	CompanyAddress  *string `json:"company_address"`
	JobTitle        *string `json:"job_title"`
	MonthlySalary   *string `json:"monthly_salary"`
	SeniorityYear   *string `json:"seniority_year"`
	CardInfo        *string `json:"card_info"`
	CardBank        *string `json:"card_bank"`
	CardExpiry      *string `json:"card_expiry"`

	// 聯絡人資料
	Contact1Name           string  `json:"contact1_name"`
	Contact1Relationship   string  `json:"contact1_relationship"`
	Contact1Phone          string  `json:"contact1_phone"`
	Contact1IsConfidential *string `json:"contact1_is_confidential"`
	Contact2Name           string  `json:"contact2_name"`
	Contact2Relationship   string  `json:"contact2_relationship"`
	Contact2Phone          string  `json:"contact2_phone"`
	Contact2IsConfidential *string `json:"contact2_is_confidential"`
	Contact3Name           *string `json:"contact3_name"`
	Contact3Relationship   *string `json:"contact3_relationship"`
	Contact3Phone          *string `json:"contact3_phone"`
	Contact3IsConfidential *string `json:"contact3_is_confidential"`

	// 連帶保證人一資料
	Guarantor1Name           *string `json:"guarantor1_name"`
	Guarantor1NationalID     *string `json:"guarantor1_national_id"`
	Guarantor1Phone          *string `json:"guarantor1_phone"`
	Guarantor1Relationship   *string `json:"guarantor1_relationship"`
	Guarantor1IDIssueDate    *string `json:"guarantor1_id_issue_date"`
	Guarantor1IDIssueType    *string `json:"guarantor1_id_issue_type"`
	Guarantor1BirthDate      *string `json:"guarantor1_birth_date"`
	Guarantor1IDIssueCity    *string `json:"guarantor1_id_issue_city"`
	Guarantor1CurrentAddress *string `json:"guarantor1_current_address"`
	Guarantor1CurrentPhone   *string `json:"guarantor1_current_phone"`
	Guarantor1HomeCity       *string `json:"guarantor1_home_city"`
	Guarantor1HomePhone      *string `json:"guarantor1_home_phone"`
	Guarantor1CompanyName    *string `json:"guarantor1_company_name"`
	Guarantor1JobTitle       *string `json:"guarantor1_job_title"`
	Guarantor1SeniorityYear  *string `json:"guarantor1_seniority_year"`
	Guarantor1CompanyAddress *string `json:"guarantor1_company_address"`
	Guarantor1CompanyPhone   *string `json:"guarantor1_company_phone"`
	Guarantor1CompanyExt     *string `json:"guarantor1_company_ext"`
	Guarantor1MonthlySalary  *string `json:"guarantor1_monthly_salary"`

	// 連帶保證人二資料
	Guarantor2Name           *string `json:"guarantor2_name"`
	Guarantor2NationalID     *string `json:"guarantor2_national_id"`
	Guarantor2Phone          *string `json:"guarantor2_phone"`
	Guarantor2Relationship   *string `json:"guarantor2_relationship"`
	Guarantor2IDIssueDate    *string `json:"guarantor2_id_issue_date"`
	Guarantor2IDIssueType    *string `json:"guarantor2_id_issue_type"`
	Guarantor2BirthDate      *string `json:"guarantor2_birth_date"`
	Guarantor2IDIssueCity    *string `json:"guarantor2_id_issue_city"`
	Guarantor2CurrentAddress *string `json:"guarantor2_current_address"`
	Guarantor2CurrentPhone   *string `json:"guarantor2_current_phone"`
	Guarantor2HomeCity       *string `json:"guarantor2_home_city"`
	Guarantor2HomePhone      *string `json:"guarantor2_home_phone"`
	Guarantor2CompanyName    *string `json:"guarantor2_company_name"`
	Guarantor2JobTitle       *string `json:"guarantor2_job_title"`
	Guarantor2SeniorityYear  *string `json:"guarantor2_seniority_year"`
	Guarantor2CompanyAddress *string `json:"guarantor2_company_address"`
	Guarantor2CompanyPhone   *string `json:"guarantor2_company_phone"`
	Guarantor2CompanyExt     *string `json:"guarantor2_company_ext"`
	Guarantor2MonthlySalary  *string `json:"guarantor2_monthly_salary"`

	// 商品資料
	ProductName      *string `json:"product_name"`
	ProductPrice     *int    `json:"product_price"`
	ProductQuantity  *int    `json:"product_quantity"`
	TotalAmount      *int    `json:"total_amount"`
	TotalInstallment *int    `json:"total_installment"`
	InstAmountDue    *int    `json:"inst_amount_due"`

	// 客戶資訊
	Customer CustomerResponse `json:"customer"`
}

// CreateCaseRequest 建立案件請求
type CreateCaseRequest struct {
	DisbursementDate *string       `json:"disbursement_date"`
	ApproveDate      *string       `json:"approve_date"`
	DepartmentID     int           `json:"department_id" binding:"required"`
	SalesID          int           `json:"sales_id" binding:"required"`
	StaffID          *int          `json:"staff_id"`
	ProjectID        int           `json:"project_id" binding:"required"`
	LoanAmount       int           `json:"loan_amount" binding:"required,min=1"`
	LoanTerm         int           `json:"loan_term" binding:"required,min=1"`
	InterestRate     float64       `json:"interest_rate" binding:"required,min=0"`
	Guarantor1Name   string        `json:"guarantor1_name"`
	Guarantor1Phone  string        `json:"guarantor1_phone"`
	Guarantor2Name   string        `json:"guarantor2_name"`
	Guarantor2Phone  string        `json:"guarantor2_phone"`
	Contact1Name     string        `json:"contact1_name"`
	Contact1Phone    string        `json:"contact1_phone"`
	Contact2Name     string        `json:"contact2_name"`
	Contact2Phone    string        `json:"contact2_phone"`
	Contact3Name     string        `json:"contact3_name"`
	Contact3Phone    string        `json:"contact3_phone"`
	Customer         CustomerInput `json:"customer" binding:"required"`
}

// （用於建立案件時）
type CustomerInput struct {
	Name             string  `json:"name" binding:"required"`
	NationalIDNumber string  `json:"national_id_number" binding:"required"`
	BirthDate        *string `json:"birth_date"`
	IDType           string  `json:"id_type"`
	// Gender                   string   `json:"gender"`
	MobilePhone              *string  `json:"mobile_phone"`
	HouseholdAddress         *string  `json:"household_address"`
	HouseholdPhone           *string  `json:"household_phone"`
	HomeAddress              *string  `json:"home_address"`
	HomePhone                *string  `json:"home_phone"`
	CurrentAddress           *string  `json:"current_address"`
	Email                    *string  `json:"email"`
	CompanyName              *string  `json:"company_name"`
	CompanyAddress           *string  `json:"company_address"`
	CompanyPhone             *string  `json:"company_phone"`
	JobTitle                 *string  `json:"job_title"`
	AnnualIncome             *float64 `json:"annual_income"`
	MonthlyIncome            *float64 `json:"monthly_income"`
	AvatarURL                *string  `json:"avatar_url"`
	MaritalStatus            *string  `json:"marital_status"`
	Education                *string  `json:"education"`
	LiveWithFamily           *string  `json:"live_with_family"`
	Relationship             *string  `json:"relationship"`
	MailingAddress           *string  `json:"mailing_address"`
	EmergencyContactName     *string  `json:"emergency_contact_name"`
	EmergencyContactPhone    *string  `json:"emergency_contact_phone"`
	EmergencyContactRelation *string  `json:"emergency_contact_relation"`
}

// UpdateCaseRequest 更新案件請求
type UpdateCaseRequest struct {
	DepartmentID     int      `json:"department_id" binding:"required"`
	SalesID          int      `json:"sales_id" binding:"required"`
	ProjectID        int      `json:"project_id" binding:"required"`
	StaffID          *int     `json:"staff_id"`
	LoanAmount       *int     `json:"loan_amount"`
	LoanTerm         *int     `json:"loan_term"`
	InterestRate     *float64 `json:"interest_rate"`
	ApproveDate      *string  `json:"approve_date" binding:"omitempty,datetime=2006-01-02"`
	DisbursementDate *string  `json:"disbursement_date" binding:"omitempty,datetime=2006-01-02"`
	ContractID       *int     `json:"contract_id"`
	CaseStatus       *int     `json:"case_status"`

	// 財務欄位
	NetDisbursementAmount *float64 `json:"net_disbursement_amount"`
	CMRF                  *float64 `json:"cmrf"`
	ChannelCommission     *float64 `json:"channel_commission"`
	CompanyRevenue        *float64 `json:"company_revenue"`
	Payee1                *string  `json:"payee1"`
	RemittanceAmount1     *float64 `json:"remittance_amount1"`
	RemittanceDate1       *string  `json:"remittance_date1" binding:"omitempty,datetime=2006-01-02"`
	Payee2                *string  `json:"payee2"`
	RemittanceAmount2     *float64 `json:"remittance_amount2"`
	RemittanceDate2       *string  `json:"remittance_date2" binding:"omitempty,datetime=2006-01-02"`

	// 申請人基本資料
	ApplicationDate *string `json:"application_date"`
	CustomerName    *string `json:"customer_name"`
	NationalID      *string `json:"national_id"`
	BirthDate       *string `json:"birth_date"`
	IDIssueDate     *string `json:"id_issue_date"`
	IDIssueType     *string `json:"id_issue_type"`
	IDIssueCity     *string `json:"id_issue_city"`
	MaritalStatus   *string `json:"marital_status"`
	MobilePhone     *string `json:"mobile_phone"`
	OtherNote       *string `json:"other_note"`
	HomeCity        *string `json:"home_city"`
	HomePhone       *string `json:"home_phone"`
	CurrentAddress  *string `json:"current_address"`
	CurrentPhone    *string `json:"current_phone"`
	CompanyName     *string `json:"company_name"`
	CompanyPhone    *string `json:"company_phone"`
	CompanyExt      *string `json:"company_ext"`
	CompanyAddress  *string `json:"company_address"`
	JobTitle        *string `json:"job_title"`
	MonthlySalary   *string `json:"monthly_salary"`
	SeniorityYear   *string `json:"seniority_year"`
	CardInfo        *string `json:"card_info"`
	CardBank        *string `json:"card_bank"`
	CardExpiry      *string `json:"card_expiry"`

	// 聯絡人資料
	Contact1Name           *string `json:"contact1_name"`
	Contact1Relationship   *string `json:"contact1_relationship"`
	Contact1Phone          *string `json:"contact1_phone"`
	Contact1IsConfidential *string `json:"contact1_is_confidential"`
	Contact2Name           *string `json:"contact2_name"`
	Contact2Relationship   *string `json:"contact2_relationship"`
	Contact2Phone          *string `json:"contact2_phone"`
	Contact2IsConfidential *string `json:"contact2_is_confidential"`
	Contact3Name           *string `json:"contact3_name"`
	Contact3Relationship   *string `json:"contact3_relationship"`
	Contact3Phone          *string `json:"contact3_phone"`
	Contact3IsConfidential *string `json:"contact3_is_confidential"`

	// 連帶保證人一資料
	Guarantor1Name           *string `json:"guarantor1_name"`
	Guarantor1NationalID     *string `json:"guarantor1_national_id"`
	Guarantor1Phone          *string `json:"guarantor1_phone"`
	Guarantor1Relationship   *string `json:"guarantor1_relationship"`
	Guarantor1IDIssueDate    *string `json:"guarantor1_id_issue_date"`
	Guarantor1IDIssueType    *string `json:"guarantor1_id_issue_type"`
	Guarantor1BirthDate      *string `json:"guarantor1_birth_date"`
	Guarantor1IDIssueCity    *string `json:"guarantor1_id_issue_city"`
	Guarantor1CurrentAddress *string `json:"guarantor1_current_address"`
	Guarantor1CurrentPhone   *string `json:"guarantor1_current_phone"`
	Guarantor1HomeCity       *string `json:"guarantor1_home_city"`
	Guarantor1HomePhone      *string `json:"guarantor1_home_phone"`
	Guarantor1CompanyName    *string `json:"guarantor1_company_name"`
	Guarantor1JobTitle       *string `json:"guarantor1_job_title"`
	Guarantor1SeniorityYear  *string `json:"guarantor1_seniority_year"`
	Guarantor1CompanyAddress *string `json:"guarantor1_company_address"`
	Guarantor1CompanyPhone   *string `json:"guarantor1_company_phone"`
	Guarantor1CompanyExt     *string `json:"guarantor1_company_ext"`
	Guarantor1MonthlySalary  *string `json:"guarantor1_monthly_salary"`

	// 連帶保證人二資料
	Guarantor2Name           *string `json:"guarantor2_name"`
	Guarantor2NationalID     *string `json:"guarantor2_national_id"`
	Guarantor2Phone          *string `json:"guarantor2_phone"`
	Guarantor2Relationship   *string `json:"guarantor2_relationship"`
	Guarantor2IDIssueDate    *string `json:"guarantor2_id_issue_date"`
	Guarantor2IDIssueType    *string `json:"guarantor2_id_issue_type"`
	Guarantor2BirthDate      *string `json:"guarantor2_birth_date"`
	Guarantor2IDIssueCity    *string `json:"guarantor2_id_issue_city"`
	Guarantor2CurrentAddress *string `json:"guarantor2_current_address"`
	Guarantor2CurrentPhone   *string `json:"guarantor2_current_phone"`
	Guarantor2HomeCity       *string `json:"guarantor2_home_city"`
	Guarantor2HomePhone      *string `json:"guarantor2_home_phone"`
	Guarantor2CompanyName    *string `json:"guarantor2_company_name"`
	Guarantor2JobTitle       *string `json:"guarantor2_job_title"`
	Guarantor2SeniorityYear  *string `json:"guarantor2_seniority_year"`
	Guarantor2CompanyAddress *string `json:"guarantor2_company_address"`
	Guarantor2CompanyPhone   *string `json:"guarantor2_company_phone"`
	Guarantor2CompanyExt     *string `json:"guarantor2_company_ext"`
	Guarantor2MonthlySalary  *string `json:"guarantor2_monthly_salary"`

	// 商品資料
	ProductPrice    *int `json:"product_price"`
	ProductQuantity *int `json:"product_quantity"`
	InstAmountDue   *int `json:"inst_amount_due"`

	// 客戶資訊
	Customer *CustomerInput `json:"customer"`
}

// UpdateCaseStatusRequest 更新案件狀態請求
type UpdateCaseStatusRequest struct {
	CaseStatus int `json:"status" binding:"required,min=0,max=10"`
}

// ApproveCaseResponse 案件核准回應
type ApproveCaseResponse struct {
	CaseSerialNumber string `json:"case_serial_number"`
	ContractID       int    `json:"contract_id"`
}

// DisbursementRequest 撥款請求
type DisbursementRequest struct {
	DisbursementDate   string  `json:"disbursement_date" binding:"required,datetime=2006-01-02"`           // 必填
	NetDisbursementAmt float64 `json:"net_disbursement_amount" binding:"required"`                         // 必填
	CMRF               float64 `json:"CMRF" binding:"required"`                                            // 必填
	ChannelCommission  float64 `json:"channel_commission" binding:"required"`                              // 必填
	CompanyRevenue     float64 `json:"company_revenue" binding:"required"`                                 // 必填
	DeductedAmt        float64 `json:"deducted_amount"`                                                    // 選填：內扣金額
	Payee1             string  `json:"payee1"`                                                             // 選填：受款人1
	RemittanceAmount1  float64 `json:"remittance_amount1"`                                                 // 選填：匯款金額1
	RemittanceDate1    string  `json:"remittance_date1,omitempty" binding:"omitempty,datetime=2006-01-02"` // 選填：匯款日期1(非必填)
	Payee2             string  `json:"payee2"`                                                             // 選填：受款人2
	RemittanceAmount2  float64 `json:"remittance_amount2"`                                                 // 選填：匯款金額2
	RemittanceDate2    string  `json:"remittance_date2,omitempty" binding:"omitempty,datetime=2006-01-02"` // 選填：匯款日期2(非必填)
}

// RepaymentScheduleItem 還款表項目
type RepaymentScheduleItem struct {
	Installment        int    `json:"installment"`
	DueDate            string `json:"due_date"`
	RemainingPrincipal int    `json:"remaining_principal"`
	AmountDue          int    `json:"amount_due"`
	Principal          int    `json:"principal"`
	Interest           int    `json:"interest"`
	LateFee            int    `json:"late_fee"`
}

// RepaymentScheduleResponse 還款表回應
type RepaymentScheduleResponse struct {
	CaseSerialNumber string                  `json:"case_serial_number"`
	TotalAmount      int                     `json:"total_amount"`
	TotalPrincipal   int                     `json:"total_principal"`
	TotalInterest    int                     `json:"total_interest"`
	Items            []RepaymentScheduleItem `json:"items"`
}

// CaseInvoiceListResponse 案件發票列表回應
type CaseInvoiceListResponse struct {
	CaseSerialNumber string              `json:"case_serial_number"`
	Total            int                 `json:"total"`
	Items            []InvoiceItemDetail `json:"items"`
}

// CreateCaseForExcelRequest Excel 匯入專用的建立案件請求 (對齊 singda-backend)
type CreateCaseForExcelRequest struct {
	CaseSerialNumber *string  `json:"case_serial_number"`
	DisbursementDate *string  `json:"disbursement_date"`
	ApproveDate      *string  `json:"approve_date"`
	DepartmentID     int      `json:"department_id"`
	SalesID          *int     `json:"sales_id"`
	StaffID          *int     `json:"staff_id"`
	ProjectID        int      `json:"project_id"`
	LoanAmount       *int     `json:"loan_amount"`
	LoanTerm         *int     `json:"loan_term"`
	InterestRate     *float64 `json:"interest_rate"`
	Guarantor1Name   *string  `json:"guarantor1_name"`
	Guarantor1Phone  *string  `json:"guarantor1_phone"`
	Guarantor2Name   *string  `json:"guarantor2_name"`
	Guarantor2Phone  *string  `json:"guarantor2_phone"`
	Guarantor3Name   *string  `json:"guarantor3_name"`
	Guarantor3Phone  *string  `json:"guarantor3_phone"`
	Guarantor4Name   *string  `json:"guarantor4_name"`
	Guarantor4Phone  *string  `json:"guarantor4_phone"`
	Contact1Name     *string  `json:"contact1_name"`
	Contact1Phone    *string  `json:"contact1_phone"`
	Contact2Name     *string  `json:"contact2_name"`
	Contact2Phone    *string  `json:"contact2_phone"`
	Contact3Name     *string  `json:"contact3_name"`
	Contact3Phone    *string  `json:"contact3_phone"`
	Contact4Name     *string  `json:"contact4_name"`
	Contact4Phone    *string  `json:"contact4_phone"`
	// 撥款相關欄位
	CMRF                  *float64 `json:"cmrf"`
	NetDisbursementAmount *float64 `json:"net_disbursement_amount"` // 內扣金額
	CompanyRevenue        *float64 `json:"company_revenue"`
	ChannelCommission     *float64 `json:"channel_commission"`
	Payee1                *string  `json:"payee1"`
	RemittanceAmount1     *float64 `json:"remittance_amount1"`
	RemittanceDate1       *string  `json:"remittance_date1"`
	Payee2                *string  `json:"payee2"`
	RemittanceAmount2     *float64 `json:"remittance_amount2"`
	RemittanceDate2       *string  `json:"remittance_date2"`
	CaseStatus            *int     `json:"case_status"`
	// 客戶資料
	Customer CustomerForExcel `json:"customer"`
}

// CustomerForExcel Excel 匯入專用的客戶資料
type CustomerForExcel struct {
	Name             string  `json:"name"`
	NationalIDNumber string  `json:"national_id_number"`
	Email            *string `json:"email"`
	AvatarURL        *string `json:"avatar_url"`
	IDType           string  `json:"id_type"` // "1": 身分證, "2": 居留證, "3": 護照
	BirthDate        *string `json:"birth_date"`
	MobilePhone      *string `json:"mobile_phone"`
	HomePhone        *string `json:"home_phone"`
	HouseholdPhone   *string `json:"household_phone"`
	HomeAddress      *string `json:"home_address"`
	HouseholdAddress *string `json:"household_address"`
	CompanyName      *string `json:"company_name"`
	JobTitle         *string `json:"job_title"`
	AnnualIncome     *int    `json:"annual_income"`
	MonthlyIncome    *int    `json:"monthly_income"`
	CompanyPhone     *string `json:"company_phone"`
	CompanyAddress   *string `json:"company_address"`
}
