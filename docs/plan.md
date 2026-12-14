# iOS 快捷指令账单同步与 AI 规则自学习计划

## 目标
1. **脱离钱迹的极简记账闭环**：历史账目通过钱迹 CSV 一次性导入后，后续只需 iOS 快捷指令截屏 OCR 提取 `source_text` 推送给 LifeOS，后端结合用户主账本已有分类与个人专属规则调用内置 AI 解析，自动无缝续写到同一主账本的 `finance_transactions`。
2. **清晰自动入账 + 疑问待核对反哺**：AI 高置信度且通过 Go 侧严格校验（整数分金额、枚举类型、日期格式）的账单自动入账（`auto_recorded`）；解析不清楚、低置信度或 AI 失败的记录暂存为待核对（`needs_review`），保留原始 `source_text` 与 AI 草稿供人工修正并持续迭代个人匹配规则。
3. **安全隔离与幂等防重**：复用现有 `api_tokens` 体系新增独立 scope `finance:sync`；路由落在 `/api/v1/finance/*` 自动继承跳过访问日志的隐私保护；支持可选 `idempotency_key` 及 5 分钟内相同 `source_text` 哈希去重。

---

## 阶段 1 (后端)
- [x] **数据模型与迁移**（`internal/model/finance.go`、`internal/model/api_token.go`、`internal/model/system.go`、`internal/database/database.go`）：
  - `api_token.go` 新增 `TokenScopeFinanceSync = "finance:sync"`，同步支持凭证创建接口勾选/指定该 scope。
  - 新增 `FinanceSyncConfig` 表（`user_id` 唯一索引、`default_ledger_name`、`rules_text` 自然语言个人规则、`updated_at`）。
  - 新增 `FinanceSyncRecord` 表（`user_id`、`ledger_id`、`transaction_id` 可空、`external_id`、`idempotency_key`、`source_text`、`source_hash`、`status` [`auto_recorded` / `needs_review` / `confirmed` / `ignored`]、`confidence`、`unclear_reason`、`parsed_json`、`error_message`、`captured_at`、`created_at`、`updated_at`）。
  - `CurrentSchemaVersion` 升至 `43`，纳入幂等 `AutoMigrate` 与 SQLite 备份覆盖范围。
- [x] **AI 解析器与结构校验**（`internal/ai/` 新增账单解析接口与实现）：
  - 输入：`source_text`、`captured_at`（缺省用服务器本地时间）、目标账本已有的一级/二级分类列表、用户 `rules_text`。
  - 输出严格结构化校验：类型（`支出`/`收入`/`转账`）、十进制金额转整数分（`AmountMinor`）、币种（默认 `CNY`）、时间（`YYYY-MM-DD HH:mm:ss` 本地时间）、一级/二级分类、账户、备注、标签、`confidence`（`high`/`medium`/`low`）、`unclear_reason`。
  - 凡金额缺失/非法、类型不明、AI 返回 `low`/非空 `unclear_reason` 或 AI 调用失败，一律不强行入账，落为 `needs_review`。
- [x] **仓储与业务服务**（`internal/repository/finance_repository.go`、`internal/service/finance_sync_service.go`）：
  - 幂等防重：优先按 `(user_id, idempotency_key)` 命中返回；未传时对 5 分钟内同 `source_hash` 返回已有记录（标记 `deduplicated: true`）。
  - 自动入账与人工确认均在事务内写入 `finance_transactions`（使用 `sync_<uuid/hash>` 作为稳定 `ExternalID`，递增 `FinanceLedger.Revision`，填充完整 `RawJSON`/`TagsJSON`/`ContentHash`）并回填 `FinanceSyncRecord.TransactionID`。
  - 提供配置读写、账本已有分类提取、同步记录分页/按状态查询、人工修正确认（`confirm`）与忽略（`ignore`）。
- [x] **HTTP 路由与后端单测**（`internal/httpapi/finance_sync_handler.go`、`internal/httpapi/router.go`）：
  - `POST /api/v1/finance/sync`（Bearer `finance:sync` 或会话，返回简洁状态、解析摘要与可读消息供 iOS 通知提示；受 `privateFinancePath` 隐私日志保护）。
  - 会话保护的管理接口：`GET/PUT /api/v1/finance/sync/config`、`GET /api/v1/finance/sync/records`、`POST /api/v1/finance/sync/records/:id/confirm`、`POST /api/v1/finance/sync/records/:id/ignore`。
  - 覆盖单测：Schema 43 迁移、Token scope 鉴权隔离（非 `finance:sync` 拒绝）、高置信自动入账、低置信/AI 失败转 `needs_review`、幂等防重、人工确认入库与主账本统计一致性、`go vet` 与 `go test` 通过。

