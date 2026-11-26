# 物品价值（Phase 2）

更新：2026-11-24。入口：顶部「财务」→ 财务档案 → 视图栏「数据导入」右侧的物品价值，手机通过导航菜单「财务」进入；工作台个人档案的财务快捷入口保留。路由 `/life/finance/value-items`。生活视图栏不再重复提供财务入口，月度回顾位于生活页标题右侧；独立财务和物品页的原路由、数据与返回路径保留。

## 数据和计算

Schema 36 创建独立 `value_items`，Schema 37 新增可空 `expected_lifetime` 和独立 `value_item_events`；均经既有 AutoMigrate 升级，可重复执行；旧库升级沿用迁移前备份。字段：id、user_id（复用现有身份范围）、name、category、purchase_price_minor（int64 分）、purchase_date（YYYY-MM-DD）、icon、status、note、transaction_id（可空、未来账单关联预留）、version、created_at、updated_at。索引为 `(user_id, category)`、`(user_id, status)`、`(user_id, purchase_date)`。不保存使用天数或日均成本。

分类沿用现有账单的名称存储方式，但物品分类独立，不修改账单导入事实；不另建分类管理基础设施。内置未分类、电子产品、交通工具、家用电器、生活用品、其他；表单输入名称并按 Enter 可新增自定义分类，保存后出现在筛选栏。

新增默认为 active，详情支持暂停/恢复及出售/报废；基本信息编辑保留原状态和全部事件。出售/报废为本期终态，不开放恢复。列表显示全部状态，统计仅纳入 active，在用数量、购买总额、总日均成本与分类统计不受列表筛选影响。新增、编辑、删除不创建或更改账单，也不影响收支及资产统计；不实现账单关联或环比估算。

输入采用十进制文本转整数分，金额范围 0 至 9,999,999,999.99 元，最多两位小数；API 金额使用字符串。后端用 `math/big.Rat` 保留单项除法精度，合计后再按分四舍五入，购买总额用大整数累计。因此总日均成本可能与各卡片已舍入值的相加结果相差几分。

浏览器每次请求传 `date=YYYY-MM-DD`（用户当前本地日期），不转换本地午夜为 UTC 时间戳。后端将日期当自然日标签，无暂停时使用 Unix 日差加一、最少一天；有生命周期时合并有效使用日期区间，避免夏令时和 time.Duration 年限溢出。未传 date 按服务器本地日期；其他时区 API 调用者应明确传入本地日期。购买日期不得晚于本次请求日期，最早 1900-01-01。页面每 30 秒及窗口重新获得焦点时检查跨日刷新。预测为从今天起 1/2/3 年后的使用成本，闰日周年收敛到二月最后一天，不计维护费用和残值。

列表按未舍入的真实比值排序，支持分页；当前单用户耐用品规模下，repository 按现有身份范围读取，service 过滤与精确排序，尚未针对海量记录优化数据库分页。

## API

沿用 `/api/v1`、session 鉴权、财务隐私日志策略和统一响应 `{ data: ... }` / `{ error: { code, message, retryable } }`。错误不暴露 SQL、个人内容或堆栈。

| 方法 | 地址 | 行为 |
| --- | --- | --- |
| GET | `/api/v1/value-items` | 列表：search、category、sort、order、page、page_size、date |
| POST | `/api/v1/value-items` | 新增 active 物品 |
| GET | `/api/v1/value-items/:id` | 详情、使用天数、日均成本和未来预测 |
| PUT | `/api/v1/value-items/:id` | 编辑，必须传 version |
| DELETE | `/api/v1/value-items/:id?version=N` | 删除，版本冲突返回 409 |
| POST | `/api/v1/value-items/:id/lifecycle` | type（pause/resume/sold/retired）、version、可选 note；操作日期来自 date 查询参数 |
| GET | `/api/v1/value-items/statistics` | active_count、total_purchase_minor、total_daily_cost_minor、categories |

排序字段：purchase_date（默认）、purchase_price、daily_cost、used_days；order 为 asc/desc（默认 desc），同值按 ID 降序。分页默认 30、最大 100。

新增/编辑请求示例（URL 同样传 date）：

```json
{
  "name": "通勤自行车",
  "purchase_price_minor": "249900",
  "purchase_date": "2026-11-24",
  "expected_lifetime": 5,
  "category": "交通工具",
  "icon": "🚲",
  "note": "",
  "version": 1
}
```

