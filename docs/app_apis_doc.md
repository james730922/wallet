# 前台 JSON API（Demo）

給前端串接用的精簡規格。Base URL：

```text
http://127.0.0.1:17801/api
```

## 共通格式

所有會員 API 統一使用 HTTP JSON，不再接受或回傳 Protobuf。GET 欄位放 query string，POST 欄位放 JSON body。回應預設就是 JSON，不必透過 `Accept` 切換格式。

欄位原始碼集中在 `service/internal/dto/request/` 與 `service/internal/dto/response/`，每個 DTO 各有獨立檔案，名稱以 `Request`／`Response` 區分。完整目錄請看 [API 欄位索引](../service/internal/dto/README.md)。

有 request body 時請帶：

```http
Accept: application/json
Content-Type: application/json
```

會員 API 另外帶登入成功取得的 token。token 直接放值，不加 `Bearer`：

```http
Authorization: <member-token>
```

成功使用 HTTP `200`。失敗格式：

```json
{
  "code": "401-2003",
  "message": "請重新登入"
}
```

每個 response 都有 `X-Trace-ID` header，可用於查 log。JSON 中值為 `0`、空字串或空陣列的欄位可能省略，前端請依型別視為預設值。

## API 一覽

| Method | Path | Token | 用途 |
| --- | --- | --- | --- |
| POST | `/registration` | 否 | 註冊 |
| POST | `/login` | 否 | 登入 |
| POST | `/logout` | 是 | 登出 |
| POST | `/update-pwd` | 是 | 修改登入密碼 |
| GET | `/security-passwd/first` | 是 | 是否第一次設定安全密碼 |
| POST | `/security-passwd/forget` | 是 | 取得安全密碼重設 token |
| POST | `/security-passwd/update` | 是 | 設定／修改安全密碼 |
| POST | `/security-passwd/identifier` | 是 | 驗證安全密碼 |
| GET | `/banks` | 是 | 銀行清單 |
| GET | `/deposit` | 是 | 存款單列表 |
| GET | `/deposit/methods` | 是 | 存款方式與帳號 |
| POST | `/deposit/order` | 是 | 建立存款單 |
| GET | `/transaction` | 是 | 交易紀錄 |
| GET | `/transaction/detail/:id` | 是 | 交易詳情 |
| POST | `/scan-pay/scan` | 是 | 解析付款碼字串 |
| POST | `/scan-pay/qrcode` | 是 | 解析 QR 圖片 |
| POST | `/scan-pay/pay` | 是 | 付款 |

## 註冊與登入

### `POST /registration`

```json
{
  "mobile": "13800000001",
  "country_code": "86",
  "passwd": "demo1234",
  "confirm_passwd": "demo1234",
  "qq_acount": "12345678",
  "name": "王小明",
  "invite_code": "",
  "mode": 0
}
```

注意：`qq_acount` 是目前 API 的既有拼字。登入密碼長度為 8–16 字元。

Response：

```json
{
  "token": "member-token",
  "mobile": "13800000001",
  "country_code": "86"
}
```

### `POST /login`

```json
{
  "mobile": "13800000000",
  "country_code": "86",
  "passwd": "demo1234"
}
```

Response 格式與註冊相同。本地 demo 帳號為 `86 / 13800000000 / demo1234`，安全密碼為 `123456`。

### `POST /logout`

Request：空物件 `{}`。

```json
{
  "status": 1
}
```

### `POST /update-pwd`

```json
{
  "mobile": "13800000000",
  "country_code": "86",
  "passwd": "demo1234",
  "new_passwd": "demo5678",
  "confirm_new_passwd": "demo5678"
}
```

Response 會回傳新的 `token`、`mobile`、`country_code`。舊 token 立即失效，前端要用新 token 覆蓋。

## 安全密碼

安全密碼固定為 6 位數字。

### `GET /security-passwd/first`

```json
{
  "status": 1
}
```

`1` 表示尚未設定；`0` 或省略 `status` 表示已設定。

### `POST /security-passwd/forget`

```json
{
  "mobile": "13800000000",
  "qq_account": "12345678",
  "name": "測試會員",
  "login_passwd": "demo1234"
}
```

Response：

```json
{
  "status": 1,
  "token": "reset-token"
}
```

### `POST /security-passwd/update`

首次設定：

```json
{
  "type": 0,
  "new_passwd": "123456"
}
```

知道舊安全密碼時修改：

```json
{
  "type": 1,
  "passwd": "123456",
  "new_passwd": "654321"
}
```

忘記密碼後重設：

```json
{
  "type": 2,
  "new_passwd": "654321",
  "token": "reset-token"
}
```

成功 response：`{"status":1}`。

### `POST /security-passwd/identifier`

