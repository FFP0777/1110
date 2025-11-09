# 板信虛擬帳號整合設定指南

## 📋 目前狀態

✅ **已完成**：
- API 資料結構定義
- 資料庫 Entity 和 Migration
- Repository 層
- Service 層
- API Client
- Handler 層
- **加密工具完整實作**
- 路由註冊

⏳ **等待中**：
- 板信提供的 RSA 金鑰檔案
- 企業統編、虛擬帳號前綴等參數

---

## 🔑 拿到金鑰後的設定步驟

### 1. 放置金鑰檔案

將板信提供的金鑰檔案放到專案目錄：

```
lightpay-backend-SSH/
├── keys/
│   ├── bankva_private.pem   # RSA 私鑰
│   └── bankva_public.pem    # RSA 公鑰（可選，可從私鑰提取）
```

### 2. 設定環境變數

在 `.env` 檔案或環境中設定：

```bash
# 板信 API 端點
BANKVA_BASE_URL=https://test.bankapi.com.tw

# 企業統一編號（板信提供）
BANKVA_COMPANY_NUMBER=12345678

# 虛擬帳號前綴（前 5 碼，板信提供）
BANKVA_ACCOUNT=99999

# 私鑰序號（板信提供）
BANKVA_KEY_SN=KEY001

# RSA 私鑰檔案路徑
BANKVA_PRIVATE_KEY_PATH=./keys/bankva_private.pem

# RSA 公鑰檔案路徑（可選）
BANKVA_PUBLIC_KEY_PATH=./keys/bankva_public.pem
```

### 3. 在 main.go 整合

```go
package main

import (
	"log"
	
	"lightpay-backend/internal/payment/bankva"
	"lightpay-backend/internal/payment/bankva/crypto"
	
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func main() {
	// ... 初始化資料庫 db *gorm.DB
	
	// 載入板信配置
	config, err := bankva.LoadConfigFromEnv()
	if err != nil {
		log.Fatalf("Failed to load bankva config: %v", err)
	}
	
	// 建立加密工具
	bankCrypto, err := crypto.NewBankCrypto(
		config.PrivateKeyPath,
		config.PublicKeyPath,
		config.KeySN,
	)
	if err != nil {
		log.Fatalf("Failed to create bank crypto: %v", err)
	}
	
	// 建立板信 API 客戶端
	bankClient := bankva.NewBankClient(config, bankCrypto)
	
	// 註冊路由
	router := gin.Default()
	bankva.RegisterRoutes(router, db, bankClient)
	
	// 啟動服務
	router.Run(":8080")
}
```

---

## 🧪 測試步驟

### 步驟 1: 測試加密工具（拿到金鑰後）

```bash
# 測試 RSA 加密
go test ./internal/payment/bankva/crypto -v

# 應該看到：
# === RUN   TestEncryptDecrypt
# --- PASS: TestEncryptDecrypt
# === RUN   TestSignVerify
# --- PASS: TestSignVerify
# === RUN   TestHmacSHA256
# --- PASS: TestHmacSHA256
```

### 步驟 2: 測試本地功能（現在就可以）

```bash
# 啟動服務
go run ./cmd/core

# 測試 Webhook（不需要板信金鑰）
curl -X POST http://localhost:8080/webhooks/bankva/payment \
  -H "Content-Type: application/json" \
  -d '{
    "ReturnCode": "0000",
    "UUID": "test-uuid-001",
    "VTACCT": "9999912345678901",
    "TXNAMT": "1000000",
    "TXNDATETIME": "2025110710300012",
    "PAYBANK": "012",
    "PAYACCT": "1234567890",
    "HOSTTXNSEQNO": "123456",
    "KeySN": "KEY001",
    "SHA256": "mock-signature"
  }'
```

### 步驟 3: 測試完整流程（拿到金鑰後）

```bash
# 1. 註冊虛擬帳號
curl -X POST http://localhost:8080/contracts/1/virtual-account \
  -H "Content-Type: application/json" \
  -d '{
    "virtual_account": "9999912345678901",
    "check_repeat": "N",
    "check_single": "Y",
    "single_limit": "5000000",
    "check_total": "Y",
    "total_limit": "10000000",
    "check_deadline": "Y",
    "deadline": "202511301200",
    "recycle_date": "20251201"
  }'

# 2. 查詢虛擬帳號
curl http://localhost:8080/contracts/1/virtual-account

# 3. 註銷虛擬帳號
curl -X DELETE http://localhost:8080/contracts/1/virtual-account
```

---

## 📝 金鑰檔案格式範例

### RSA 私鑰 (PKCS#1 或 PKCS#8 格式)

```
-----BEGIN RSA PRIVATE KEY-----
MIIEpAIBAAKCAQEA...
...
-----END RSA PRIVATE KEY-----
```

或

```
-----BEGIN PRIVATE KEY-----
MIIEvQIBADANBgkq...
...
-----END PRIVATE KEY-----
```

### RSA 公鑰 (PKIX 格式)

```
-----BEGIN PUBLIC KEY-----
MIIBIjANBgkqhkiG...
...
-----END PUBLIC KEY-----
```

---

## ⚠️ 注意事項

1. **金鑰安全**：
   - 絕對不要將金鑰檔案 commit 到 Git
   - 在 `.gitignore` 加入 `keys/` 目錄
   - 正式環境使用密鑰管理服務（如 AWS Secrets Manager）

2. **環境區分**：
   - 測試環境使用測試金鑰
   - 正式環境使用正式金鑰
   - URL 端點也要對應切換

3. **Webhook URL**：
   - 需要提供給板信註冊
   - 格式：`https://your-domain.com/webhooks/bankva/payment`
   - 格式：`https://your-domain.com/webhooks/bankva/block`

4. **虛擬帳號格式**：
   - 固定 16 碼
   - 前 5 碼：板信指定的企業代碼
   - 後 11 碼：自訂（可用合約 ID、客戶 ID 等）

---

## 🔍 加密工具功能說明

已實作的加密功能（`internal/payment/bankva/crypto/crypto.go`）：

### 1. RSA 加密/解密
```go
// 加密企業統一編號
encrypted, err := bankCrypto.EncryptRSA("12345678")
// 回傳 Base64URL 編碼字串

// 解密
plaintext, err := bankCrypto.DecryptRSA(encrypted)
```

### 2. SHA256withRSA 簽章/驗證
```go
// 簽章
message := "12345678" + "99999"
signature, err := bankCrypto.SignRSA(message)
// 回傳大寫 Hex 字串

// 驗證
err := bankCrypto.VerifyRSASignature(message, signature)
```

### 3. HmacSHA256 計算
```go
// 計算 SHA-256
message := "12345678" + "99999" + "KEY001"
hash := bankCrypto.ComputeHmacSHA256(message)
// 回傳大寫 Hex 字串
```

---

## 📞 後續支援

拿到金鑰後如果遇到問題：
1. 檢查金鑰檔案格式是否正確
2. 確認環境變數是否設定正確
3. 查看加密工具測試結果
4. 檢查板信 API 回應錯誤訊息
