# 财务页「本月账单」AI 后续开销建议计划

## 目标
在财务页「本月账单」视图新增 **AI 本月后续开销建议** 能力：基于实时已用金额、历史月份消费规律与可选的「月度目标预算（账本默认 + 可选按月覆盖）」，在当月视图 Hero 下方以紧凑可折叠卡片展示剩余日均建议额度与 2~3 条可执行控费建议，支持每日首次打开自动更新一次 + 随时手动刷新。

---

## 阶段 1 (后端)
- [x] **数据模型与可重复迁移**（`internal/model/finance.go`、`internal/database/`）：
  - `FinanceBudget`：按 `(user_id, ledger_id, month, currency)` 唯一，存 `target_minor`（`int64`）；`month == ""` 表示账本默认月目标，`month == "YYYY-MM"` 表示单月覆盖目标。
  - `FinanceMonthlyAdvice`：按 `(user_id, ledger_id, month, currency)` 唯一，存 `generated_date`（`YYYY-MM-DD`）、`target_minor`、`snapshot_expense_minor`、`snapshot_tx_count`、`advice_json`、`provider`、`model`、`prompt_version`、`generated_at`。
- [x] **AI 生成与结构校验**（`internal/ai/finance_advice.go`）：
  - 定义 `FinanceAdviceProvider` 接口，并在 `RuntimeProvider`、`DeepSeekProvider`、`MockProvider` 实现。
  - 聚合输入上下文：当月已用支出、已过/剩余天数、一/二级分类占比、大额单笔支出（便于区分房租等固定大额与日常弹性消费）、近 3~6 个月历史月均与分类均值、当月生效预算目标（若有）。
  - 严格 JSON 解码与字段校验，输出结构化结果：`status`（`on_track` / `caution` / `over_budget`）、`headline`（一句话总评）、`suggested_daily_minor`（剩余日均建议额度，整型分字符串）、`items`（2~3 条，含 `kind`、`title`、`detail`）。
- [x] **仓储、服务与 HTTP API**（`internal/repository/finance_advice_repository.go`、`internal/service/finance_advice_service.go`、`internal/httpapi/finance_advice_handler.go` 及路由注册）：
  - `GET /api/v1/finance/ledgers/:ledger/monthly-budget?month=YYYY-MM&currency=CNY`：返回当月生效目标、来源（`month_override` / `ledger_default` / `none`）及账本默认目标。
  - `PUT /api/v1/finance/ledgers/:ledger/monthly-budget`：设置或清除账本默认月目标 / 指定月份覆盖目标。
  - `GET /api/v1/finance/ledgers/:ledger/monthly-advice?month=YYYY-MM&currency=CNY`：非阻塞读取缓存建议，并实时计算当前账单差异（`stale`、`delta_expense_minor`、`delta_tx_count`、`budget_changed`、`remaining_days`、`should_auto_refresh`：当月且今日未生成且存在支出/预算变化时为 `true`）。
  - `POST /api/v1/finance/ledgers/:ledger/monthly-advice/refresh`：仅允许当前自然月触发，调用 AI 生成并落库返回最新建议；AI 未配置或超时返回清晰可恢复错误，不泄漏堆栈。
- [x] **后端定向单测**：
  - 覆盖迁移可重复性、预算默认与按月覆盖优先级、AI JSON 严格校验与 Mock 兜底、跨天 `should_auto_refresh` 与新增账单 `stale` 判断及 Handler 参数/鉴权校验；执行 `go vet ./...`、`go build ./...` 及财务定向 `go test` 通过。

