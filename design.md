# LifeOS / LearnOS 当前设计规范

更新：2026-12-08。状态：**森系胶片 · 实体手账风（Botanical Editorial Personal OS）** 视觉与交互重构（阶段一至阶段四）已全部落地并部署；旧版 Playwright E2E 套件已移除。适用：全站桌面与移动端。

本文是当前视觉与导航的统一规范。三套皮肤（全息 HUD / 霓虹电路 / 流体玻璃）与 Modern Studio Warm-Paper 只作历史过程，不覆盖本文；后续改动应同步更新本文。

## 0. 稳定约束与规则作用域

### 0.1 主题轴

- **5 套实体胶片色系写在 `<html data-theme>` 上**：`botanical`（森系棉纸，默认）/ `terracotta`（京都暖陶）/ `nordic`（北欧雾蓝）/ `plum`（烟雨梅墨）/ `darkroom`（复古暗房，深色）。
- **它们是同一套设计语言的换色，不是「明暗两版」**：4 套浅色 + 1 套深色，共用画布/卡片明度差、颗粒、衬线排版与弹簧动效。
- **持久化键 `learnos-film-theme`**（`web/src/theme.ts`）。旧键 `learnos-skin` 与 `learnos-theme` **一律忽略、不迁移**——两套设计语言不可互换，硬映射只会得到半新半旧的界面；没有新键时回落 `botanical`。
- **首帧之前落主题**：`web/index.html` 内联脚本在首帧前写 `data-theme` / `color-scheme` / `meta[name=theme-color]`，避免画布与卡片闪烁。`index.html` 与 `theme.ts` 的主题 id、画布色、明暗模式**必须保持一致**。
- **`data-skin` 已下线**：皮肤轴相关文件（`skin-theme.css`、`ambient/SkinBackdrop.vue`、`ambient/HomeAmbient.vue`、`HomeLightField.vue`）已删除，全站不再有 `--skin-*` token（实测残留 0 处）。

### 0.2 Token 加载顺序与特异性约定

`styles.css` → `fonts.css` → `workspace-theme.css` → `glass-system.css` → `motion/tokens.css` → `App.vue`（含各 SFC scoped 样式）→ **`theme.css`**，见 `web/src/main.ts`。

`theme.css` 必须最后引入：SFC scoped 样式按模块求值顺序注入，只有放在组件之后才能覆盖 `AppShell` / `LoginView` 的作用域样式。

| 选择器形态 | 特异性 | 用途 |
| --- | --- | --- |
| `:root` | (0,1,0) | `theme.css` 里的共享派生 token（全部 `var()` 引用语义色，不写死色值） |
| `:root[data-theme='x']` | (0,2,0) | 主题色值，压掉上面的共享块 |
| `:root[data-theme]:root[data-home-accent='custom']` | (0,3,0) | 让用户自定义强调色叠在主题之上 |

**颜色只写在 `theme.css`**。`workspace-theme.css` / `glass-system.css` 只保留「别名 → 语义 token」映射与结构规则，**不写死任何色值、不按 `data-theme` 分支**。

### 0.3 通用稳定约束

