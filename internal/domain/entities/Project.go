package entities

import "time"

type Project struct {
	ID           int       `json:"id" db:"id"`
	Name         string    `json:"name" db:"name"`
	Description  *string   `json:"description,omitempty" db:"description"`
	TimeAdded    time.Time `json:"time_added" db:"time_added"`
	TimeModified time.Time `json:"time_modified" db:"time_modified"`
	Staffs       []Staff   `json:"staffs,omitempty"`
}
