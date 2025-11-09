package entities

import "time"

// Customer 客戶實體
type Customer struct {
	ID               int       `json:"customer_id" db:"id"`
	Name             string    `json:"name" db:"name"`
	NationalIDNumber string    `json:"national_id_number" db:"national_id_number"`
	IDType           string    `json:"id_type" db:"id_type"` // ROC, ARC, Passport
	BirthDate        *string   `json:"birth_date,omitempty" db:"birth_date"`
	MobilePhone      *string   `json:"mobile_phone,omitempty" db:"mobile_phone"`
	HomePhone        *string   `json:"home_phone,omitempty" db:"home_phone"`
	HouseholdPhone   *string   `json:"household_phone,omitempty" db:"household_phone"`
	HomeAddress      *string   `json:"home_address,omitempty" db:"home_address"`
	HouseholdAddress *string   `json:"household_address,omitempty" db:"household_address"`
	Email            *string   `json:"email,omitempty" db:"email"`
	CompanyName      *string   `json:"company_name,omitempty" db:"company_name"`
	JobTitle         *string   `json:"job_title,omitempty" db:"job_title"`
	AnnualIncome     *float64  `json:"annual_income,omitempty" db:"annual_income"`
	MonthlyIncome    *float64  `json:"monthly_income,omitempty" db:"monthly_income"`
	CompanyPhone     *string   `json:"company_phone,omitempty" db:"company_phone"`
	CompanyAddress   *string   `json:"company_address,omitempty" db:"company_address"`
	AvatarURL        *string   `json:"avatar_url,omitempty" db:"avatar_url"`
	PasswordHash     []byte    `json:"password_hash,omitempty" db:"password_hash"` // []byte 會自動轉成 base64
	CurrentAddress   *string   `json:"current_address,omitempty" db:"current_address"`
	TimeAdded        time.Time `json:"time_added" db:"time_added"`
	TimeModified     time.Time `json:"time_modified" db:"time_modified"`
}