- **高对比安全红线（不要回退）**：正文 / 次级 / 辅助文字在 `--color-surface` / `--color-surface-subtle` / `--color-surface-hover` / `--color-accent-soft` 上 ≥ 4.5:1；`--color-border-strong` 与 `--color-focus` 在 `--color-surface` 上 ≥ 3:1；`--button-primary-text` 在 `--color-accent` 上 ≥ 4.5:1；语义按钮文字在 `--color-success` / `--color-warning` / `--color-danger` 上 ≥ 4.5:1。**半透明表面必须先合成到画布底色再计算**，不能把 `rgba()` 前三个通道当不透明色。
- **严禁**：背景漂浮发光渐变球、厚重毛玻璃、霓虹投影、满屏彩色 Emoji、花哨彩色药丸标签。全站 `backdrop-filter` 必须为 0（实测 0 处）；浮层一律不透明纸面。
- **35mm 胶片颗粒层**：`body::after`，`position: fixed; inset: 0; pointer-events: none; z-index: 2147483000; opacity: .03`（要求区间 0.025~0.035），背景是 SVG `feTurbulence` 噪点（240px 平铺，浅色主题用暗颗粒、`darkroom` 用亮颗粒）。颗粒层是纯静态合成层，不参与动效。
- **自托管衬线字体**：`web/public/fonts/newsreader`（拉丁 400/500/600，3 个 woff2）+ `web/public/fonts/noto-serif-sc`（400/600，202 个 unicode-range 分片，9 MB）。`web/src/fonts.css` 由 `.tmp/gen-fonts.mjs` 从 `@fontsource` 生成，**只保留 woff2 且必须带 `unicode-range`**，否则浏览器会一次拉全部 202 个文件。重跑生成器需先 `npm install --no-save @fontsource/newsreader @fontsource/noto-serif-sc`。
- **弹簧曲线**：`--ease-spring: cubic-bezier(.34, 1.56, .64, 1)` 与 `--motion-spring: 420ms` 定义在 `motion/tokens.css`，全站共用。
- **`prefers-reduced-motion` 的已知副作用**：`workspace-theme.css` 对 `*` 强制 `transition-duration: .01ms !important`，这让**任何元素**对所有属性起 0.01ms 过渡。写自动化断言时若在改完样式后同步读 `getComputedStyle`，会读到过渡起始值——探针元素必须显式 `transition: none`。
- **唯一入口不复制**：日常执行流程见 [AGENTS.md](AGENTS.md)，核对项见 [设计评审清单](docs/DESIGN_REVIEW_CHECKLIST.md)，命令见 [本地开发说明](docs/LOCAL_DEV_NOTES.md)。

| 范围 | 复用入口 | 局部修改边界 |
| --- | --- | --- |
| 主题色值与颗粒层 | `web/src/theme.css` | 只在这里加/改色值；不回改 `workspace-theme.css` / `glass-system.css` 写死颜色 |
| 主题轴与持久化 | `web/src/theme.ts`、`web/index.html` 内联启动脚本 | 两处主题 id / 画布色 / 明暗模式必须一致 |
| 共享别名、间距、圆角与 Element Plus 映射 | `web/src/workspace-theme.css`、`web/src/glass-system.css` | 不为修一页改根级变量或全局 `.el-*`，先检查共享别名与 cascade |
| 动效 token | `web/src/motion/tokens.css` | 弹簧曲线与时长只在这里定义 |
| 字体 | `web/src/fonts.css` + `web/public/fonts/**` | 只保留 woff2；必须带 `unicode-range` |
| 页面结构 | `AppShell`、`PageShell`、`PageHeader`、`SectionHeader` | 先用既有 props / slots；不另建框架或为局部样式改全站壳 |

## 1. 产品与视觉原则

LifeOS / LearnOS 是每天使用的个人长期学习与生活管理工作台。整体定调为**森系胶片 · 实体手账风**：

- **层级靠明度差、留白与字阶**，不靠描边、分割线与静态阴影。画布与卡片只差几个明度级；**表面只有两级**：静态纸面（无框无阴影）与浮层（弹窗/抽屉/浮层/输入条）。**阴影与 `-2px` 位移只作为交互（hover）与浮层的语言**，静态内容一律不抬升。
- **实体胶片质感**：全局一层极弱颗粒，让纯色表面有纸感。
- **杂志排版**：大标题用衬线（Newsreader + Noto Serif SC），正文用无衬线；日期、序号、金额、统计数字用等宽 + `tabular-nums`。
- **物理感交互**：统一弹簧曲线，按钮按压回弹、导航滑块、勾选、拖拽落位、弹窗展开共用。

## 2. 全站导航与页面框架

- 所有已登录页面使用同一条顶部导航（`.home-topbar`），桌面高 `64px`，移动端（`≤ 700px`）高 `60px`；`--sidebar-width: 0px`，**无侧边栏**。
- 顶栏底色 `--home-bar`（画布 90% 不透明）、`--home-bar-filter: none`（**无毛玻璃**）。
- 导航选中态统一走 `--home-nav-active` / `--home-nav-active-text` / `--home-nav-active-shadow`，不再写死纸面胶囊或 `rgba(255,255,255,.09)`。
- 各功能页面沿用最适合自身密度的结构（看板列、时间线、列表、双栏阅读、表格、知识路径图），共享统一的表面、圆角、阴影与按钮语法。

