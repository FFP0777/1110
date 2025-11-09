# 虛擬帳號 API

## 板信虛擬帳號 API 測試指南

### 📚 API 分類

本系統的虛擬帳號功能分為三層：

#### 🔵 第 1 層：呼叫板信 API（由我們發起）
**這些 API 需要加密、簽章、驗算**

| 功能 | HTTP | 路徑 | 說明 |
|------|------|------|------|
| 更換金鑰 | POST | `https://{domain}/VTAM/ChangeKey` | 需要板信金鑰 |
| 啟用金鑰 | POST | `https://{domain}/VTAM/ConfirmKey` | 需要板信金鑰 |
| 虛擬帳號註冊 | POST | `https://{domain}/VTAM/RegisterAccount` | 需要板信金鑰 |
| 虛擬帳號取款 | POST | `https://{domain}/VTAM/Appropriation` | 需要板信金鑰 |
| 虛擬帳號註銷 | POST | `https://{domain}/VTAM/CancelAccount` | 需要板信金鑰 |
| QRCode 註冊 | POST | `https://{domain}/VTAM/RegisterAccountQRCode` | 需要板信金鑰 |

#### 🟢 第 2 層：本地 API（我們提供）
**這些 API 管理本地資料庫的虛擬帳號紀錄**

| 功能 | HTTP | 路徑 | 說明 |
|------|------|------|------|
| 本地建立虛擬帳號 | POST | `/contracts/:id/virtual-account` | 不呼叫板信，只存本地 |
| 本地查詢虛擬帳號 | GET | `/contracts/:id/virtual-account` | 查詢本地紀錄 |
| 本地註銷虛擬帳號 | DELETE | `/contracts/:id/virtual-account` | 刪除本地紀錄 |
| 本地查詢繳款記錄 | GET | `/contracts/:id/payments` | 查詢本地繳款紀錄 |

#### 🟡 第 3 層：Webhook（板信推送）
**這些 API 接收板信的通知**

| 功能 | HTTP | 路徑 | 說明 |
|------|------|------|------|
| 繳款通知 | POST | `/webhooks/bankva/payment` | 板信推送繳款通知 |
| 圈存通知 | POST | `/webhooks/bankva/block` | 板信推送圈存通知 |

---

## 🧪 現在可以測試的（無需板信金鑰）

### 1️⃣ 本地 API 測試

#### 建立虛擬帳號本地紀錄
```bash
POST http://localhost:8080/contracts/1/virtual-account
Content-Type: application/json

{
  "virtual_account": "1234567890123456",
  "check_repeat": "N",
  "check_single": "Y",
  "single_limit": "5000000",
  "check_total": "Y",
  "total_limit": "10000000",
  "check_deadline": "Y",
  "deadline": "202511301200",
  "recycle_date": "20251201"
}
```

**欄位說明：**
- `virtual_account`: 16 碼虛擬帳號
- `check_repeat`: 是否可重複入帳 (Y/N)
- `check_single`: 是否檢核單筆金額 (Y/N)
- `single_limit`: 單筆金額限制
- `check_total`: 是否檢核總金額 (Y/N)
- `total_limit`: 總金額限制
- `check_deadline`: 是否檢核付款期限 (Y/N)
- `deadline`: 付款期限 (YYYYMMDDhhmm)
- `recycle_date`: 虛擬帳號回收日期 (YYYYMMDD)

**預期回應：**
```json
{
  "message": "virtual account registered successfully",
  "virtual_account": "1234567890123456",
  "uuid": "550e8400-e29b-41d4-a716-446655440000",
  "status": "active"
}
```

---

#### 查詢虛擬帳號本地紀錄
```bash
GET http://localhost:8080/contracts/1/virtual-account
```

**預期回應：**
```json
{
  "id": 1,
  "contract_id": 1,
  "uuid": "550e8400-e29b-41d4-a716-446655440000",
  "virtual_account": "1234567890123456",
  "check_repeat": "N",
  "single_limit": "5000000",
  "total_limit": "10000000",
  "total_accumulate": "0",
  "deadline": "202511301200",
  "status": "active",
  "registered_at": "2025-11-07T10:30:00Z"
}
```

---

#### 註銷虛擬帳號本地紀錄
```bash
DELETE http://localhost:8080/contracts/1/virtual-account
```

**預期回應：**
```json
{
  "message": "virtual account cancelled successfully",
  "virtual_account": "1234567890123456",
  "status": "cancelled"
}
```

