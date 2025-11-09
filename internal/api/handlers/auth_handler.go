package handlers

import (
	"fmt"
	"lightpay-backend/internal/application/dto"
	"lightpay-backend/internal/application/service"
	"lightpay-backend/internal/domain/entities"
	"log"
	"net/http"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type AuthHandler struct {
	staffService *service.StaffService
	roleService  *service.RoleService
	jwtConfig    *JWTConfig
	smsService   SMSService // 簡訊服務接口
}

// JWTConfig JWT 配置
type JWTConfig struct {
	Issuer        string
	Audience      string
	Secret        string
	TokenExpiry   time.Duration
	RefreshExpiry time.Duration
}

// SMSService 簡訊服務接口 (待實作)
type SMSService interface {
	SendVerification(phone string) error
	CheckVerification(phone, code string) (bool, error)
}

// jwtUser JWT payload 結構
type jwtUser struct {
	StaffID uint            `json:"staff_id"`
	Roles   []entities.Role `json:"roles"`
	Admin   bool            `json:"admin"`
}

// TokenPairs token 對
type TokenPairs struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func NewAuthHandler(staffService *service.StaffService, roleService *service.RoleService, jwtConfig *JWTConfig, smsService SMSService) *AuthHandler {
	return &AuthHandler{
		staffService: staffService,
		roleService:  roleService,
		jwtConfig:    jwtConfig,
		smsService:   smsService,
	}
}

// HandleLogin 處理登入請求 POST /api/v1/login
func (h *AuthHandler) HandleLogin(c *gin.Context) {
	// 1. 綁定並驗證請求
	var req struct {
		StaffNo  string `json:"staff_no" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    1001,
			Message: "參數錯誤",
			Errors:  err.Error(),
		})
		return
	}

	// 2. 取出該員工
	staff, err := h.staffService.GetStaffByNo(req.StaffNo)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusNotFound, dto.ErrorResponse{
			Code:    1003,
			Message: "員工不存在",
			Errors:  err.Error(),
		})
		return
	}

	// 3. 比對密碼
	match, err := argon2id.ComparePasswordAndHash(req.Password, staff.PasswordHash)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    1009,
			Message: "驗證失敗",
			Errors:  err.Error(),
		})
		return
	}
	if !match {
		c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{
			Code:    1008,
			Message: "帳號或密碼不符",
		})
		return
	}

	// 4. 產生包含角色信息的 JWT
	token, err := h.generateTokenWithRoles(uint(staff.ID))
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    1010,
			Message: "Token 生成失敗",
			Errors:  err.Error(),
		})
		return
	}

	// 5. 回傳成功，包含用戶基本信息和角色
	c.JSON(http.StatusOK, dto.SuccessResponse{
		Message: "登入成功",
		Data: gin.H{
			"token": token,
			"user": gin.H{
				"staff_id": staff.ID,
				"staff_no": staff.StaffNo,
				"email":    staff.Email,
				"phone":    staff.Phone,
				"name":     staff.StaffName,
			},
		},
	})
}

// ValidateAccount 檢查員工編號是否存在，以及密碼是否已設定 POST /auth/validate
func (h *AuthHandler) ValidateAccount(c *gin.Context) {
	// 1. 取得查詢參數
	staffNo := c.Query("staff_no")
	if staffNo == "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40001,
			Message: "缺少員工編號參數",
		})
		return
	}

	// 2. 從資料庫查詢
	staff, err := h.staffService.GetStaffByNo(staffNo)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusNotFound, dto.ErrorResponse{
			Code:    40401,
			Message: "找不到您的員工編號",
			Errors:  err.Error(),
		})
		return
	}

	// 3. 未設定密碼 → 發送 OTP
	if len(staff.PasswordHash) == 0 {
		if h.smsService != nil {
			if err := h.smsService.SendVerification(staff.Phone); err != nil {
				c.AbortWithStatusJSON(http.StatusInternalServerError, dto.ErrorResponse{
					Code:    50002,
					Message: "OTP 發送失敗，請稍後再試",
					Errors:  err.Error(),
				})
				return
			}
		}
		c.JSON(http.StatusOK, dto.SuccessResponse{
			Message: "OTP 已發送，請留意您的簡訊",
			Data: gin.H{
				"exists":            true,
				"need_verification": true,
			},
		})
		return
	}

	// 4. 已設定密碼 → 進入驗證流程
	c.JSON(http.StatusOK, dto.SuccessResponse{
		Data: gin.H{
			"exists":            true,
			"need_verification": false,
		},
	})
}

// ResendCode 重新發送驗證碼 POST /auth/resend-code
func (h *AuthHandler) ResendCode(c *gin.Context) {
	var req struct {
		StaffNo string `json:"staff_no" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40001,
			Message: "參數錯誤",
			Errors:  err.Error(),
		})
		return
	}

	// 查詢員工
	staff, err := h.staffService.GetStaffByNo(req.StaffNo)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusNotFound, dto.ErrorResponse{
			Code:    40401,
			Message: "找不到該員工",
			Errors:  err.Error(),
		})
		return
	}

	// 發送驗證碼
	if h.smsService != nil {
		if err := h.smsService.SendVerification(staff.Phone); err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, dto.ErrorResponse{
				Code:    50001,
				Message: "OTP 發送失敗，請稍後再試",
				Errors:  err.Error(),
			})
			return
		}
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Message: "驗證碼已重新發送",
		Data:    gin.H{"resend_count": 1},
	})
}