- **阶段二（布局与导航）已落地**：移除卡片描边 / 顶栏横线 / 主要列表分割线，内容区统一收敛到 `max-width: 1120px`，吸顶导航采用弹簧滑动指示块（`components/nav/NavSlider.vue`），顶栏右上角与移动端抽屉提供 5 色主题圆点（`components/nav/ThemeDots.vue`）。

## 3. 主题 token 阶

### 3.1 核心色彩（5 套）

| 角色 / Token | botanical | terracotta | nordic | plum | darkroom |
| --- | --- | --- | --- | --- | --- |
| 画布 `--color-canvas` | `#F4F1EA` | `#F5EFE8` | `#EEF2F5` | `#F3EFF2` | `#141513` |
| 卡片 `--color-surface` | `#FAF8F4` | `#FCF9F5` | `#F8FAFC` | `#FAF8FA` | `#1D1F1C` |
| 凹槽 `--color-surface-subtle` | `#f7f4ef` | `#f8f4ee` | `#f3f6f8` | `#f6f3f6` | `#181a17` |
| 悬停 `--color-surface-hover` | `#f5f2ec` | `#f6f1ea` | `#f0f3f6` | `#f4f0f3` | `#151714` |
| 浮层 `--color-surface-elevated` | `#ffffff` | `#ffffff` | `#ffffff` | `#ffffff` | `#252722` |
| 强调 `--color-accent` | `#2E4A3B` | `#A84A32` | `#3B5B76` | `#6B435B` | `#C89B6E` |
| 强调悬停 `--color-accent-hover` | `#253B2F` | `#863B28` | `#2F495E` | `#563649` | `#E0AE7B` |
| 强调淡底 `--color-accent-soft` | `#e2e3de` | `#f2e4de` | `#e1e7ec` | `#e9e2e7` | `#322e26` |
| 辅助点缀 `--color-accent-2` | `#B85D43` | `#2E4A3B` | `#B85D43` | `#B85D43` | `#7FA08A` |
| 正文 `--color-text` | `#222723` | `#2B221E` | `#1E2933` | `#2A2128` | `#E8E4DC` |
| 次级 `--color-text-secondary` | `#545753` | `#5b534e` | `#505962` | `#5a5258` | `#b5b2ac` |
| 辅助 `--color-text-muted` | `#61645f` | `#6c645f` | `#5c656d` | `#6a6369` | `#979590` |
| 描边 `--color-border-strong` | `rgba(34,39,35,.5)` | `rgba(43,34,30,.5)` | `rgba(30,41,51,.5)` | `rgba(42,33,40,.5)` | `rgba(232,228,220,.42)` |
| 主按钮文字 `--button-primary-text` | `#ffffff` | `#ffffff` | `#ffffff` | `#ffffff` | `#141513` |
| 语义色 success / warning / danger | `#1f6b4b` / `#8a5612` / `#a82e24` | 同左 | 同左 | 同左 | `#79c99e` / `#e9c174` / `#f2a298` |

### 3.2 派生规则（不要手写派生值）

- `--color-border` = `color-mix(in srgb, var(--color-text) 9%, transparent)`（暗房 10%）
- `--control-border` = `color-mix(in srgb, var(--color-text) 16%, transparent)`
- `--control-border-hover` = `color-mix(in srgb, var(--color-accent) 46%, transparent)`（暗房 50%）
- 阴影用 `--shadow-tint`（正文色 RGB，暗房为 `0 0 0`）拼 `rgb(var(--shadow-tint) / α)`：**`--studio-card-shadow` 恒为 `none`（静态表面不抬升）**；hover 用 `--studio-card-shadow-hover`（`0 2px 6px / .06` + `0 22px 48px -22px / .22`）；浮层与弹窗用 `--shadow-popover` / `--shadow-modal`，并保留一层极淡描边环。
- 别名、材质角色、首页 token、`--el-*` 映射全部在共享 `:root` 块里用 `var()` 引用上表，**不在主题块里重复**。
- `--color-accent-2`（辅助点缀）目前只作装饰色，**不要当文字色用**：botanical / nordic / plum 的 `#B85D43` 在卡片上只有约 4.2:1，低于 4.5:1 文字红线。

