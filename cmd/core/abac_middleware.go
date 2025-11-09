package main

import (
	"fmt"
	"log"
	"net/http"
	"lightpay-backend/internal/application/dto"
	"lightpay-backend/internal/domain/repositories"

	"github.com/gin-gonic/gin"
)

// ABACMiddleware 基於屬性的訪問控制中間件
type ABACMiddleware struct {
	repo repositories.DatabaseRepo
}

// NewABACMiddleware 創建新的 ABAC 中間件實例
func NewABACMiddleware(repo repositories.DatabaseRepo) *ABACMiddleware {
	return &ABACMiddleware{
		repo: repo,
	}
}

// RequireAbacAllPermissions 檢查用戶是否對指定資源具有所有必需的權限
// 使用方式: RequireAbacAllPermissions(string(entities.ResourceStaff), string(entities.RolePermissionRead), string(entities.RolePermissionCreate))
func (m *ABACMiddleware) RequireAbacAllPermissions(resource string, requiredPermissions ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		log.Printf("=== ABAC權限檢查開始 ===")
		log.Printf("RequireAbacAllPermissions: 資源: %s", resource)
		log.Printf("RequireAbacAllPermissions: 需要的權限: %v", requiredPermissions)
		log.Printf("RequireAbacAllPermissions: 請求路徑: %s", c.Request.URL.Path)
		log.Printf("RequireAbacAllPermissions: 請求方法: %s", c.Request.Method)

		// 1. 從 context 獲取用戶信息
		staffIDRaw, staffExists := c.Get("staff_id")
		if !staffExists {
			log.Printf("RequireAbacAllPermissions: ❌ 無法獲取staff_id")
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{
				Code:    40101,
				Message: "未認證用戶",
				Errors:  "無法獲取用戶信息",
			})
			return
		}

		// 轉換 staffID 為 int
		var staffID int
		switch v := staffIDRaw.(type) {
		case int:
			staffID = v
		case float64:
			staffID = int(v)
		case int64:
			staffID = int(v)
		default:
			log.Printf("RequireAbacAllPermissions: ❌ staffID類型轉換失敗: %T", staffIDRaw)
			c.AbortWithStatusJSON(http.StatusInternalServerError, dto.ErrorResponse{
				Code:    50001,
				Message: "系統錯誤",
				Errors:  "用戶ID格式錯誤",
			})
			return
		}

		log.Printf("RequireAbacAllPermissions: ✓ staffID=%d", staffID)

		// 2. 從資料庫查詢用戶的 ABAC 策略
		log.Printf("RequireAbacAllPermissions: === 查詢用戶ABAC策略 ===")
		userPolicies, err := m.repo.GetUserAbacPolicies(c.Request.Context(), staffID)
		if err != nil {
			log.Printf("RequireAbacAllPermissions: ❌ 查詢ABAC策略失敗: %v", err)
			c.AbortWithStatusJSON(http.StatusInternalServerError, dto.ErrorResponse{
				Code:    50002,
				Message: "權限查詢失敗",
				Errors:  err.Error(),
			})
			return
		}

		log.Printf("RequireAbacAllPermissions: ✓ 成功查詢到用戶策略，資源數量: %d", len(userPolicies))

		// 3. 檢查指定資源的權限
		resourcePolicy, resourceExists := userPolicies[resource]
		if !resourceExists {
			log.Printf("RequireAbacAllPermissions: ❌ 用戶沒有資源 '%s' 的任何權限", resource)
			c.AbortWithStatusJSON(http.StatusForbidden, dto.ErrorResponse{
				Code:    40305,
				Message: "權限不足",
				Errors:  fmt.Sprintf("無權訪問資源: %s", resource),
			})
			return
		}

		log.Printf("RequireAbacAllPermissions: ✓ 找到資源 '%s' 的權限策略", resource)
		log.Printf("RequireAbacAllPermissions: Target: %s, Actions: %v", resourcePolicy.Target, resourcePolicy.Actions)

		// 4. 檢查是否具有所有必需的權限
		log.Printf("RequireAbacAllPermissions: === 開始檢查具體權限 ===")

		// 收集所有可用的權限
		availablePermissions := make(map[string]bool)
		for _, action := range resourcePolicy.Actions {
			availablePermissions[action] = true
			log.Printf("RequireAbacAllPermissions: 可用權限: %s (target: %s)", action, resourcePolicy.Target)
		}

		log.Printf("RequireAbacAllPermissions: 用戶對資源 '%s' 的所有權限: %v", resource, getKeys(availablePermissions))

		// 檢查是否具有所有必需的權限
		missingPermissions := []string{}
		for _, requiredPerm := range requiredPermissions {
			if !availablePermissions[requiredPerm] {
				missingPermissions = append(missingPermissions, requiredPerm)
				log.Printf("RequireAbacAllPermissions: ❌ 缺少權限: %s", requiredPerm)
			} else {
				log.Printf("RequireAbacAllPermissions: ✓ 具有權限: %s", requiredPerm)
			}
		}

		if len(missingPermissions) > 0 {
			log.Printf("RequireAbacAllPermissions: ❌ ABAC權限檢查失敗")
			log.Printf("RequireAbacAllPermissions: 缺少的權限: %v", missingPermissions)

			c.AbortWithStatusJSON(http.StatusForbidden, dto.ErrorResponse{
				Code:    40306,
				Message: "權限不足",
				Errors:  fmt.Sprintf("缺少以下權限: %v", missingPermissions),
			})
			return
		}

		log.Printf("RequireAbacAllPermissions: ✅ ABAC權限檢查通過")
		log.Printf("RequireAbacAllPermissions: 資源: %s, 需要: %v, 具有: %v",
			resource, requiredPermissions, getKeys(availablePermissions))
		log.Printf("=== ABAC權限檢查結束 ===\n")

		// 繼續處理請求
		c.Next()
	}
}

