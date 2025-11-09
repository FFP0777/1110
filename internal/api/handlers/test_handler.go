package handlers

import (
	"net/http"

	"lightpay-backend/internal/domain/repositories"

	"github.com/gin-gonic/gin"
)

// TestHandler 測試相關的 handler
type TestHandler struct {
	repo repositories.DatabaseRepo
}

// NewTestHandler 建立新的 TestHandler
func NewTestHandler(repo repositories.DatabaseRepo) *TestHandler {
	return &TestHandler{
		repo: repo,
	}
}

// ClearTestData 清空測試資料，僅供測試環境使用
// POST /api/v1/operate1
// @Summary 清空測試資料
// @Description 清空 invoice、cases、customer 等測試資料，僅供測試環境使用
// @Tags Test
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "清空成功"
// @Router /api/v1/operate1 [post]
func (h *TestHandler) ClearTestData() gin.HandlerFunc {
	return func(c *gin.Context) {
		result, err := h.repo.ClearTestData(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    50000,
				"message": "清空資料失敗",
				"error":   err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"code":    200,
			"message": "成功清空測試資料",
			"data": gin.H{
				"deleted_records": result,
			},
		})
	}
}
