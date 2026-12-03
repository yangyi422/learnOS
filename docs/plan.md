# Steam 全成就典藏视觉与游戏随笔计划

## 目标
1. **100% 达成视觉重塑**：移除游戏卡片、列表行与详情标题旁的中文「全成就」胶囊，改用 **精装典藏画框（香槟金双层细边：外细边 + 封面内嵌金线）+ 无文字几何八角星芒勋章 SVG 微标**，贴合 `design.md` 暖白/深炭纸面系统，拒绝大面积光晕。
2. **个人评分与游戏随笔**：详情页新增单篇随笔与 `1–10` 分个人评分（置于 Hero 下方、成就列表上方；空态收敛为单行引导条，支持轻量 Markdown 渲染与 `Ctrl/Cmd+S` 保存）；外层游戏库卡片/列表联动显示「`X 分`」微标并支持按个人评分排序。
3. **全成就详情默认体验**：100% 游戏进入详情页时，默认激活「已解锁」标签而非空白的「未解锁 0」。

---

## 阶段 1 (后端)
- [x] **数据模型与迁移**（`internal/model/steam_game.go`、`internal/model/system.go`）：`SteamGame` 新增 `Rating *int`（`json:"rating,omitempty"`，`1..10` 或 `nil`）、`Notes string`（`json:"notes" gorm:"type:text"`）、`NotesUpdatedAt *time.Time`（`json:"notes_updated_at,omitempty"`），`CurrentSchemaVersion` 升至 `42` 触发自动备份与幂等 `AutoMigrate`。
- [x] **仓储持久化与同步保留**（`internal/repository/steam_game.go`）：
  - `Save` 的 `OnConflict` 不覆盖 `rating` / `notes` / `notes_updated_at`，并在 `clause.Returning` 中一并返回这三列，确保同步成就后评分与随笔不丢失。
  - 新增 `UpdateReview(ctx, user, appID, rating, notes, updatedAt)`，清空随笔与评分时正确置空，内容变更时更新 `notes_updated_at`。
- [x] **服务与 API 路由**（`internal/service/steam_game.go`、`internal/httpapi/steam_game.go`、`internal/httpapi/router.go`）：
  - 校验 `rating`（允许 `nil` 或 `1..10` 整数）与 `notes`（上限 `10000` 字符，请求体限制 `64KB`）。
  - 注册 `PUT /api/v1/library/steam-games/:appID/review` 并返回更新后的 `SteamGame`（错误码 `STEAM_INVALID_REVIEW`）。
- [x] **后端单测**（`internal/database/database_test.go`、`internal/service/steam_game_test.go`、`internal/httpapi/steam_game_test.go`）：覆盖迁移列断言、评分/随笔保存、清空、非法分值拦截及 `Sync` 后保留随笔与评分，`verify-local.ps1`（`go vet` + `go test`）全部通过。

## 阶段 2 (前端)
- [x] **API 类型与方法**（`web/src/api/steamGames.ts`）：`SteamGame` 补充 `rating`、`notes`、`notes_updated_at`，新增 `updateSteamGameReview(appId, { rating, notes }, signal)`。
- [x] **典藏画框与几何星芒微标**（`web/src/components/media/SteamPerfectSeal.vue` + 局部 scoped CSS）：
  - `web/src/views/SteamGamesView.vue`：移除 `.steam-perfect-badge` / `.steam-perfect-pill` 的中文「全成就」，100% 游戏卡片加 `.is-perfect` 香槟金双层细边（外框细金边 + 封面内嵌 1px 微亮金线）与几何八角星芒微标；已评分游戏显示 `X 分` 微标；排序新增「按个人评分」。
  - `web/src/views/SteamGameDetailView.vue`：Hero 卡片及封面在 `isPerfect` 时应用同款双层香槟金细线与标题旁星芒微标；当 `unlocked_count >= achievement_count` 时初始筛选默认设为 `'unlocked'`。
- [x] **详情页个人评分与随笔卡**（`web/src/views/SteamGameDetailView.vue`）：
  - 位于 Hero 下方、成就列表上方；空态显示单行轻量入口「记录个人评分与游玩想法…」，点击展开编辑（`1–10` 分点选胶囊可再次点击取消 + 多行文本框支持 `Ctrl/Cmd+S`）；已填写态展示评分徽标、最后更新时间及经 `DOMPurify` + `marked`（复用 `libraryMarkdown.ts`）净化的轻量 Markdown 正文。
