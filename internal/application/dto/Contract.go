package dto

// ContractDetailResponse 合約詳情回應 - 完全仿照 singda-backend
type ContractDetailResponse struct {
	IsSigned        bool                   `json:"is_signed"`
	Signatory       SignatoryResponse      `json:"signatory"`
	Deed            DeedResponse           `json:"deed"`
	SignatureImages map[string]interface{} `json:"signature_images"`
	Contacts        interface{}            `json:"contact"`
	CaseID          int                    `json:"case_id"`
}

// SignatoryResponse 簽約人資訊 - 只返回 singda 格式中的字段
type SignatoryResponse struct {
	CustomerID          int    `json:"customer_id"`
	Name                string `json:"name"`
	NationalIDNumber    string `json:"national_id_number"`
	IDType              string `json:"id_type"`
	MobilePhone         string `json:"mobile_phone"`
	RegistrationAddress string `json:"registration_address"`
	CurrentAddress      string `json:"current_address"`
	RegAddrPhone        string `json:"reg_addr_phone"`
	CurrentAddrPhone    string `json:"current_addr_phone"`
	CompanyName         string `json:"company_name"`
	JobTitle            string `json:"job_title"`
	AnnualIncome        int    `json:"annual_income"`
	MonthlyIncome       int    `json:"monthly_income"`
	CompanyAddress      string `json:"company_address"`
	CompanyPhone        string `json:"company_phone"`
}

// DeedResponse 契約資訊 - 只返回 singda 格式中的字段
type DeedResponse struct {
	ProductName      string `json:"product_name"`
	TotalInstallment int    `json:"total_installment"`
	InstAmountDue    int    `json:"inst_amount_due"`
}

// ContactResponse 聯絡人資訊
type ContactResponse struct {
	ID               int    `json:"id"`
	ContractID       int    `json:"contract_id"`
	ContactName      string `json:"contact_name"`
	Relationship     string `json:"relationship"`
	CurrentAddrPhone string `json:"current_addr_phone"`
	MobilePhone      string `json:"mobile_phone"`
}

// SignatureImages 簽名圖片
type SignatureImages struct {
	ApplicantImg         string `json:"applicant_img"`
	CoGuarantorImg       string `json:"co_guarantor_img"`
	ContractConfirmerImg string `json:"contract_confirmer_img"`
	InvoiceIssuerImg     string `json:"invoice_issuer_img"`
	InvoiceGuarantorImg  string `json:"invoice_guarantor_img"`
	Applicant2Img        string `json:"applicant2_img"`
	CoGuarantor2Img      string `json:"co_guarantor2_img"`
}

// CreateContractRequest 建立合約請求
type CreateContractRequest struct {
	Signatory      SignatoryInput  `json:"signatory" binding:"required"`
	Deed           DeedInput       `json:"deed"`
	SignatureImage SignatureImages `json:"signature_images"`
	Contacts       []ContactInput  `json:"contact"`
}

// SignatoryInput 簽約人輸入
type SignatoryInput struct {
	CustomerID          int     `json:"customer_id" binding:"required"`
	Name                string  `json:"name" binding:"required"`
	NationalIDNumber    string  `json:"national_id_number" binding:"required"`
	IDType              *string `json:"id_type,omitempty"`
	BirthDate           *string `json:"birth_date,omitempty"`
	MobilePhone         *string `json:"mobile_phone,omitempty"`
	RegistrationAddress *string `json:"registration_address,omitempty"`
	CurrentAddress      *string `json:"current_address,omitempty"`
	RegAddrPhone        *string `json:"reg_addr_phone,omitempty"`
	CurrentAddrPhone    *string `json:"current_addr_phone,omitempty"`
	CompanyName         *string `json:"company_name,omitempty"`
	JobTitle            *string `json:"job_title,omitempty"`
	AnnualIncome        *int    `json:"annual_income,omitempty"`
	MonthlyIncome       *int    `json:"monthly_income,omitempty"`
	CompanyAddress      *string `json:"company_address,omitempty"`
	CompanyPhone        *string `json:"company_phone,omitempty"`
	HomePhone           *string `json:"home_phone,omitempty"`
	HouseholdPhone      *string `json:"household_phone,omitempty"`
}

// DeedInput 契約輸入
type DeedInput struct {
	ProductName      *string `json:"product_name,omitempty"`
	StoreName        *string `json:"store_name,omitempty"`
	StoreFax         *string `json:"store_fax,omitempty"`
	TotalInstallment *int    `json:"total_installment,omitempty"`
	InstAmountDue    *int    `json:"inst_amount_due,omitempty"`
	TotalAmount      *int    `json:"total_amount,omitempty"`
	StorePhoneNum    *string `json:"store_phone_num,omitempty"`
	SalesName        *string `json:"sales_name,omitempty"`
}

// ContactInput 聯絡人輸入
type ContactInput struct {
	ContactName      string  `json:"contact_name" binding:"required"`
	Relationship     *string `json:"relationship,omitempty"`
	CurrentAddrPhone *string `json:"current_addr_phone,omitempty"`
	MobilePhone      *string `json:"mobile_phone,omitempty"`
}

// SignContractRequest 簽署合約請求
type SignContractRequest struct {
	ApplicantImg         string `json:"applicant" binding:"required"`
	CoGuarantorImg       string `json:"co_guarantor" binding:"required"`
	ContractConfirmerImg string `json:"contract_confirmer" binding:"required"`
	InvoiceIssuerImg     string `json:"invoice_issuer" binding:"required"`
	InvoiceGuarantorImg  string `json:"invoice_guarantor" binding:"required"`
	Applicant2Img        string `json:"applicant2" binding:"required"`
	CoGuarantor2Img      string `json:"co_guarantor2" binding:"required"`
}

// ContractCreateResult 建立合約結果
type ContractCreateResult struct {
	ContractID int `json:"contract_id"`
}