## 阶段 2 (前端)
- [x] **API 凭证支持 `finance:sync`**（设置页凭证管理组件与 `web/src/api/`）：支持生成与展示 `finance:sync` 作用域的 Bearer Token，附简明 iOS 快捷指令请求示例。
- [x] **财务页「快捷同步」面板/视图**（`/life/finance`）：
  - 展示待核对记录（`needs_review`）列表与徽标计数：展开可见原始 OCR `source_text`、AI 解析字段与 `unclear_reason`，支持直接编辑金额/类型/分类/时间/备注后一键「确认入账」或「忽略」。
  - 提供「个人记账规则与默认账本」编辑区（选择现有主账本 + 编辑自然语言规则文本并保存），支持在核对待确认账单时顺手补充规则。
- [x] **前端静态与单测验证**：补齐 API/组件单元测试，执行 `npm --prefix web run typecheck`、`npm --prefix web run test`、`npm --prefix web run build:check` 全部通过。

## 阶段 3 (部署收尾)
- [x] **集成验证与上线核验**：已完成 Go 端到端 HTTP 鉴权/同步/核对单测与前端单测/生产构建，重启本机服务后核验 `/health` 返回 `200 {"status":"ok"}`、未认证 API 返回 `401`，首页加载最新嵌入资源 `assets/index-BrSXIMW8.js`（含 `FinanceView-pQzMnOXN.js` 与 `SettingsView-g9wlnSQS.js`）。
- [x] **文档同步**：更新 `docs/FINANCE_ARCHIVE.md` 与 `docs/ROADMAP.md` 中关于 Schema 43、iOS 快捷指令同步接口及待核对/规则闭环的说明。
- [x] **本机部署与核验**：重新构建嵌入静态资源与 `bin\learnos.exe`，自动生成迁移前备份 `learnos-20261214-044913.813244100.zip` 并完成 `.data\prod` 的 Schema 43 迁移，本机服务已启动（`http://127.0.0.1:8080`，PID `32776`）。

---

