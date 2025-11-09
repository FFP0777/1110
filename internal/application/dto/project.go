package dto

type CreateProjectReq struct {
	Name        string  `json:"proj_name" binding:"required"`
	Description *string `json:"description,omitempty"`
}

type UpdateProjectReq struct {
	Name        string  `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
}

// ProjectListResponse 分頁回傳
type ProjectListResponse struct {
	Total int               `json:"total"`
	Items []ProjectResponse `json:"items"`
}

type ProjectResponse struct {
	ID          int    `json:"proj_id"`
	ProjectName string `json:"proj_name"`
}
