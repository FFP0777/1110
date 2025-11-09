package handlers

import (
	"lightpay-backend/internal/application/dto"
	"lightpay-backend/internal/application/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ProjectHandler struct {
	projectService *service.ProjectService
}

func NewProjectHandler(projectService *service.ProjectService) *ProjectHandler {
	return &ProjectHandler{
		projectService: projectService,
	}
}

// GetProjectList 取得專案列表 GET /api/v1/projects
func (h *ProjectHandler) GetProjectList(c *gin.Context) {
	list, err := h.projectService.QueryProjectList(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50001,
			Message: "無法取得帳單列表",
			Errors:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		// Message: "查詢成功",
		Data: list,
	})
}

// CreateProject 創建專案 POST /api/v1/projects
func (h *ProjectHandler) CreateProject(c *gin.Context) {
	var req dto.CreateProjectReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40001,
			Message: "參數錯誤",
			Errors:  err.Error(),
		})
		return
	}

	projectID, err := h.projectService.CreateProject(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50001,
			Message: "無法建立專案",
			Errors:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, dto.SuccessResponse{
		Code:    201,
		Message: "專案建立成功",
		Data: gin.H{
			"id": projectID,
		},
	})
}

// DeleteProject 刪除專案 DELETE /api/v1/projects/:projId
func (h *ProjectHandler) DeleteProject(c *gin.Context) {
	projIDStr := c.Param("projId")
	projID, err := strconv.Atoi(projIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40001,
			Message: "projId 格式錯誤",
			Errors:  err.Error(),
		})
		return
	}

	if err := h.projectService.DeleteProject(c.Request.Context(), projID); err != nil {
		// 檢查是否為找不到專案的錯誤
		if err.Error() == "找不到要刪除的專案" {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{
				Code:    40401,
				Message: "找不到要刪除的專案",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50001,
			Message: "刪除專案失敗",
			Errors:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Code:    200,
		Message: "刪除成功",
		Data:    gin.H{"proj_id": projID},
	})
}
