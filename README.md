# 虛擬錢包交易

使用 Go 與 Gin 開發的虛擬錢包交易專案，提供會員註冊與登入、安全密碼、存款、交易紀錄及掃碼付款功能。

會員 API 全部使用 **HTTP JSON**。API 欄位由一般 Go struct 定義，直接修改即可，不需要 Protobuf 或程式碼產生工具。

API 網址統一以 `/api` 開頭，例如 `/api/login`、`/api/deposit`，不含版本路徑。

## 程式架構與資料夾

採用 Spring Boot 常見的責任分層，實作語言仍是 Go：

```text
HTTP 請求 → controller → service → repository → MySQL／Redis
                ↕                        ↕
        dto/request、dto/response       entity
```

主要程式位於 `service/internal/`：

| 資料夾 | 中文意思與用途 | 什麼時候修改 |
| --- | --- | --- |
| `controller/` | HTTP 控制層：解析請求、呼叫業務邏輯、回傳 JSON | 調整 API 的接收與回應流程 |
| `service/` | 業務邏輯層：登入驗證、存款、交易與付款流程 | 調整功能規則 |
| `repository/` | 資料存取層：定義並執行查詢、新增與更新 | 調整資料庫存取 |
| `repository/query/` | 資料查詢條件與分頁參數 | 調整查詢條件 |
| `entity/` | 資料表模型：Go struct、GORM 欄位與表名 | 調整資料表對應欄位 |
| `dto/request/` | API 輸入欄位：前端傳給後端的資料 | 新增或修改 request 欄位 |
| `dto/response/` | API 輸出欄位：後端回傳給前端的資料 | 新增或修改 response 欄位 |
| `dto/enums/` | API 狀態、模式與類型的固定值 | 調整列舉值 |
| `app/` | HTTP 路由、middleware 與服務啟停 | 新增路由或調整請求共用流程 |
| `config/` | 讀取服務與各元件設定 | 調整設定的讀取方式 |
| `config/injection/` | 依賴組裝：把各層需要的元件連接起來 | 新增需要注入的服務或元件 |
| `infrastructure/` | 基礎設施：DB、Redis、日誌、檔案服務與監控介接 | 調整連線或外部系統介接 |
| `utils/` | 共用工具：密碼、簽章、錯誤、context 等 | 調整共用功能 |

例如：`infrastructure/db` 建立資料庫連線，`repository/user` 使用連線查會員，`service/auth` 驗證登入資格，最後由 controller 回傳 `LoginResponse`。

Controller 的共用請求／回應處理位於 `service/internal/controller/handler/handler_ctx.go`：`BindRequest` 沿用既有 JSON／GET query 解析與驗證，失敗時記錄錯誤並寫入錯誤回應，呼叫端須立即 `return`；`WriteResult` 統一處理 Service 回傳的結果與錯誤，保留既有 HTTP 狀態、JSON 格式和輸出失敗處理。路徑參數解析、回應資料轉換及授權 middleware 的 `Abort`／`Next` 仍由各自流程處理。

其他位置：

- `cmd/zqbapis/`：應用程式執行入口。
- `service/run.go`、`service/server.go`：組裝與啟停整個服務。
- `conf.d/`：實際設定值，主要為 `app.conf`、`zqb.yaml`。
- `develop/tools/`：本機 MySQL、Redis 的 Docker Compose 與初始化 SQL。
- `docs/`：API、環境與功能文件。
- `vendor/`：由 `go mod vendor` 產生、與 `go.mod` / `go.sum` 一致的依賴快照。

## API 欄位在哪裡

DTO（Data Transfer Object）就是用來定義傳輸欄位的 struct。每個 DTO 獨立一個檔案：