## 阶段 2 (前端)
- [x] **API 类型与接口封装**（`web/src/api/finance.ts`）：补充 `MonthlyBudget`、`MonthlyAdvice`、`MonthlyAdviceItem` 类型及预算读写、建议获取/刷新请求方法。
- [x] **Hero 下方紧凑可折叠 AI 建议卡片**（`web/src/components/finance/FinanceMonthlyAdviceCard.vue`、`web/src/views/FinanceView.vue`、`web/src/finance.css`）：
  - **生效范围**：仅在「本月账单」视图、当前自然月、无局部明细筛选时渲染（使用当前主币种）；切历史月、按年/全部或开启筛选时自动隐藏。
  - **自动与手动刷新**：不阻塞账单流水渲染；若接口返回 `should_auto_refresh: true`，后台自动静默调用一次刷新；当日已有建议但新增账单/改预算后，在卡片顶部轻提示数据已变化并引导点「刷新」。
  - **纸面风格与交互**：贴合现有暖纸色系与 `tabular-nums`，默认精简展开（顶部一句话总评 + 剩余天数与建议日均额度 + 更新时间 + 「改目标 / 刷新 / 收起」，下方 3 列自适应建议卡片），折叠状态持久化至 `localStorage`；覆盖加载态、空支出态与 AI 未配置/失败提示。
  - **月度目标编辑弹窗**：支持设置「账本默认月目标」或「仅本月目标」，并支持一键清除当月覆盖恢复默认。
- [x] **前端定向验证**：执行 `npm --prefix web run typecheck`、`npm --prefix web run test`、`npm --prefix web run build:check` 通过。

## 阶段 3 (部署收尾)
- [x] **文档同步与变更审查**：更新 `docs/ROADMAP.md`，执行 `codex_review` 审查未提交改动并修复 4 项问题（后端 P1 不发送原始账单备注、P2 校验 `target` 显式提供；前端 P1 拆分独立 `refreshSeq` 防并发锁死、P2 等待 `summary` 确定主币种后再挂载卡片）。
- [x] **集成构建与本机部署核验**：重新构建嵌入静态资源（`assets/index-B5xPqggf.js`，财务分块 `FinanceView-eM-xoUmA.js`）与 `bin\learnos.exe`，以 `.data\prod` 重启本机服务（`http://127.0.0.1:8080`，PID `31592`），核验 `/health` 返回 `200 {"status":"ok"}`、未认证 API 返回 `401`、首页加载最新资源版本。

---