// VerifyCode 驗證 OTP POST /auth/verify-code
func (h *AuthHandler) VerifyCode(c *gin.Context) {
	var req struct {
		StaffNo string `json:"staff_no" binding:"required"`
		Code    string `json:"code"     binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40001,
			Message: "參數錯誤",
			Errors:  err.Error(),
		})
		return
	}

	// 查詢員工
	staff, err := h.staffService.GetStaffByNo(req.StaffNo)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusNotFound, dto.ErrorResponse{
			Code:    40401,
			Message: "該員工不存在",
			Errors:  err.Error(),
		})
		return
	}

	// 驗證 OTP
	var valid bool
	if h.smsService != nil {
		valid, err = h.smsService.CheckVerification(staff.Phone, req.Code)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, dto.ErrorResponse{
				Code:    50002,
				Message: "驗證服務失敗",
				Errors:  err.Error(),
			})
			return
		}
	} else {
		// 沒有 SMS 服務時的 fallback
		valid = true
	}

	if valid {
		c.JSON(http.StatusOK, dto.SuccessResponse{
			Data: gin.H{"valid": true},
		})
	} else {
		c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{
			Code:    40101,
			Message: "驗證碼錯誤",
		})
	}
}

// SetPassword 設定密碼 POST /auth/set-password
func (h *AuthHandler) SetPassword(c *gin.Context) {
	var req struct {
		StaffNo  string `json:"staff_no" binding:"required"`
		Password string `json:"password" binding:"required,min=8"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, dto.ErrorResponse{
			Code:    40001,
			Message: "參數錯誤",
			Errors:  err.Error(),
		})
		return
	}

	// 產生密碼雜湊
	hash, err := argon2id.CreateHash(req.Password, argon2id.DefaultParams)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50001,
			Message: "伺服器異常，請通知開發人員",
			Errors:  err.Error(),
		})
		return
	}

	// 更新密碼
	if err := h.staffService.UpdatePassword(req.StaffNo, hash); err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, dto.ErrorResponse{
			Code:    50002,
			Message: "更新密碼失敗",
			Errors:  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.SuccessResponse{
		Message: "設定密碼成功",
		Data:    gin.H{"updated": true},
	})
}

// generateTokenWithRoles 根據 staff ID 生成包含角色信息的 token
func (h *AuthHandler) generateTokenWithRoles(staffID uint) (string, error) {
	// 取得員工角色
	roles, err := h.roleService.GetStaffRoles(int(staffID))
	if err != nil {
		return "", fmt.Errorf("取得員工角色失敗: %w", err)
	}

	// 檢查是否為管理員
	isAdmin := false
	for _, role := range roles {
		if role.Name == string(entities.RoleNameAdmin) || role.Name == string(entities.RoleNameOwner) {
			isAdmin = true
			break
		}
	}

	user := &jwtUser{
		StaffID: staffID,
		Roles:   roles,
		Admin:   isAdmin,
	}

	tp, err := h.generateTokenPair(user)
	if err != nil {
		return "", err
	}

	return tp.AccessToken, nil
}

func (h *AuthHandler) generateTokenPair(u *jwtUser) (TokenPairs, error) {
	now := time.Now().UTC()

	// --- Access Token ---
	tok := jwt.New(jwt.SigningMethodHS256)
	claims := tok.Claims.(jwt.MapClaims)

	// 注意：為了與外部服務 (singda.com.tw) 兼容，使用 customer_id 而非 staff_id
	claims["customer_id"] = u.StaffID
	claims["aud"] = h.jwtConfig.Audience
	claims["iss"] = h.jwtConfig.Issuer
	claims["iat"] = now.Unix()
	claims["typ"] = "JWT"

	// DEBUG: 記錄 customer_id (實際存的是 staff ID)
	log.Printf("[DEBUG] 生成 Token - customer_id (staff): %v (type: %T)", u.StaffID, u.StaffID)
	log.Printf("[DEBUG] Token claims: %+v", claims)

	// 添加角色信息到 token payload
	if len(u.Roles) > 0 {
		roleData := make([]map[string]interface{}, len(u.Roles))
		for i, role := range u.Roles {
			roleData[i] = map[string]interface{}{
				"role_id":   role.ID,
				"role_name": role.Name,
			}
		}
		claims["roles"] = roleData
		claims["admin"] = u.Admin
	} else {
		claims["roles"] = []map[string]interface{}{}
		claims["admin"] = false
	}

	// 計算過期時間
	accessExpiry := h.jwtConfig.TokenExpiry
	if accessExpiry == 0 {
		accessExpiry = 2 * time.Hour
	}
	claims["exp"] = now.Add(accessExpiry).Unix()

	access, err := tok.SignedString([]byte(h.jwtConfig.Secret))
	if err != nil {
		return TokenPairs{}, err
	}

	// --- Refresh Token ---
	rt := jwt.New(jwt.SigningMethodHS256)
	rtClaims := rt.Claims.(jwt.MapClaims)
	rtClaims["staff_id"] = u.StaffID
	rtClaims["iat"] = now.Unix()

	refreshExpiry := h.jwtConfig.RefreshExpiry
	if refreshExpiry == 0 {
		refreshExpiry = 24 * time.Hour
	}
	rtClaims["exp"] = now.Add(refreshExpiry).Unix()

	refresh, err := rt.SignedString([]byte(h.jwtConfig.Secret))
	if err != nil {
		return TokenPairs{}, err
	}

	return TokenPairs{AccessToken: access, RefreshToken: refresh}, nil
}
