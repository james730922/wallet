# Wallet API 黑箱測試範例

這個資料夾集中存放前台 Wallet API 的黑箱測試。測試只經由 HTTP 與公開的 JSON contract 操作系統，不會直接呼叫 controller、service、repository 或查詢資料庫。

測試使用 `api_blackbox` build tag，因此一般的 `go test ./...` 不會要求本機一定已經啟動 API。這套測試目前不綁 CI/CD，由開發者在 disposable demo 環境手動執行。

## 執行方式

先從 repository root 啟動 MySQL、Redis 與 API：

```bash
docker compose -f develop/tools/docker-compose.yaml up -d
GOFLAGS=-mod=vendor go run ./cmd/zqbapis
```

另一個 terminal 執行不改變主要業務狀態的案例：

```bash
make api-test
```

或直接執行：

```bash
GOFLAGS=-mod=vendor go test -tags=api_blackbox -count=1 -v ./service/tests/api
```

註冊、跨會員修改密碼與存款並發防重會建立測試資料，必須明確啟用：

```bash
make api-test-mutating
```

ScanPay 使用一次性 demo record，只有在重建 demo database 後才執行：

```bash
WALLET_API_RUN_MUTATING=1 \
WALLET_API_RUN_SCANPAY=1 \
GOFLAGS=-mod=vendor go test -tags=api_blackbox -count=1 -v ./service/tests/api
```

如果要重跑 ScanPay 成功流程，先重建 demo volume：

```bash
docker compose -f develop/tools/docker-compose.yaml down -v
docker compose -f develop/tools/docker-compose.yaml up -d
```

## 環境變數

| 變數 | 預設值 | 說明 |
| --- | --- | --- |
| `WALLET_API_BASE_URL` | `http://127.0.0.1:17801` | 被測 API 位址 |
| `WALLET_API_COUNTRY_CODE` | `86` | Demo 會員國碼 |
| `WALLET_API_MOBILE` | `13800000000` | Demo 會員手機 |
| `WALLET_API_PASSWORD` | `demo1234` | Demo 登入密碼 |
| `WALLET_API_SECURITY_PASSWORD` | `123456` | Demo 安全密碼 |
| `WALLET_API_QR_CODE` | Demo fixture QR | 可供 scan/pay 的簽章內容 |
| `WALLET_API_RUN_MUTATING` | `false` | 執行會建立資料的案例 |
| `WALLET_API_RUN_SCANPAY` | `false` | 執行一次性 ScanPay 成功案例 |

## 三、API 對應測試方法

| API 功能 | 測試檔案 | 主要黑箱方法 |
| --- | --- | --- |
| live/readiness/metrics | `operational_test.go` | Use Case、Decision Table |
| login/logout/token | `auth_test.go` | Equivalence Class、State Transition |
| registration | `auth_test.go` | Equivalence Class、Boundary Values |
| update password ownership | `auth_test.go` | Decision Table、Authorization Use Case |
| security password | `security_password_test.go` | State Transition、Boundary Values |
| bank/deposit methods/list | `catalog_test.go` | Use Case、Equivalence Class |
| transaction list/detail | `catalog_test.go` | Equivalence Class、Boundary Values |
| deposit order | `deposit_test.go` | Boundary Values、Decision Table、Concurrency |
| ScanPay | `scanpay_test.go` | State Transition、Decision Table、Boundary Values |

Pairwise 適合後續用來縮減 token、member status、Captcha、Redis、IP/device limit 等環境組合，但金流狀態與扣款結果不可只依賴 Pairwise。

## 四、Authentication 測試內容

目前範例包含：

- protected API 缺少 token 必須回 401。
- malformed Protobuf 必須回結構化錯誤。
- 正確帳密登入並取得 token。
- Captcha bootstrap endpoint 回傳可解碼 contract。
- token 可以存取 protected API。
- logout 後原 token 必須失效。
- 註冊欄位等價類別：缺少 mobile、短密碼、確認密碼不同、QQ 太短。
- A 會員 token 不可用 B 會員帳密修改 B 的登入密碼。
- 被拒絕的跨會員修改後，B 的原密碼仍可登入。
- 自己修改登入密碼後 token 輪替，舊 token 失效，新密碼可登入。