新增可省略 version；名称、价格、日期必填。空分类/图标默认为未分类/📦。名称最多 100 字、分类 40 字、图标 16 Unicode 字符、备注 4000 字。非法参数 400、不可见或不存在记录 404、版本冲突 409。编辑保留生命周期状态和预留关联字段。

## 界面与验证

复用 PageShell、SectionHeader、EmptyState、Element Plus 卡片/表单/弹窗及现有 Token。页面 CSS 为 scoped，Teleport 弹窗使用唯一 value-item-dialog 作用域，不改全局材质。顶部为一个日均成本主区域及两个辅助指标。分类横向滚动，与搜索、排序和显示方式位于同一工具栏；网格桌面三列、平板两列、手机一列，另支持紧凑列表，切换复用原数据并保存在当前浏览器。卡片等高、长名称两行、详情保留全文；独立更多菜单支持详情/编辑/删除。备注单独展示，空备注标示暂无备注。卡片支持键盘操作，保存和删除失败可重试。

价值等级仅用于展示，以购买价格整数分比较：低于 1000 元为普通，1000 至不足 3000 元为值得记录，3000 至不足 5000 元为高价值，5000 元起为重大消费。不参与成本计算、不新增持久化字段。展示辅助函数与八个边界测试位于 `web/src/utils/valueItemsPresentation.ts` 及对应测试文件。

精修中核实截图的重复长名称来自 `web/e2e/value-items.spec.ts` 的 `.repeat(4)` 压力 fixture，而非 name/note 拼接或线上测试数据污染；未修改真实数据。前后截图分别保留默认态与键盘焦点，不用清除焦点轮廓来改善截图。

新增后端测试覆盖自然日、跨月跨年与闰日、精确合计、零值/非法金额、状态排除、身份范围、排序分页、版本冲突、API 鉴权、重复迁移和持久化、与账单隔离。`web/e2e/value-items.spec.ts` 使用合成数据覆盖 CRUD、错误/重试、搜索分类排序、light/dark × 1440/1024/390 列表/详情/表单截图，固定日期、时区、DPR 与 Reduced Motion。

截图、JSON 上下文与详细测试日志保存在忽略的 `.tmp/value-*`。浏览器证据代表系统 Chrome 与 fixture，不代表 Safari/Firefox、真机或真实私密数据验收。

## Phase 2：详情与生命周期（2026-11-24）

点击卡片进入独立路由 `/life/finance/value-items/:id`，保留 PageShell、面包屑和顶部财务选中态。基本信息、成本分析、公式曲线、事件记录均在详情中；首页布局保留，仅接入详情及统计规则 Tooltip。新增和编辑共用业务组件 ValueItemEditor，继续复用 Element Plus，不新增基础组件或依赖，不改全局 Token。

`expected_lifetime` 单位为整数年，可空，范围 1–100；从购买日到对应周年（闰日收敛）计算预计总使用天数，不含周年当天。详情响应补充 expected_days、target_daily_cost_minor、progress_percent；未设置时均为 null。进度为有效使用天数 / 目标天数的整数百分比，文字允许超过 100%，进度条最大 100%。该目标仅供参考，不代表折旧或残值。

事件字段：id、item_id、sequence（操作时物品版本，purchase 固定为 0）、type、occurred_on（本地自然日）、amount_minor（可空整数分）、note、created_at；索引 `(item_id, sequence)` 唯一、`(item_id, occurred_on)`。预留 purchase / maintenance / accessory / pause / resume / sold / retired；本期开放购入及四种状态操作，维修/配件可展示但不开放复杂管理，也不把其金额加入购买价。归属通过物品查询隔离，不开放独立事件写入接口。

新增物品与购入事件原子提交；状态/版本更新与事件写入同事务，错误全部回滚；版本过期返回 409，非法状态转换、逆序日期返回 400。编辑不重建或删除历史事件，初始购入事件保留原始记录，当前价格和日期以上方基本信息为准；购买日期不能改到已有生命周期操作之后。删除物品时同事务删除关联事件，不留下孤立记录。

有效使用天数按所有在用区间的自然日并集计算：购买当天第 1 天，暂停当天为最后使用日，恢复当天重新计入，同一天反复操作只算一次；完整暂停日期不计入。例：12/30 购买、12/31 暂停、1/3 恢复、1/4 查询，合计 4 天（12/30、12/31、1/3、1/4）。暂停后冻结，出售/报废在在用状态下计入当日，在暂停状态下保持冻结。总额和分类统计仍仅纳入 active，按精确分数合计，不累加已舍入值。

