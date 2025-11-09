package crypto

import (
	"crypto"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"os"
	"strings"
)

// BankCrypto 板信銀行加密工具
type BankCrypto struct {
	privateKey *rsa.PrivateKey
	publicKey  *rsa.PublicKey
	keySN      string // 私鑰序號
	hmacSeed   string // HmacSHA256 種子
}

// NewBankCrypto 建立加密工具
// privateKeyPath: RSA 私鑰檔案路徑 (PEM 格式)
// publicKeyPath: RSA 公鑰檔案路徑 (PEM 格式，可選)
// keySN: 私鑰序號
func NewBankCrypto(privateKeyPath, publicKeyPath, keySN string) (*BankCrypto, error) {
	crypto := &BankCrypto{
		keySN: keySN,
	}

	// 載入私鑰
	if err := crypto.loadPrivateKey(privateKeyPath); err != nil {
		return nil, fmt.Errorf("failed to load private key: %w", err)
	}

	// 載入公鑰（如果提供）
	if publicKeyPath != "" {
		if err := crypto.loadPublicKey(publicKeyPath); err != nil {
			return nil, fmt.Errorf("failed to load public key: %w", err)
		}
	} else {
		// 從私鑰提取公鑰
		crypto.publicKey = &crypto.privateKey.PublicKey
	}

	// 計算 HmacSHA256 種子
	if err := crypto.computeHmacSeed(); err != nil {
		return nil, fmt.Errorf("failed to compute hmac seed: %w", err)
	}

	return crypto, nil
}

// NewBankCryptoFromBase64 從 Base64 編碼的私鑰建立加密工具
// base64Key: 板信解密工具直接複製的 Base64 Key
// keySN: 私鑰序號
func NewBankCryptoFromBase64(base64Key, keySN string) (*BankCrypto, error) {
	crypto := &BankCrypto{
		keySN: keySN,
	}

	// 解碼 Base64
	privateKeyBytes, err := base64.StdEncoding.DecodeString(base64Key)
	if err != nil {
		return nil, fmt.Errorf("failed to decode base64 key: %w", err)
	}

	// 嘗試解析 PKCS#1 格式
	privateKey, err := x509.ParsePKCS1PrivateKey(privateKeyBytes)
	if err == nil {
		crypto.privateKey = privateKey
		crypto.publicKey = &privateKey.PublicKey

		// 計算 HmacSHA256 種子
		if err := crypto.computeHmacSeed(); err != nil {
			return nil, fmt.Errorf("failed to compute hmac seed: %w", err)
		}

		return crypto, nil
	}

	// 嘗試解析 PKCS#8 格式
	key, err := x509.ParsePKCS8PrivateKey(privateKeyBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key (PKCS1/PKCS8): %w", err)
	}

	rsaKey, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("not an RSA private key")
	}

	crypto.privateKey = rsaKey
	crypto.publicKey = &rsaKey.PublicKey

	// 計算 HmacSHA256 種子
	if err := crypto.computeHmacSeed(); err != nil {
		return nil, fmt.Errorf("failed to compute hmac seed: %w", err)
	}

	return crypto, nil
}

// loadPrivateKey 載入 RSA 私鑰
func (c *BankCrypto) loadPrivateKey(path string) error {
	keyData, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	block, _ := pem.Decode(keyData)
	if block == nil {
		return fmt.Errorf("failed to decode PEM block")
	}

	// 嘗試解析 PKCS#1 格式
	privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err == nil {
		c.privateKey = privateKey
		return nil
	}

	// 嘗試解析 PKCS#8 格式
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return fmt.Errorf("failed to parse private key: %w", err)
	}

	rsaKey, ok := key.(*rsa.PrivateKey)
	if !ok {
		return fmt.Errorf("not an RSA private key")
	}

	c.privateKey = rsaKey
	return nil
}

// loadPublicKey 載入 RSA 公鑰
func (c *BankCrypto) loadPublicKey(path string) error {
	keyData, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	block, _ := pem.Decode(keyData)
	if block == nil {
		return fmt.Errorf("failed to decode PEM block")
	}

	// 嘗試解析 PKIX 格式
	publicKey, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return fmt.Errorf("failed to parse public key: %w", err)
	}

	rsaKey, ok := publicKey.(*rsa.PublicKey)
	if !ok {
		return fmt.Errorf("not an RSA public key")
	}

	c.publicKey = rsaKey
	return nil
}

