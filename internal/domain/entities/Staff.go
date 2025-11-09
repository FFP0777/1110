package entities

type Staff struct {
	ID            uint    `json:"id" db:"id"`
	StaffNo       string  `json:"staff_no,omitempty" db:"staff_no"`
	Email         string  `json:"email" db:"email"`
	Phone         string  `json:"phone" db:"phone"`
	Name          string  `json:"name" db:"name"`
	Birthday      *string `json:"birthday,omitempty"`
	Gender        *string `json:"gender,omitempty"`
	Country       *string `json:"country,omitempty"`
	AvatarURL     *string `json:"avatar_url,omitempty" db:"avatar_url"`
	BackgroundURL *string `json:"background_url,omitempty" db:"background_url"`
	PasswordHash  []byte  `json:"password_hash,omitempty" db:"password_hash"`
}
