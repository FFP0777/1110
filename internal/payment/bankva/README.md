# 虛擬帳號整合模組

## 📋 功能概述

完整實作板信銀行虛擬帳號 2.0 API 串接，包含：

### ✅ 已實作功能

1. **資料結構** (`internal/payment/bankva/models/`)
   - 虛擬帳號註冊/註銷
   - 繳款通知 (Webhook)
   - 圈存通知 (Webhook)
   - QRCode 註冊
   - 金鑰管理

2. **資料庫層** (`internal/domain/entities/`)
   - `VirtualAccount` - 虛擬帳號資訊
   - `Payment` - 繳款記錄
   - `BlockAmount` - 圈存記錄

3. **Repository 層** (`internal/payment/bankva/repository/`)
   - 虛擬帳號 CRUD
   - 繳款記錄 CRUD
   - 圈存記錄 CRUD

4. **Service 層** (`internal/payment/bankva/service/`)
   - 虛擬帳號註冊/註銷
   - 繳款通知處理
   - 圈存通知處理

5. **API 客戶端** (`internal/payment/bankva/client/`)
   - HTTP 客戶端框架
   - 預留加密工具介面
   - 所有 API 方法實作

6. **Handler 層** (`internal/payment/bankva/handlers/`)
   - POST `/contracts/:id/virtual-account` - 註冊虛擬帳號
   - GET `/contracts/:id/virtual-account` - 查詢虛擬帳號
   - DELETE `/contracts/:id/virtual-account` - 註銷虛擬帳號
   - GET `/contracts/:id/payments` - 查詢繳款記錄
   - POST `/webhooks/bankva/payment` - 繳款通知 Webhook
   - POST `/webhooks/bankva/block` - 圈存通知 Webhook

## 🔧 環境變數配置

在 `.env` 檔案中新增：

```bash
# 板信虛擬帳號配置
BANKVA_BASE_URL=https://your-bankva-api-domain.com
BANKVA_COMPANY_NUMBER=12345678  # 企業統一編號
BANKVA_ACCOUNT=99001            # 公司虛擬帳號前5碼
BANKVA_KEY_SN=3030303031        # 私鑰序號
```

## 📝 整合步驟

### 1. 執行資料庫 Migration

```bash
# Migration 已建立：migrations/000005_add_virtual_account_tables.go
# 會自動建立 virtual_accounts, payments, block_amounts 三個表
```

### 2. 在 main.go 中初始化

```go
package main

import (
    "log"
    "lightpay-backend/internal/payment/bankva"
    // ... 其他 imports
)

func main() {
    // ... 現有的初始化代碼 ...

    // 載入虛擬帳號配置
    bankvaConfig, err := bankva.LoadConfigFromEnv()
    if err != nil {
        log.Printf("Warning: BankVA config not loaded: %v", err)
        // 不中斷啟動，允許系統在沒有虛擬帳號功能的情況下運行
    }

    // 初始化板信 API 客戶端
    var bankClient *client.Client
    if bankvaConfig != nil {
        // TODO: 等拿到加密工具後，注入這裡
        // cryptoTool := crypto.NewBankVACrypto(privateKeyPEM, keySN)
        // bankClient = bankva.NewBankClient(bankvaConfig, cryptoTool)
        
        // 暫時用 nil 初始化（功能會受限）
        bankClient = bankva.NewBankClient(bankvaConfig, nil)
    }

    // 設定路由（現有代碼）
    router := SetupRouter(
        staffService,
        roleService,
        // ... 其他 services
    )

    // 註冊虛擬帳號路由
    if bankClient != nil {
        bankva.RegisterRoutes(router, db, bankClient)
        log.Println("BankVA routes registered")
    }

    // ... 啟動服務器 ...
}
```

### 3. 在 router.go 中整合（可選）

如果想要統一管理路由，可以在 `SetupRouter` 函數中加入：

```go
func SetupRouter(
    // ... 現有參數
    bankClient *client.Client, // 新增參數
) *gin.Engine {
    // ... 現有代碼 ...

    // 虛擬帳號路由（如果有配置）
    if bankClient != nil {
        bankva.RegisterRoutes(router, db, bankClient)
    }

    return router
}
```

## 🔐 加密工具整合（待完成）

當拿到加密工具後，需要修改的地方：

### 1. 實作 `CryptoInterface`

```go
// 在拿到的加密工具中實作這個介面
type CryptoInterface interface {
    EncryptRSA(plaintext string) (string, error)
    DecryptRSA(ciphertext string) (string, error)
    SignRSA(message string) (string, error)
    VerifyRSASignature(message, signature string) error
    ComputeHmacSHA256(message string) string
}
```

### 2. 注入到 Client

```go
// 在 main.go 中
cryptoTool := NewYourCryptoTool(privateKeyPEM, keySN)
bankClient = bankva.NewBankClient(bankvaConfig, cryptoTool)
```

### 3. 完善 Webhook 簽章驗證

在 `handlers/handler.go` 的 Webhook 處理函數中，有標註 `// TODO` 的地方需要補上簽章邏輯。

## 📡 API 使用範例

### 註冊虛擬帳號

```bash
POST /contracts/123/virtual-account
Content-Type: application/json

{
  "virtual_account": "9900110101234567",
  "check_repeat": "N",
  "check_single": "N",
  "single_limit": "1000",
  "check_total": "N",
  "total_limit": "50000",
  "check_deadline": "Y",
  "deadline": "202512311159",
  "recycle_date": "20260131"
}
```

### 查詢虛擬帳號

```bash
GET /contracts/123/virtual-account
```

### 查詢繳款記錄

```bash
GET /contracts/123/payments
```

### 註銷虛擬帳號

```bash
DELETE /contracts/123/virtual-account
```

## 🔔 Webhook 接收

板信會推送到以下端點：

- **繳款通知**: `POST /webhooks/bankva/payment`
- **圈存通知**: `POST /webhooks/bankva/block`

確保這些端點可以被板信服務器訪問（可能需要設定防火牆、反向代理等）。

## 📊 資料表結構

### virtual_accounts
- 儲存虛擬帳號資訊
- 關聯 contract_id 或 case_id

### payments
- 儲存每筆繳款記錄
- 包含交易金額、時間、轉出行等資訊

### block_amounts
- 儲存圈存/解圈記錄
- 用於追蹤帳戶凍結狀態

## ⚠️ 注意事項

1. **加密工具**: 目前預留介面，等拿到加密工具後才能完整運作
2. **環境變數**: 務必設定正確的 API 端點和企業資訊
3. **Webhook URL**: 提供給板信的 webhook URL 需要是可公開訪問的 HTTPS 端點
4. **錯誤處理**: Webhook 建議都回傳 200，避免板信無限重試
5. **測試**: 建議先在測試環境完整測試後再上線

## 🚀 下一步

1. ✅ 執行 Migration 建立資料表
2. ⏳ 取得板信提供的加密工具
3. ⏳ 整合加密工具到 Client
4. ⏳ 設定環境變數
5. ⏳ 註冊 Webhook URL 給板信
6. ⏳ 測試完整流程
