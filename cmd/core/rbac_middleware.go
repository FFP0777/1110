package main

import (
	"fmt"
	"log"
	"net/http"
	"lightpay-backend/internal/application/dto"
	"lightpay-backend/internal/domain/entities"

	"github.com/gin-gonic/gin"
)

// RBACMiddleware 基於角色的訪問控制中間件
type RBACMiddleware struct{}

// NewRBACMiddleware 創建新的 RBAC 中間件實例
func NewRBACMiddleware() *RBACMiddleware {
	return &RBACMiddleware{}
}

// roleHierarchy 定義角色階層 - 數字越小，權限越高
var roleHierarchy = map[string]int{
	string(entities.RoleNameOwner):   1, // 最高權限
	string(entities.RoleNameAdmin):   2,
	string(entities.RoleNameManager): 3,
	string(entities.RoleNameStaff):   4,
	string(entities.RoleNameVisitor): 5, // 最低權限
}

// RequireRbacAllPermissions 檢查用戶是否具有指定角色或更高級別的角色
// 使用方式: RequireRbacAllPermissions(string(entities.RoleNameAdmin))
func (m *RBACMiddleware) RequireRbacAllPermissions(requiredRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		log.Printf("=== RBAC權限檢查開始 ===")
		log.Printf("RequireRbacAllPermissions: 檢查角色權限 requiredRole=%s", requiredRole)
		log.Printf("RequireRbacAllPermissions: 請求路徑: %s", c.Request.URL.Path)
		log.Printf("RequireRbacAllPermissions: 請求方法: %s", c.Request.Method)

		// 1. 從 context 獲取用戶信息
		staffID, staffExists := c.Get("staff_id")
		userRoles, rolesExists := c.Get("user_roles")

		log.Printf("RequireRbacAllPermissions: === Context檢查 ===")
		log.Printf("RequireRbacAllPermissions: staff_id - exists: %t, value: %v", staffExists, staffID)
		log.Printf("RequireRbacAllPermissions: user_roles - exists: %t", rolesExists)

		if !staffExists {
			log.Printf("RequireRbacAllPermissions: ❌ 權限檢查失敗 - 無法獲取staff_id")
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{
				Code:    40101,
				Message: "未認證用戶",
				Errors:  "無法獲取用戶信息",
			})
			return
		}

		if !rolesExists {
			log.Printf("RequireRbacAllPermissions: ❌ 無法從context獲取user_roles")
			c.AbortWithStatusJSON(http.StatusForbidden, dto.ErrorResponse{
				Code:    40301,
				Message: "無法獲取用戶角色信息",
				Errors:  "請確保已正確登入",
			})
			return
		}

		// 2. 轉換角色數據
		log.Printf("RequireRbacAllPermissions: === 角色數據分析 ===")
		var roleNames []string

		if roles, ok := userRoles.([]entities.Role); ok {
			log.Printf("RequireRbacAllPermissions: ✓ 成功轉換user_roles為[]entities.Role，包含 %d 個角色", len(roles))
			for i, role := range roles {
				roleName := role.Name
				roleNames = append(roleNames, roleName)
				log.Printf("RequireRbacAllPermissions: 角色[%d] - ID=%d, Name='%s'", i, role.ID, roleName)
			}
		} else {
			log.Printf("RequireRbacAllPermissions: ❌ user_roles類型轉換失敗，實際類型: %T", userRoles)
			c.AbortWithStatusJSON(http.StatusForbidden, dto.ErrorResponse{
				Code:    40302,
				Message: "用戶角色信息格式錯誤",
				Errors:  "請重新登入",
			})
			return
		}

		if len(roleNames) == 0 {
			log.Printf("RequireRbacAllPermissions: ❌ 用戶沒有任何角色, staffID=%v", staffID)
			c.AbortWithStatusJSON(http.StatusForbidden, dto.ErrorResponse{
				Code:    40303,
				Message: "用戶沒有任何角色",
				Errors:  "請聯繫管理員分配角色",
			})
			return
		}

		log.Printf("RequireRbacAllPermissions: ✓ 用戶角色列表: %v", roleNames)

		// 3. 檢查角色階層權限
		log.Printf("RequireRbacAllPermissions: === 開始RBAC權限檢查 ===")
		log.Printf("RequireRbacAllPermissions: 需要的最低角色: '%s'", requiredRole)

		// 檢查所需角色是否在階層中定義
		requiredLevel, roleExists := roleHierarchy[requiredRole]
		if !roleExists {
			log.Printf("RequireRbacAllPermissions: ❌ 未知的角色: %s", requiredRole)
			c.AbortWithStatusJSON(http.StatusInternalServerError, dto.ErrorResponse{
				Code:    50001,
				Message: "系統錯誤",
				Errors:  fmt.Sprintf("未知的角色定義: %s", requiredRole),
			})
			return
		}

		log.Printf("RequireRbacAllPermissions: 所需角色 '%s' 的層級: %d", requiredRole, requiredLevel)

		// 檢查用戶是否具有足夠的權限
		hasPermission := false
		var userHighestRole string
		var userHighestLevel int = 999 // 初始化為最低權限

		for _, userRole := range roleNames {
			if userLevel, exists := roleHierarchy[userRole]; exists {
				log.Printf("RequireRbacAllPermissions: 檢查用戶角色 '%s' (層級: %d)", userRole, userLevel)

				// 數字越小代表權限越高
				if userLevel <= requiredLevel {
					hasPermission = true
					log.Printf("RequireRbacAllPermissions: ✓ 角色 '%s' 具有足夠權限 (層級 %d <= %d)",
						userRole, userLevel, requiredLevel)
				}

				// 記錄用戶的最高權限角色
				if userLevel < userHighestLevel {
					userHighestLevel = userLevel
					userHighestRole = userRole
				}
			} else {
				log.Printf("RequireRbacAllPermissions: ⚠️  角色 '%s' 未在階層中定義，跳過", userRole)
			}
		}

		log.Printf("RequireRbacAllPermissions: 用戶最高權限角色: '%s' (層級: %d)", userHighestRole, userHighestLevel)

		// 4. 權限檢查結果
		if !hasPermission {
			log.Printf("RequireRbacAllPermissions: ❌ 權限不足")
			log.Printf("RequireRbacAllPermissions: 需要: %s (層級 %d)", requiredRole, requiredLevel)
			log.Printf("RequireRbacAllPermissions: 用戶最高: %s (層級 %d)", userHighestRole, userHighestLevel)

			c.AbortWithStatusJSON(http.StatusForbidden, dto.ErrorResponse{
				Code:    40304,
				Message: "權限不足",
				Errors:  fmt.Sprintf("需要 %s 或更高權限", requiredRole),
			})
			return
		}

		log.Printf("RequireRbacAllPermissions: ✅ RBAC權限檢查通過")
		log.Printf("RequireRbacAllPermissions: 用戶角色: %v, 需要角色: %s", roleNames, requiredRole)
		log.Printf("=== RBAC權限檢查結束 ===\n")

		// 繼續處理請求
		c.Next()
	}
}