### 3.3 对比度实测（真实浏览器，2026-12-07）

5 套主题 × 1440 / 390，18 项检查全部通过（0 失败）：

| 主题 | 最低文字对比度 | `borderStrong/surface` |
| --- | --- | --- |
| botanical | 4.66（`muted/accentSoft`） | 3.05 |
| terracotta | 4.59（`accent/accentSoft`） | 3.10 |
| nordic | 4.76（`muted/accentSoft`） | 3.03 |
| plum | 4.58（`muted/accentSoft`） | 3.10 |
| darkroom | 4.51（`muted/accentSoft`） | 3.43 |

### 3.4 表面与浮层分级

| 表面角色 | 实现要求 |
| --- | --- |
| 卡片（`.el-card`, `.current-focus`, `.domain-tile`, `.project-list-card`, `.life-*`, `.library-*`, `.media-*`, `.task-card`, `.finance-totals > button`） | `--color-surface` + `--studio-card-shadow`，**无 `backdrop-filter`**；阶段二移除 `1px` 描边 |
| 阅读与工作区（`.inbox-list`, `.finance-content`, `.library-reader`, `.life-note-editor`） | `--material-reading-fill`（= `--color-surface`）+ `--studio-card-shadow` |
| 轻量清单/流区（`.today-section`, `.projects-section`, `.recent-section`） | 透明无框直接落在画布上 |
| 浮层（`.learning-composer`, `.el-dialog`, `.el-drawer`, `.el-popper`, `.el-message-box`） | 不透明 `--color-surface` + `--shadow-popover` / `--shadow-modal` |

- **看板任务卡例外（2026-12-10）**：`KanbanBoard.vue` 的 `.kanban-scroll .kanban-column__cards .task-card` 静态用 `color-mix(in srgb, var(--color-surface) 25%, transparent)` + `--radius-field`，列内间距 `--space-3`；hover 才浮成实心 `--color-surface`（选中 / 拖拽仍用 `--color-accent-soft`）+ hover 阴影 + `-2px`。项目上下文条 `.projects-context` 同样用 25% 半透。原因：近白卡片压在画布上会在纸面上切出一排白色大圆角块（实测与画布亮度差 9–10），降到 25% 后静态色差约 0–2，底纹能连续穿过卡片。**未覆盖**：项目列表视图的 `.project-list-card` 仍是实心 `--color-surface`。

> **约束**：`backdrop-filter` 会为 `position: fixed` 后代创建包含块。凡是可能包裹 `el-dialog` / `el-drawer` / `el-popper` 的容器都**不能**加滤镜，否则浮层会被关进容器而不是视口。本轮已全站移除滤镜，这条约束继续保留。

### 3.5 按钮、表单与外观定制

- **主次配对**：主行动使用实心 `--color-accent` 配 `--button-primary-text`；默认次级操作使用 `--color-surface` 配 `1px solid var(--control-border)`；弱操作用文字/幽灵样式。
- **表单控件**：`--material-control-fill` 配合 `1px` 全周内描边 `--control-border`，聚焦显示 `--color-primary` 边框配 `--focus-ring`。
- **外观设置**：提供 5 套胶片色系切换（外观面板 + 系统设置页），以及保留的界面色系预设与自定义颜色。
- **自定义强调色的已知风险**：`home-appearance` 写入 `:root[data-home-accent='custom']`，`theme.css` 用 `(0,3,0)` 把行动色交还给用户预设。用户自选色**不受对比度红线约束**，可能让主按钮文字或链接低于 4.5:1——这是保留既有功能的取舍，不是缺陷。

### 3.6 全站铺底图

