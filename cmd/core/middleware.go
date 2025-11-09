package main

import (
	"fmt"
	"log"
	"net/http"
	"lightpay-backend/internal/api/handlers"
	"lightpay-backend/internal/application/dto"
	"lightpay-backend/internal/domain/entities"
	"lightpay-backend/internal/domain/repositories"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// Middleware 中介軟體結構
type Middleware struct {
	jwtConfig *handlers.JWTConfig
	repo      repositories.DatabaseRepo
}

// NewMiddleware 創建新的中介軟體
func NewMiddleware(jwtConfig *handlers.JWTConfig, repo repositories.DatabaseRepo) *Middleware {
	return &Middleware{
		jwtConfig: jwtConfig,
		repo:      repo,
	}
}

// AuthMiddleware JWT 認證中介軟體
func (m *Middleware) AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 取得並驗證 Authorization 標頭
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{
				Code:    40101,
				Message: "缺少 Authorization header",
			})
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{
				Code:    40102,
				Message: "Authorization 格式錯誤",
			})
			return
		}
		tokenStr := parts[1]

		// 2. 解析並驗證 JWT
		token, err := jwt.ParseWithClaims(tokenStr, jwt.MapClaims{}, func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
			}
			return []byte(m.jwtConfig.Secret), nil
		})
		if err != nil {
			if strings.Contains(err.Error(), "expired") {
				c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{
					Code:    40104,
					Message: "Token 已過期",
					Errors:  err.Error(),
				})
				return
			}
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{
				Code:    40103,
				Message: "無效的 Token",
				Errors:  err.Error(),
			})
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{
				Code:    40103,
				Message: "無效的 Token claims",
			})
			return
		}

		// 3. 檢查過期時間
		exp, ok := claims["exp"].(float64)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{
				Code:    40105,
				Message: "Token 缺少 exp 欄位",
			})
			return
		}
		if int64(exp) < time.Now().Unix() {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{
				Code:    40104,
				Message: "Token 已過期",
			})
			return
		}

		// 4. 提取 staff_id (從 customer_id 欄位讀取，與外部服務保持一致)
		var staffID int
		if staffIDFloat, ok := claims["customer_id"].(float64); ok {
			staffID = int(staffIDFloat)
		} else if staffIDInt, ok := claims["customer_id"].(int); ok {
			staffID = staffIDInt
		} else {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{
				Code:    40105,
				Message: "Token 缺少 customer_id (staff_id)",
			})
			return
		}

		// 5. 提取角色信息
		var userRoles []entities.Role
		if rolesInterface, exists := claims["roles"]; exists {
			if roleSlice, ok := rolesInterface.([]interface{}); ok {
				for _, roleInterface := range roleSlice {
					if roleMap, ok := roleInterface.(map[string]interface{}); ok {
						role := entities.Role{}

						// 提取 role_id
						if idFloat, ok := roleMap["role_id"].(float64); ok {
							role.ID = int(idFloat)
						} else if idInt, ok := roleMap["role_id"].(int); ok {
							role.ID = idInt
						}

						// 提取 role_name
						if nameStr, ok := roleMap["role_name"].(string); ok {
							role.Name = nameStr
						} else if nameStr, ok := roleMap["name"].(string); ok {
							role.Name = nameStr
						}

						userRoles = append(userRoles, role)
					}
				}
			}
		}

		// 6. 設置 context
		c.Set("staff_id", staffID)
		c.Set("user_roles", userRoles)
		c.Set("user", map[string]any{
			"staff_id":   staffID,
			"user_roles": userRoles,
			"admin":      claims["admin"],
		})

		c.Next()
	}
}

// RBACMiddleware 基於角色的訪問控制中介軟體
func (m *Middleware) RBACMiddleware(requiredRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 從 context 取得角色
		userRolesInterface, exists := c.Get("user_roles")
		if !exists {
			c.AbortWithStatusJSON(http.StatusForbidden, dto.ErrorResponse{
				Code:    40301,
				Message: "無法取得使用者角色",
			})
			return
		}

		userRoles, ok := userRolesInterface.([]entities.Role)
		if !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, dto.ErrorResponse{
				Code:    40302,
				Message: "角色資料格式錯誤",
			})
			return
		}

		// 檢查是否有任一要求的角色
		hasRole := false
		for _, userRole := range userRoles {
			for _, requiredRole := range requiredRoles {
				if string(userRole.Name) == requiredRole {
					hasRole = true
					break
				}
			}
			if hasRole {
				break
			}
		}

		if !hasRole {
			c.AbortWithStatusJSON(http.StatusForbidden, dto.ErrorResponse{
				Code:    40303,
				Message: "權限不足",
			})
			return
		}

		c.Next()
	}
}

