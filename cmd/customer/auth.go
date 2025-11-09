package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type Auth struct {
	Issuer        string
	Audience      string
	Secret        string
	TokenExpiry   time.Duration
	RefreshExpiry time.Duration
	CookieDomain  string
	CookiePath    string
	CookieName    string
}

type jwtUser struct {
	CustomerID uint // 只存主鍵
}

type TokenPairs struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func (j *Auth) GetRefreshCookie(refreshToken string) *http.Cookie {
	return &http.Cookie{
		Name:     j.CookieName,
		Path:     j.CookiePath,
		Value:    refreshToken,
		Expires:  time.Now().Add(j.RefreshExpiry),
		MaxAge:   int(j.RefreshExpiry.Seconds()),
		SameSite: http.SameSiteStrictMode,
		Domain:   j.CookieDomain,
		HttpOnly: true,
		Secure:   true,
	}
}

func (j *Auth) GetExpiredRefreshCookie() *http.Cookie {
	return &http.Cookie{
		Name:     j.CookieName,
		Path:     j.CookiePath,
		Value:    "",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		SameSite: http.SameSiteStrictMode,
		Domain:   j.CookieDomain,
		HttpOnly: true,
		Secure:   true,
	}
}

func (j *Auth) GenerateTokenPair(u *jwtUser) (TokenPairs, error) {
	now := time.Now().UTC()
	// --- Access Token ---
	tok := jwt.New(jwt.SigningMethodHS256)
	claims := tok.Claims.(jwt.MapClaims)

	claims["customer_id"] = u.CustomerID
	claims["aud"] = j.Audience
	claims["iss"] = j.Issuer
	claims["iat"] = time.Now().UTC().Unix()
	claims["typ"] = "JWT"

	// 計算 exp：若 j.TokenExpiry 為 0，就預設 2h
	accessExpiry := j.TokenExpiry
	if accessExpiry == 0 {
		accessExpiry = 2 * time.Hour
	}
	claims["exp"] = now.Add(accessExpiry).Unix()

	access, err := tok.SignedString([]byte(j.Secret))
	if err != nil {
		return TokenPairs{}, err
	}

	// --- Refresh Token ---
	rt := jwt.New(jwt.SigningMethodHS256)
	rtClaims := rt.Claims.(jwt.MapClaims)
	rtClaims["customer_id"] = u.CustomerID
	rtClaims["iat"] = time.Now().UTC().Unix()
	rtClaims["exp"] = time.Now().UTC().Add(j.RefreshExpiry).Unix()

	refresh, err := rt.SignedString([]byte(j.Secret))
	if err != nil {
		return TokenPairs{}, err
	}

	return TokenPairs{AccessToken: access, RefreshToken: refresh}, nil
}

// 給登入流程呼叫：傳入 customer.Id
func (j *Auth) GenerateToken(customerID uint) (string, error) {
	tp, err := j.GenerateTokenPair(&jwtUser{CustomerID: customerID})
	if err != nil {
		return "", err
	}
	return tp.AccessToken, nil
}

func (j *Auth) CustomerAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		log.Println("Auth header =", c.GetHeader("Authorization"))
		// 1. 解析 Bearer
		auth := c.GetHeader("Authorization")
		parts := strings.SplitN(auth, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "缺少或錯誤的授權資訊"})
			return
		}
		tokenStr := parts[1]

		// 2. Parse & validate
		tok, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method")
			}
			return []byte(j.Secret), nil
		})
		log.Printf("parse err=%v valid=%v", err, tok != nil && tok.Valid)
		if err != nil || !tok.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "無效 Token"})
			return
		}

		// 3. 取出 customer_id
		claims := tok.Claims.(jwt.MapClaims)
		cidFloat, ok := claims["customer_id"].(float64) // JSON number → float64
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "Token 無 customer_id"})
			return
		}
		customerID := int(cidFloat)

		// 4. 寫入 context
		c.Set("customer_id", customerID)

		c.Next()
	}
}

// SendCodeToCustomer 取得客戶後再發送驗證碼
func (app *application) SendCodeToCustomer(customerNationalID string) (string, error) {
	// 1. 取得客戶，並區分「不存在」與「錯誤」
	customer, exists, err := app.Repo.GetCustomerByNationalID(app.ctx, customerNationalID)
	if err != nil {
		// 資料庫錯誤
		return "", fmt.Errorf("查詢客戶失敗: %w", err)
	}
	if !exists {
		// 查無此客戶
		return "", fmt.Errorf("客戶 %s 不存在", customerNationalID)
	}

	// 2. 呼叫 Twilio Verify 發送驗證碼
	if customer.MobilePhone == nil || *customer.MobilePhone == "" {
		return "", fmt.Errorf("客戶無手機號碼")
	}

	if err := app.SMSClient.SendVerification(*customer.MobilePhone); err != nil {
		return "", fmt.Errorf("發送驗證碼失敗: %w", err)
	}
	return *customer.MobilePhone, nil
}