- **所有已登录路由共用**：`AppShell.vue` 的 `.app-shell .app-content::before`，`position: fixed; inset: 0; z-index: -1; pointer-events: none`。`app-content` 已 `isolation: isolate`，所以它落在画布底色之上、内容之下，不需要额外 DOM。登录页不经过 `AppShell`，不铺。
- **token**：每套主题在 `theme.css` 给 `--home-backdrop-image`（`/backgrounds/learnos-bg-<theme>.jpg`）与 `--home-backdrop-opacity`（全部 `.1`，2026-12-09 从 `.5` 降下来）。**不要调回 `.5`**：`.5` 下暗房主题的亮斑会让正文色文字也跌破 4.5:1（实测最低 1.78:1），换任何文字色都救不回来，只能靠降低不透明度。
- **全屏铺底，不加遮罩**：每套主题各用各的主体，全部极低对比、没有物体和文字，主体不进入阅读区。botanical 是棉纸上的无色压花叶脉浮雕，terracotta 是石灰灰泥墙加一道柔和弧形光，plum 是淡紫灰亚麻织物的柔软褶皱，nordic / darkroom 是纸面加虚化的窗影枝影。
- **出图提示词**：只用图像模型出图，提示词写英文、不写否定式约束，并且避开「笔记本 / 纸本 / workspace / cards」这类词——模型会据此画出带假文字的 UI 卡片。开头用 `Plain background texture: an empty, uninterrupted …` 描述整幅底面，并写明画面中央几乎均匀。
- **落在画布上的文字以实测为准**：铺底纹理会吃掉次要色 / 弱化色 / 强调色的余量——`.5` 透明度下逐路由实测有 169 处跌破 4.5:1（最低 1.15:1），降到 `.1` 后 7 个业务页 272 处测量 0 失败。`styles.css` 末尾仍保留一层全局规则，把页头描述、`eyebrow`、面包屑、页头操作区链接与文字按钮、收集箱页签与计数、看板的添加 / 更多按钮、项目工具栏统计、课程结构页签、学习页面包屑与 `muted-text`、媒体页的筛选下拉 / 视图切换 / 复选框标签、空态文案统一设为 `--color-text`；首页另有 `WorkspaceHomeView.vue` 末尾的 `--home-ink` 规则。**新增直接落在画布上的文字时，必须按下面「验证口径」重测，不达标就改成正文色。**
- **加载遮罩不铺底色**：`.el-loading-mask` 背景为 `transparent`，只留 spinner 并延迟 180ms 显影。画布色遮罩会在纹理上显出一块平板，加载时看起来像「白色闪一下」。
- **资源**：Web 版 2560×1440 JPEG 在 `web/public/backgrounds/`（botanical 879 KB、terracotta 399 KB、nordic 590 KB、plum 997 KB、darkroom 703 KB；织物纹理密度高，plum 用质量 70、其余用 82 压缩），4K 原图与历史版本在未跟踪的 `backgrounds/`。
- **验证口径**：对比度按「真实笔画像素」量（同一区域截两次图，一次正常、一次隐藏文字，差分出笔画位置），不用文字包围盒的最差像素——后者会把没有笔画的深色像素也算进去。逐路由脚本是未提交的临时文件 `.tmp/backdrop-routes-audit.mjs`（`AUDIT_BASE` / `AUDIT_ROUTES` / `AUDIT_THEMES` 可配），报告写 `.tmp/backdrop-routes/routes-audit.json`。
- **实测余量**：2026-12-09 在 `.1` 透明度下重测 7 个业务页（工作台 / 项目 / 生活 / 财务 / 收集箱 / 资料库 / 单课学习页）× botanical / darkroom × 1440，共 272 处画布文字 **0 失败**；390 只做了结构与溢出检查，没有逐字量对比度。**未覆盖**：terracotta / nordic / plum 在 `.1` 下没有重测；`/settings` 与媒体中心等页未纳入本轮；数据来自 fixture（当前账号没有课程，单课页用 mock 渲染）。再调高不透明度前必须重测。

## 4. 排版、比例与响应式布局