| 功能 | 輸入 Request | 輸出 Response |
| --- | --- | --- |
| 登入 | [login_request.go](service/internal/dto/request/login_request.go) | [login_response.go](service/internal/dto/response/login_response.go) |
| 註冊 | [registration_request.go](service/internal/dto/request/registration_request.go) | [registration_response.go](service/internal/dto/response/registration_response.go) |
| 建立存款單 | [deposit_order_request.go](service/internal/dto/request/deposit_order_request.go) | [deposit_order_response.go](service/internal/dto/response/deposit_order_response.go) |
| 交易列表 | [transaction_request.go](service/internal/dto/request/transaction_request.go) | [transaction_list_response.go](service/internal/dto/response/transaction_list_response.go) |

完整功能對照請看 [API 欄位索引](service/internal/dto/README.md)；網址、欄位與範例請看 [HTTP JSON API 文件](docs/app_apis_doc.md)。

- Request 型別以 `Request` 結尾，檔名以 `_request.go` 結尾。
- 完整回應型別以 `Response` 結尾，檔名以 `_response.go` 結尾。巢狀資料與清單項目也放在 `response/`。
- JSON 欄位名稱由 struct 的 `json:"欄位名稱"` 決定。
- GET 使用 query string；POST 使用 JSON body，搭配 `Content-Type: application/json`。
- 會員驗證使用 `Authorization: <member-token>`，token 直接放值，不加 `Bearer`。
- 失敗回應使用 `{"code":"...","message":"..."}`，HTTP 狀態碼保留錯誤類別。

## 依賴版本與 GORM v2 寫法

公開直接依賴已按 2026-12-03 查得的穩定版本更新；精確版本以 `go.mod`、`go.sum` 為準。

| 元件 | 版本 |
| --- | --- |
| Go | 1.27.4 |
| GORM v2 / MySQL dialect | `gorm.io/gorm v1.31.2` / `gorm.io/driver/mysql v1.6.0` |
| MySQL driver | 1.11.0 |
| go-redis v9 | 9.24.1 |
| Decimal | 1.6.0 |
| Viper / fsnotify | 1.21.0 / 1.10.1 |
| Zap / Dig | 1.28.0 / 1.19.0 |
| Prometheus / OpenTelemetry | 1.25.0 / 1.47.0 |

GORM v2 的模組版號仍以 `v1` 開頭，辨識方式是 import 路徑 `gorm.io/gorm`，不是舊的 `github.com/jinzhu/gorm`。

- 連線：`gorm.Open(mysql.Open(dsn), &gorm.Config{...})`。
- 請求與交易：`db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { ... })`；回傳錯誤會回滾，交易內所有操作使用同一個 `tx`。
- 鎖定：交易內使用 `tx.Clauses(clause.Locking{Strength: "UPDATE"})`，不再使用舊的 query option 字串。
- 分頁：先以獨立 statement 計數，再加入 `Limit` / `Offset` 查資料，`Count` 使用 `int64`。
- Entity 欄位使用 `gorm:"column:..."`；單筆查詢使用 `First` / `Take` 處理查無資料。
- 更新需寫入 `0`、`false` 或空字串時，使用明確的欄位 map；錢包更新必須恰好影響一筆。
- 關閉與監控：先取得 `sqlDB, err := db.DB()`，處理錯誤後再使用連線池。
- MySQL 錯誤以 `errors.As` 解析 `*mysql.MySQLError`，不解析錯誤文字。
- Redis v9 每個指令傳入 context，例如 `client.Get(ctx, key)`。

AWS SDK 已移除；原本的指標轉換改用 `utils/pointer.To` 與 `Value`。已移除未使用的事件通知、Pyroscope 與極驗整合；集合篩選改用 Go 迴圈，銀行卡校驗以一般 Go 實作，移除多餘的圖片原尺寸縮放。`github.com/pkg/errors` 保留。更新依賴後必須同步執行 `go mod tidy` 與 `go mod vendor`，不要直接編輯 vendor 原始碼。

## 本機 Build

專案的 `go.mod` 指定 Go 1.27.4。Go 工具鏈需允許自動下載（`GOTOOLCHAIN=auto`），或在 GoLand 選用 Go 1.27.4 SDK。從專案根目錄執行：