## 阶段交接记录
- **2026-12-14（/grill-me 定稿）**：完成需求对齐并生成三阶段极简计划（Schema 43，主账本无缝续写 + `finance:sync` 独立凭证 + AI 规则自学习与待核对闭环），尚未开始代码修改。等待指令启动 **阶段 1 (后端)**。
- **2026-12-14（阶段 1 完成）**：
  - 由 Codex 分三批实现并经本机实测验收通过：
    - 模型与迁移：Schema `42 -> 43`（[system.go](file:///d:/Project/Self/learnOS/internal/model/system.go)），新增 `FinanceSyncConfig` / `FinanceSyncRecord`（[finance.go](file:///d:/Project/Self/learnOS/internal/model/finance.go)）与 `TokenScopeFinanceSync = "finance:sync"`（[api_token.go](file:///d:/Project/Self/learnOS/internal/model/api_token.go)），纳入 `AutoMigrate`（[database.go](file:///d:/Project/Self/learnOS/internal/database/database.go)）。
    - AI 与业务层：新增 `FinanceSyncParserProvider` 及 `DeepSeekProvider`/`RuntimeProvider`/`MockProvider` 实现（[finance_sync.go](file:///d:/Project/Self/learnOS/internal/ai/finance_sync.go)）；新增 [finance_sync_repository.go](file:///d:/Project/Self/learnOS/internal/repository/finance_sync_repository.go)、[finance_sync_service.go](file:///d:/Project/Self/learnOS/internal/service/finance_sync_service.go)，并在 [finance_repository.go](file:///d:/Project/Self/learnOS/internal/repository/finance_repository.go) 增加保护防止 CSV 导入误删快捷同步交易。
    - 对外接口（[finance_sync_handler.go](file:///d:/Project/Self/learnOS/internal/httpapi/finance_sync_handler.go)、[router.go](file:///d:/Project/Self/learnOS/internal/httpapi/router.go)、[api_token_handler.go](file:///d:/Project/Self/learnOS/internal/httpapi/api_token_handler.go)）：
      - `POST /api/v1/api-tokens` 支持 `scope: "finance:sync"`。
      - `POST /api/v1/finance/sync`（Bearer `finance:sync` 或会话，新建 `201` / 去重 `200`，返回 `{ data: { record, deduplicated, message } }`）。
      - 会话保护管理接口：`GET/PUT /api/v1/finance/sync/config`、`GET /api/v1/finance/sync/records`、`POST /api/v1/finance/sync/records/:id/confirm`、`POST /api/v1/finance/sync/records/:id/ignore`。
  - 验证结果：`go vet ./...`、`go build ./...`、`internal/ai`（`TestFinanceSyncDecode`/`TestFinanceSyncMock`）、`internal/database`（`TestFinanceSyncMigration43`）、`internal/service`（`TestFinanceSyncLifecycle`/`TestFinanceSyncReview`/`TestFinanceSyncValidation`）、`internal/httpapi`（`TestFinanceSyncHTTP` 及全部现有 `TestFinance*` 回归）全部通过。
  - 下一阶段（阶段 2 前端）可直接对接上述接口，完成设置页 `finance:sync` 凭证生成与 `/life/finance` 待核对账单审核及个人规则编辑面板。等待指令启动 **阶段 2 (前端)**。
- **2026-12-14（阶段 2 完成）**：
  - 凭证管理：更新 [apiTokens.ts](file:///d:/Project/Self/learnOS/web/src/api/apiTokens.ts)、[IntegrationTokens.vue](file:///d:/Project/Self/learnOS/web/src/views/IntegrationTokens.vue) 与 [SettingsView.vue](file:///d:/Project/Self/learnOS/web/src/views/SettingsView.vue)，支持创建、复制与撤销 `finance:sync` 令牌，并提供同步接口地址复制。
  - 财务页快捷同步：在 [finance.ts](file:///d:/Project/Self/learnOS/web/src/api/finance.ts) 新增同步配置/记录/确认/忽略 API 与草稿解析工具；新增 [FinanceSyncPanel.vue](file:///d:/Project/Self/learnOS/web/src/components/finance/FinanceSyncPanel.vue) 并作为独立标签页「快捷同步」接入 [FinanceView.vue](file:///d:/Project/Self/learnOS/web/src/views/FinanceView.vue)（含待核对徽标计数、原始 OCR 文本展开、核对入账弹窗、忽略操作、默认账本与个人规则 `Ctrl/Cmd+S` 保存、已有分类预览及 iOS 快捷指令接入示例）。
  - 验证结果：补充 [finance.test.ts](file:///d:/Project/Self/learnOS/web/src/api/finance.test.ts) 单测，`vue-tsc --noEmit`、`vitest run src/api/finance.test.ts`（3/3 PASS）与 `vite build --outDir ../.tmp/dist-check` 全部通过。
  - 下一阶段（阶段 3 部署收尾）将同步更新文档、重建嵌入静态资源与本机可执行文件，按本机 Windows 流程部署并核验 `/health`、Schema 43 迁移与线上页面。等待指令启动 **阶段 3 (部署收尾)**。
- **2026-12-14（阶段 3 完成 · 全部收尾）**：
  - 同步更新 [FINANCE_ARCHIVE.md](file:///d:/Project/Self/learnOS/docs/FINANCE_ARCHIVE.md) 与 [ROADMAP.md](file:///d:/Project/Self/learnOS/docs/ROADMAP.md)。
  - 重新构建前端嵌入产物（`internal/webassets/dist`）与 `bin\learnos.exe`，以 `.data\prod` 启动本机服务（`http://127.0.0.1:8080`，PID `32776`），自动生成迁移前备份 `backups/learnos-20261214-044913.813244100.zip` 并完成 Schema 43 迁移。
  - 核验 `/health` 返回 `200 {"status":"ok"}`，未认证 API 返回 `401`，首页加载新资源 `assets/index-BrSXIMW8.js`（含 `FinanceView-pQzMnOXN.js` 与 `SettingsView-g9wlnSQS.js`）。未执行真实浏览器多主题截图，你可在页面直接点击核对。
