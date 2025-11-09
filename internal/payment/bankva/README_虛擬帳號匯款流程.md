# 板信銀行虛擬帳號匯款完整流程說明

## 📋 目錄
1. [系統架構概覽](#系統架構概覽)
2. [階段一：建立虛擬帳號](#階段一建立虛擬帳號)
3. [階段二：客戶匯款](#階段二客戶匯款)
4. [階段三：自動分配還款](#階段三自動分配還款)
5. [關鍵資料表結構](#關鍵資料表結構)
6. [API 端點總覽](#api-端點總覽)
7. [常見問題 FAQ](#常見問題-faq)

---

## 系統架構概覽

```
┌─────────────┐      ┌─────────────┐      ┌─────────────┐
│   前端/     │      │  你的系統    │      │  板信銀行    │
│  管理後台    │      │  (Backend)  │      │   (API)     │
└─────────────┘      └─────────────┘      └─────────────┘
       │                    │                     │
       │  ① 建立虛擬帳號      │                     │
       ├──────────────────→ │                     │
       │                    │  ② 註冊虛擬帳號       │
       │                    ├──────────────────→ │
       │                    │  ③ 回傳虛擬帳號       │
       │                    │ ←──────────────────┤
       │  ④ 回傳虛擬帳號      │                     │
       │ ←──────────────────┤                     │
       │                    │                     │
       │                    │                     │
┌─────────────┐             │                     │
│   客戶       │             │                     │
│  (匯款)     │             │                     │
└─────────────┘             │                     │
       │                    │                     │
       │  ⑤ 轉帳到虛擬帳號     │                     │
       ├────────────────────────────────────────→ │
       │                    │                     │
       │                    │  ⑥ Webhook 通知繳款  │
       │                    │ ←──────────────────┤
       │                    │  ⑦ 自動分配還款       │
       │                    │   (FIFO 邏輯)       │
       │                    │                     │
```

---

## 階段一：建立虛擬帳號

### 1. 前端發起請求

```http
POST /api/v1/contracts/10/virtual-account
Authorization: Bearer <token>
Content-Type: application/json

{
  "check_repeat": "N",      // 是否可重複入帳
  "check_single": "Y",      // 是否檢核單筆金額
  "single_limit": "100000", // 單筆限額
  "check_total": "Y",       // 是否檢核總額
  "total_limit": "80000",   // 總額限制
  "check_deadline": "Y",    // 是否檢核期限
  "deadline": "202512311200", // 付款期限
  "recycle_date": "20251231"  // 帳號回收日
}
```

### 2. 系統處理流程

#### 📁 檔案：`internal/payment/bankva/handlers/handler.go`
```go
// Handler 收到請求
func (h *VirtualAccountHandler) RegisterVirtualAccount(c *gin.Context) {
    contractID := c.Param("id")
    
    // 1. 查詢合約資訊（取得 case_id）
    contract := // 從資料庫查詢
    
    // 2. 產生虛擬帳號（16碼）
    virtualAccount := generateVirtualAccountNumber()
    
    // 3. 呼叫 Service
    va, err := h.service.RegisterVirtualAccount(ctx, &service.RegisterVirtualAccountRequest{
        ContractID:     &contractID,
        CaseID:         &contract.CaseID,  // ⭐ 綁定案件ID
        VirtualAccount: virtualAccount,
        CheckRepeat:    "N",
        // ...
    })
}
```

#### 📁 檔案：`internal/payment/bankva/service/service.go`
```go
func (s *VirtualAccountService) RegisterVirtualAccount(ctx, req) {
    // 1. 產生 UUID
    requestUUID := generateUUID()
    
    // 2. 呼叫板信 API
    if s.bankClient != nil {
        resp, err := s.bankClient.RegisterAccount(ctx, &models.RegisterAccountRequestData{
            UUID:        requestUUID,
            VTACCT:      "9999123456789012",  // 虛擬帳號
            CHKREPEAT:   "N",
            // ...
        })
    }
    
    // 3. 儲存到資料庫
    va := &entities.VirtualAccount{
        ContractID:      req.ContractID,
        CaseID:          req.CaseID,        // ⭐ 關鍵：儲存 case_id
        UUID:            responseUUID,
        VirtualAccount:  "9999123456789012",
        Status:          "active",
        // ...
    }
    s.vaRepo.Create(ctx, va)
}
```

#### 📁 檔案：`internal/payment/bankva/client/client.go`
```go
func (c *BankVAClient) RegisterAccount(ctx, req) {
    // 呼叫板信 API
    url := c.baseURL + "/api/v1/VTAM/RegisterAccount"
    
    // 加密簽章
    signature := c.crypto.SignWithRSA(jsonData)
    
    // 發送 HTTP POST
    resp := http.Post(url, encryptedData)
    
    return response, nil
}
```

### 3. 資料庫儲存結果

**表：`virtual_accounts`**
| id | contract_id | case_id | virtual_account | status |
|----|-------------|---------|----------------|--------|
| 1  | 10          | **22**  | 9999123456789012 | active |

⭐ **關鍵點**：虛擬帳號 `9999123456789012` 已綁定 `case_id = 22`

---

## 階段二：客戶匯款

### 1. 客戶操作

```
客戶打開網銀 APP
  ↓
選擇轉帳
  ↓
輸入虛擬帳號：9999123456789012
  ↓
輸入金額：5,454 元
  ↓
確認轉帳
  ↓
板信銀行收到款項
```

### 2. 板信銀行發送 Webhook

```http
POST https://your-domain.com/api/v1/webhooks/bankva/payment
Content-Type: application/json

{
  "UUID": "d4e5f6g7-h8i9-j0k1-l2m3-n4o5p6q7r8s9",
  "VTACCT": "9999123456789012",         // ⭐ 只有虛擬帳號
  "TXNAMOUNT": "5454",                  // 匯款金額
  "TXNDATETIME": "20251108120000",      // 交易時間
  "PAYBANK": "822",                     // 付款銀行
  "PAYACCT": "1234567890",              // 付款帳號
  "HOSTTXNSEQNO": "TXN20251108001",     // 交易序號
  "KeySN": "ABC123",
  "HMACSIGNATURE": "3a7b9c2d..."        // 簽章驗證
}
```

⭐ **注意**：板信只告訴你虛擬帳號 `9999123456789012`，**沒有** `case_id`！

---

## 階段三：自動分配還款

### 1. Webhook 接收與驗證

#### 📁 檔案：`internal/payment/bankva/handlers/handler.go`
```go
func (h *VirtualAccountHandler) HandlePaymentNotification(c *gin.Context) {
    var notification models.PaymentNotificationRequest
    c.BindJSON(&notification)
    
    // 1. 驗證簽章
    if !h.service.VerifySignature(notification) {
        c.JSON(400, "Invalid signature")
        return
    }
    
    // 2. 處理繳款
    err := h.service.ProcessPaymentNotification(ctx, &notification.Data)
    
    c.JSON(200, gin.H{"status": "success"})
}
```

### 2. 查詢虛擬帳號資訊（取得 case_id）

#### 📁 檔案：`internal/payment/bankva/service/service.go` (line 168-172)
```go
func (s *VirtualAccountService) ProcessPaymentNotification(ctx, notification) {
    // ⭐ 關鍵步驟：用虛擬帳號查詢 case_id
    va, err := s.vaRepo.FindByVirtualAccount(ctx, "9999123456789012")
    // va.CaseID = 22  ← 從資料庫取得！
    
    // 記錄繳款到 payments 表
    payment := &entities.Payment{
        ContractID:       va.ContractID,
        CaseID:           va.CaseID,      // ⭐ 取得 case_id
        UUID:             notification.UUID,
        VirtualAccount:   "9999123456789012",
        Amount:           "5454",
        PaymentDateTime:  "20251108120000",
        Status:           "processed",
    }
    s.paymentRepo.Create(ctx, payment)
    
    // ⭐ 呼叫自動分配服務
    if s.allocationService != nil && va.CaseID != nil {
        result, err := s.allocationService.AllocatePayment(ctx, &allocation.AllocationRequest{
            CaseID:        22,           // ⭐ 從虛擬帳號取得
            PaymentAmount: 5454.0,
            PaymentDate:   time.Now(),
            PaymentID:     payment.ID,
        })
    }
}
```

### 3. FIFO 自動分配邏輯

#### 📁 檔案：`internal/payment/bankva/allocation/service.go`
```go
func (s *AllocationService) AllocatePayment(ctx, req) {
    // 1. 查詢未繳清發票（FIFO：按期數排序）
    unpaidInvoices := s.invoiceRepo.FindUnpaidByCaseID(ctx, 22)
    
    // 結果：
    // [
    //   {invoice_id: 115, installment: 1, amount_due: 5454, amount_received: 0},
    //   {invoice_id: 116, installment: 2, amount_due: 5454, amount_received: 0},
    //   {invoice_id: 117, installment: 3, amount_due: 5454, amount_received: 0},
    //   ...
    // ]
    
    remainingAmount := 5454.0  // 入帳金額
    
    // 2. 依序分配
    for _, invoice := range unpaidInvoices {
        if remainingAmount <= 0 {
            break
        }
        
        // 計算該期還需要繳多少
        needed := invoice.AmountDue - invoice.AmountReceived  // 5454 - 0 = 5454
        
        // 決定這期可以分配多少
        allocated := min(needed, remainingAmount)  // min(5454, 5454) = 5454
        
        // ⭐ 優先抵利息，剩餘抵本金
        remainingInterest := invoice.Interest - invoice.InterestReceived  // 1800 - 0 = 1800
        
        if allocated <= remainingInterest {
            interestAllocated = allocated      // 利息
            principalAllocated = 0             // 本金
        } else {
            interestAllocated = remainingInterest  // 1800
            principalAllocated = allocated - 1800  // 5454 - 1800 = 3654
        }
        
        // ⭐ 更新發票
        invoice.AmountReceived += 5454         // 0 + 5454 = 5454
        invoice.InterestReceived += 1800       // 0 + 1800 = 1800
        invoice.PrincipalReceived += 3654      // 0 + 3654 = 3654
        
        // 計算欠繳/溢繳
        if invoice.AmountReceived < invoice.AmountDue {
            invoice.Overdue = invoice.AmountDue - invoice.AmountReceived  // 0
        }
        
        // 更新剩餘本金
        invoice.OutstandingPrincipal = invoice.Principal - invoice.PrincipalReceived
        
        // ⭐ 更新狀態
        if invoice.AmountReceived >= invoice.AmountDue {
            invoice.InvoiceStatus = 1  // 已繳清
            invoice.PaymentDate = now
        } else if invoice.AmountReceived > 0 {
            invoice.InvoiceStatus = 2  // 部分繳款 ✨ 新增
        } else {
            invoice.InvoiceStatus = 0  // 未繳
        }
        
        // 儲存更新
        s.invoiceRepo.UpdateInvoicePayment(ctx, invoice)
        
        // 扣除已分配金額
        remainingAmount -= allocated  // 5454 - 5454 = 0
    }
    
    return result
}
```

### 4. 資料庫更新結果

**表：`invoice`**
| invoice_id | case_id | installment | amount_due | amount_received | interest_received | principal_received | overdue | invoice_status | payment_date |
|------------|---------|-------------|------------|-----------------|-------------------|-------------------|---------|----------------|--------------|
| 115        | 22      | 1           | 5454       | **5454**        | **1800**          | **3654**          | **0**   | **1**          | 2025-11-08   |
| 116        | 22      | 2           | 5454       | 0               | 0                 | 0                 | 0       | 0              | NULL         |
| 117        | 22      | 3           | 5454       | 0               | 0                 | 0                 | 0       | 0              | NULL         |

**表：`payments`**
| id | case_id | virtual_account  | amount | payment_datetime | status    |
|----|---------|------------------|--------|------------------|-----------|
| 1  | 22      | 9999123456789012 | 5454   | 20251108120000   | processed |

---

## 關鍵資料表結構

### 1. `virtual_accounts` 表（虛擬帳號）
```sql
CREATE TABLE virtual_accounts (
    id INT PRIMARY KEY AUTO_INCREMENT,
    contract_id INT,                    -- 合約ID
    case_id INT,                        -- ⭐ 案件ID（關鍵欄位）
    virtual_account VARCHAR(16) UNIQUE, -- 虛擬帳號
    status VARCHAR(20),                 -- active/cancelled
    total_accumulate VARCHAR(10),       -- 累計金額
    created_at TIMESTAMP,
    INDEX idx_case_id (case_id),
    INDEX idx_virtual_account (virtual_account)
);
```

### 2. `payments` 表（繳款記錄）
```sql
CREATE TABLE payments (
    id INT PRIMARY KEY AUTO_INCREMENT,
    contract_id INT,
    case_id INT,                    -- ⭐ 案件ID
    uuid VARCHAR(36) UNIQUE,        -- 板信的 UUID
    virtual_account VARCHAR(16),    -- 虛擬帳號
    amount VARCHAR(10),             -- 入帳金額
    payment_datetime VARCHAR(14),   -- 入帳時間
    status VARCHAR(20),             -- processed
    processed_at TIMESTAMP,
    INDEX idx_case_id (case_id),
    INDEX idx_uuid (uuid)
);
```

### 3. `invoice` 表（分期帳單）
```sql
CREATE TABLE invoice (
    invoice_id INT PRIMARY KEY AUTO_INCREMENT,
    case_id INT,                      -- ⭐ 案件ID
    installment INT,                  -- 期數
    invoice_status INT,               -- 0:未繳, 1:已繳, 2:部分繳款 ✨
    amount_due INT,                   -- 應繳金額
    amount_received INT,              -- 實收金額
    interest INT,                     -- 應繳利息
    interest_received INT,            -- 實收利息
    principal INT,                    -- 應繳本金
    principal_received INT,           -- 實收本金
    overdue INT,                      -- 欠繳金額
    overpaid INT,                     -- 溢繳金額
    outstanding_principal INT,        -- 剩餘本金
    payment_date TIMESTAMP,           -- 繳款日期
    due_date TIMESTAMP,               -- 到期日
    INDEX idx_case_installment (case_id, installment)
);
```

---

## API 端點總覽

### 對外 API（你的系統提供）

#### 虛擬帳號管理
```
POST   /api/v1/contracts/:id/virtual-account    # 建立虛擬帳號
GET    /api/v1/contracts/:id/virtual-account    # 查詢虛擬帳號
DELETE /api/v1/contracts/:id/virtual-account    # 註銷虛擬帳號
GET    /api/v1/contracts/:id/payments           # 查詢繳款記錄
```

#### Webhook（板信呼叫）
```
POST /api/v1/webhooks/bankva/payment  # 繳款通知
POST /api/v1/webhooks/bankva/block    # 圈存通知
```

#### 測試 API（開發用）
```
POST /api/v1/cases/:case_id/simulate-payment     # 模擬繳款
GET  /api/v1/cases/:case_id/unpaid-invoices      # 查詢未繳清發票
GET  /api/v1/cases/:case_id/invoice-summary      # 查詢發票摘要
```

#### 舊的手動繳款 API
```
PUT /api/v1/invoices/:id/payment  # 手動更新單期繳款（人工記帳用）
```

### 板信 API（你的系統呼叫）

```
POST {{domain}}/api/v1/VTAM/RegisterAccount   # 註冊虛擬帳號
POST {{domain}}/api/v1/VTAM/QueryAccount      # 查詢虛擬帳號
POST {{domain}}/api/v1/VTAM/CancelAccount     # 註銷虛擬帳號
POST {{domain}}/api/v1/VTAM/ChangeLimit       # 修改金額限制
POST {{domain}}/api/v1/VTAM/BlockAmount       # 圈存
POST {{domain}}/api/v1/VTAM/ReleaseBlockAmt   # 解除圈存
POST {{domain}}/api/v1/VTAM/CancelBlockAmt    # 取消圈存
POST {{domain}}/api/v1/VTAM/CreateQRCode      # 產生 QRCode
POST {{domain}}/api/v1/VTAM/QueryQRCode       # 查詢 QRCode
```

---

## 常見問題 FAQ

### Q1: 板信 Webhook 只給虛擬帳號，怎麼知道是哪個客戶？
**A:** 透過 `virtual_accounts` 表查詢：
```go
va := s.vaRepo.FindByVirtualAccount(ctx, "9999123456789012")
caseID := va.CaseID  // 取得 case_id = 22
```

### Q2: 客戶繳 5000 元（短繳 454），會發生什麼？
**A:** 
- 第 1 期：分配 5000 元
  - `amount_received = 5000`
  - `interest_received = 1800`（優先抵利息）
  - `principal_received = 3200`
  - `overdue = 454`（欠繳）
  - `invoice_status = 2`（部分繳款）✨
- 第 2 期：還是 0（沒錢分配）

### Q3: 客戶一次繳 20000 元，會怎麼分配？
**A:** FIFO 邏輯：
- 第 1 期：5454 → 繳清 ✅
- 第 2 期：5454 → 繳清 ✅
- 第 3 期：5454 → 繳清 ✅
- 第 4 期：3638 → 部分繳款（`invoice_status = 2`）
- 剩餘：0

### Q4: 新 API 跟舊的 `PUT /invoices/:id/payment` 有什麼差別？
**A:** 
| 項目 | 新 API (simulate-payment) | 舊 API (invoices/:id/payment) |
|------|--------------------------|-------------------------------|
| **功能** | **自動分配一筆款項到多期** | **手動更新指定單期** |
| **場景** | 銀行匯款（Webhook） | 人工記帳/調整 |
| **邏輯** | FIFO + 優先抵利息 | 直接更新數值 |

**建議：兩個 API 保持獨立，各司其職。**

### Q5: invoice_status 的值代表什麼？
**A:** 
- **0**: 未繳款（`amount_received = 0`）
- **2**: 部分繳款（`0 < amount_received < amount_due`）✨ 新增
- **1**: 已繳清（`amount_received >= amount_due`）

### Q6: 如果客戶匯錯帳號怎麼辦？
**A:** 
- 如果匯到不存在的虛擬帳號：板信不會接受（帳號無效）
- 如果匯到別人的虛擬帳號：會分配到該帳號綁定的 case_id

### Q7: 測試時沒有板信環境怎麼辦？
**A:** 使用測試 API：
```http
POST /api/v1/cases/22/simulate-payment
{
  "amount": 5454
}
```
這個 API 會跳過板信，直接模擬分配邏輯。

### Q8: outstanding_principal 是什麼？
**A:** 剩餘本金（累計往後所有期數的未繳本金）
- 目前實作：`invoice.Principal - invoice.PrincipalReceived`（單期剩餘）
- 實際應該：累計往後總剩餘本金（待主管確認）

---

## 檔案結構導覽

```
internal/payment/bankva/
├── models/models.go              # API 資料結構（9組板信API）
├── entities/                     # 資料庫 Entity
│   ├── virtual_account.go        # 虛擬帳號
│   ├── payment.go                # 繳款記錄
│   └── block_amount.go           # 圈存記錄
├── repository/repository.go      # 虛擬帳號 CRUD
├── service/service.go            # 業務邏輯（含 Webhook 處理）
├── client/                       # 板信 API 客戶端
│   ├── client.go                 # HTTP Client
│   └── config.go                 # 配置
├── crypto/                       # 加密工具
│   ├── crypto.go                 # RSA, SHA256withRSA
│   └── hmac.go                   # HmacSHA256
├── handlers/
│   ├── handler.go                # 虛擬帳號 Handler
│   └── allocation_handler.go     # 還款分配測試 Handler
├── allocation/                   # 還款分配服務 ⭐
│   ├── models.go                 # 分配資料結構
│   ├── invoice_repository.go    # Invoice CRUD
│   └── service.go                # FIFO 分配邏輯
└── routes.go                     # 路由註冊
```

---

## 開發者備註

### 環境變數配置（等板信提供金鑰後設定）
```env
BANK_VA_BASE_URL=https://api.bank.com
BANK_VA_MERCHANT_ID=YOUR_MERCHANT_ID
BANK_VA_RSA_PRIVATE_KEY=-----BEGIN RSA PRIVATE KEY-----...
BANK_VA_BANK_PUBLIC_KEY=-----BEGIN PUBLIC KEY-----...
BANK_VA_HMAC_KEY=YOUR_HMAC_KEY
```

### 待確認事項
1. ⚠️ `outstanding_principal` 定義（單期 vs 累計）
2. ⚠️ `payment_date` 是否在部分繳款時清空
3. ✅ `invoice_status = 2` 已實作（部分繳款）

### 測試資料
- case_id: 22
- 分期數: 18 期
- 每期金額: 5454 元（本金 3654 + 利息 1800）
- 總金額: 80000 元

---

**最後更新**：2025-11-08  
**開發分支**：B-1107-01  
**版本**：v1.0
