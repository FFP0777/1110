package dto

type CreateDepartmentReq struct {
	Code             string `json:"code"`
	DeptName         string `json:"dept_name" binding:"required"`
	StoreName        string `json:"store_name"`
	StorePhone       string `json:"store_phone"`
	StoreFax         string `json:"store_fax"`
	TaxID            string `json:"tax_id"`
	SelfDisbursement bool   `json:"self_disbursement"`
}

type UpdateDepartmentReq struct {
	Code             *string `json:"code,omitempty"`
	DeptName         *string `json:"dept_name,omitempty"`
	StoreName        *string `json:"store_name,omitempty"`
	StorePhone       *string `json:"store_phone,omitempty"`
	StoreFax         *string `json:"store_fax,omitempty"`
	TaxID            *string `json:"tax_id,omitempty"`
	SelfDisbursement *bool   `json:"self_disbursement,omitempty"`
}

type AssignDepartmentStaffReq struct {
	DepartmentID int `json:"department_id" binding:"required"`
	StaffID      int `json:"staff_id" binding:"required"`
}

// DepartmentResponse 單筆
type DepartmentResponse struct {
	ID               int    `json:"dept_id"`
	Code             string `json:"code"`
	DeptName         string `json:"dept_name"`
	StoreName        string `json:"store_name"`
	StorePhone       string `json:"store_phone"`
	StoreFax         string `json:"store_fax"`
	TaxID            string `json:"tax_id"`
	SelfDisbursement bool   `json:"self_disbursement"`
}

// DepartmentListResponse 分頁回傳
type DepartmentListResponse struct {
	Total int                  `json:"total"`
	Items []DepartmentResponse `json:"items"`
}
