# 财务页「本月账单」筛选金额联动计划

## 目标
修复财务页「本月账单」视图在启用筛选条件（分类、二级分类、收支类型、标签、关键词等）后，顶部大字总值与右侧指标仍停留在整月总额、不随筛选变化的问题；在支持跨分页精准聚合的同时，保留全月对照与快速切换分类的体验。

---

## 阶段 1 (后端)
- [x] **流水列表返回筛选聚合总计**（不改表结构，无需升 Schema）：
  - `internal/repository/finance_repository.go`：在 `Page` 查询复用同一套筛选条件（不含 `LIMIT / OFFSET`），聚合返回符合条件的 `ExpenseMinor`、`IncomeMinor`、`TransferMinor`（`int64`，按 `kind` 汇总 `amount_minor`）。
  - `internal/service/finance_service.go`：在 `FinancePage` 结构体中新增字符串化字段 `expense_minor`、`income_minor`、`transfer_minor`、`difference_minor`（`income_minor - expense_minor`，与 `FinanceSummary` 序列化格式一致），在 `Transactions()` 中填充并返回。
- [x] **后端定向单测**：
  - 在 `internal/service/finance_service_test.go` 与 `internal/httpapi/finance_handler_test.go` 补充用例：验证按分类、收支类型（支出/收入/转账）、关键词/标签筛选且跨分页（`page_size` 小于总笔数）时，`GET /api/v1/finance/ledgers/:ledger/transactions` 返回的聚合总计仍覆盖全部匹配记录；执行 `go vet ./...`、`go build ./...` 及定向 `go test` 通过。

## 阶段 2 (前端)
- [x] **API 类型同步**（`web/src/api/finance.ts`）：为 `TransactionPage` 补充 `expense_minor`、`income_minor`、`transfer_minor`、`difference_minor` 字段定义。
- [x] **「本月账单」顶部 Hero 筛选联动**（`web/src/views/FinanceView.vue`、`web/src/finance.css`）：
  - **大字总值与标题**：存在明细筛选（`kind` / `category` / `subcategory` / `tag` / `keyword` / `category_empty` / `subcategory_empty`）时，大字切为筛选结果总计，并按 `filters.kind` 自动切换口径——筛「收入」显 `income_minor`、筛「转账」显 `transfer_minor`、筛「支出」或未限定类型显 `expense_minor`；标题清晰标明当前筛选口径。
  - **全月对照小字**：筛选态下在大字旁/下方展示一行轻柔对照（如「占本月总支出 25.9% · 全月 ¥3,833.09」；按对应类型取整期分母，分母为 0 或转账无全月基准时仅显示简洁说明）。
  - **右侧 4 项指标联动**：收入、结余、笔数、日均支出均切为当前筛选结果口径（无筛选时保持整期 `summary`）。
  - **底部分类占比条与图例**：保留整月分类占比条，高亮当前筛中的一级分类（其余条段与图例柔和变淡）；再次点击已选中的分类图例时取消该分类筛选；仅在筛选「收入 / 转账」时隐藏占比条。
  - **「收支分析」保持不变**：继续展示整期全貌。
- [x] **前端定向验证**：执行 `npm --prefix web run typecheck`、`npm --prefix web run test` 与 `npm --prefix web run build:check` 通过。

## 阶段 3 (部署收尾)
- [x] **文档与集成核验**：同步更新 `docs/ROADMAP.md`，通过 `codex_review` 变更审查并修复 P1 多币种防混算、P2 溢出校验与前端币种符号/图例取消还原细节，完成后端+前端集成构建。
- [x] **本机部署与验证**：重新构建嵌入静态资源（`assets/index-DyKTngpg.js`，财务分块 `FinanceView-DQJj3ULt.js`）与 `bin\learnos.exe`，重启本机 `.data\prod` 服务（`http://127.0.0.1:8080`，PID `22608`），核验 `/health` 返回 `200 {"status":"ok"}`、未认证 API 返回 `401`、首页实际加载最新资源版本。

---

