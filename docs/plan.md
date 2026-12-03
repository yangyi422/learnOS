# Steam 游戏成就增强与美化计划

## 目标
修复 Steam 游戏名称非中文（如 `ValveTestApp71340`）与部分游戏无封面问题，并将游戏成就模块升级为「游戏库专属卡片 + 独立成就详情子页」的沉浸式视觉与交互体验。

## 已确认决策
1. **名称与封面策略**：同步时自动从 Steam 商店接口拉取中文名与真实封面（竖版封面优先，缺省自动回退横版头图）；支持在详情页手动修改名称与封面 URL 作为兜底（同步时保留自定义覆盖，清空恢复官方值）。
2. **成就详情承载形态**：新增独立详情子页 `/explore/library/media/games/:appId`（带面包屑、完整页面宽度展示 Hero Banner 与成就列表），替代现有窄弹窗。
3. **成就数据丰富度**：全量接入成就彩/灰图标（`icon` / `icongray`）、解锁时间（`unlocktime`）与全球达成率（`GetGlobalAchievementPercentagesForApp/v2/`，稀有成就高亮 + 支持按稀有度排序）。
4. **范围边界**：
   - 包含：游戏库页专属卡片（封面自适应 + 进度条 + 全成就 100% 徽章 + 顶部汇总统计）、删除已添加游戏、隐藏成就手动点击显示名称。
   - 不包含：详情页成就关键词搜索、一键同步全部游戏、本地图片上传。

## 改动清单

### 1. 数据模型与仓库（Go）
- `internal/model/steam_game.go`：
  - `SteamGame` 新增：`CoverURL`、`HeaderURL`、`CustomTitle`、`CustomCoverURL`（可重复 `AutoMigrate` 迁移）。
  - `SteamAchievement` 新增：`IconURL`、`IconGrayURL`、`UnlockedAt`（`*time.Time` 或 `int64`）、`GlobalPercent`（`*float64`）。
- `internal/repository/steam_game.go`：
  - `Save` 保留已有 `CustomTitle` / `CustomCoverURL` 与成就 `Pinned` 状态。
  - 新增 `UpdateMetadata(ctx, user, appID, customTitle, customCoverURL)` 与 `Delete(ctx, user, appID)`（事务删除游戏及成就）。

### 2. Steam 同步与 API（Go）
- `internal/service/steam_game.go`：
  - 同步时调用 `https://store.steampowered.com/api/appdetails?appids=<id>&l=schinese&cc=CN`（及必要时 `IStoreBrowseService/GetItems/v1`）获取商店中文名、竖版封面和横版 `header_image`；商店请求失败时优雅回退 `GetSchemaForGame` 名称与默认路径，不阻断成就同步。
  - 从 `GetSchemaForGame/v2/` 保存每个成就的 `icon`、`icongray`；从 `GetPlayerAchievements/v1/` 保存 `unlocktime`。
  - 调用 `ISteamUserStats/GetGlobalAchievementPercentagesForApp/v2/` 填充 `GlobalPercent`（失败时优雅降级为 `nil`）。
  - 新增 `UpdateMetadata` 与 `Delete` 服务方法（校验 URL 仅允许 `http://` / `https://` 或空字符串）。
- `internal/httpapi/steam_game.go` & 路由注册：
  - `PATCH /api/v1/library/steam-games/:appId`：更新自定义名称 / 封面 URL。
  - `DELETE /api/v1/library/steam-games/:appId`：删除游戏与成就。
- 单元测试：`internal/service/steam_game_test.go`、`internal/httpapi/steam_game_test.go` 覆盖商店中文名/封面回退、自定义覆盖保留、稀有度降级、编辑与删除接口。

### 3. 前端 API、路由与视图（Vue 3 + TS）
- `web/src/api/steamGames.ts`：补充新字段类型及 `updateSteamGame`、`deleteSteamGame`。
- `web/src/router/`：新增 `/explore/library/media/games/:appId` 指向 `SteamGameDetailView.vue`。
- `web/src/views/SteamGamesView.vue`：
  - 顶部增加汇总统计条（游戏数、累计已解锁成就、全成就游戏数）。
  - 替换为游戏专属卡片（画廊/列表双视图）：优先展示 `custom_cover_url || cover_url || header_url`，横版头图兜底时采用优雅裁切/虚化底衬避免“无封面”灰块；底部含进度条、解锁数与百分比，100% 展示「全成就」金标徽章。
  - 点击游戏卡片跳转到 `/explore/library/media/games/:appId`，移除原详情弹窗。
- `web/src/views/SteamGameDetailView.vue`（新建）：
  - 面包屑：`我的资料库 / 媒体中心 / 游戏 / <游戏名>`。
  - 顶部沉浸式 Hero：柔和头图氛围底图 + 清晰封面 + 标题 + 进度条与完成率 + 上次同步时间 + 操作按钮（同步成就、编辑名称/封面、删除游戏）。
  - 筛选（未解锁 / 已解锁 / 全部）与排序（默认 / 按稀有度）。
  - 成就卡片：左侧 56×56 彩/灰图标（稀有成就 `<10%` 金色微光边框与稀有徽章）、中间名称/描述/解锁时间/全球达成率、右侧置顶按钮；隐藏成就默认遮罩名称，支持单项点击「显示名称」。
  - 严格遵循 `design.md` 主题 Token，保证 light / dark × 1440 / 390 响应式与键盘焦点。

## 验证与部署
1. 后端：`go test ./internal/service/... ./internal/httpapi/... ./internal/repository/...`
2. 前端：`cd web && npm run typecheck && npm run test && npm run build:check`，并使用 Playwright / 真实浏览器复核 `SteamGamesView` 与 `SteamGameDetailView` 在 light / dark × 1440 / 390 下的渲染效果。
3. 文档与部署：同步更新 `docs/ROADMAP.md`，完成后按本机 Windows 流程重启部署并核实 `/health` 与前端资源版本。
