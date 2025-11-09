package dto

// UpdateStaffReq 更新員工請求 - 完全對齐 singda-backend
type UpdateStaffReq struct {
	StaffNo   string `json:"staff_no" binding:"required"`
	StaffName string `json:"staff_name" binding:"required"`
	DeptID    int    `json:"dept_id" binding:"required"`
	RoleID    int    `json:"role_id" binding:"required,gt=0"`
	Phone     string `json:"phone"`
	Email     string `json:"email"`
	AvatarURL string `json:"avatar_url"`
}

// StaffListResponse 用於封裝分頁後的員工列表
type StaffListResponse struct {
	Total int             `json:"total"`
	Items []StaffResponse `json:"items"`
}

type StaffResponse struct {
	ID             int     `json:"id"`
	StaffNo        string  `json:"staff_no"`
	StaffName      string  `json:"staff_name"`
	Department     *int    `json:"dept_id,omitempty"`
	DepartmentName *string `json:"dept_name,omitempty"`
	RoleID         int     `json:"role_id"`
	RoleName       string  `json:"role_name"`
	Email          *string `json:"email,omitempty"`
	Phone          string  `json:"phone,omitempty"`
	PasswordHash   string  `json:"-"` // 不序列化到 JSON，僅供內部認證使用
}

type StaffDetailResponse struct {
	ID           int    `json:"id"`
	StaffNo      string `json:"staff_no"`
	StaffName    string `json:"staff_name"`
	DepartmentID *int   `json:"dept_id,omitempty"`
	RoleID       int    `json:"role_id"`
	RoleName     string `json:"-"`
	Phone        string `json:"phone"`
	Email        string `json:"email,omitempty"`
	AvatarURL    string `json:"avatar_url,omitempty"`
}
