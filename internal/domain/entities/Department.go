package entities

import "time"

type Department struct {
	ID           int       `json:"id" db:"id"`
	Name         string    `json:"name" db:"name"`
	Division     *string   `json:"division,omitempty" db:"division"`
	ProjectID    int       `json:"project_id" db:"project_id"`
	TimeAdded    time.Time `json:"time_added" db:"time_added"`
	TimeModified time.Time `json:"time_modified" db:"time_modified"`
	Staffs       []Staff   `json:"staffs,omitempty"`
	StaffCount   int       `json:"staff_count"`
}

type DepartmentStaff struct {
	ID           int       `json:"id" db:"id"`
	StaffID      int       `json:"staff_id" db:"staff_id"`
	DepartmentID int       `json:"department_id" db:"department_id"`
	TimeAdded    time.Time `json:"time_added" db:"time_added"`
	TimeModified time.Time `json:"time_modified" db:"time_modified"`
}