- **字体角色**：`--font-serif`（Newsreader + Noto Serif SC + Georgia）用于 `h1` / `h2` 与 `--font-display` / `--font-editorial`；`--font-sans` 用于正文与 `--font-ui`；`--font-mono` / `--font-numeric` 用于数字。
- **数字排版**：`body` 全局 `font-variant-numeric: tabular-nums`；等宽字体已应用到 `time`、`.num`、`.tabular` 与一批已核实的纯数字类名（`.life-event-date`、`.kanban-column__count`、`.project-row__counts`、`.coverage-summary strong`、`.graph-stats strong` 等）。**其余数字位点在阶段二/三逐组件补齐**，不要用 `[class*='__meta']` 这类宽泛选择器硬套——`__meta` 里混有正文散文。
- **业务页宽度**：`PageShell` 标准/宽页上限 `1360px`，项目看板 `1248px`，阅读栏 `760px`；4K 屏幕保留 `2200px+` / `3200px+` 渐进拓宽。**阶段二收敛到内容区 `max-width: 1120px`**（token `--content-max-width` 已在 `theme.css` 备好）。
- **圆角阶**：`--radius-surface: 20px`（容器）、`--radius-field: 14px`（输入）、`--radius-pill: 999px`（控件与药丸）。页面里不要再出现 5 / 8 / 9 / 10 / 12 / 16 / 18px 这类零散圆角；行 hover 的底色块统一用 `--radius-field`（14px）。
- **字号只有 5 档**：`--font-page-title: 34px`（页面标题，衬线）/ `--font-section-title: 20px`（区块标题，衬线）/ `--font-card-title` 与 `--font-body`: 16px / `--font-meta: 13px` / `--font-caption: 12px`。**禁止 11.5 / 12.5 / 13.5 / 14.5px 半档**；同语义必须同规格（例如任务标题在看板与今日视图一致）。
- **Element Plus 也要落在这 5 档里**：`workspace-theme.css` 把 `--el-font-size-base / medium` 映射到 16px、`small / extra-small` 到 12px、`large / extra-large` 到 20px；按钮 13px、标签 12px、下拉与输入 16px、复选框与单选 13px（Element 把这些写死成 14px，必须显式覆盖）。顶栏品牌字 19px / 11px 是外壳既有规格，与 demo 一致，不受页面 5 档约束。
- **间距只用 `--space-*`**（4/8/12/16/20/24/28/32/40/48）；卡片内边距统一 `--card-padding: 24px`，页头与内容间距 `--page-header-gap: 32px`。
- **药丸只表示状态**（今天、逾期、里程碑、筛选条件）；计数、时长、金额、占比一律等宽数字（`--font-numeric` + `tabular-nums`）裸排。
- **动效**：时长与曲线只来自 `web/src/motion/tokens.css`；卡片 hover = 底色 + `translateY(-2px)` + hover 阴影（`--motion-spring` / `--ease-spring`），列表行 hover 只变底色不位移。禁止写死 140/150/160/180ms。

## 5. 动效与交互

- **统一弹簧曲线** `--ease-spring: cubic-bezier(.34, 1.56, .64, 1)`：已全量落地到按钮按压（`:active` → `scale(.96)`）、顶栏导航滑块（`NavSlider`）、待办勾选（`PlanningTaskRow`）、复选框勾选、看板拖拽落位（`KanbanBoard`）、弹窗/抽屉展开（`theme.css`）、全局命令面板（`CommandPalette`）与打卡热力图格子点击（`CheckinHeatmap`）。
- **3D 倾斜 + 典藏全息扫光**（阶段三已落地并微调）：已封装为共享样式 `web/src/styles/tilt-holo.css`、全局指令 `web/src/directives/tiltHolo.ts`（`v-tilt-holo`）和复用组件 `web/src/components/fx/TiltCard.vue`，具备外层 `perspective: 1000px`、卡片 `preserve-3d` + `will-change: transform`、`±8deg` 默认温润倾角（可配）、反向动态 `box-shadow`、前景 `.tilt-holo__depth`（`translateZ(22px)`）、全息箔片层（斜向扫光光束 + 径向高光 + 珍珠彩虹流光、`--mx`/`--my`、`pointer-events: none`）与 `560ms` 弹簧回弹，已接入媒体中心入口、书架/影视画廊、Steam 游戏库与学习学科卡。
- **全局命令面板与热力图**（阶段四已落地）：`components/nav/CommandPalette.vue` 支持 `Ctrl / Cmd + K` 全局唤起、零摩擦快速录入收集箱、全站跳转与 5 主题切换；`components/workspace/CheckinHeatmap.vue` 落地工作台近 16 周手账打卡热力图，`--heat-0`~`--heat-4` 全部由 `--color-accent` 动态派生，随 5 套胶片色系同步变色。