```json
{
  "passwd": "123456"
}
```

Response：`{"token":"security-token"}`。目前掃碼付款仍直接傳安全密碼，不使用這個 token。

## 銀行與存款

### `GET /banks`

```json
{
  "data": [
    {"code": "ICBC", "name": "工商銀行", "image": "image-url"}
  ]
}
```

### `GET /deposit`

```text
/deposit?status=-1&page_index=1&page_size=25
```

`status`：`-1` 全部、`0` 待確認、`1` 成功、`2` 取消、`3` 暫停。若不傳，預設是 `0`，不是全部。

```json
{
  "paging": {"page_index": 1, "page_size": 25, "total_page": 1, "total_row": 1},
  "data": [
    {
      "id": "10001",
      "added_time": "2026-10-05T01:00:00Z",
      "update_time": "2026-10-05T01:00:00Z",
      "currency_code": "CNY",
      "amount": 100,
      "bonus_amount": 5,
      "bonus_rate": 5,
      "status": "待確認"
    }
  ]
}
```

### `GET /deposit/methods`

```json
{
  "methods": [
    {"id": "1", "name": "銀行轉帳", "type": "bank", "icon": "icon-url"}
  ],
  "items": [
    {
      "id": "1",
      "accounts": [
        {
          "id": "10",
          "bank_name": "工商銀行",
          "bank_image": "image-url",
          "account_name": "Demo",
          "account_number": "1234567890",
          "account_branch": "台北",
          "min": 100,
          "max": 50000,
          "qr_code": "qr-image-url"
        }
      ]
    }
  ]
}
```

以 `methods[].id` 對應 `items[].id`，建立訂單時使用 `accounts[].id`。

### `POST /deposit/order`

```json
{
  "account_id": "10",
  "amount": 100,
  "pay_name": "王小明"
}
```

`amount` 必須是正整數並符合該帳號的 min/max。Response：

```json
{
  "id": "deposit-order-id"
}
```

## 交易紀錄

### `GET /transaction`

```text
/transaction?class=0&page_index=1&page_size=25
```

`class`：`0` 全部、`3` 存款、`4` 掃碼付款。`5` 尚未完成過濾，前端暫勿使用。

```json
{
  "paging": {"page_index": 1, "page_size": 25, "total_page": 1, "total_row": 1},
  "data": [
    {
      "id": "transaction-id",
      "class": "掃碼支付",
      "source_type": "掃碼支付確認",
      "amount": 100,
      "changed_balance": -100,
      "added_time": "2026-10-05T01:00:00Z",
      "brand_name": ""
    }
  ]
}
```

### `GET /transaction/detail/:id`

```json
{
  "data": {
    "id": "transaction-id",
    "member_id": "member-id",
    "source_type": "掃碼支付確認",
    "source_id": "order-id",
    "amount": 100,
    "current_total_amount": 1000,
    "changed_total_amount": -100,
    "current_balance": 1000,
    "changed_balance": -100,
    "added_time": "2026-10-05T01:00:00Z",
    "remarks": ""
  }
}
```

## 掃碼支付

### `POST /scan-pay/scan`

```json
{
  "qr_code": "掃描器讀出的完整付款碼字串"
}
```

Response：

```json
{
  "id": "scanpay-record-id",
  "amount": 100,
  "expired_time": "2026-10-05T02:00:00Z"
}
```

### `POST /scan-pay/qrcode`

```json
{
  "qr_code": "PNG或JPEG圖片的純Base64字串"
}
```

不要包含 `data:image/png;base64,` 前綴；解碼後最大 4 MiB。Response 與 `/scan` 相同。這支 API 是解析圖片，不是產生 QR code。

### `POST /scan-pay/pay`

```json
{
  "id": "scanpay-record-id",
  "amount": 100,
  "passwd": "123456"
}
```

`id` 與 `amount` 必須原樣使用掃描 response 的值。

```json
{
  "status": 1,
  "amount": 100,
  "remark": ""
}
```

Failure 訂單已作廢，不可自動重送付款；必須重新取得付款碼。

## 健康檢查

以下不加 `/api`：

| Method | URL | Response |
| --- | --- | --- |
| GET | `http://127.0.0.1:17801/livez` | `{"status":"alive"}` |
| GET | `http://127.0.0.1:17801/readyz` | DB／Redis readiness JSON |
| GET | `http://127.0.0.1:17801/metrics` | Prometheus metrics |

## 前端注意事項

- 所有 ID 都當 string，不要轉成 JavaScript `Number`。
- 金額顯示與計算請使用 decimal library。
- 非 2xx response 依 `{code,message}` 處理。
- HTTP timeout 不代表付款失敗，掃碼付款不可盲目重送。