後續可擴充 login rate-limit 的第 3/4/5/6 次、IP 第 29/30/31 次，以及 Captcha enabled/disabled 的決策表。這些案例需要隔離 Redis key 或每次重置測試環境，避免互相污染。

## 五、Security Password 測試內容

目前範例包含：

- Demo 會員已設定安全密碼，`first` 回非首次。
- 錯誤安全密碼被拒絕。
- 正確安全密碼取得 security token。
- 新安全密碼 5 位、7 位、非數字被拒絕。
- 新會員 FirstToAdd、identifier、forget、ForgetToUpdate 完整流程。
- forget token 成功使用後不能重複使用。

完整狀態模型應再涵蓋：

```text
NotConfigured -> FirstToAdd -> Configured
Configured -> Identifier -> Verified
Configured -> Forget -> ForgetToken -> Reset
ForgetToken -> Consumed / Expired
```

其中 FirstToAdd 併發、forget token 跨會員、過期及重複使用需要專用會員 fixture。

## 六、Deposit 測試內容

`TestDepositOrderBoundaries` 會從 `/deposit/methods` 動態取得 account 的 min/max，避免把環境設定硬編碼進測試，並覆蓋：

- 0、負數、小數。
- `min-1`、`max+1`。
- 銀行入款的空白 pay name。

`TestDepositOrderConcurrentIdempotency` 是 opt-in 案例：

1. 透過 registration 建立獨立會員。
2. 同時送出 8 個相同 deposit order。
3. 驗證只有一個 request 成功。
4. 再經由 GET `/deposit` 驗證只有一筆符合金額的訂單。

測試的 oracle 使用公開 API，不直接查資料庫。

## 七、Transaction 測試內容

目前範例分別測試：

- class `All(0)`、`Deposit(3)`、`ScanPay(4)`。
- `page_index=1`、`page_size=1` 是否真的反映在 response paging。
- 非數字 transaction detail ID 必須被拒絕。
- ScanPay 成功後，transaction list 只能出現一次對應金額。
- list 中的 transaction ID 可以取得一致的 detail。
- 其他會員 token 不可讀取該 transaction detail。

若要完整測 ownership，需要準備 A、B 各自有 transaction 的 fixture，再驗證 A token 查 B transaction ID 不會洩漏資料。

## 八、ScanPay 測試內容

預設可重複案例包含：

- 合法簽章 QR 可以解析出 record ID、amount、expiry。
- 被修改的 QR 被拒絕。
- Base64 解碼後超過 4 MiB 的圖片被拒絕。
- request amount 與 record amount 不一致時，不會開始付款。

一次性 opt-in 案例包含：

```text
Waiting -> Transaction -> Done
Done -> retry rejected
```

並從 transaction API 驗證只有一次帳務結果。Failure、Cancel、Transaction timeout 與 reconciliation 需要個別 fixture 才能完整覆蓋：

```text
Transaction -> Done
Transaction -> Failure (terminal)
Transaction -> Cancel (terminal)
```

## 九、Operational API 測試內容

- `/livez` 必須回 200 與 `status=alive`。
- `/readyz` 在 demo dependency 正常時，DB/Redis 都必須為 ready。
- `/metrics` 必須包含 request、latency、DB pool、Redis pool 指標。
- 每個 response 必須包含 `X-Trace-ID`。

DB/Redis failure 的 readiness 決策表需要在獨立測試環境停止指定 dependency 後執行，不應混入一般 smoke suite。

## 十、Pairwise 使用方式

建議後續建立下列因子：

| 因子 | Values |
| --- | --- |
| token | valid / missing / expired |
| member | enabled / frozen / blacklisted |
| Captcha | disabled / valid / invalid |
| Redis | healthy / unavailable |
| IP/device limit | below / reached |
| encoding | valid JSON / malformed JSON |

Pairwise 產出的組合適合放在另一個 table-driven test，但以下案例仍必須完整測試，不能被 Pairwise 取代：

- wallet debit exactly once。
- deposit idempotency。
- update password ownership。
- reset token one-time semantics。
- ScanPay Failure terminal semantics。
