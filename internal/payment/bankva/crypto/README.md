# 板信銀行加密工具

## 功能

實作板信虛擬帳號 2.0 API 所需的加密功能：

1. **RSA 加密/解密**（ECB/PKCS1Padding）
2. **SHA256withRSA 簽章/驗證**
3. **HmacSHA256 計算**

## 使用方式

### 1. 準備金鑰檔案

拿到板信提供的金鑰後，放在專案目錄下：

```
lightpay-backend-SSH/
├── keys/
│   ├── bankva_private.pem    # RSA 私鑰
│   └── bankva_public.pem     # RSA 公鑰（可選）
```

### 2. 設定環境變數

在 `.env` 檔案中加入：

```bash
# 板信虛擬帳號配置
BANKVA_BASE_URL=https://api.bank.com.tw
BANKVA_COMPANY_NUMBER=12345678      # 企業統編
BANKVA_ACCOUNT=99999                # 虛擬帳號前 5 碼
BANKVA_KEY_SN=KEY001                # 私鑰序號
BANKVA_PRIVATE_KEY_PATH=./keys/bankva_private.pem
BANKVA_PUBLIC_KEY_PATH=./keys/bankva_public.pem  # 可選
```

### 3. 建立加密工具

```go
import "lightpay-backend/internal/payment/bankva/crypto"

// 方式 1: 手動建立
cryptoTool, err := crypto.NewBankCrypto(
    "./keys/bankva_private.pem",  // 私鑰路徑
    "./keys/bankva_public.pem",   // 公鑰路徑（可空字串）
    "KEY001",                      // 私鑰序號
)
if err != nil {
    log.Fatal(err)
}

// 方式 2: 從環境變數自動建立（推薦）
import "lightpay-backend/internal/payment/bankva"

client, err := bankva.NewBankClientWithCrypto()
if err != nil {
    log.Fatal(err)
}
```

### 4. 使用加密功能

```go
// RSA 加密（返回 Base64URL）
encrypted, err := cryptoTool.EncryptRSA("12345678")
// encrypted: "A1B2C3D4..."

// RSA 解密
decrypted, err := cryptoTool.DecryptRSA(encrypted)
// decrypted: "12345678"

// SHA256withRSA 簽章（返回大寫 Hex 字串）
signature, err := cryptoTool.SignRSA("CompanyNumber12345678Account99999")
// signature: "4A5B6C7D8E..."

// 驗證簽章
err = cryptoTool.VerifyRSASignature("message", signature)

// HmacSHA256 計算（返回大寫 Hex 字串）
hash := cryptoTool.ComputeHmacSHA256("CompanyNumber12345678Account99999KeySNKEY001")
// hash: "559D9B8B4509A2FE..."
```

## 加密規則（依規格書）

### RSA 加密
- **演算法**: RSA
- **工作模式**: ECB
- **字節填充**: PKCS1Padding
- **金鑰長度**: 2048 bits
- **輸出格式**: Base64URL（無 padding）

### SHA256withRSA 簽章
- **演算法**: SHA256withRSA
- **輸出格式**: Base64URL → 轉大寫 Hex 字串

### HmacSHA256
- **種子(Seed)**: 私鑰前 12 bytes（轉大寫 Hex）+ 私鑰序號
- **輸出格式**: 大寫 Hex 字串

## 金鑰格式支援

- **私鑰**: PKCS#1 或 PKCS#8 格式（PEM 編碼）
- **公鑰**: PKIX 格式（PEM 編碼）

如果未提供公鑰，會自動從私鑰提取。

## 測試

拿到金鑰前可以先準備測試金鑰：

```bash
# 生成測試用 RSA 金鑰對
openssl genrsa -out test_private.pem 2048
openssl rsa -in test_private.pem -pubout -out test_public.pem
```

**注意**: 測試金鑰無法用於正式環境，僅供開發測試。

## 整合到 main.go

```go
import (
    "lightpay-backend/internal/payment/bankva"
    "gorm.io/gorm"
)

func initBankVA(router *gin.Engine, db *gorm.DB) error {
    // 自動從環境變數建立客戶端（含加密工具）
    bankClient, err := bankva.NewBankClientWithCrypto()
    if err != nil {
        return fmt.Errorf("init bank client: %w", err)
    }

    // 註冊路由
    bankva.RegisterRoutes(router, db, bankClient)
    
    return nil
}
```

## 錯誤處理

所有加密函數都會返回錯誤，請務必檢查：

```go
encrypted, err := cryptoTool.EncryptRSA(plaintext)
if err != nil {
    // 處理錯誤：金鑰未載入、加密失敗等
    log.Printf("encrypt failed: %v", err)
    return err
}
```

## 安全注意事項

1. ⚠️ **金鑰檔案不可提交到 Git**
   - 在 `.gitignore` 加入 `keys/` 和 `*.pem`
   
2. ⚠️ **正式環境使用環境變數**
   - 不要在程式碼中寫死金鑰路徑
   
3. ⚠️ **保護私鑰檔案權限**
   ```bash
   chmod 600 keys/bankva_private.pem
   ```

4. ⚠️ **定期更換金鑰**
   - 使用板信提供的金鑰更換 API
