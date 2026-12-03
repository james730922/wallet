# 本機資料服務

從專案根目錄啟動：

```bash
docker compose -f develop/tools/docker-compose.yaml up -d
```

此 Compose 只使用 localhost 對外映射：MySQL `3306`、Redis `6379`。MySQL 首次建立 volume 時會依序載入 `develop/tools/sql/DDL_schema.sql` 與 `develop/tools/sql/DML_default_value.sql`。

MySQL 固定使用 `8.0.46`（8.0 系列最後正式版本），Apple Silicon 使用原生 ARM64；其他平台由 Docker 選擇對應架構。資料保存在獨立的 `zqb_mysql_8_data` volume。舊版 5.7 volume 不能直接掛載給新版；需要保留舊資料時，先以 `mysqldump` 匯出應用資料庫，再匯入新的 volume，不匯入舊版 `mysql` 系統資料庫。`ALTER_*.sql` 僅供舊環境升級，不會在新資料庫初始化時自動執行。

本機若已有 Redis 使用 `6379`，只啟動 MySQL：

```bash
docker compose -f develop/tools/docker-compose.yaml up -d mysql
```

若初始化 SQL 有變更，請移除專案專用 volume 後重建；這會清除該 demo volume 中的本機資料：

```bash
docker compose -f develop/tools/docker-compose.yaml down -v
docker compose -f develop/tools/docker-compose.yaml up -d
```

## 本機升級記錄

2026-12-03 已將本機 MySQL 從 5.7.44 改為 8.0.46，使用邏輯匯出／匯入搬移 `zqb` 應用資料庫。舊 volume `tools_zqb_data_volume` 保留作為升級前備份；目前使用 `tools_zqb_mysql_8_data`。回復舊 volume 僅能還原升級當時的資料，不含升級後新增內容。