迁移为历史物品幂等补全已知购入事实；旧版非 active 记录缺少准确操作日时，以其最后更新日期建立一次明确标注的“旧状态冻结基准”，不声称重建了真实暂停历史。既有物品名称、备注、价格、日期、状态、版本等字段均不改写。当前运行库升级前 24 条物品全部 active，因此没有推断的暂停区间。

曲线从当前有效天数起，假设继续使用，所有采样点均为购买价除以有效天数；以 BigInt 四舍五入到分，Number 仅用于 SVG 坐标。预计目标和未来 1/2/3 年对比仍由后端自然日公式计算，扣除过去暂停时间；暂停及终态的未来值也只是持续使用假设，不代表自动恢复。图表明确标注“公式推算、不是历史实测数据”，支持展开数值表，手机坐标字号自适应。

本轮证据：修改前 `.tmp/value-phase2-before-served`，首轮 `.tmp/value-phase2-after`，复核 `.tmp/value-phase2-final`；固定合成数据、2026-11-24、Asia/Shanghai、Chrome、Reduced Motion，覆盖 light/dark ×1440/1024/390。真实数据仅只读校验，不在生产库中创建测试物品。

### Phase 2 验证与部署结果

- 通过：前端 typecheck、107 项单元测试、隔离 build:check、发布构建；9 项 Go 物品专项（含 6 个自然日区间子用例）、受影响包 go vet。专项覆盖 CRUD、日期、精度、暂停/恢复、终态、版本冲突、错误回滚、历史保留、身份隔离及旧库迁移。
- 通过：目标页、原财务、首页材质与截图回归共 46 项；部署后的 14 项物品专项再次通过。实际查看 light/dark ×1440/1024/390 的详情、手机图表及已部署桌面/手机截图。浏览器数据均为 fixture；未验证 Safari、Firefox 或真机。
- 完整 `go test -json ./...` 仍未全绿：115 个测试/子测试存在原有 Windows SQLite 未关闭导致 TempDir 清理失败，另 1 个父测试随子测试失败，与前次完整套件的分类一致；没有降低断言或改动无关测试。日志 `.tmp/value-phase2-go-all.jsonl`，分类脚本 `.tmp/value-phase2-go-classify.py`。所有本功能专项在完整运行中同样通过。
- 原 `.data/prod` 部署成功，`/health` 200、未登录 API 401。主资源 `assets/index-DJfrfvpk.js`、详情 `ValueItemDetailView-GaZyNjc8.js` 和 CSS 均与本地构建逐项一致；部署记录 `.tmp/value-phase2-deployment.json`，截图 `.tmp/value-phase2-served`。
- 只读检查确认升级前后 24 条物品的全部原字段（包括版本和时间戳）、财务/生活/月度回顾记录指纹不变，财务服务/API、全局主题及首页源码未变。Schema 37 已生效，24 条购入事件完整，expected_lifetime 默认全部为空，事件索引及外键正常；已核实最新迁移前备份内是 Schema 36 和原 24 条物品。证据 `.tmp/value-phase2-migration.json`、`.tmp/value-phase2-data-before.json`，未在生产库创建测试记录。

## UI 精修验证与部署（2026-11-24）