- [x] **前端静态与单测验证**：新增 `web/src/api/steamGames.test.ts` 并同步更新 `web/e2e/steam-games.spec.ts`，在 `web/` 执行 `npm run typecheck`、`npm run test`、`npm run build:check` 全部通过（且已在改动前保存 `.tmp/steam-before` 基线截图）。

## 阶段 3 (部署收尾)
- [x] **浏览器视觉验收**：运行 `e2e/steam-games.spec.ts` 全量 15 项测试全部通过，逐张审阅 `light / dark` × `1440 / 1024 / 390` 渲染截图（并完成 1 轮修正：以局部 `color-mix` 修复深色行内星芒圆章底色、优化 `390px` 手机端随笔头部按钮对齐），确认零水平溢出与对比度合规。
- [x] **文档同步**：更新 `docs/ROADMAP.md` 中 Steam 游戏成就典藏视觉与个人评分随笔（Schema 42）说明。
- [x] **本机部署与核验**：重新构建嵌入静态资源与 `bin\learnos.exe`（自动生成迁移前备份 `learnos-20261203-082059.390628800.zip` 并完成 Schema 42 迁移），以 `.data\prod` 启动本机服务，核验 `http://127.0.0.1:8080/health` 返回 `200 {"status":"ok"}` 且线上加载新包 `assets/index-Ci-6Oj9a.js`（含 `SteamGamesView-BTUxTJEa.js` 与 `SteamGameDetailView-DYuCiPWv.js`）。

---

## 阶段交接记录
- **2026-12-03（/grill-me 定稿）**：完成需求对齐并生成三阶段极简计划，尚未开始代码修改。等待指令启动 **阶段 1 (后端)**。
- **2026-12-03（阶段 1 完成）**：
  - 完成 `SteamGame` 个人评分/随笔字段迁移（Schema `42`）、仓储 `UpdateReview` 与同步 `Returning` 保留机制，以及 `PUT /api/v1/library/steam-games/:appID/review` 接口（请求体 `{ rating: number | null, notes: string }`，返回 `{ data: SteamGame }`）。
  - 通过 `go vet` 与 `database` / `repository` / `service` / `httpapi` 单元测试。
  - 下一阶段（阶段 2 前端）可直接对接 `rating?: number`、`notes: string`、`notes_updated_at?: string` 与 `PUT .../review`，并实施精装典藏画框、几何星芒微标与随笔卡片。等待指令启动 **阶段 2 (前端)**。
- **2026-12-03（阶段 2 完成）**：
  - 已在修改前采集 `.tmp/steam-before` 基线截图；完成 `SteamPerfectSeal.vue`、`SteamGamesView.vue`、`SteamGameDetailView.vue`、`steamGames.ts`、`steamGames.test.ts` 与 `e2e/steam-games.spec.ts` 全部前端改造。
  - 通过 `npm --prefix web run typecheck`、`npm --prefix web run test`（25 文件 / 80 用例）与 `npm --prefix web run build:check`。
  - 下一阶段（阶段 3 部署收尾）将执行 `e2e/steam-games.spec.ts` 全量断言与 `.tmp/steam-after` 截图亲自审阅对比、同步更新 `docs/ROADMAP.md`，并按本机 Windows 流程重启部署（`-DataDir .data\prod`）与核实 `/health` 和线上 JS/CSS 版本。等待指令启动 **阶段 3 (部署收尾)**。
- **2026-12-03（阶段 3 完成 · 全部收尾）**：
  - 完成真实浏览器 E2E 全量 15 项测试与深浅多尺寸截图视觉复核（截图留存于 `.tmp/steam-before` 与 `.tmp/steam-after-r1`），修复了深色行内星芒圆章底色及 `390px` 随笔卡片标题行换行细节。
  - 同步更新 `docs/ROADMAP.md`。
  - 完成本机 Windows 生产数据（`.data\prod`）打包迁移与服务部署，核验 `/health` 200 OK 及线上资源 `assets/index-Ci-6Oj9a.js` 生效。
