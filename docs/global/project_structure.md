# 專案結構

- `cmd/zqbapis`：demo 服務執行入口。
- `conf.d`：本機服務與第三方依賴設定。
- `develop/tools`：MySQL 與 Redis 的本機 Docker Compose。
- `docker`：應用容器範例。
- `docs`：目前保留功能的文件。
- `service/internal/app`：HTTP 路由、middleware 與服務啟停。
- `service/internal/controller`：解析 HTTP 請求、呼叫 service、回傳 JSON。
- `service/internal/service`：會員登入、存款、交易、掃碼與錢包業務邏輯，依功能分資料夾。
- `service/internal/repository`：資料庫查詢、寫入與資料存取介面，依功能分資料夾。
- `service/internal/repository/query`：查詢條件與資料庫分頁參數。
- `service/internal/entity`：資料表對應的 Go struct、GORM 欄位與表名。
- `service/internal/dto/request`：API 輸入欄位；每個型別獨立一個檔案，名稱以 `Request` 結尾。
- `service/internal/dto/response`：API 輸出欄位；完整回應以 `Response` 結尾，巢狀資料型別也放此處。
- `service/internal/dto/enums`：API 欄位使用的列舉值。
- `service/internal/config`：設定讀取；`config/injection` 負責依賴組裝。
- `service/internal/infrastructure`：MySQL、Redis、檔案服務、日誌與可觀測性介接。
- `service/internal/utils`：錯誤、簽章及共用工具。
- `develop/tools/sql/DDL_schema.sql`：前台功能所需的本機資料表。
- `develop/tools/sql/DML_default_value.sql`：本機 demo 初始資料。
- `vendor`：固定版本的第三方依賴。

採用 Spring Boot 常見的責任分層，實作仍為 Go/Gin：

```text
HTTP JSON → controller → service → repository → database
               ↕                         ↕
       dto/request、dto/response        entity
```

API 欄位入口請看 [DTO 說明](../../service/internal/dto/README.md)。API 不再使用 Protobuf；第三方監控套件內部的序列化依賴不屬於會員 API 協定。
