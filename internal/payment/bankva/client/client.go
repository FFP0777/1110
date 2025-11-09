package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"lightpay-backend/internal/payment/bankva/models"
)

// CryptoInterface 加密工具介面（之後會由實際的加密工具實作）
type CryptoInterface interface {
	// EncryptRSA RSA ECB/PKCS1Padding 加密
	EncryptRSA(plaintext string) (string, error)

	// DecryptRSA RSA ECB/PKCS1Padding 解密
	DecryptRSA(ciphertext string) (string, error)

	// SignRSA SHA256withRSA 簽章
	SignRSA(message string) (string, error)

	// VerifyRSASignature 驗證 RSA 簽章
	VerifyRSASignature(message, signature string) error

	// ComputeHmacSHA256 計算 HmacSHA256
	ComputeHmacSHA256(message string) string
}

// Config 板信虛擬帳號 API 配置
type Config struct {
	BaseURL       string        // API 基礎 URL (https://{domain name})
	CompanyNumber string        // 企業統一編號
	Account       string        // 公司虛擬帳號前 5 碼
	KeySN         string        // 私鑰序號
	Timeout       time.Duration // HTTP 請求超時時間
}

// Client 板信虛擬帳號 API 客戶端
type Client struct {
	config     *Config
	httpClient *http.Client
	crypto     CryptoInterface // 加密工具（之後注入）
}

// NewClient 建立新的 API 客戶端
func NewClient(config *Config, crypto CryptoInterface) *Client {
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}

	return &Client{
		config: config,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
		crypto: crypto,
	}
}

// GetCrypto 取得加密工具
func (c *Client) GetCrypto() CryptoInterface {
	return c.crypto
}

// GetKeySN 取得金鑰序號
func (c *Client) GetKeySN() string {
	return c.config.KeySN
}

// doRequest 執行 HTTP 請求
func (c *Client) doRequest(ctx context.Context, endpoint string, requestData interface{}, responseData interface{}) error {
	// 計算 SHA-256 (用於請求驗證)
	sha256Hash := c.computeSHA256ForRequest(requestData)

	// 建立完整請求
	request := models.BaseRequest{
		Data:   requestData,
		SHA256: sha256Hash,
	}

	requestBytes, err := json.Marshal(request)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	// 發送 HTTP 請求
	url := c.config.BaseURL + endpoint
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(requestBytes))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json; charset=utf-8")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 讀取回應
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	// 解析回應
	var baseResp models.BaseResponse
	if err := json.Unmarshal(body, &baseResp); err != nil {
		return fmt.Errorf("failed to unmarshal response: %w", err)
	}

	// 驗證 SHA-256
	if err := c.verifySHA256Response(&baseResp); err != nil {
		return fmt.Errorf("SHA-256 verification failed: %w", err)
	}

	// 解析 Data
	dataBytes, err := json.Marshal(baseResp.Data)
	if err != nil {
		return fmt.Errorf("failed to marshal response data: %w", err)
	}

	if err := json.Unmarshal(dataBytes, responseData); err != nil {
		return fmt.Errorf("failed to unmarshal response data: %w", err)
	}

	return nil
}

// computeSHA256ForRequest 計算請求的 SHA-256
// 根據不同的 API 類型，按規格書定義的固定順序串接欄位
func (c *Client) computeSHA256ForRequest(data interface{}) string {
	if c.crypto == nil {
		return "" // 加密工具尚未注入
	}

	var message string

	// 根據資料類型選擇對應的串接順序
	switch v := data.(type) {
	case *models.RegisterAccountRequestData:
		message = v.UUID + v.VTACCT + v.CHKREPEAT + v.CHKSINGLE + v.SINGLELIMIT +
			v.CHKTOT + v.TOTLIMIT + v.CHKDEADLINE + v.DEADLINE + v.RECYCLEDATE + v.KeySN

	case *models.CancelAccountRequestData:
		message = v.UUID + v.VTACCT + v.KeySN

	case *models.AppropriationRequestData:
		message = v.UUID + v.VTACCT + v.TXNDATETIME + v.Status + v.KeySN

	case *models.RegisterQRCodeRequestData:
		message = v.UUID + v.VTACCT + v.CHKREPEAT + v.CHKSINGLE + v.SINGLELIMIT +
			v.CHKTOT + v.TOTLIMIT + v.QRCODEAMOUNT + v.QRCODENOTE +
			v.CHKDEADLINE + v.DEADLINE + v.RECYCLEDATE + v.KeySN

	case *models.ChangeKeyRequestData:
		// CompanyNumber(未加密) 需要從 config 取得
		message = c.config.CompanyNumber + v.Account + v.KeySN

	case *models.ConfirmKeyRequestData:
		// CompanyNumber(未加密) 需要從 config 取得
		message = c.config.CompanyNumber + v.Account + v.KeyCreateDay + v.KeyActiveDay + v.KeySN

	default:
		// 未知類型，回傳空字串
		return ""
	}

	return c.crypto.ComputeHmacSHA256(message)
}