```bash
mkdir -p bin
GOFLAGS=-mod=vendor go build -o bin/Wallet_Local_Build ./cmd/zqbapis
```

產物為 `bin/Wallet_Local_Build`。Build 只編譯程式，不需要先啟動 MySQL 或 Redis，也不會啟動 HTTP 服務。

`-mod=vendor` 使用專案固定的依賴快照。私有 eventbus 與 geetestsdk 已移除，無本地 `replace` 或私有 GitLab 下載需求。第三方監控套件仍可能使用 Protobuf 作為內部依賴，會員 HTTP API 不使用該協定。

## 本機啟動

執行服務需要 MySQL 與 Redis。已安裝 Docker 與 Docker Compose 時，從專案根目錄啟動：

```bash
docker compose -f develop/tools/docker-compose.yaml up -d
./bin/Wallet_Local_Build
```

也可以直接執行原始碼：

```bash
GOFLAGS=-mod=vendor go run ./cmd/zqbapis
```

如果本機已有可用的 Redis 在 `127.0.0.1:6379`，只啟動 MySQL，避免連接埠衝突：

```bash
docker compose -f develop/tools/docker-compose.yaml up -d mysql
./bin/Wallet_Local_Build
```

MySQL 固定使用 `8.0.46`（8.0 系列最後正式版本），Apple Silicon 使用原生 ARM64 映像。新版本使用獨立的 `zqb_mysql_8_data` volume，不會直接讀取舊 5.7 的資料目錄。新資料庫只依序載入 schema、seed；`ALTER_*.sql` 留給舊環境升級使用。

| 服務 | 本機位址 |
| --- | --- |
| HTTP API | `http://127.0.0.1:17801` |
| MySQL | `127.0.0.1:3306` |
| Redis | `127.0.0.1:6379` |

設定集中於 `conf.d/app.conf`、`conf.d/zqb.yaml`。外部檔案服務預設指向 localhost，相關功能需要該服務可連線。

MySQL 首次初始化本機資料後，可使用以下示範會員：國碼 `86`、手機 `13800000000`、登入密碼 `demo1234`、安全密碼 `123456`。這些值僅供本機示範；存款與掃碼付款資料請看 [本機環境](docs/global/environment.md)。

登入與註冊已移除極驗欄位及 `/api/captcha/register` 路由。登入使用 Redis 帳號／IP 限流，預設帳號連續失敗 3 次後阻擋，計數視窗 300 秒；註冊維持 IP／裝置限流。

## 健康檢查與監控

- `GET /livez`：服務存活狀態。
- `GET /readyz`：檢查 primary DB 與 Redis 是否可用。
- `GET /metrics`：Prometheus metrics。
- HTTP 回應附帶 `X-Trace-ID`，方便追查日誌。
- 如需匯出 OpenTelemetry traces，可設定 `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT`。

## 既有驗證

```bash
GOFLAGS=-mod=vendor go test ./...
GOFLAGS=-mod=vendor go build ./...
```

一般測試不代表已驗證實際 MySQL、Redis 或完整 HTTP 交易流程；需外部服務的整合測試另依其啟用條件執行。

本次依賴遷移已在獨立臨時 MySQL 資料庫與 Redis 執行既有 `api_blackbox` 套件，12 個頂層流程全部通過（包含會員建立、密碼／token 輪替、存款併發去重、掃碼付款、重試拒絕與交易查詢）。沒有新增測試檔；有狀態變更的案例僅能對可丟棄的示範環境啟用。

`govulncheck -mode=binary` 對本次產物未發現已知漏洞。原始碼掃描目前受工具對 Go 1.27 泛型方法的相容性限制，未完成；二進位掃描不等同完整的原始碼安全審查。

## 其他文件

- [HTTP JSON API](docs/app_apis_doc.md)
- [API 欄位索引](service/internal/dto/README.md)
- [專案結構](docs/global/project_structure.md)
- [快速啟動](docs/global/quick_start.md)
- [本機環境](docs/global/environment.md)
- [掃碼支付](docs/scanpay/scanpay.md)
