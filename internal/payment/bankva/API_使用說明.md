# 板信虛擬帳號 API 使用說明

## 📋 目錄
- [系統架構](#系統架構)
- [API 架構說明](#api-架構說明)
- [完整業務流程](#完整業務流程)
- [API 端點說明](#api-端點說明)
- [板信原生 API 端點](#板信原生-api-端點)
- [測試範例](#測試範例)
- [常見問題](#常見問題)

---

## 系統架構

```
客戶 → 虛擬帳號繳款 → 板信銀行 → Webhook 通知 → 您的系統 → 自動分配還款
```

### 核心功能
1. **虛擬帳號管理**：為每個合約建立專屬繳款帳號
2. **Webhook 接收**：板信主動通知繳款資訊
3. **自動分配還款**：FIFO 原則，優先抵利息

---

## API 架構說明

### 🔵 您的系統 API（推薦使用）

```
前端/後台 → POST /api/v1/contracts/:id/virtual-account
         ↓
    [VirtualAccountHandler]
         ↓
    呼叫板信 Client → POST {{BANKVA_BASE_URL}}/VTAM/RegisterAccount
         ↓
    儲存到資料庫 (virtual_accounts 表)
         ↓
    回傳結果給前端
```

**優點**：
- ✅ 資料庫與板信自動同步
- ✅ 統一錯誤處理
- ✅ 自動記錄日誌
- ✅ 符合現有架構

**適用場景**：
- 前端呼叫
- 後台管理
- 自動化流程

---

### 🟢 板信原生 API（進階使用）

如果您需要**直接呼叫板信 API**（例如測試、除錯、手動操作），可以參考以下端點：

```
POST {{BANKVA_BASE_URL}}/VTAM/RegisterAccount
POST {{BANKVA_BASE_URL}}/VTAM/CancelAccount
POST {{BANKVA_BASE_URL}}/VTAM/Appropriation
POST {{BANKVA_BASE_URL}}/VTAM/RegisterQRCode
POST {{BANKVA_BASE_URL}}/VTAM/ChangeKey
POST {{BANKVA_BASE_URL}}/VTAM/ConfirmKey
```

**注意**：
- ⚠️ 這些端點是板信的 API，不是您的系統暴露的
- ⚠️ 需要自行處理簽章、加密、SHA-256
- ⚠️ 呼叫後不會自動儲存到資料庫
- ⚠️ 建議僅用於測試或緊急手動操作

**環境變數**：
```bash
BANKVA_BASE_URL=https://test.bankva.com.tw  # 測試環境
BANKVA_BASE_URL=https://api.bankva.com.tw   # 正式環境
```

---

## 完整業務流程

### 階段 1：建立虛擬帳號

```
合約簽訂 → 呼叫 POST /api/v1/contracts/:id/virtual-account
→ 板信建立虛擬帳號 → 回傳帳號給客戶
```

**API 端點**：`POST /api/v1/contracts/:id/virtual-account`

**Request Body**：
```json
{
  "case_id": 123,           // 案件 ID
  "check_repeat": true,     // 是否檢查重複繳款
  "check_single": true,     // 是否檢查單筆金額限制
  "single_limit": 100000,   // 單筆限額（元）
  "check_total": true,      // 是否檢查總額限制
  "total_limit": 1000000,   // 總額限制（元）
  "check_deadline": true,   // 是否檢查繳款期限
  "deadline": "20251231",   // 繳款截止日期（YYYYMMDD）
  "recycle_date": "20260101" // 帳號回收日期（YYYYMMDD）
}
```

**Response**：
```json
{
  "id": 456,
  "contract_id": 789,
  "case_id": 123,
  "virtual_account": "9988877777777",  // ← 客戶繳款帳號
  "status": "active",
  "created_at": "2025-11-08T10:00:00Z"
}
```

**客戶拿到的繳款資訊**：
```
繳款帳號：9988877777777
收款銀行：板信銀行（代碼 118）
```

---

### 階段 2：客戶繳款

```
客戶 ATM/網銀轉帳 → 板信收到款項 → 板信主動呼叫 Webhook
```

**板信會呼叫**：`POST https://your-domain.com/api/v1/webhooks/bankva/payment`

**板信發送的 Body**（參考用，您不需要發送）：
```json
{
  "Data": {
    "UUID": "20251108001",
    "VTACCT": "9988877777777",
    "PAYAMOUNT": "5454",
    "TXNDATETIME": "20251108150000",
    "BRANCHCODE": "0001",
    "PAYBANK": "012",
    "PAYACCOUNT": "1234567890123",
    "Sign": "...",
    "KeySN": "KEY001"
  },
  "SHA256": "..."
}
```

**您的系統會自動**：
1. 驗證簽章和 SHA-256
2. 查詢虛擬帳號對應的 case_id
3. 呼叫還款分配服務（FIFO）
4. 更新 invoices 表
5. 回傳成功給板信

---

### 階段 3：還款自動分配

**還款規則**（FIFO + 優先抵利息）：
```
繳款金額 5454 元
→ 查詢 case_id 的未繳清發票（invoice_status != 1）
→ 按 installment 升序排序（第 1 期 → 第 2 期 → ...）
→ 每期優先抵 interest，剩餘抵 principal
→ 更新 amount_received、interest_received、principal_received
→ 更新 invoice_status（0:未繳, 2:部分繳, 1:已繳清）
```

**範例情境**：
```
案件：18 期，每期 5454 元（利息 1000，本金 4454）

客戶繳 5454 元：
- 第 1 期：interest_received = 1000, principal_received = 4454 → 繳清 ✅
- invoice_status = 1

客戶繳 5000 元（短繳 454）：
- 第 1 期：interest_received = 1000, principal_received = 4000 → 部分繳 ⚠️
- invoice_status = 2

客戶繳 20000 元（超繳）：
- 第 1 期：5454 → 繳清 ✅
- 第 2 期：5454 → 繳清 ✅
- 第 3 期：5454 → 繳清 ✅
- 第 4 期：3638 → 部分繳 ⚠️
```

---

## API 端點說明

### 🔵 虛擬帳號管理 API（您的前端/後台呼叫）

#### 1. 建立虛擬帳號

**端點**：`POST /api/v1/contracts/:id/virtual-account`

**路徑參數**：
- `id`：合約 ID

**Request Body**：
```json
{
  "case_id": 123,
  "check_repeat": true,
  "check_single": true,
  "single_limit": 100000,
  "check_total": true,
  "total_limit": 1000000,
  "check_deadline": true,
  "deadline": "20251231",
  "recycle_date": "20260101"
}
```

**欄位說明**：
| 欄位 | 類型 | 必填 | 說明 |
|-----|------|------|------|
| `case_id` | number | ✅ | 案件 ID |
| `check_repeat` | boolean | ✅ | 是否檢查重複繳款 |
| `check_single` | boolean | ✅ | 是否檢查單筆限額 |
| `single_limit` | number | ⚠️ | 單筆限額（check_single=true 時必填）|
| `check_total` | boolean | ✅ | 是否檢查總額限制 |
| `total_limit` | number | ⚠️ | 總額限制（check_total=true 時必填）|
| `check_deadline` | boolean | ✅ | 是否檢查期限 |
| `deadline` | string | ⚠️ | 繳款期限 YYYYMMDD（check_deadline=true 時必填）|
| `recycle_date` | string | ✅ | 帳號回收日期 YYYYMMDD |

**Response 200**：
```json
{
  "id": 456,
  "contract_id": 789,
  "case_id": 123,
  "virtual_account": "9988877777777",
  "status": "active",
  "created_at": "2025-11-08T10:00:00Z",
  "updated_at": "2025-11-08T10:00:00Z"
}
```

**Response 400**（參數錯誤）：
```json
{
  "error": "invalid request parameters"
}
```

**Response 500**（板信 API 錯誤）：
```json
{
  "error": "API error: 9999 - 系統錯誤"
}
```

---

#### 2. 查詢虛擬帳號

**端點**：`GET /api/v1/contracts/:id/virtual-account`

**路徑參數**：
- `id`：合約 ID

**Request Body**：無

**Response 200**：
```json
{
  "id": 456,
  "contract_id": 789,
  "case_id": 123,
  "virtual_account": "9988877777777",
  "status": "active",
  "created_at": "2025-11-08T10:00:00Z",
  "updated_at": "2025-11-08T10:00:00Z"
}
```

**Response 404**：
```json
{
  "error": "virtual account not found"
}
```

---

#### 3. 註銷虛擬帳號

**端點**：`DELETE /api/v1/contracts/:id/virtual-account`

**路徑參數**：
- `id`：合約 ID

**Request Body**：無

**Response 200**：
```json
{
  "message": "virtual account cancelled successfully"
}
```

**Response 404**：
```json
{
  "error": "virtual account not found"
}
```

---

#### 4. 查詢繳款記錄

**端點**：`GET /api/v1/contracts/:id/payments`

**路徑參數**：
- `id`：合約 ID

**Request Body**：無

**Response 200**：
```json
[
  {
    "id": 1001,
    "case_id": 123,
    "virtual_account": "9988877777777",
    "amount": 5454.00,
    "payment_datetime": "2025-11-08T15:00:00Z",
    "status": "success",
    "created_at": "2025-11-08T15:01:00Z"
  },
  {
    "id": 1002,
    "case_id": 123,
    "virtual_account": "9988877777777",
    "amount": 5000.00,
    "payment_datetime": "2025-11-09T10:30:00Z",
    "status": "success",
    "created_at": "2025-11-09T10:31:00Z"
  }
]
```

---

### 🟢 Webhook API（板信呼叫，您被動接收）

#### 5. 繳款通知 Webhook

**端點**：`POST /api/v1/webhooks/bankva/payment`

**呼叫方**：板信銀行

**板信發送的 Body**：
```json
{
  "Data": {
    "UUID": "20251108001",
    "VTACCT": "9988877777777",
    "PAYAMOUNT": "5454",
    "TXNDATETIME": "20251108150000",
    "BRANCHCODE": "0001",
    "PAYBANK": "012",
    "PAYACCOUNT": "1234567890123",
    "Sign": "...",
    "KeySN": "KEY001"
  },
  "SHA256": "..."
}
```

**您的系統回傳給板信**：
```json
{
  "Data": {
    "ReturnCode": "0000",
    "ReturnMsg": "成功",
    "UUID": "20251108001",
    "VTACCT": "9988877777777",
    "Sign": "...",
    "KeySN": "KEY001"
  },
  "SHA256": "..."
}
```

**自動執行的動作**：
1. ✅ 驗證 SHA-256 和 Sign
2. ✅ 查詢虛擬帳號 → 取得 case_id
3. ✅ 記錄到 payments 表
4. ✅ 呼叫還款分配服務
5. ✅ 更新 invoices 表
6. ✅ 回傳簽章回應給板信

---

#### 6. 圈存通知 Webhook

**端點**：`POST /api/v1/webhooks/bankva/block`

**呼叫方**：板信銀行

**板信發送的 Body**：
```json
{
  "Data": {
    "UUID": "20251108002",
    "VTACCT": "9988877777777",
    "BLOCKAMOUNT": "10000",
    "TXNDATETIME": "20251108160000",
    "BLOCKSTATUS": "1",
    "Sign": "...",
    "KeySN": "KEY001"
  },
  "SHA256": "..."
}
```

**自動執行的動作**：
1. ✅ 驗證 SHA-256 和 Sign
2. ✅ 記錄到 block_amounts 表
3. ✅ 回傳簽章回應給板信

---

### 🟡 測試 API（開發用）

#### 7. 模擬繳款

**端點**：`POST /api/v1/cases/:case_id/simulate-payment`

**路徑參數**：
- `case_id`：案件 ID

**Request Body**：
```json
{
  "amount": 5454.00
}
```

**Response 200**：
```json
{
  "message": "payment allocated successfully",
  "allocations": [
    {
      "invoice_id": 1,
      "installment": 1,
      "allocated_amount": 5454.00,
      "interest_paid": 1000.00,
      "principal_paid": 4454.00,
      "remaining_amount": 0
    }
  ]
}
```

---

#### 8. 查詢未繳清發票

**端點**：`GET /api/v1/cases/:case_id/unpaid-invoices`

**路徑參數**：
- `case_id`：案件 ID

**Request Body**：無

**Response 200**：
```json
[
  {
    "invoice_id": 1,
    "installment": 1,
    "amount_due": 5454.00,
    "amount_received": 0,
    "invoice_status": 0,
    "payment_date": "2025-12-01T00:00:00Z"
  },
  {
    "invoice_id": 2,
    "installment": 2,
    "amount_due": 5454.00,
    "amount_received": 0,
    "invoice_status": 0,
    "payment_date": "2026-01-01T00:00:00Z"
  }
]
```

---

#### 9. 查詢發票摘要

**端點**：`GET /api/v1/cases/:case_id/invoice-summary`

**路徑參數**：
- `case_id`：案件 ID

**Request Body**：無

**Response 200**：
```json
{
  "case_id": 123,
  "total_invoices": 18,
  "paid_count": 3,
  "unpaid_count": 15,
  "total_amount_due": 98172.00,
  "total_amount_received": 16362.00,
  "outstanding_amount": 81810.00
}
```

---

## 板信原生 API 端點

> ⚠️ **注意**：以下是板信銀行的原生 API，僅供參考或進階使用。一般情況下，請使用上方的「您的系統 API」。

### 基礎資訊

**Base URL**：
- 測試環境：`https://test-domain.banksinopac.com.tw`（板信提供）
- 正式環境：`https://api-domain.banksinopac.com.tw`（板信提供）

**板信 API 路徑格式**：
```
https://{domain}/VTAM/RegisterAccount
https://{domain}/VTAM/ChangeKey
https://{domain}/VTAM/CancelAccount
https://{domain}/VTAM/Appropriation
https://{domain}/VTAM/RegisterAccountQRCode
https://{domain}/VTAM/ConfirmKey
```

**您的 Webhook 路徑（需提供給板信）**：
```
https://your-domain.com/api/v1/webhooks/bankva/payment
https://your-domain.com/api/v1/webhooks/bankva/block
```

> ⚠️ **重要**：板信會呼叫您提供的 Webhook URL，請確保：
> 1. URL 可從外部訪問（公網 IP 或域名）
> 2. 使用 HTTPS（TLS 1.2）
> 3. 在對接測試前提供給板信窗口

**共通 Headers**：
```http
Content-Type: application/json; charset=utf-8
```

**共通 Request 格式**：
```json
{
  "Data": {
    // API 特定資料
  },
  "SHA256": "..." // HmacSHA256(Data 所有欄位按固定順序串接)
}
```

**共通 Response 格式**：
```json
{
  "Data": {
    "ReturnCode": "0000",  // 0000=成功, 其他=失敗
    "ReturnMsg": "成功",
    // API 特定資料
  },
  "SHA256": "..."
}
```

---

### 1. RegisterAccount（建立虛擬帳號）

**端點**：`POST https://{domain}/VTAM/RegisterAccount`

**Request Body**：
```json
{
  "Data": {
    "UUID": "20251108001",           // 交易序號（唯一）
    "VTACCT": "",                    // 虛擬帳號（板信產生，第一次傳空字串）
    "CHKREPEAT": "1",                // 檢查重複繳款：0=否, 1=是
    "CHKSINGLE": "1",                // 檢查單筆限額：0=否, 1=是
    "SINGLELIMIT": "100000",         // 單筆限額
    "CHKTOT": "1",                   // 檢查總額：0=否, 1=是
    "TOTLIMIT": "1000000",           // 總額限制
    "CHKDEADLINE": "1",              // 檢查期限：0=否, 1=是
    "DEADLINE": "20251231",          // 繳款期限 YYYYMMDD
    "RECYCLEDATE": "20260101",       // 帳號回收日期 YYYYMMDD
    "Sign": "...",                   // SHA256withRSA(UUID + VTACCT + ...)
    "KeySN": "KEY001"                // 金鑰序號
  },
  "SHA256": "..."  // HmacSHA256(UUID + VTACCT + CHKREPEAT + ...)
}
```

**Response**：
```json
{
  "Data": {
    "ReturnCode": "000000",
    "ReturnMsg": "成功",
    "UUID": "20251108001",
    "VTACCT": "9988877777777"  // ← 板信產生的虛擬帳號
  },
  "SHA256": "..."
}
```

**簽章計算順序**：
```
Sign: UUID + VTACCT + CHKREPEAT + CHKSINGLE + SINGLELIMIT + CHKTOT + TOTLIMIT + CHKDEADLINE + DEADLINE + RECYCLEDATE
SHA-256: 所有 Data 欄位（除了 Sign）
```

---

### 2. CancelAccount（註銷虛擬帳號）

**端點**：`POST https://{domain}/VTAM/CancelAccount`

**Request Body**：
```json
{
  "Data": {
    "UUID": "20251108002",
    "VTACCT": "9988877777777",  // 要註銷的虛擬帳號
    "Sign": "...",
    "KeySN": "KEY001"
  },
  "SHA256": "..."
}
```

**簽章計算順序**：
```
Sign: UUID + VTACCT
SHA-256: UUID + VTACCT + KeySN
```

---

### 3. Appropriation（撥款記錄查詢）

**端點**：`POST https://{domain}/VTAM/Appropriation`

**Request Body**：
```json
{
  "Data": {
    "UUID": "20251108003",
    "VTACCT": "9988877777777",
    "TXNDATETIME": "20251108",      // 查詢日期 YYYYMMDD
    "Status": "0",                   // 0=全部, 1=成功, 2=失敗
    "Sign": "...",
    "KeySN": "KEY001"
  },
  "SHA256": "..."
}
```

---

### 4. RegisterQRCode（建立 QRCode 繳款）

**端點**：`POST https://{domain}/VTAM/RegisterAccountQRCode`

**Request Body**：
```json
{
  "Data": {
    "UUID": "20251108004",
    "VTACCT": "9988877777777",
    "CHKREPEAT": "1",
    "CHKSINGLE": "1",
    "SINGLELIMIT": "100000",
    "CHKTOT": "1",
    "TOTLIMIT": "1000000",
    "QRCODEAMOUNT": "5454",         // QRCode 金額
    "QRCODENOTE": "第1期還款",      // QRCode 備註
    "CHKDEADLINE": "1",
    "DEADLINE": "20251231",
    "RECYCLEDATE": "20260101",
    "Sign": "...",
    "KeySN": "KEY001"
  },
  "SHA256": "..."
}
```

---

### 5. ChangeKey（更換金鑰）

**端點**：`POST https://{domain}/VTAM/ChangeKey`

**Request Body**：
```json
{
  "Data": {
    "CompanyNumber": "...",  // RSA 加密的企業統一編號
    "Account": "99888",      // 公司虛擬帳號前 5 碼
    "Sign": "...",           // SHA256withRSA(CompanyNumber明文 + Account)
    "KeySN": "KEY001"
  },
  "SHA256": "..."
}
```

**Response**：
```json
{
  "Data": {
    "ReturnCode": "0000",
    "ReturnMsg": "成功",
    "CompanyNumber": "12345678",
    "Account": "99888",
    "Key": "新金鑰（明文）",           // 板信會給解密後的
    "TempKey": "暫時金鑰（明文）",
    "KeyCreateDay": "20251108",
    "KeyActiveDay": "20251109",
    "KeyEndDay": "20260108",
    "KeySN": "KEY002"                // 新的金鑰序號
  },
  "SHA256": "..."
}
```

---

### 6. ConfirmKey（啟用金鑰）

**端點**：`POST https://{domain}/VTAM/ConfirmKey`

**Request Body**：
```json
{
  "Data": {
    "CompanyNumber": "...",    // RSA 加密
    "Account": "99888",
    "KeyCreateDay": "20251108",
    "KeyActiveDay": "20251109",
    "Sign": "...",
    "KeySN": "KEY002"          // 新金鑰序號
  },
  "SHA256": "..."
}
```

---

### 📌 如何使用板信原生 API

#### 方式 1：使用 Postman/curl（手動測試）

```bash
curl -X POST https://test.bankva.com.tw/VTAM/RegisterAccount \
  -H "Content-Type: application/json" \
  -d '{
    "Data": {
      "UUID": "TEST001",
      "VTACCT": "",
      "CHKREPEAT": "1",
      "CHKSINGLE": "1",
      "SINGLELIMIT": "100000",
      "CHKTOT": "1",
      "TOTLIMIT": "1000000",
      "CHKDEADLINE": "1",
      "DEADLINE": "20251231",
      "RECYCLEDATE": "20260101",
      "Sign": "YOUR_RSA_SIGNATURE",
      "KeySN": "KEY001"
    },
    "SHA256": "YOUR_HMAC_SHA256"
  }'
```

#### 方式 2：透過您的系統 Client（程式碼）

```go
// internal/payment/bankva/client/client.go
client := client.NewClient(config, crypto)

req := &models.RegisterAccountRequestData{
    UUID:         "TEST001",
    VTACCT:       "",
    CheckRepeat:  true,
    CheckSingle:  true,
    SingleLimit:  "100000",
    // ...
}

resp, err := client.RegisterAccount(ctx, req)
if err != nil {
    log.Fatal(err)
}

fmt.Println("虛擬帳號:", resp.VTACCT)
```

---

## 測試範例

### 範例 1：完整流程測試

#### Step 1：建立虛擬帳號

```bash
curl -X POST http://localhost:8080/api/v1/contracts/789/virtual-account \
  -H "Content-Type: application/json" \
  -d '{
    "case_id": 123,
    "check_repeat": true,
    "check_single": true,
    "single_limit": 100000,
    "check_total": true,
    "total_limit": 1000000,
    "check_deadline": true,
    "deadline": "20251231",
    "recycle_date": "20260101"
  }'
```

**預期回應**：
```json
{
  "id": 456,
  "virtual_account": "9988877777777"
}
```

---

#### Step 2：查詢虛擬帳號

```bash
curl -X GET http://localhost:8080/api/v1/contracts/789/virtual-account
```

**預期回應**：
```json
{
  "virtual_account": "9988877777777",
  "status": "active"
}
```

---

#### Step 3：模擬繳款 5454 元

```bash
curl -X POST http://localhost:8080/api/v1/cases/123/simulate-payment \
  -H "Content-Type: application/json" \
  -d '{
    "amount": 5454.00
  }'
```

**預期回應**：
```json
{
  "message": "payment allocated successfully",
  "allocations": [
    {
      "invoice_id": 1,
      "installment": 1,
      "allocated_amount": 5454.00,
      "interest_paid": 1000.00,
      "principal_paid": 4454.00,
      "remaining_amount": 0
    }
  ]
}
```

---

#### Step 4：查詢發票狀態

```bash
curl -X GET http://localhost:8080/api/v1/cases/123/unpaid-invoices
```

**預期回應**：
```json
[
  {
    "invoice_id": 2,
    "installment": 2,
    "amount_due": 5454.00,
    "amount_received": 0,
    "invoice_status": 0
  }
]
```

第 1 期已繳清，不會出現在未繳清清單中 ✅

---

### 範例 2：短繳測試

#### 繳 5000 元（短繳 454）

```bash
curl -X POST http://localhost:8080/api/v1/cases/123/simulate-payment \
  -H "Content-Type: application/json" \
  -d '{
    "amount": 5000.00
  }'
```

**預期回應**：
```json
{
  "allocations": [
    {
      "invoice_id": 1,
      "installment": 1,
      "allocated_amount": 5000.00,
      "interest_paid": 1000.00,
      "principal_paid": 4000.00,
      "remaining_amount": 454.00
    }
  ]
}
```

**資料庫狀態**：
```
invoice_id: 1
amount_due: 5454
amount_received: 5000
interest_received: 1000
principal_received: 4000
invoice_status: 2  ← 部分繳款
```

---

### 範例 3：超繳測試

#### 繳 20000 元（可繳 3 期多）

```bash
curl -X POST http://localhost:8080/api/v1/cases/123/simulate-payment \
  -H "Content-Type: application/json" \
  -d '{
    "amount": 20000.00
  }'
```

**預期回應**：
```json
{
  "allocations": [
    {
      "invoice_id": 1,
      "installment": 1,
      "allocated_amount": 5454.00,
      "remaining_amount": 14546.00
    },
    {
      "invoice_id": 2,
      "installment": 2,
      "allocated_amount": 5454.00,
      "remaining_amount": 9092.00
    },
    {
      "invoice_id": 3,
      "installment": 3,
      "allocated_amount": 5454.00,
      "remaining_amount": 3638.00
    },
    {
      "invoice_id": 4,
      "installment": 4,
      "allocated_amount": 3638.00,
      "remaining_amount": 0
    }
  ]
}
```

---

## 常見問題

### Q1：板信如何知道要呼叫哪個 Webhook URL？

**A**：在對接測試前，需要提供給板信：
```
Webhook URL: https://your-domain.com/api/v1/webhooks/bankva/payment
Webhook URL: https://your-domain.com/api/v1/webhooks/bankva/block
```

板信會設定在他們的系統中，客戶繳款時自動呼叫。

---

### Q2：Webhook 需要認證嗎？

**A**：不需要 JWT/Bearer Token，但會驗證：
- ✅ SHA-256（防止資料被竄改）
- ✅ Sign（RSA 簽章，確認是板信發送）

---

### Q3：客戶繳錯金額怎麼辦？

**A**：系統會自動處理：
- **短繳**：標記為部分繳款（invoice_status = 2），等待補繳
- **超繳**：自動繳下一期，剩餘金額繼續往後繳

---

### Q4：可以手動調整還款分配嗎？

**A**：可以，使用舊的 API：
```bash
PUT /api/v1/invoices/:id/payment
```

但建議使用自動分配，避免帳務錯誤。

---

### Q5：如何測試 Webhook？

**A**：有兩種方式：

**方式 1：使用測試 API（推薦）**
```bash
POST /api/v1/cases/:case_id/simulate-payment
```

**方式 2：使用 Postman/curl 模擬板信發送**
```bash
curl -X POST http://localhost:8080/api/v1/webhooks/bankva/payment \
  -H "Content-Type: application/json" \
  -d '{
    "Data": {
      "UUID": "TEST001",
      "VTACCT": "9988877777777",
      "PAYAMOUNT": "5454",
      "TXNDATETIME": "20251108150000",
      "BRANCHCODE": "0001",
      "PAYBANK": "012",
      "PAYACCOUNT": "1234567890123",
      "Sign": "",
      "KeySN": "KEY001"
    },
    "SHA256": ""
  }'
```

---

### Q6：invoice_status 的值代表什麼？

**A**：
| 值 | 狀態 | 說明 |
|----|------|------|
| 0 | 未繳款 | amount_received = 0 |
| 2 | 部分繳款 | 0 < amount_received < amount_due |
| 1 | 已繳清 | amount_received >= amount_due |

---

### Q7：板信對接測試需要準備什麼？

**A**：
1. ✅ 提供 Webhook URL 給板信
2. ✅ 提供公鑰給板信（用於驗證您的簽章）
3. ✅ 取得板信的公鑰（用於驗證板信的簽章）
4. ✅ 取得板信的金鑰序號（KeySN）
5. ✅ 設定環境變數（BANKVA_BASE_URL, BANKVA_COMPANY_NUMBER 等）

---

## 聯絡資訊

如有問題，請聯絡開發團隊。
