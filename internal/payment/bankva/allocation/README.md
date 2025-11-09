# 板信虛擬帳號還款分配服務

## 📋 功能說明

當客戶透過虛擬帳號匯款時，系統會自動將款項分配到各期發票（invoice表）。

### 核心邏輯

1. **FIFO（先進先出）原則**：按期數順序，優先抵扣最早的未繳清期數
2. **優先抵利息**：每期款項先抵利息，剩餘抵本金
3. **支援部分繳款**：金額不足時標記為「部分繳款」
4. **自動處理溢繳**：超額繳款自動分配到下一期

## 🎯 使用場景

### 場景 1：正常繳款（每期 5000）

```
案件：12期，每期應繳5000，已繳5期

入帳 5000 →  自動分配到第6期 → 第6期標記為「已繳清」
```

### 場景 2：短繳 + 補繳

```
第一筆：4950 進來
  → 分配到第6期
  → 第6期狀態：「部分繳款」(已繳 4950，待繳 50)

第二筆：5050 進來
  → 先補足第6期的 50 → 第6期「已繳清」
  → 剩餘 5000 分配到第7期 → 第7期「已繳清」
```

### 場景 3：一次繳兩期

```
入帳 10000 → 
  → 分配 5000 到第6期「已繳清」
  → 分配 5000 到第7期「已繳清」
```

## 📊 資料流程

```
板信推送繳款通知 (Webhook)
    ↓
1. 記錄到 payments 表
    ↓
2. AllocationService.AllocatePayment()
    ↓
3. 查詢 invoice 表未繳清的期數（按 installment 排序）
    ↓
4. FIFO 分配邏輯
    ↓
5. 更新 invoice 表的繳款資訊
   - amount_received（實收金額）
   - interest_received（實收利息）
   - principal_received（實收本金）
   - invoice_status（0:未繳, 1:已繳）
   - overdue（欠繳金額）
   - overpaid（溢繳金額）
    ↓
6. 返回分配結果
```

## 💻 程式碼結構

```
internal/payment/bankva/allocation/
├── models.go              # 資料結構定義
├── invoice_repository.go  # Invoice 資料庫操作
└── service.go             # 還款分配核心邏輯
```

### 主要模組

#### 1. AllocationService（分配服務）

```go
type AllocationService struct {
    invoiceRepo InvoiceRepository
    strategy    AllocationStrategy // FIFO/InterestFirst/OverdueFirst
}

func (s *AllocationService) AllocatePayment(
    ctx context.Context, 
    req *AllocationRequest,
) (*AllocationResult, error)
```

#### 2. InvoiceRepository（發票資料庫）

```go
type InvoiceRepository interface {
    FindUnpaidByCaseID(ctx context.Context, caseID int) ([]*Invoice, error)
    UpdateInvoicePayment(ctx context.Context, invoice *Invoice) error
}
```

## 🔧 如何使用

### 自動觸發（已整合）

當板信推送繳款通知時，系統會自動執行分配：

```go
// internal/payment/bankva/service/service.go
func (s *VirtualAccountService) ProcessPaymentNotification(...) {
    // 1. 記錄繳款
    // 2. 自動分配（已整合）
    result, err := s.allocationService.AllocatePayment(ctx, allocationReq)
}
```

### 手動呼叫

```go
allocationService := allocation.NewAllocationService(invoiceRepo)

result, err := allocationService.AllocatePayment(ctx, &allocation.AllocationRequest{
    CaseID:        1,
    PaymentAmount: 5000.0,
    PaymentDate:   time.Now(),
    PaymentID:     123,
})

// result.FullyPaidCount - 完全繳清的期數
// result.PartialPaidCount - 部分繳款的期數
// result.RemainingAmount - 溢繳金額
```

## 📈 分配結果範例

```json
{
  "allocations": [
    {
      "invoice_id": 101,
      "installment": 6,
      "allocated_amount": 5000,
      "previous_paid": 0,
      "new_paid_amount": 5000,
      "amount_due": 5000,
      "status": "paid",
      "interest_allocated": 500,
      "principal_allocated": 4500
    }
  ],
  "total_allocated": 5000,
  "remaining_amount": 0,
  "fully_paid_count": 1,
  "partial_paid_count": 0
}
```

## 🗃️ Invoice 表更新欄位

| 欄位 | 說明 | 更新邏輯 |
|------|------|----------|
| `amount_received` | 實收金額 | += 本次分配金額 |
| `interest_received` | 實收利息 | += 分配到利息的金額 |
| `principal_received` | 實收本金 | += 分配到本金的金額 |
| `invoice_status` | 發票狀態 | 0:未繳 → 1:已繳（當 amount_received >= amount_due） |
| `payment_date` | 完成繳費日期 | 繳清時更新為當前時間 |
| `overdue` | 欠繳金額 | amount_due - amount_received（如果 < 0 則為 0） |
| `overpaid` | 溢繳金額 | amount_received - amount_due（如果 < 0 則為 0） |
| `outstanding_principal` | 剩餘本金 | principal - principal_received |

## ⚙️ 配置選項

### 分配策略（未來可擴展）

```go
const (
    StrategyFIFO            = "fifo"             // 先進先出（目前使用）
    StrategyInterestFirst   = "interest_first"   // 優先抵利息
    StrategyOverdueFirst    = "overdue_first"    // 優先抵欠款
)
```

## 🧪 測試建議

### 1. 正常繳款測試

```sql
-- 查詢未繳清的發票
SELECT * FROM invoice 
WHERE case_id = 1 
AND amount_received < amount_due
ORDER BY installment;

-- 模擬繳款後檢查
SELECT 
    installment,
    amount_due,
    amount_received,
    invoice_status,
    overdue,
    overpaid
FROM invoice 
WHERE case_id = 1
ORDER BY installment;
```

### 2. 短繳測試

```
第一筆：4950 → 檢查 amount_received, overdue
第二筆：5050 → 檢查兩期的狀態
```

### 3. 溢繳測試

```
一筆 15000 → 應該分配到 3 期
```

## ❗ 注意事項

1. **防重複處理**：payment 表的 UUID 必須唯一
2. **事務處理**：分配過程應在事務中執行（待實作）
3. **溢繳處理**：目前溢繳金額會記錄到最後一期的 overpaid 欄位
4. **錯誤處理**：分配失敗不影響繳款記錄，會記錄警告日誌

## 🔮 未來優化

- [ ] 支援多種分配策略切換
- [ ] 新增 payment_allocations 表記錄詳細分配歷史
- [ ] 支援退款處理
- [ ] 支援滯納金自動計算
- [ ] 支援預繳款管理
