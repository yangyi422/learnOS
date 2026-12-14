# 财务页重设计：日常手账记账中枢计划

## 目标
1. **彻底弃用钱迹的日常闭环**：在保留现有历史档案与资产快照体系的前提下，补齐单笔交易「记一笔 / 编辑 / 删除」能力与准确来源标识，彻底移除“只读档案、请到钱迹编辑”的限制与文案。
2. **森系胶片 · 实体手账风 UI 重设计**：遵循 [design.md](../design.md) 5 套胶片色系（无描边/无静态阴影/0 `backdrop-filter`/衬线标题 + 等宽 `tabular-nums` 数字），将原 7 个散乱标签收拢为 **4 个高频视图**（`本月账单` / `收支分析` / `资产与物品` / `同步与规则`），首屏默认聚焦当前自然月，采用**按天分组的手账流水 + 右侧纸面抽屉编辑**。
3. **一步直达的高频入口**：保持 `/life/finance` 路由兼容，并在全局顶部主导航栏新增直达「财务」的一级入口。

---

## 阶段 1 (后端)
- [x] **单笔交易 CRUD 与来源识别**（不改表结构，无需升 Schema）：
  - `internal/repository/finance_repository.go`：新增单笔交易 `CreateTransaction`、`UpdateTransaction`、`DeleteTransaction`（均校验账本 `UserID` 归属，在事务内写入/更新/删除并递增 `FinanceLedger.Revision`）；同时保护 `manual_` 与 `sync_` 前缀的 `ExternalID` 不被后续钱迹 CSV 完整范围导入误删或覆盖。
  - `internal/service/finance_service.go`：
    - 新增 `CreateTransaction`、`UpdateTransaction`、`DeleteTransaction`，复用整数分金额解析（`FinanceMoney`）、本地时间校验、标签解析与 `ContentHash` 计算；手工记账使用 `manual_<rand>` 作为 `ExternalID`，并在 `RawJSON` 写入 `"来源": "手工记账"`。
    - 修正 `Transaction.Source` 展示逻辑：`sync_` 前缀返回 `"iOS快捷指令"`，`manual_` 前缀返回 `"手工记账"`，其余历史导入保留 `"钱迹"`。
- [x] **HTTP 路由与后端单测**（`internal/httpapi/finance_handler.go`、`internal/httpapi/router.go`、`internal/service/finance_service_test.go`、`internal/httpapi/finance_handler_test.go`）：
  - 在 `/api/v1/finance` 会话组下新增：
    - `POST /ledgers/:ledger/transactions`（新建，返回 `201` 与 `Transaction`）
    - `PUT /ledgers/:ledger/transactions/:id`（编辑，返回 `200` 与更新后的 `Transaction`）
    - `DELETE /ledgers/:ledger/transactions/:id`（删除，返回 `200 { deleted: true }`）
  - 继承 `/api/v1/finance/` 隐私无日志保护；补齐单测覆盖新建/编辑/删除、非法金额/分类拦截、跨用户归属隔离与统计联动，执行 `go vet ./...`、`go build ./...` 及定向 `go test` 通过。

## 阶段 2 (前端)
- [x] **全站一级导航入口**（`web/src/components/AppShell.vue`）：已核验顶部主导航栏与移动端抽屉均已内置「财务」（`/life/finance`）一级直达入口，无需重复改造。
- [x] **前端 API 扩展**（`web/src/api/finance.ts`、`web/src/api/finance.test.ts`）：新增 `createTransaction`、`updateTransaction`、`deleteTransaction` 及按天分组/月度切换纯函数，并补齐单元测试。
- [x] **财务页 4 视图手账风重设计**（`web/src/views/FinanceView.vue`、`web/src/finance.css` 及 `web/src/components/finance/` 拆分组件）：
  - **导航与页头**：精简为 4 个主视图（`本月账单` / `收支分析` / `资产与物品` / `同步与规则`），页头主按钮改为 **「+ 记一笔」**，低频「钱迹 CSV 导入」收进右上角轻量弹窗/抽屉入口（保留完整预览/导入/撤销能力）。
  - **「本月账单」默认首屏**：默认定位当前自然月，顶部提供 `< 2026年12月 >` 快捷切月与「本月 / 今年 / 全部」切换、账本选择与搜索筛选；焦点纸面展示本月支出/收入/结余等宽大数字；若有待核对同步记录则展示轻柔提醒条直达审核；下方为**按天分组的实体手账流水**（每日日期+星期+当日收支小计，单笔无框清爽排布，hover 柔和浮起）。
  - **右侧纸面抽屉（`el-drawer`）**：点击任意账单从右侧滑出不透明纸面抽屉，展示准确来源（iOS快捷指令 / 手工记账 / 钱迹），支持直接原地修改字段并保存、或二次确认删除；点击「+ 记一笔」共用同款抽屉表单快速录入（带主账本已有分类补全）。
  - **「收支分析」与「资产与物品」**：合并月度趋势与一级/二级分类及标签排行为统一「收支分析」视图（支持下钻回流水）；「资产档案」与「物品价值」收进「资产与物品」的轻量二级切换。
  - 适配 5 套胶片主题与 1440 / 390 响应式布局，0 `backdrop-filter`，零水平溢出。
- [x] **前端静态与单测验证**：执行 `npm --prefix web run typecheck`、`npm --prefix web run test` 与 `npm --prefix web run build:check` 全部通过。

