# API 欄位

這裡只放 HTTP JSON API 使用的普通 Go struct，可以直接修改欄位，不需要產生程式碼。

- `request/`：前端傳進來的欄位，每個型別及檔名都以 `Request`／`_request.go` 結尾。
- `response/`：回傳給前端的欄位，完整回應以 `Response`／`_response.go` 結尾；清單項目及巢狀資料也放這裡。
- `enums/`：欄位允許的狀態、模式或類型值。

例如：登入輸入在 [request/login_request.go](request/login_request.go)，登入輸出在 [response/login_response.go](response/login_response.go)。JSON 欄位名稱看 struct 後面的 `json:"..."`。

| API（省略 `/api`） | Request 型別 | Response 型別 |
| --- | --- | --- |
| POST `/registration` | RegistrationRequest | RegistrationResponse |
| POST `/login` | LoginRequest | LoginResponse |
| POST `/logout` | 無欄位 | LogoutResponse |
| POST `/update-pwd` | LoginUpdatePasswdRequest | LoginUpdatePasswdResponse |
| GET `/security-passwd/first` | 無欄位 | SecurityPasswdFirstUseResponse |
| POST `/security-passwd/forget` | SecurityPasswdForgetRequest | SecurityPasswdForgetResponse |
| POST `/security-passwd/update` | SecurityPasswdUpdateRequest | SecurityPasswdUpdateResponse |
| POST `/security-passwd/identifier` | SecurityPasswdIdentifierRequest | SecurityPasswdIdentifierResponse |
| GET `/banks` | 無欄位 | BankListResponse |
| GET `/deposit` | DepositListRequest（query） | DepositListResponse |
| GET `/deposit/methods` | 無欄位 | DepositMethodResponse |
| POST `/deposit/order` | DepositOrderRequest | DepositOrderResponse |
| GET `/transaction` | TransactionRequest（query） | TransactionListResponse |
| GET `/transaction/detail/:id` | URL 路徑的 `id` | TransactionDetailResponse |
| POST `/scan-pay/scan` | ScanPayScanRequest | ScanPayScanResponse |
| POST `/scan-pay/qrcode` | ScanPayScanRequest | ScanPayScanResponse |
| POST `/scan-pay/pay` | ScanPayAddPayRequest | ScanPayAddPayResponse |

錯誤統一回傳 `ErrorResponse`，保留錯誤對應的 HTTP 狀態碼。分頁查詢使用 `page_index`、`page_size`，回傳分頁資訊使用 `PagingResponse`。

新增 API 時，先在 `request/` 和 `response/` 建立對應 struct，再於 `controller/` 解析與回傳；業務流程放 `service/`，資料存取放 `repository/`。資料庫欄位定義在 `entity/`，不直接當作 API 回應。