## 阶段交接记录
- **2026-12-15（/grill-me 定稿）**：完成需求对齐并生成三阶段极简计划（历史消费基准 + 可选账本默认/按月覆盖预算；每日首次打开自动更新一次 + 手动刷新；Hero 下方紧凑可折叠卡片，仅当月无筛选时展示）。尚未开始代码修改，等待指令启动 **阶段 1 (后端)**。
- **2026-12-15（阶段 1 完成）**：
  - 由 Codex 分 1A / 1B / 1C-1 / 1C-2 四批完成并经只读 diff 与本机编译/单测验收通过：
    - 模型与迁移（[system.go](file:///d:/Project/Self/learnOS/internal/model/system.go)、[finance.go](file:///d:/Project/Self/learnOS/internal/model/finance.go)、[database.go](file:///d:/Project/Self/learnOS/internal/database/database.go)）：Schema 升级至 `44`，新增 `FinanceBudget` 与 `FinanceMonthlyAdvice` 及联合唯一索引与迁移单测。
    - AI Provider（[finance_advice.go](file:///d:/Project/Self/learnOS/internal/ai/finance_advice.go)）：实现 `FinanceAdviceProvider`（`RuntimeProvider` / `DeepSeekProvider` / `MockProvider`）及严格 JSON 校验（`status`、`headline`、`suggested_daily_minor`、2~3 条 `items`）。
    - 仓储、服务与接口（[finance_advice_repository.go](file:///d:/Project/Self/learnOS/internal/repository/finance_advice_repository.go)、[finance_advice_service.go](file:///d:/Project/Self/learnOS/internal/service/finance_advice_service.go)、[finance_advice_handler.go](file:///d:/Project/Self/learnOS/internal/httpapi/finance_advice_handler.go)、[handler.go](file:///d:/Project/Self/learnOS/internal/httpapi/handler.go)、[router.go](file:///d:/Project/Self/learnOS/internal/httpapi/router.go)、[app.go](file:///d:/Project/Self/learnOS/internal/app/app.go)）：
      - `GET /api/v1/finance/ledgers/:ledger/monthly-budget?month=YYYY-MM&currency=CNY`
      - `PUT /api/v1/finance/ledgers/:ledger/monthly-budget`
      - `GET /api/v1/finance/ledgers/:ledger/monthly-advice?month=YYYY-MM&currency=CNY`
      - `POST /api/v1/finance/ledgers/:ledger/monthly-advice/refresh`（AI 未配置返回 503 `AI_NOT_CONFIGURED`，异常/超时返回 502 `AI_ADVICE_FAILED`）
    - 验证结果：`go vet ./...`、`go build ./...` 与 `go test ./internal/database ./internal/ai ./internal/repository ./internal/service ./internal/httpapi -run 'TestFinance|TestDatabase'` 全部通过。
  - 下一阶段（**阶段 2 前端**）将由 Antigravity 实现类型封装与「本月账单」Hero 下方紧凑可折叠 AI 建议卡片与预算弹窗。等待指令启动 **阶段 2 (前端)**。
- **2026-12-15（阶段 2 完成）**：
  - API 封装（[finance.ts](file:///d:/Project/Self/learnOS/web/src/api/finance.ts)）：新增 `FinanceMonthlyBudget`、`FinanceMonthlyAdvice`、`FinanceMonthlyAdviceDetail`、`FinanceMonthlyAdviceItem` 及 `getFinanceMonthlyBudget` / `saveFinanceMonthlyBudget` / `getFinanceMonthlyAdvice` / `refreshFinanceMonthlyAdvice`。
  - 紧凑可折叠 AI 建议卡片与预算弹窗（[FinanceMonthlyAdviceCard.vue](file:///d:/Project/Self/learnOS/web/src/components/finance/FinanceMonthlyAdviceCard.vue)、[FinanceView.vue](file:///d:/Project/Self/learnOS/web/src/views/FinanceView.vue)）：
    - 仅在「本月账单」当前自然月且无局部明细筛选时挂载在 Hero 下方；
    - 支持每日首次打开自动静默刷新、新账单/改预算触发 `stale` 轻提示与手动刷新、折叠状态持久化至 `localStorage`、以及「账本默认月目标 / 仅本月覆盖目标」编辑与清除弹窗。
  - 验证结果：`vue-tsc --noEmit`、`vitest run`（22 文件 79 用例全部 PASS）与 `vite build --outDir ../.tmp/dist-check`（2.81s）全部通过。
  - 下一阶段（**阶段 3 部署收尾**）将同步更新 `docs/ROADMAP.md`、执行 `codex_review` 变更审查、重建嵌入资源并重启本机服务核验。等待指令启动 **阶段 3 (部署收尾)**。
- **2026-12-15（阶段 3 完成 · 全部收尾）**：
  - 变更审查与收尾修复：通过 `codex_review` 审查全部未提交改动并完成 4 项修复——后端（Codex 修复并复测通过）去除向外部 AI 发送的原始账单 `Note` 并在 `PUT monthly-budget` 校验 `target` 字段必填；前端为 `FinanceMonthlyAdviceCard.vue` 拆分独立 `refreshSeq` 消除并发锁死风险，且在 `FinanceView.vue` 等待 `summary` 确定主币种后再挂载建议卡片。
  - 文档同步：更新 [ROADMAP.md](file:///d:/Project/Self/learnOS/docs/ROADMAP.md)。
  - 集成构建与本机部署：`vue-tsc --noEmit`、`vite build`（输出 `assets/index-B5xPqggf.js` / `FinanceView-eM-xoUmA.js` / `FinanceView-CVSXdN1H.css`）、后端定向 `go test` 与 `go build -o bin\learnos.exe ./cmd/server` 全部通过；以 `.data\prod` 重启本机服务 `http://127.0.0.1:8080`（PID `31592`），核验 `/health` 200 OK、未登录 API 401、首页加载最新 `assets/index-B5xPqggf.js`。未执行真实浏览器多主题截图，可直接在页面点击确认。