// verifySHA256Response 驗證回應的 SHA-256
func (c *Client) verifySHA256Response(response *models.BaseResponse) error {
	if c.crypto == nil {
		return nil // 加密工具尚未注入，跳過驗證
	}

	var message string

	// 根據回應類型選擇對應的串接順序
	switch data := response.Data.(type) {
	case map[string]interface{}:
		// 判斷回應類型並按固定順序串接
		if returnCode, ok := data["ReturnCode"].(string); ok {
			if returnMsg, ok := data["ReturnMsg"].(string); ok {
				// 檢查是否有 UUID (大部分 API 都有)
				if uuid, ok := data["UUID"].(string); ok {
					// 檢查是否有 VTACCT
					if vtacct, ok := data["VTACCT"].(string); ok {
						// RegisterAccount, CancelAccount, Appropriation Response
						message = returnCode + returnMsg + uuid + vtacct
					} else if account, ok := data["Account"].(string); ok {
						// ChangeKey Response
						key := getStringValue(data, "Key")
						tempKey := getStringValue(data, "TempKey")
						keyCreateDay := getStringValue(data, "KeyCreateDay")
						keyActiveDay := getStringValue(data, "KeyActiveDay")
						keyEndDay := getStringValue(data, "KeyEndDay")
						keySN := getStringValue(data, "KeySN")
						companyNumber := getStringValue(data, "CompanyNumber")

						message = returnCode + returnMsg + companyNumber + account +
							key + tempKey + keyCreateDay + keyActiveDay + keyEndDay + keySN
					}
				} else if account, ok := data["Account"].(string); ok {
					// ConfirmKey Response
					companyNumber := getStringValue(data, "CompanyNumber")
					keyCreateDay := getStringValue(data, "KeyCreateDay")
					keyActiveDay := getStringValue(data, "KeyActiveDay")
					keyEndDay := getStringValue(data, "KeyEndDay")
					keySN := getStringValue(data, "KeySN")
					status := getStringValue(data, "Status")

					message = returnCode + returnMsg + companyNumber + account +
						keyCreateDay + keyActiveDay + keyEndDay + keySN + status
				}
			}
		}
	}

	if message == "" {
		// 無法識別的回應類型，跳過驗證
		return nil
	}

	expectedHash := c.crypto.ComputeHmacSHA256(message)
	if expectedHash != response.SHA256 {
		return fmt.Errorf("SHA-256 mismatch: expected %s, got %s", expectedHash, response.SHA256)
	}

	return nil
}

// getStringValue 從 map 中安全取得字串值
func getStringValue(data map[string]interface{}, key string) string {
	if value, ok := data[key].(string); ok {
		return value
	}
	return ""
}

// encryptCompanyNumber 加密企業統一編號
func (c *Client) encryptCompanyNumber() (string, error) {
	if c.crypto == nil {
		return "", fmt.Errorf("crypto tool not initialized")
	}
	return c.crypto.EncryptRSA(c.config.CompanyNumber)
}

// signData 對資料進行簽章
func (c *Client) signData(message string) (string, error) {
	if c.crypto == nil {
		return "", fmt.Errorf("crypto tool not initialized")
	}
	return c.crypto.SignRSA(message)
}