// RequireAnyRole 檢查用戶是否具有任意一個指定的角色
func (m *RBACMiddleware) RequireAnyRole(requiredRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		log.Printf("=== RBAC任意角色檢查開始 ===")
		log.Printf("RequireAnyRole: 需要的角色列表: %v", requiredRoles)

		// 1. 從 context 獲取用戶角色
		userRoles, rolesExists := c.Get("user_roles")
		if !rolesExists {
			c.AbortWithStatusJSON(http.StatusForbidden, dto.ErrorResponse{
				Code:    40301,
				Message: "無法獲取用戶角色信息",
			})
			return
		}

		// 2. 轉換角色數據
		var roleNames []string
		if roles, ok := userRoles.([]entities.Role); ok {
			for _, role := range roles {
				roleNames = append(roleNames, role.Name)
			}
		} else {
			c.AbortWithStatusJSON(http.StatusForbidden, dto.ErrorResponse{
				Code:    40302,
				Message: "用戶角色信息格式錯誤",
			})
			return
		}

		// 3. 檢查是否有任意一個匹配的角色
		hasPermission := false
		for _, userRole := range roleNames {
			for _, requiredRole := range requiredRoles {
				if userRole == requiredRole {
					hasPermission = true
					log.Printf("RequireAnyRole: ✓ 找到匹配角色: %s", userRole)
					break
				}
			}
			if hasPermission {
				break
			}
		}

		if !hasPermission {
			log.Printf("RequireAnyRole: ❌ 權限不足，用戶角色: %v", roleNames)
			c.AbortWithStatusJSON(http.StatusForbidden, dto.ErrorResponse{
				Code:    40304,
				Message: "權限不足",
				Errors:  fmt.Sprintf("需要以下任意角色: %v", requiredRoles),
			})
			return
		}

		log.Printf("RequireAnyRole: ✅ 角色檢查通過")
		log.Printf("=== RBAC任意角色檢查結束 ===\n")
		c.Next()
	}
}