- 本轮修改：`web/src/views/ValueItemsView.vue`、`web/src/utils/valueItemsPresentation.ts` 及对应单元测试、`web/e2e/value-items.spec.ts`，并同步本说明、ROADMAP 与 ui-design。没有修改 API、数据库模型/迁移、成本计算、其他财务页面或全局主题文件。
- 通过：类型检查、105 项单元测试（含价值等级的八个金额边界）、隔离 build:check、发布构建。12 项目标页与 13 项原有首页材质/截图回归在临时服务和已部署 8080 上均通过，共 25 项；未重跑完整 Go 套件，后端源码保持原样。
- 实际查看了 light/dark × 1440/1024/390 的网格、列表和详情；另验证长名称、等高卡片、空备注、更多菜单、原 CRUD、搜索分类排序、视图偏好、空态与错误重试、390×640 弹窗、Reduced Motion。视图切换保持所有文本/金额/顺序且不请求或写入数据。
- 基线 `.tmp/value-refine-before`、修改后 `.tmp/value-refine-after`、最终部署 `.tmp/value-refine-served` 分别保存截图与环境 JSON；固定合成数据、日期、时区、浏览器、字体及静态动效条件。默认态与键盘焦点分开保存，截图中的长名称明确属于压力 fixture。
- 沿用原 `.data/prod`，先完成临时可执行文件构建后切换，再使用 `scripts/run-local.ps1 -Detached -NoBuild -DataDir .data/prod` 启动。Windows 进程退出尚未释放文件时曾切换失败，已自动恢复旧版；等待进程完全退出后重试成功。
- 最终 `/health` 正常，主资源 `assets/index-CfDGvWhL.js`、页面资源 `ValueItemsView-Dan2bJqq.js` 与本地构建完全一致。只读 SHA-256 检查确认物品及四张财务表原始记录、API、模型、成本服务、财务页、全局主题源码均未变化。部署记录 `.tmp/value-refine-deployment.json`，指纹证据 `.tmp/value-refine-data-before.json`；不在生产库中创建测试物品。
- 覆盖系统 Chrome 与 fixture；Safari、Firefox、真机和真实私密物品列表未做视觉验收。

## Phase 1 验证与部署

- 通过：前端 typecheck、97 项单元测试、隔离 build:check；新增 5 项 Go 测试及原财务专项；受影响包 go vet；服务构建。
- 已部署的 `http://127.0.0.1:8080` 上，物品价值 8 项 E2E 与现有首页截图/材质 13 项回归全部通过，截图已实际查看，资源为 `assets/index-Ba6nwo87.js`。证据：`.tmp/value-served`；页面为固定合成数据，不在生产库中创建测试物品。
- 原财务 E2E 为 10/11 通过；1440px 长分类遮挡“更多筛选”在升级前原 8080 也复现，未改断言或扩范围修复。证据：`.tmp/value-before`、`.tmp/value-after`。
- 完整 `go test ./...` 未全绿：115 个测试/子测试报告 Windows SQLite 文件仍占用导致 TempDir 清理失败，另 1 个父测试随子测试失败；没有删除或降低这些断言。完整 JSON 日志：`.tmp/value-go-tests.jsonl`；本功能与财务专项结果：`.tmp/value-focused-tests.log`。
- 原库实际位于 `.data/prod/learnos.db`，已根据历史启动日志纠正 LOCAL_DEV_NOTES 中的路径。部署使用 `. ./scripts/dev-env.ps1` 后 `./scripts/run-local.ps1 -Detached -RebuildWeb -DataDir .data/prod`；本次构建后的启动重试使用 `-NoBuild`。默认 `data/prod` 路径启动曾被目录权限拒绝，随后使用核实的原目录恢复成功，没有创建空数据库替代原库。
- 已核实 `/health`、新资源、401 鉴权保护、Schema 36、value_items 表、迁移前自动备份，以及四张财务表在迁移前后的行数与 SHA-256 指纹完全一致。

## 修改文件

| 范围 | 文件 |
| --- | --- |
| 页面与入口 | `web/src/views/ValueItemsView.vue`、`web/src/views/ValueItemDetailView.vue`、`web/src/components/ValueItemEditor.vue`、`web/src/api/valueItems.ts`、`web/src/router/index.ts`、`web/src/views/FinanceView.vue` |
| 公式与展示 | `web/src/utils/valueItemsTrend.ts`、`web/src/utils/valueItemsPresentation.ts` |
| 后端分层 | `internal/model/value_item.go`、`internal/repository/value_item_repository.go`、`internal/service/value_item_service.go`、`internal/service/value_item_lifecycle.go`、`internal/httpapi/value_item_handler.go` |
| 路由、装配、迁移 | `internal/httpapi/router.go`、`internal/httpapi/handler.go`、`internal/app/app.go`、`internal/database/database.go`、`internal/model/system.go` |
| 测试 | `internal/service/value_item_lifecycle_test.go`、`web/src/utils/valueItemsTrend.test.ts`、`internal/service/value_item_service_test.go`、`internal/httpapi/value_item_handler_test.go`、`internal/database/value_item_migration_test.go`、`web/e2e/value-items.spec.ts` |
| 文档 | `docs/VALUE_ITEMS.md`、`docs/ROADMAP.md`、`docs/ui-design.md`、`docs/LOCAL_DEV_NOTES.md` |
| 部署产物 | `internal/webassets/dist/index.html` 与忽略的前端 bundle、`bin/learnos.exe` |