// computeHmacSeed 計算 HmacSHA256 種子
// 規則：私鑰前 12 bytes 轉大寫 Hex + 私鑰序號
func (c *BankCrypto) computeHmacSeed() error {
	// 將私鑰序列化為 DER 格式
	privateKeyBytes := x509.MarshalPKCS1PrivateKey(c.privateKey)

	// 取前 12 bytes
	if len(privateKeyBytes) < 12 {
		return fmt.Errorf("private key too short")
	}

	first12Bytes := privateKeyBytes[:12]

	// 轉為大寫 Hex 字串
	hexString := strings.ToUpper(hex.EncodeToString(first12Bytes))

	// 加上私鑰序號
	c.hmacSeed = hexString + c.keySN

	return nil
}

// EncryptRSA RSA ECB/PKCS1Padding 加密
// 加密後回傳 Base64URL 編碼字串
func (c *BankCrypto) EncryptRSA(plaintext string) (string, error) {
	ciphertext, err := rsa.EncryptPKCS1v15(rand.Reader, c.publicKey, []byte(plaintext))
	if err != nil {
		return "", fmt.Errorf("RSA encryption failed: %w", err)
	}

	// Base64URL 編碼（無 padding）
	encoded := base64.RawURLEncoding.EncodeToString(ciphertext)
	return encoded, nil
}

// DecryptRSA RSA ECB/PKCS1Padding 解密
// 輸入為 Base64URL 編碼字串
func (c *BankCrypto) DecryptRSA(ciphertext string) (string, error) {
	// Base64URL 解碼
	decoded, err := base64.RawURLEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", fmt.Errorf("base64 decode failed: %w", err)
	}

	plaintext, err := rsa.DecryptPKCS1v15(rand.Reader, c.privateKey, decoded)
	if err != nil {
		return "", fmt.Errorf("RSA decryption failed: %w", err)
	}

	return string(plaintext), nil
}

// SignRSA SHA256withRSA 簽章
// 簽章後回傳 Base64URL 格式，再轉為大寫 Hex 字串
func (c *BankCrypto) SignRSA(message string) (string, error) {
	// 計算 SHA-256 雜湊
	hashed := sha256.Sum256([]byte(message))

	// 使用私鑰簽章
	signature, err := rsa.SignPKCS1v15(rand.Reader, c.privateKey, crypto.SHA256, hashed[:])
	if err != nil {
		return "", fmt.Errorf("RSA signature failed: %w", err)
	}

	// Base64URL 編碼
	encoded := base64.RawURLEncoding.EncodeToString(signature)

	// 轉為大寫 Hex 字串
	hexString := strings.ToUpper(hex.EncodeToString([]byte(encoded)))

	return hexString, nil
}

// VerifyRSASignature 驗證 RSA 簽章
// signature 為大寫 Hex 字串
func (c *BankCrypto) VerifyRSASignature(message, signature string) error {
	// Hex 解碼
	signatureBytes, err := hex.DecodeString(signature)
	if err != nil {
		return fmt.Errorf("hex decode failed: %w", err)
	}

	// Base64URL 解碼
	decoded, err := base64.RawURLEncoding.DecodeString(string(signatureBytes))
	if err != nil {
		return fmt.Errorf("base64 decode failed: %w", err)
	}

	// 計算 SHA-256 雜湊
	hashed := sha256.Sum256([]byte(message))

	// 驗證簽章
	err = rsa.VerifyPKCS1v15(c.publicKey, crypto.SHA256, hashed[:], decoded)
	if err != nil {
		return fmt.Errorf("signature verification failed: %w", err)
	}

	return nil
}

// ComputeHmacSHA256 計算 HmacSHA256
// 回傳大寫 Hex 字串
func (c *BankCrypto) ComputeHmacSHA256(message string) string {
	// 使用種子作為 HMAC 金鑰
	mac := hmac.New(sha256.New, []byte(c.hmacSeed))
	mac.Write([]byte(message))
	hash := mac.Sum(nil)

	// 轉為大寫 Hex 字串
	return strings.ToUpper(hex.EncodeToString(hash))
}

// GetKeySN 取得私鑰序號
func (c *BankCrypto) GetKeySN() string {
	return c.keySN
}

// GetHmacSeed 取得 HmacSHA256 種子（用於測試）
func (c *BankCrypto) GetHmacSeed() string {
	return c.hmacSeed
}