## 6. 本轮范围、验证与后续阶段

### 6.1 阶段一（主题层）已完成

- 新增 `web/src/fonts.css`、`web/src/theme.css`；重写 `web/src/theme.ts`、`web/index.html`、`web/src/main.ts`、`web/src/App.vue`、`web/src/motion/tokens.css`、`web/src/workspace-theme.css`、`web/src/glass-system.css`、`web/src/components/HomeAppearanceDialog.vue`；适配 `AppShell.vue`、`LoginView.vue`、`SettingsView.vue`、`ProjectsView.vue`、`LearningView.vue`、`styles.css`。
- 删除 `web/src/skin-theme.css`、`web/src/components/ambient/SkinBackdrop.vue`、`web/src/components/ambient/HomeAmbient.vue`、`web/src/components/HomeLightField.vue`。
- 字体落到 `web/public/fonts/**`（205 个 woff2）。

### 6.2 验证结果（2026-12-07）

- `npm run typecheck` 通过；`npm run test` 22 文件 / 75 用例通过；`npm run build:check` 通过（隔离输出 `.tmp/dist-check`，未覆盖 `internal/webassets/dist`）。
- 本机部署（pid 见 `.tmp/run-local.pid`）：`/health` 200，首页资源 `assets/index-B2rqEiB1.js`。
- 真实浏览器（Chrome，sRGB）5 主题 × 1440 / 390 截图 + 审计，脚本 `.tmp/theme-capture.mjs`，产物 `.tmp/theme-shots/`：**对比度 0 失败**、颗粒层 `opacity .03` / `pointer-events: none` / 含 `feTurbulence`、`h1` 实际渲染 `Newsreader`、`.bgfx` 不存在、`backdrop-filter` 0 处、`--skin-*` 残留 0 处、衬线 @font-face 205 条。
- **截图范围说明**：本轮只截了登录页（无需鉴权）。工作台与各业务页的截图留到阶段二（布局与导航改动）一起做，避免为截图捏造业务数据。

### 6.3 已知未完成 / 风险

- **E2E 仍是皮肤轴**：10 个 spec 共约 137 处断言还在断言 `learnos-skin` / `data-skin` / 玻璃材质 / 旧描边对比度，**当前必然失败**，按计划在阶段四统一重写。重写前不要用「降低断言」的方式凑绿。
- 阶段二/三/四未开始（见 §2、§4、§5 的待办）。
- 用户自定义强调色不受对比度红线约束（见 §3.5）。
- 前端包体：衬线字体约 9 MB 进入 `internal/webassets/dist`，Go 二进制体积相应增大（自托管场景可接受）。

## 7. 实现入口与验收标准

- 核心样式入口：`web/src/theme.css`（主题层）、`web/src/workspace-theme.css`、`web/src/glass-system.css`、`web/src/styles.css`、`web/src/library.css`、`web/src/fonts.css`。
- 主题轴：`web/src/theme.ts` + `web/index.html` 内联启动脚本（两处必须一致）。
- 修改后需通过 `npm --prefix web run typecheck`、`npm --prefix web run test`、`npm --prefix web run build:check`，并用真实浏览器检查 **5 套主题** × 桌面 / 移动端截图：零水平溢出、零控制台错误、对比度按「表面合成到画布」满足 WCAG ≥ 4.5:1、`backdrop-filter` 0 处、无 `.bgfx`。
- E2E 重写完成前，`npm run test:ui` 与各页面 E2E **不作为本轮验收依据**（见 §6.3）。
