package dto

// CustomerListResponse 客戶列表回應
type CustomerListResponse struct {
	Total int                `json:"total"`
	Items []CustomerResponse `json:"items"`
}

// CustomerResponse 客戶回應
type CustomerResponse struct {
	ID               int      `json:"customer_id"`
	Name             string   `json:"name"`
	NationalIDNumber string   `json:"national_id_number"`
	IDType           string   `json:"id_type"`
	BirthDate        *string  `json:"birth_date,omitempty"`
	MobilePhone      *string  `json:"mobile_phone,omitempty"`
	HomePhone        *string  `json:"home_phone,omitempty"`
	HouseholdPhone   *string  `json:"household_phone,omitempty"`
	HomeAddress      *string  `json:"home_address,omitempty"`
	HouseholdAddress *string  `json:"household_address,omitempty"`
	Email            *string  `json:"email,omitempty"`
	CompanyName      *string  `json:"company_name,omitempty"`
	JobTitle         *string  `json:"job_title,omitempty"`
	AnnualIncome     *float64 `json:"annual_income,omitempty"`
	MonthlyIncome    *float64 `json:"monthly_income,omitempty"`
	CompanyPhone     *string  `json:"company_phone,omitempty"`
	CompanyAddress   *string  `json:"company_address,omitempty"`
	AvatarURL        *string  `json:"avatar_url,omitempty"`
	CurrentAddress   *string  `json:"current_address,omitempty"`
}

// CustomerAuthResponse 客戶認證回應（包含密碼雜湊）
type CustomerAuthResponse struct {
	ID               int     `json:"id"`
	Name             string  `json:"name"`
	NationalIDNumber string  `json:"national_id_number"`
	MobilePhone      *string `json:"mobile_phone,omitempty"`
	PasswordHash     string  `json:"-"` // 不序列化，僅供內部認證使用
}

// CreateCustomerRequest 創建客戶請求
type CreateCustomerRequest struct {
	Name             string   `json:"name" binding:"required"`
	NationalIDNumber string   `json:"national_id_number" binding:"required"`
	IDType           string   `json:"id_type" binding:"required"`
	BirthDate        *string  `json:"birth_date,omitempty"`
	MobilePhone      *string  `json:"mobile_phone,omitempty"`
	HomePhone        *string  `json:"home_phone,omitempty"`
	HouseholdPhone   *string  `json:"household_phone,omitempty"`
	HomeAddress      *string  `json:"home_address,omitempty"`
	HouseholdAddress *string  `json:"household_address,omitempty"`
	Email            *string  `json:"email,omitempty"`
	CompanyName      *string  `json:"company_name,omitempty"`
	JobTitle         *string  `json:"job_title,omitempty"`
	AnnualIncome     *float64 `json:"annual_income,omitempty"`
	MonthlyIncome    *float64 `json:"monthly_income,omitempty"`
	CompanyPhone     *string  `json:"company_phone,omitempty"`
	CompanyAddress   *string  `json:"company_address,omitempty"`
	CurrentAddress   *string  `json:"current_address,omitempty"`
}

// UpdateCustomerRequest 更新客戶請求
type UpdateCustomerRequest struct {
	Name             *string  `json:"name,omitempty"`
	BirthDate        *string  `json:"birth_date,omitempty"`
	MobilePhone      *string  `json:"mobile_phone,omitempty"`
	HomePhone        *string  `json:"home_phone,omitempty"`
	HouseholdPhone   *string  `json:"household_phone,omitempty"`
	HomeAddress      *string  `json:"home_address,omitempty"`
	HouseholdAddress *string  `json:"household_address,omitempty"`
	Email            *string  `json:"email,omitempty"`
	CompanyName      *string  `json:"company_name,omitempty"`
	JobTitle         *string  `json:"job_title,omitempty"`
	AnnualIncome     *float64 `json:"annual_income,omitempty"`
	MonthlyIncome    *float64 `json:"monthly_income,omitempty"`
	CompanyPhone     *string  `json:"company_phone,omitempty"`
	CompanyAddress   *string  `json:"company_address,omitempty"`
	CurrentAddress   *string  `json:"current_address,omitempty"`
}
