package bankva

import (
	"fmt"
	"os"
	"time"

	"lightpay-backend/internal/payment/bankva/client"
	"lightpay-backend/internal/payment/bankva/crypto"
)

// Config 虛擬帳號配置
type Config struct {
	BaseURL        string
	CompanyNumber  string
	Account        string
	KeySN          string
	PrivateKeyPath string
	PublicKeyPath  string
	Timeout        time.Duration
}

// LoadConfigFromEnv 從環境變數載入配置
func LoadConfigFromEnv() (*Config, error) {
	baseURL := os.Getenv("BANKVA_BASE_URL")
	if baseURL == "" {
		return nil, fmt.Errorf("BANKVA_BASE_URL environment variable is required")
	}

	companyNumber := os.Getenv("BANKVA_COMPANY_NUMBER")
	if companyNumber == "" {
		return nil, fmt.Errorf("BANKVA_COMPANY_NUMBER environment variable is required")
	}

	account := os.Getenv("BANKVA_ACCOUNT")
	if account == "" {
		return nil, fmt.Errorf("BANKVA_ACCOUNT environment variable is required")
	}

	keySN := os.Getenv("BANKVA_KEY_SN")
	if keySN == "" {
		return nil, fmt.Errorf("BANKVA_KEY_SN environment variable is required")
	}

	privateKeyPath := os.Getenv("BANKVA_PRIVATE_KEY_PATH")
	if privateKeyPath == "" {
		return nil, fmt.Errorf("BANKVA_PRIVATE_KEY_PATH environment variable is required")
	}

	// 公鑰路徑可選（若不提供則從私鑰提取）
	publicKeyPath := os.Getenv("BANKVA_PUBLIC_KEY_PATH")

	return &Config{
		BaseURL:        baseURL,
		CompanyNumber:  companyNumber,
		Account:        account,
		KeySN:          keySN,
		PrivateKeyPath: privateKeyPath,
		PublicKeyPath:  publicKeyPath,
		Timeout:        30 * time.Second,
	}, nil
}

// NewBankClient 建立板信 API 客戶端（需手動傳入加密工具）
func NewBankClient(config *Config, cryptoTool client.CryptoInterface) *client.Client {
	clientConfig := &client.Config{
		BaseURL:       config.BaseURL,
		CompanyNumber: config.CompanyNumber,
		Account:       config.Account,
		KeySN:         config.KeySN,
		Timeout:       config.Timeout,
	}

	return client.NewClient(clientConfig, cryptoTool)
}

// NewBankClientWithCrypto 建立板信 API 客戶端（自動建立加密工具）
// 從環境變數載入配置並建立加密工具
func NewBankClientWithCrypto() (*client.Client, error) {
	// 載入配置
	config, err := LoadConfigFromEnv()
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	// 建立加密工具
	cryptoTool, err := crypto.NewBankCrypto(
		config.PrivateKeyPath,
		config.PublicKeyPath,
		config.KeySN,
	)
	if err != nil {
		return nil, fmt.Errorf("create crypto tool: %w", err)
	}

	// 建立客戶端
	return NewBankClient(config, cryptoTool), nil
}