// RequireAbacAnyPermission 檢查用戶是否對指定資源具有任意一個權限
func (m *ABACMiddleware) RequireAbacAnyPermission(resource string, requiredPermissions ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		log.Printf("=== ABAC任意權限檢查開始 ===")
		log.Printf("RequireAbacAnyPermission: 資源: %s", resource)
		log.Printf("RequireAbacAnyPermission: 需要的權限(任一): %v", requiredPermissions)

		// 1. 從 context 獲取用戶信息
		staffIDRaw, staffExists := c.Get("staff_id")
		if !staffExists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{
				Code:    40101,
				Message: "未認證用戶",
			})
			return
		}

		var staffID int
		switch v := staffIDRaw.(type) {
		case int:
			staffID = v
		case float64:
			staffID = int(v)
		default:
			c.AbortWithStatusJSON(http.StatusInternalServerError, dto.ErrorResponse{
				Code:    50001,
				Message: "系統錯誤",
			})
			return
		}

		// 2. 查詢用戶的 ABAC 策略
		userPolicies, err := m.repo.GetUserAbacPolicies(c.Request.Context(), staffID)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, dto.ErrorResponse{
				Code:    50002,
				Message: "權限查詢失敗",
			})
			return
		}

		// 3. 檢查指定資源的權限
		resourcePolicy, resourceExists := userPolicies[resource]
		if !resourceExists {
			c.AbortWithStatusJSON(http.StatusForbidden, dto.ErrorResponse{
				Code:    40305,
				Message: "權限不足",
			})
			return
		}

		// 4. 收集所有可用的權限
		availablePermissions := make(map[string]bool)
		for _, action := range resourcePolicy.Actions {
			availablePermissions[action] = true
		} // 5. 檢查是否具有任意一個必需的權限
		hasAnyPermission := false
		for _, requiredPerm := range requiredPermissions {
			if availablePermissions[requiredPerm] {
				hasAnyPermission = true
				log.Printf("RequireAbacAnyPermission: ✓ 找到匹配權限: %s", requiredPerm)
				break
			}
		}

		if !hasAnyPermission {
			log.Printf("RequireAbacAnyPermission: ❌ 權限檢查失敗，需要: %v", requiredPermissions)
			c.AbortWithStatusJSON(http.StatusForbidden, dto.ErrorResponse{
				Code:    40306,
				Message: "權限不足",
				Errors:  fmt.Sprintf("需要以下任意權限: %v", requiredPermissions),
			})
			return
		}

		log.Printf("RequireAbacAnyPermission: ✅ 權限檢查通過")
		log.Printf("=== ABAC任意權限檢查結束 ===\n")
		c.Next()
	}
}

// HasAbacPermission 檢查用戶是否對指定資源具有特定權限（非中間件，可在 handler 中調用）
func (m *ABACMiddleware) HasAbacPermission(c *gin.Context, resource string, permission string) bool {
	staffIDRaw, staffExists := c.Get("staff_id")
	if !staffExists {
		return false
	}

	var staffID int
	switch v := staffIDRaw.(type) {
	case int:
		staffID = v
	case float64:
		staffID = int(v)
	default:
		return false
	}

	userPolicies, err := m.repo.GetUserAbacPolicies(c.Request.Context(), staffID)
	if err != nil {
		return false
	}

	resourcePolicy, resourceExists := userPolicies[resource]
	if !resourceExists {
		return false
	}

	for _, action := range resourcePolicy.Actions {
		if action == permission {
			return true
		}
	}

	return false
}

// getKeys 輔助函數：獲取 map 的所有 key
func getKeys(m map[string]bool) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