---

#### 查詢繳款記錄
```bash
GET http://localhost:8080/contracts/1/payments
```

**預期回應：**
```json
{
  "contract_id": 1,
  "virtual_account": "1234567890123456",
  "total_payments": 2,
  "payments": [
    {
      "id": 1,
      "uuid": "payment-uuid-001",
      "amount": "1000000",
      "payment_datetime": "20251107103000",
      "pay_bank": "012",
      "pay_account": "1234567890",
      "status": "processed",
      "created_at": "2025-11-07T10:30:00Z"
    }
  ]
}
```

---

### 2️⃣ Webhook 通知測試（模擬板信推送）

#### 模擬繳款通知
```bash
POST http://localhost:8080/webhooks/bankva/payment
Content-Type: application/json

{
  "ReturnCode": "0000",
  "UUID": "payment-uuid-001",
  "VTACCT": "1234567890123456",
  "TXNAMOUNT": "1000000",
  "TXNDATETIME": "20251107103000",
  "PAYBANK": "012",
  "PAYACCT": "1234567890",
  "HOSTTXNSEQNO": "123456",
  "KeySN": "KEY001",
  "SHA-256": "mock-signature"
}
```

**欄位說明（來自規格書第 8 節）：**
- `ReturnCode`: 0000=成功
- `UUID`: 唯一序號
- `VTACCT`: 虛擬帳號
- `TXNAMOUNT`: 交易金額
- `TXNDATETIME`: 入帳日期時間 (yyyymmddHHmmssSS)
- `PAYBANK`: 轉出行銀行代碼
- `PAYACCT`: 轉出帳號
- `HOSTTXNSEQNO`: 交易序號
- `KeySN`: 金鑰序號
- `SHA-256`: HmacSHA256 簽章

**預期回應：**
```json
{
  "ReturnCode": "0000",
  "UUID": "payment-uuid-001",
  "VTACCT": "1234567890123456",
  "SHA-256": "response-signature"
}
```

---

#### 模擬圈存通知
```bash
POST http://localhost:8080/webhooks/bankva/block
Content-Type: application/json

{
  "ReturnCode": "0000",
  "UUID": "block-uuid-001",
  "VTACCT": "1234567890123456",
  "Amount": "500000",
  "BlockDateTime": "20251107160000",
  "HoldCode": "01",
  "BlockCode": "02",
  "BlockRemark": "01",
  "TxnDateTime": "20251107160000",
  "HOSTTXNSEQNO": "123457",
  "KeySN": "KEY001",
  "SHA-256": "mock-signature"
}
```

**欄位說明（來自規格書第 9 節）：**
- `Amount`: 金額
- `BlockDateTime`: 圈存/解圈日期時間
- `HoldCode`: 報案來源 (01:本行 02:165反詐騙 03:警察局 04:同業 05:其他)
- `BlockCode`: 圈存理由 (01:法務扣押 02:自行扣押 03:圈存存款 04:本金設質 05:本息設質)
- `BlockRemark`: 註記 (01:圈存 02:解圈)
- `TxnDateTime`: 交易入帳時間

**預期回應：**
```json
{
  "ReturnCode": "0000",
  "UUID": "block-uuid-001",
  "VTACCT": "1234567890123456",
  "SHA-256": "response-signature"
}
```

---

## ⚠️ 暫時無法測試（等拿到板信金鑰）

### 呼叫板信 API 需要：

1. **RSA 加密** `CompanyNumber` 欄位
   - 演算法：RSA ECB/PKCS1Padding
   - 金鑰長度：2048 bits
   - 輸出格式：Base64URL

2. **SHA256withRSA 簽章**
   - 簽章內容：依 API 而不同（見規格書）
   - 輸出格式：Base64URL → 轉大寫 Hex

3. **HmacSHA256 驗算**
   - 種子：私鑰前 12 bytes (Hex) + 私鑰序號
   - 輸出格式：大寫 Hex 字串

---

## 🔑 拿到板信金鑰後的步驟

1. **準備金鑰檔案**
   ```bash
   mkdir keys
   # 放入板信提供的 .pem 檔案
   ```

2. **設定環境變數**
   ```bash
   BANKVA_PRIVATE_KEY_PATH=./keys/bankva_private.pem
   BANKVA_PUBLIC_KEY_PATH=./keys/bankva_public.pem
   BANKVA_KEY_SN=KEY001
   BANKVA_BASE_URL=https://api.bank.com.tw  # 板信提供的 domain
   ```