// ABACMiddleware 基於屬性的訪問控制中介軟體
func (m *Middleware) ABACMiddleware(resource string, actions ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 從 context 取得 staff_id
		staffIDInterface, exists := c.Get("staff_id")
		if !exists {
			c.AbortWithStatusJSON(http.StatusForbidden, dto.ErrorResponse{
				Code:    40301,
				Message: "無法取得使用者資訊",
			})
			return
		}

		staffID, ok := staffIDInterface.(int)
		if !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, dto.ErrorResponse{
				Code:    40302,
				Message: "使用者資料格式錯誤",
			})
			return
		}

		// 取得使用者的 ABAC policies
		policies, err := m.repo.GetUserAbacPolicies(c.Request.Context(), staffID)
		if err != nil {
			log.Printf("取得使用者 ABAC policies 失敗: %v", err)
			c.AbortWithStatusJSON(http.StatusInternalServerError, dto.ErrorResponse{
				Code:    50001,
				Message: "取得權限資訊失敗",
				Errors:  err.Error(),
			})
			return
		}

		// 檢查是否有要求的權限
		hasPermission := false
		for _, action := range actions {
			if m.checkPermission(policies, resource, action, staffID, c) {
				hasPermission = true
				break
			}
		}

		if !hasPermission {
			c.AbortWithStatusJSON(http.StatusForbidden, dto.ErrorResponse{
				Code:    40303,
				Message: "權限不足",
			})
			return
		}

		c.Next()
	}
}

// checkPermission 檢查特定權限
func (m *Middleware) checkPermission(policies entities.AbacPolicies, resource, action string, staffID int, c *gin.Context) bool {
	// 檢查是否有該資源的權限配置
	permConfig, exists := policies[resource]
	if !exists {
		return false
	}

	// 檢查是否允許該操作
	actionAllowed := false
	for _, allowedAction := range permConfig.Actions {
		if allowedAction == action {
			actionAllowed = true
			break
		}
	}

	if !actionAllowed {
		return false
	}

	// 檢查目標限制（如果有）
	if permConfig.Target != "" && permConfig.Target != "*" {
		// 實作目標檢查邏輯
		// 根據 target 類型進行不同的權限判斷
		return m.checkTarget(entities.TargetType(permConfig.Target), staffID, c)
	}

	return true
}

// checkTarget 檢查目標限制
func (m *Middleware) checkTarget(target entities.TargetType, staffID int, c *gin.Context) bool {
	switch target {
	case entities.TargetSelf:
		// 檢查是否訪問自己的資源
		// 優先從 URL 參數取得 resource ID
		resourceID := c.Param("id")
		if resourceID == "" {
			resourceID = c.Param("staffId")
		}
		if resourceID == "" {
			resourceID = c.Query("staff_id")
		}

		// 如果沒有指定資源 ID,允許訪問（例如列表查詢）
		if resourceID == "" {
			return true
		}

		// 比較資源 ID 與 staff ID
		return resourceID == fmt.Sprintf("%d", staffID)

	case entities.TargetTenantID:
		// 檢查租戶訪問權限
		// 從參數取得資源 ID
		resourceID := c.Param("id")
		if resourceID == "" {
			return true // 允許列表查詢
		}

		// 實作租戶權限檢查邏輯
		// 例如：查詢資料庫確認該資源是否屬於該員工的租戶/部門
		// 這裡簡化處理,實際應查詢 department_id 或相關租戶資訊
		return m.checkTenantAccess(staffID, resourceID, c)

	case entities.TargetAll:
		return true

	default:
		return false
	}
}

// checkTenantAccess 檢查租戶訪問權限
func (m *Middleware) checkTenantAccess(staffID int, resourceID string, c *gin.Context) bool {
	// 這裡應該根據實際業務邏輯實現
	// 例如：查詢資料庫確認該資源是否屬於該員工的部門/租戶
	// 目前簡化處理,允許所有已認證用戶訪問
	return true
}
