package handlers

import (
	"lightpay-backend/internal/application/dto"
	"lightpay-backend/internal/application/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ContractHandler struct {
	service *service.ContractService
}

func NewContractHandler(service *service.ContractService) *ContractHandler {
	return &ContractHandler{
		service: service,
	}
}

// GetContractDetail 獲取合約詳情
// GET /api/v1/contract/:contractId
func (h *ContractHandler) GetContractDetail(c *gin.Context) {
	// 1. 讀取路由參數
	idStr := c.Param("contractId")
	contractID, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "contractId 格式錯誤",
		})
		return
	}

	// 2. 呼叫 Service
	detail, exists, err := h.service.GetContractByID(contractID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "查詢失敗",
			"error":   err.Error(),
		})
		return
	}

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "找不到該合約",
		})
		return
	}

	// 3. 回傳
	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "取得合約詳情成功",
		"data":    detail,
	})
}

// CreateContract 建立合約
// POST /api/v1/contract
func (h *ContractHandler) CreateContract(c *gin.Context) {
	var req dto.CreateContractRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    40001,
			"message": "參數錯誤",
			"errors":  err.Error(),
		})
		return
	}

	// 呼叫 Service
	contractID, err := h.service.CreateContract(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    50001,
			"message": "無法建立合約",
			"errors":  err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"code":    201,
		"message": "合約建立成功",
		"data":    gin.H{"contract_id": contractID},
	})
}

// SignContract 簽署合約
// POST /api/v1/contract/:contractId/sign
func (h *ContractHandler) SignContract(c *gin.Context) {
	// 1. 解析 URL 中的 contractId
	idStr := c.Param("contractId")
	contractID, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    40001,
			"message": "contractId 格式錯誤",
			"errors":  err.Error(),
		})
		return
	}

	// 2. 綁定 JSON 輸入
	var req dto.SignContractRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    40002,
			"message": "請提供完整的簽名圖片 URL",
			"errors":  err.Error(),
		})
		return
	}

	// 3. 取得 Authorization header（用於呼叫外部服務）
	authHeader := c.GetHeader("Authorization")

	// 4. 呼叫 Service 進行簽約
	err = h.service.SignContract(contractID, &req, authHeader)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    50001,
			"message": "簽約處理失敗",
			"errors":  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "簽約成功",
	})
}

// SignCaseHandler 從 Signit 回調更新案件簽約狀態
// PUT /api/v1/contracts/:contractId/sign
func (h *ContractHandler) SignCaseHandler(c *gin.Context) {
	// 1. 解析路由參數 contractId
	idStr := c.Param("contractId")
	contractID, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    40001,
			"message": "contractId 格式錯誤",
			"errors":  err.Error(),
		})
		return
	}

	// 2. 呼叫 Service 更新案件狀態為已簽約
	err = h.service.SignCaseByContractID(contractID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    40401,
			"message": "找不到對應的案件或已簽約",
			"errors":  err.Error(),
		})
		return
	}

	// 3. 回傳成功
	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "案件簽約完成",
		"data":    gin.H{"contract_id": contractID},
	})
}