## 阶段 3 (部署收尾)
- [x] **文档同步**：更新 `docs/FINANCE_ARCHIVE.md` 与 `docs/ROADMAP.md` 中关于日常记账 CRUD、顶栏入口与手账风财务页重设计的说明。
- [x] **本机部署与核验**：重新构建嵌入静态资源（`internal/webassets/dist`）与 `bin\learnos.exe`，重启 `.data\prod` 本机服务（`http://127.0.0.1:8080`，PID `36808`），核验 `/health` 返回 `200 {"status":"ok"}`、未认证 API 返回 `401`，首页加载最新资源 `assets/index-CtHuAJpU.js`（含 `FinanceView-CBbgVxlY.js`）。

---

## 阶段交接记录
- **2026-12-14（/grill-me 定稿）**：完成需求对齐并生成三阶段极简计划（单笔交易 CRUD + 顶栏一级入口 + 4 视图森系手账风重设计 + 按天流水与右侧抽屉编辑），尚未开始代码修改。等待指令启动 **阶段 1 (后端)**。
- **2026-12-14（阶段 1 完成）**：
  - 由 Codex 实现并经本机实测验收通过（无需升 Schema，保持 `43`）：
    - 仓储与服务（[finance_repository.go](file:///d:/Project/Self/learnOS/internal/repository/finance_repository.go)、[finance_sync_repository.go](file:///d:/Project/Self/learnOS/internal/repository/finance_sync_repository.go)、[finance_service.go](file:///d:/Project/Self/learnOS/internal/service/finance_service.go)）：新增单笔 `CreateTransaction` / `UpdateTransaction` / `DeleteTransaction`（事务递增账本 `Revision`）；保护 `manual_` 与 `sync_` 前缀不被 CSV 导入误删；`TransactionView.Source` 修正为按来源返回 `"iOS快捷指令"` / `"手工记账"` / `"钱迹"`。
    - HTTP 接口（[finance_handler.go](file:///d:/Project/Self/learnOS/internal/httpapi/finance_handler.go)、[router.go](file:///d:/Project/Self/learnOS/internal/httpapi/router.go)）：新增 `POST /api/v1/finance/ledgers/:ledger/transactions`（`201`）、`PUT /api/v1/finance/ledgers/:ledger/transactions/:id`（`200`）、`DELETE /api/v1/finance/ledgers/:ledger/transactions/:id`（`200 { deleted: true }`），入参支持 `{ occurred_at, kind, amount, currency, category, subcategory, account, note, tags }`。
  - 验证结果：`go vet ./...`、`go build ./...`、`internal/service` 与 `internal/httpapi` 全部 `TestFinance*` 单测（含新增 [finance_crud_test.go](file:///d:/Project/Self/learnOS/internal/service/finance_crud_test.go) 与 [finance_handler_test.go](file:///d:/Project/Self/learnOS/internal/httpapi/finance_handler_test.go)）全部通过。
  - 下一阶段（阶段 2 前端）将由 Antigravity 实施顶栏「财务」一级入口、4 视图手账风重设计、按天分组流水与右侧纸面抽屉编辑。等待指令启动 **阶段 2 (前端)**。
- **2026-12-14（阶段 2 完成）**：
  - 顶栏入口核验：[AppShell.vue](file:///d:/Project/Self/learnOS/web/src/components/AppShell.vue) 已内置「财务」（`/life/finance`）一级直达入口。
  - API 与纯函数：[finance.ts](file:///d:/Project/Self/learnOS/web/src/api/finance.ts) 新增 `createTransaction` / `updateTransaction` / `deleteTransaction`、`groupTransactionsByDay`、`shiftYearMonth`、`minorToDecimalInput`，并在 [finance.test.ts](file:///d:/Project/Self/learnOS/web/src/api/finance.test.ts) 补齐单测。
  - 组件拆分与重设计：新增 [FinanceTransactionDrawer.vue](file:///d:/Project/Self/learnOS/web/src/components/finance/FinanceTransactionDrawer.vue)（右侧纸面抽屉：记一笔/查看编辑/删除）、[FinanceImportDialog.vue](file:///d:/Project/Self/learnOS/web/src/components/finance/FinanceImportDialog.vue)（CSV 导入与批次撤销弹窗）、[FinanceAssetsPanel.vue](file:///d:/Project/Self/learnOS/web/src/components/finance/FinanceAssetsPanel.vue)（资产快照与物品价值二级切换）；重写 [FinanceView.vue](file:///d:/Project/Self/learnOS/web/src/views/FinanceView.vue) 为 4 视图手账结构（默认当月、快捷切月条、焦点收支纸面、待核对提醒条与按天分组流水）。
  - 验证结果：`vue-tsc --noEmit`、`vitest run src/api/finance.test.ts`（4/4 PASS）与 `vite build --outDir ../.tmp/dist-check` 全部通过。
  - 下一阶段（阶段 3 部署收尾）将同步更新文档并重建本机嵌入资源与服务部署，核验 `/health` 与线上资源版本。等待指令启动 **阶段 3 (部署收尾)**。
- **2026-12-14（阶段 3 完成 · 全部收尾）**：
  - 同步更新 [FINANCE_ARCHIVE.md](file:///d:/Project/Self/learnOS/docs/FINANCE_ARCHIVE.md) 与 [ROADMAP.md](file:///d:/Project/Self/learnOS/docs/ROADMAP.md)。
  - 重新构建前端嵌入产物与 `bin\learnos.exe`，以 `.data\prod` 启动本机服务（`http://127.0.0.1:8080`，PID `36808`），核验 `/health` 200 OK、未认证 API 401，首页加载最新包 `assets/index-CtHuAJpU.js`（含 `FinanceView-CBbgVxlY.js`）。未执行真实浏览器多主题截图，可直接在页面点击体验。
