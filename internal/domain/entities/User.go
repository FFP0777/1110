package entities

type User struct {
	ID            uint    `json:"id" db:"id"`
	Email         *string `json:"email,omitempty" db:"email"`
	Phone         *string `json:"phone,omitempty" db:"phone"`
	Name          string  `json:"name" db:"name"`
	Birthday      *string `json:"birthday,omitempty" db:"birthday"`
	Gender        *string `json:"gender,omitempty" db:"gender"`
	Country       *string `json:"country,omitempty" db:"country"`
	AvatarURL     *string `json:"avatar_url,omitempty" db:"avatar_url"`
	BackgroundURL *string `json:"background_url,omitempty" db:"background_url"`
	PasswordHash  []byte  `json:"password_hash,omitempty" db:"password_hash"`
}