3. **測試呼叫板信 API**
   ```bash
   # 例如：虛擬帳號註冊
   POST https://api.bank.com.tw/VTAM/RegisterAccount
   ```

---

## 📋 完整測試流程

### 本地測試流程（無需金鑰）

```
1️⃣ POST /contracts/1/virtual-account
   → 建立本地虛擬帳號紀錄
   
2️⃣ GET /contracts/1/virtual-account
   → 確認本地紀錄已建立
   
3️⃣ POST /webhooks/bankva/payment
   → 模擬板信推送繳款通知
   
4️⃣ GET /contracts/1/payments
   → 確認繳款記錄已儲存
   
5️⃣ POST /webhooks/bankva/block
   → 模擬板信推送圈存通知
   
6️⃣ DELETE /contracts/1/virtual-account
   → 註銷本地虛擬帳號紀錄
```

### 完整流程（拿到金鑰後）

```
1️⃣ POST https://api.bank.com.tw/VTAM/RegisterAccount
   → 呼叫板信註冊虛擬帳號（返回虛擬帳號）
   
2️⃣ POST /contracts/1/virtual-account
   → 建立本地虛擬帳號紀錄
   
3️⃣ POST https://api.bank.com.tw/VTAM/Appropriation
   → 呼叫板信取款/撥款
   
4️⃣ [板信推送] POST /webhooks/bankva/payment
   → 接收繳款通知
   
5️⃣ [板信推送] POST /webhooks/bankva/block
   → 接收圈存通知
   
6️⃣ POST https://api.bank.com.tw/VTAM/CancelAccount
   → 呼叫板信註銷虛擬帳號
```

---

## 🛠️ 測試工具推薦

### 使用 Postman

1. **導入環境變數**
   ```json
   {
     "base_url": "http://localhost:8080",
     "contract_id": "1"
   }
   ```

2. **建立請求集合**
   - 本地 API 測試
   - Webhook 測試
   - 板信 API 測試（拿到金鑰後）

### 使用 cURL

```bash
# 建立虛擬帳號
curl -X POST http://localhost:8080/contracts/1/virtual-account \
  -H "Content-Type: application/json" \
  -d '{...}'

# 查詢虛擬帳號
curl -X GET http://localhost:8080/contracts/1/virtual-account

# 模擬繳款通知
curl -X POST http://localhost:8080/webhooks/bankva/payment \
  -H "Content-Type: application/json" \
  -d '{...}'
```

---

## 📊 資料庫驗證

測試完成後，用 MySQL Workbench 驗證資料是否正確儲存：

```sql
-- 查詢虛擬帳號
SELECT * FROM virtual_accounts WHERE contract_id = 1;

-- 查詢繳款記錄
SELECT * FROM payments WHERE contract_id = 1;

-- 查詢圈存記錄
SELECT * FROM block_amounts WHERE contract_id = 1;
```

---

## ✅ 測試檢查清單

### 本地 API 測試
- [ ] 建立虛擬帳號本地紀錄
- [ ] 查詢虛擬帳號本地紀錄
- [ ] 模擬繳款通知
- [ ] 模擬圈存通知
- [ ] 查詢繳款記錄
- [ ] 註銷虛擬帳號本地紀錄
- [ ] 驗證資料庫中的資料

### 板信 API 測試（拿到金鑰後）
- [ ] 更換金鑰 API
- [ ] 啟用金鑰 API
- [ ] 虛擬帳號註冊 API
- [ ] 虛擬帳號取款 API
- [ ] 虛擬帳號註銷 API
- [ ] QRCode 註冊 API
- [ ] Webhook 簽章驗證

---

## 🐛 常見問題

### Q: 為什麼呼叫板信 API 失敗？
A: 需要板信金鑰才能加密、簽章。拿到金鑰後放到 `keys/` 目錄，設定環境變數即可。

### Q: Webhook 簽章驗證失敗？
A: 目前簽章驗證未啟用（TODO），需要金鑰才能實施。

### Q: 如何測試加密功能？
A: 用測試金鑰生成：`openssl genrsa -out test.pem 2048`

---

## 📞 參考資料

- 規格書位置：`./虛擬帳號2.0_API_串接規格書.md`
- 加密工具：`internal/payment/bankva/crypto/`
- 配置指南：`internal/payment/bankva/config.go`
- 整合步驟：`internal/payment/bankva/README.md`