## 阶段交接记录
- **2026-12-14（/grill-me 定稿）**：完成需求对齐并生成三阶段极简计划（后端 `FinancePage` 返回筛选聚合总计 → 前端「本月账单」Hero 大字/全月对照/右侧指标/图例高亮联动 → 部署收尾）。尚未开始代码修改，等待指令启动 **阶段 1 (后端)**。
- **2026-12-14（阶段 1 完成）**：
  - 由 Codex 在 `danger-full-access` 模式下完成并经只读 diff 与本机编译/单测验收通过（不改表结构，无需升 Schema）：
    - 仓储与服务（[finance_repository.go](file:///d:/Project/Self/learnOS/internal/repository/finance_repository.go)、[finance_service.go](file:///d:/Project/Self/learnOS/internal/service/finance_service.go)）：新增 `FinanceTotals`，`Page()` 使用独立 `Session(&gorm.Session{})` 对全量匹配筛选条件的记录执行聚合查询（不含 `Order/Offset/Limit`，无匹配返回 0）；`FinancePage` 新增字符串化字段 `expense_minor`、`income_minor`、`transfer_minor`、`difference_minor`（`income_minor - expense_minor`）。
    - 接口契约：`GET /api/v1/finance/ledgers/:ledger/transactions` 原有入参与字段不变，新增上述 4 个字符串化金额字段。
    - 测试验证：新增 [finance_service_test.go](file:///d:/Project/Self/learnOS/internal/service/finance_service_test.go) `TestFinanceTransactionsFilteredTotals` 与 [finance_handler_test.go](file:///d:/Project/Self/learnOS/internal/httpapi/finance_handler_test.go) 跨分页筛选断言；`go vet ./...`、`go build ./...`、`go test ./internal/repository/... ./internal/service/... ./internal/httpapi/... -run TestFinance` 全部通过。
  - 下一阶段（阶段 2 前端）将由 Antigravity 实施前端类型同步与「本月账单」Hero 筛选联动。等待指令启动 **阶段 2 (前端)**。
- **2026-12-14（阶段 2 完成）**：
  - API 类型同步（[finance.ts](file:///d:/Project/Self/learnOS/web/src/api/finance.ts)）：`TransactionPage` 新增 `expense_minor`、`income_minor`、`transfer_minor`、`difference_minor`。
  - 「本月账单」Hero 联动（[FinanceView.vue](file:///d:/Project/Self/learnOS/web/src/views/FinanceView.vue)）：明细筛选生效时主大字切为筛选聚合总计，并按 `filters.kind` 自动切换支出 / 收入 / 转账口径；主大字下方新增全期对照与占比小字；右侧收入、结余、笔数、日均支出同步联动；底部分类占比条与图例高亮当前筛中分类（其余柔和变淡），再点已选分类可取消筛选，仅筛收入 / 转账时隐藏占比条；「收支分析」保持整期全貌不变。
  - 验证结果：`vue-tsc --noEmit`、`vitest run`（22 文件 79 用例全部 PASS）与 `vite build --outDir ../.tmp/dist-check`（2.35s）全部通过。
  - 下一阶段（阶段 3 部署收尾）将同步文档、重建嵌入资源与本机部署核验。等待指令启动 **阶段 3 (部署收尾)**。
- **2026-12-14（阶段 3 完成 · 全部收尾）**：
  - 变更审查与收尾修复：通过 `codex_review` 审查未提交改动，由 Codex 修复后端 P1 多币种未指定币种防混算与 P2 差额溢出校验并补齐单测，前端同步修复全月对照多币种前缀显示及图例取消时仅撤回图例自动带入的 `expense` 类型。
  - 文档同步：更新 [ROADMAP.md](file:///d:/Project/Self/learnOS/docs/ROADMAP.md)。
  - 集成构建与本机部署：`vue-tsc --noEmit`、`vite build`（输出 `assets/index-DyKTngpg.js` / `FinanceView-DQJj3ULt.js`）、`go vet ./...`、财务定向 `go test` 与 `go build -o bin\learnos.exe ./cmd/server` 全部通过；以 `.data\prod` 重启本机服务 `http://127.0.0.1:8080`（PID `22608`），核验 `/health` 200 OK、未登录 API 401、首页加载 `assets/index-DyKTngpg.js`。未执行真实浏览器多主题截图，可直接在页面点击确认。
