package crypto

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"
)

// 測試用的金鑰對
var (
	testPrivateKey *rsa.PrivateKey
	testPublicKey  *rsa.PublicKey
)

func init() {
	// 生成測試用的 RSA 金鑰對
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	testPrivateKey = privateKey
	testPublicKey = &privateKey.PublicKey
}

// createTestKeyFiles 建立測試用的金鑰檔案
func createTestKeyFiles(t *testing.T) (privateKeyPath, publicKeyPath string, cleanup func()) {
	tmpDir := t.TempDir()

	// 寫入私鑰
	privateKeyPath = filepath.Join(tmpDir, "private.pem")
	privateKeyBytes := x509.MarshalPKCS1PrivateKey(testPrivateKey)
	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: privateKeyBytes,
	})
	if err := os.WriteFile(privateKeyPath, privateKeyPEM, 0600); err != nil {
		t.Fatal(err)
	}

	// 寫入公鑰
	publicKeyPath = filepath.Join(tmpDir, "public.pem")
	publicKeyBytes, err := x509.MarshalPKIXPublicKey(testPublicKey)
	if err != nil {
		t.Fatal(err)
	}
	publicKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: publicKeyBytes,
	})
	if err := os.WriteFile(publicKeyPath, publicKeyPEM, 0644); err != nil {
		t.Fatal(err)
	}

	cleanup = func() {
		// TempDir 會自動清理
	}

	return privateKeyPath, publicKeyPath, cleanup
}

func TestNewBankCrypto(t *testing.T) {
	privateKeyPath, publicKeyPath, cleanup := createTestKeyFiles(t)
	defer cleanup()

	crypto, err := NewBankCrypto(privateKeyPath, publicKeyPath, "TEST001")
	if err != nil {
		t.Fatalf("NewBankCrypto failed: %v", err)
	}

	if crypto.keySN != "TEST001" {
		t.Errorf("Expected keySN TEST001, got %s", crypto.keySN)
	}

	if crypto.privateKey == nil {
		t.Error("Private key not loaded")
	}

	if crypto.publicKey == nil {
		t.Error("Public key not loaded")
	}

	if crypto.hmacSeed == "" {
		t.Error("HMAC seed not computed")
	}

	t.Logf("HMAC Seed: %s", crypto.hmacSeed)
}

func TestEncryptDecryptRSA(t *testing.T) {
	privateKeyPath, publicKeyPath, cleanup := createTestKeyFiles(t)
	defer cleanup()

	crypto, err := NewBankCrypto(privateKeyPath, publicKeyPath, "TEST001")
	if err != nil {
		t.Fatalf("NewBankCrypto failed: %v", err)
	}

	plaintext := "12345678"

	// 加密
	ciphertext, err := crypto.EncryptRSA(plaintext)
	if err != nil {
		t.Fatalf("EncryptRSA failed: %v", err)
	}

	t.Logf("Ciphertext (Base64URL): %s", ciphertext)

	// 解密
	decrypted, err := crypto.DecryptRSA(ciphertext)
	if err != nil {
		t.Fatalf("DecryptRSA failed: %v", err)
	}

	if decrypted != plaintext {
		t.Errorf("Expected %s, got %s", plaintext, decrypted)
	}
}

func TestSignVerifyRSA(t *testing.T) {
	privateKeyPath, publicKeyPath, cleanup := createTestKeyFiles(t)
	defer cleanup()

	crypto, err := NewBankCrypto(privateKeyPath, publicKeyPath, "TEST001")
	if err != nil {
		t.Fatalf("NewBankCrypto failed: %v", err)
	}

	message := "1234567899999"

	// 簽章
	signature, err := crypto.SignRSA(message)
	if err != nil {
		t.Fatalf("SignRSA failed: %v", err)
	}

	t.Logf("Signature (Hex): %s", signature)

	// 驗證簽章
	err = crypto.VerifyRSASignature(message, signature)
	if err != nil {
		t.Fatalf("VerifyRSASignature failed: %v", err)
	}

	// 驗證錯誤的簽章
	err = crypto.VerifyRSASignature("wrong message", signature)
	if err == nil {
		t.Error("Expected verification to fail for wrong message")
	}
}

func TestComputeHmacSHA256(t *testing.T) {
	privateKeyPath, publicKeyPath, cleanup := createTestKeyFiles(t)
	defer cleanup()

	crypto, err := NewBankCrypto(privateKeyPath, publicKeyPath, "TEST001")
	if err != nil {
		t.Fatalf("NewBankCrypto failed: %v", err)
	}

	message := "1234567899999TEST001"

	// 計算 HMAC
	hash := crypto.ComputeHmacSHA256(message)

	t.Logf("HMAC SHA-256: %s", hash)

	// 驗證格式（應該是大寫 Hex 字串，64 個字元）
	if len(hash) != 64 {
		t.Errorf("Expected hash length 64, got %d", len(hash))
	}

	// 驗證是否為大寫 Hex
	for _, c := range hash {
		if !((c >= '0' && c <= '9') || (c >= 'A' && c <= 'F')) {
			t.Errorf("Invalid hex character: %c", c)
		}
	}

	// 同樣的訊息應該產生同樣的 hash
	hash2 := crypto.ComputeHmacSHA256(message)
	if hash != hash2 {
		t.Error("Same message should produce same hash")
	}
}

func TestLoadPrivateKeyOnly(t *testing.T) {
	privateKeyPath, _, cleanup := createTestKeyFiles(t)
	defer cleanup()

	// 只提供私鑰路徑
	crypto, err := NewBankCrypto(privateKeyPath, "", "TEST001")
	if err != nil {
		t.Fatalf("NewBankCrypto failed: %v", err)
	}

	if crypto.publicKey == nil {
		t.Error("Public key should be extracted from private key")
	}

	// 測試加密解密
	plaintext := "test"
	ciphertext, err := crypto.EncryptRSA(plaintext)
	if err != nil {
		t.Fatalf("EncryptRSA failed: %v", err)
	}

	decrypted, err := crypto.DecryptRSA(ciphertext)
	if err != nil {
		t.Fatalf("DecryptRSA failed: %v", err)
	}

	if decrypted != plaintext {
		t.Errorf("Expected %s, got %s", plaintext, decrypted)
	}
}
