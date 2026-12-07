# LifeOS / LearnOS 当前设计规范

更新：2026-12-04。状态：全站采用**三套可切换皮肤**（全息 HUD / 霓虹电路 / 流体玻璃），每套锁定自己的明暗模式。适用：全站桌面与移动端。

本文是当前视觉与导航的统一规范。Modern Studio Warm-Paper（暖白纸面）、Wope、冷调玻璃拟态与早期衬线试验只作历史过程，不覆盖本文；后续改动应同步更新本文。

## 0. 稳定约束与规则作用域

### 0.1 皮肤体系

- **皮肤轴取代明暗轴**：全站只有 `data-skin`（`holo` / `neon` / `aurora`）一个外观轴，不再有独立的浅色 / 深色 / 跟随系统偏好。每套皮肤锁定自己的 `data-theme`（`holo` / `neon` 为 `dark`，`aurora` 为 `light`）；`data-theme` 仍然写入，因为 Element Plus 派生与既有规则依赖它。
- **三套不是同一设计语言的深浅两版**：它们在画布构成、表面材质、描边语言、行动色与背景层上各不相同，切换皮肤会改变整体气质而不只是配色。
- **默认皮肤**：`holo`（全息 HUD）。首帧之前由 `web/index.html` 内联脚本落到 `<html>`，避免背景层与 token 闪烁。
- **迁移**：没有 `learnos-skin` 时读旧键 `learnos-theme`，`light` → `aurora`、`dark` → `holo`、`system` → 按 `prefers-color-scheme` 落 `holo` 或 `aurora`。旧键不删除；用户显式选过皮肤后新键优先。
- **Token 加载顺序**：`styles.css` → `workspace-theme.css` → `glass-system.css` → `motion/tokens.css` → `App.vue`（含各 SFC scoped 样式）→ **`skin-theme.css`**，见 `web/src/main.ts`。皮肤层必须最后引入：SFC scoped 样式按模块求值顺序注入，只有放在组件之后才能覆盖 `AppShell` / `LoginView` 的作用域样式。

### 0.2 皮肤层特异性约定

| 选择器形态 | 特异性 | 用途 |
| --- | --- | --- |
| `:root[data-skin='x']` | (0,2,0) | 压 `workspace-theme.css` / `glass-system.css` 的 `:root[data-theme]`，靠后位置胜出 |
| `:root[data-skin='x'] .app-shell--home` | (0,3,0) | 压首页材质块（同级，靠后胜出） |
| `:root[data-skin] .app-shell .home-topnav > a[aria-current='page']` | (0,5,1) | 压导航选中态（`workspace-theme.css` 与 `AppShell` 曾在 (0,5,1) / (0,4,1) 写死纸面胶囊） |
| `:root[data-skin]:root[data-home-accent='custom']` | (0,3,0) | 让用户色系叠在皮肤之上 |

### 0.3 通用稳定约束

- **画布在 `<html>` 上**：皮肤下 `--color-canvas` / `--home-canvas` / `--home-environment` 一律 `transparent`，底色由 `html[data-skin]` 绘制，`body` / `.app-shell` / `.app-content` / `.login-page` 全部透明，背景层 `.bgfx`（`position: fixed; z-index: 0`）才能透出来；`.app-shell` 用 `position: relative; z-index: 1` 压在背景层之上。
- **旧纸面环境光场已下线**：`HomeAmbient` / `HomeLightField` 宿主（`.home-ambient` / `.login-ambient`）在皮肤下 `display: none`，由 `.bgfx` 接管。
- **浮层必须近实色**：半透明弹层叠在动态背景上会掉对比度。`.el-popper` / `.el-message-box` / `.el-dialog` / `.el-drawer` 一律用 `--skin-float`（霓虹 `rgba(13,16,22,.96)`、HUD `#08100e`、玻璃 `rgba(255,255,255,.86)`）。
- **高对比安全红线**：正文 / 次级 / 辅助文字在 `--color-surface` / `--color-surface-subtle` / `--color-surface-hover` / `--color-accent-soft` 上必须达到 WCAG ≥ 4.5:1；`--color-border-strong` 与 `--color-focus` 在 `--color-surface` 上 ≥ 3:1；`--button-primary-text` 在 `--color-accent` 上 ≥ 4.5:1。**皮肤表面是半透明的，对比度必须把表面合成到画布底色上再计算**，不能把 `rgba()` 的前三个通道当不透明色。
- **背景层是常驻合成层**：`prefers-reduced-motion: reduce` 时 `.bgfx__live` / `.bgfx__scan` / `.bgfx__blob` 全部静态化。
- **唯一入口不复制**：日常执行流程见 [AGENTS.md](AGENTS.md)，核对项见 [设计评审清单](docs/DESIGN_REVIEW_CHECKLIST.md)，命令见 [本地开发说明](docs/LOCAL_DEV_NOTES.md)。

| 范围 | 复用入口 | 局部修改边界 |
| --- | --- | --- |
| 皮肤 token 与背景层 | `web/src/skin-theme.css`、`web/src/components/ambient/SkinBackdrop.vue` | 只在皮肤层加 token，不回改 `workspace-theme.css` / `glass-system.css` 的纸面值 |
| 皮肤轴与迁移 | `web/src/theme.ts`、`web/index.html` 内联启动脚本 | 两处 `SKIN_MAP` / `MODES` 必须保持一致 |
| 共享语义、阴影与 Element Plus 映射 | `web/src/workspace-theme.css`、`web/src/glass-system.css` | 不为修一页改根级变量或全局 `.el-*`，先检查共享别名与 cascade |
| 页面结构 | `AppShell`、`PageShell`、`PageHeader`、`SectionHeader` | 先用既有 props / slots；不另建框架或为局部样式改全站壳 |

## 1. 产品与视觉原则

LifeOS / LearnOS 是每天使用的个人长期学习与生活管理工作台。三套皮肤共用同一套信息架构、导航模型与组件语法，差异只在颜色、材质与背景层：

- **全息 HUD（深）**：发丝线框、顶边受光、准星弧与扫描带。绿色是唯一行动色，琥珀是状态色。
- **霓虹电路（深）**：青色走线与焊盘点阵，品红是状态色。卡片是极薄白叠层，靠描边与辉光分层而非投影。
- **流体玻璃（浅）**：半透明玻璃叠在漂移色场上，每个区块有自己的色相。

## 2. 全站导航与页面框架

- 所有已登录页面使用同一条顶部导航（`.home-topbar`），桌面高 `64px`，移动端（`≤ 700px`）高 `60px`。
- 顶栏底色与磨砂强度跟随皮肤：`--home-bar` + `--home-bar-filter`（HUD 不透明无模糊 / 霓虹 `blur(16px) saturate(150%)` / 玻璃 `blur(28px) saturate(190%)`）。
- 导航选中态统一走 `--home-nav-active` / `--home-nav-active-text` / `--home-nav-active-shadow`，不再写死纸面胶囊或 `rgba(255,255,255,.09)`。
- 各功能页面沿用最适合自身密度的结构（看板列、时间线、列表、双栏阅读、表格、知识路径图），共享统一的表面、圆角、边框、阴影与按钮语法。

## 3. 皮肤 token 阶

### 3.1 核心色彩

| 角色 / Token | holo（深） | neon（深） | aurora（浅） |
| --- | --- | --- | --- |
| 画布底色 `--skin-canvas` | `#05070a` | `#06070b` | `#f1f3fc` |
| 抬升主卡面 `--color-surface` | `rgba(57,255,180,.03)` | `rgba(255,255,255,.04)` | `rgba(255,255,255,.44)` |
| 凹槽/分段底 `--color-surface-subtle` | `rgba(57,255,180,.05)` | `rgba(255,255,255,.07)` | `rgba(255,255,255,.64)` |
| 悬停表面 `--color-surface-hover` | `rgba(57,255,180,.09)` | `rgba(255,255,255,.11)` | `rgba(255,255,255,.78)` |
| 浮层 `--skin-float` | `#08100e` | `rgba(13,16,22,.96)` | `rgba(255,255,255,.86)` |
| 行动色 `--color-accent` | `#39ffb4` | `#3ef0e0` | `#1a5fd0` |
| 状态色 `--color-exploration` | `#ffb454` | `#ff3d81` | `#8b5cf6` |
| 正文 `--color-text` | `#dff7ee` | `#e9ecf1` | `#171a30` |
| 次级 `--color-text-secondary` | `#7fae9c` | `#8f96a3` | `#4d546f` |
| 辅助 `--color-text-muted` | `#64907e` | `#858d9c` | `#5a6079` |
| 细边 `--color-border` | `rgba(57,255,180,.22)` | `rgba(255,255,255,.09)` | `rgba(24,28,66,.085)` |
| 描边 `--color-border-strong` | `rgba(57,255,180,.4)` | `rgba(255,255,255,.38)` | `rgba(24,28,66,.5)` |
| 玻璃材质 `--skin-glass` | `none` | `blur(16px) saturate(150%)` | `blur(28px) saturate(190%)` |

### 3.2 与参考页的偏离（对比度修正）

参考页 `design-lab/index.html` 的三套 token 是纯视觉样板，落地时为满足 AA 做了四处调整，**不要回退**：

| Token | 参考页 | 落地值 | 原因 |
| --- | --- | --- | --- |
| holo `--color-text-muted` | `#4d6f62` | `#64907e` | 原值在 `--color-surface-hover` 上仅 3.6:1 |
| neon `--color-text-muted` | `#5b6270` | `#858d9c` | 原值在 `--color-accent-soft` 上仅 3.3:1 |
| aurora `--color-text-muted` | `#676d8a` | `#5a6079` | 原值在 `--color-accent-soft` 上仅 4.38:1 |
| aurora `--color-accent` | `#2f7df6` | `#1a5fd0` | 白字按钮与 soft 底标签都需 ≥ 4.5:1；装饰亮蓝保留在 `--skin-accent` |

### 3.2.1 首版落地值的对比度修正（E2E 复查后追加）

`ui-foundation.spec.ts` 的 `semantic contrast and native control focus` 会把半透明表面先合成到 `--skin-canvas`、描边再合成到表面上，再按 WCAG 相对亮度比判定。首版落地值按这个口径有 6 处不达标，已修正，**同样不要回退**：

| Token | 首版落地值 | 修正值 | 原因 |
| --- | --- | --- | --- |
| aurora `--color-accent-soft` | `rgba(26,95,208,.12)` | `rgba(26,95,208,.1)` | plain 主按钮是「行动色字 + soft 底」，`.12` 时只有 4.46:1 |
| aurora `--color-success` | `#0d9a78` | `#096f56` | 实心白字 3.55:1、plain 2.78:1，两种形态都需 ≥ 4.5:1 |
| aurora `--color-warning` | `#b9770f` | `#88580b` | 实心白字 3.68:1、plain 2.89:1 |
| aurora `--color-danger` | `#dd3f62` | `#b92142` | 实心白字 4.23:1、plain 3.23:1 |
| neon `--color-border-strong` | `rgba(255,255,255,.2)` | `rgba(255,255,255,.38)` | 描边叠在表面后仅 1.84:1；它同时喂 `--el-border-color`、卡片 focus-within 边框与标签边框，需 ≥ 3:1 |
| aurora `--color-border-strong` | `rgba(24,28,66,.17)` | `rgba(24,28,66,.5)` | 同上，原值仅 1.41:1 |

对应的 `-soft` 底色同步换成修正后的 RGB（`rgba(9,111,86,.13)` / `rgba(136,88,11,.13)` / `rgba(185,33,66,.13)`），保持「语义色字 + 同色淡底」的配对关系。

### 3.3 表面与浮层分级

| 表面角色 | 实现要求 |
| --- | --- |
| 卡片（`.el-card`, `.current-focus`, `.domain-tile`, `.project-list-card`, `.life-*`, `.library-*`, `.media-*`, `.task-card`, `.finance-totals > button`） | `--color-surface` + `1px solid var(--color-border)` + `--studio-card-shadow` + `backdrop-filter: var(--skin-glass)` |
| 阅读与工作区（`.inbox-list`, `.finance-content`, `.library-reader`, `.life-note-editor`） | `--material-reading-fill`（近实色）+ `1px` 细边，**不加 `backdrop-filter`** |
| 轻量清单/流区（`.today-section`, `.projects-section`, `.recent-section`） | 透明无框直接落在画布上 |
| 浮层（`.learning-composer`, `.el-dialog`, `.el-drawer`, `.el-popper`, `.el-message-box`） | `--skin-float` + `1px` 细边 + `--shadow-popover` / `--shadow-modal` |

> **约束**：`backdrop-filter` 会为 `position: fixed` 后代创建包含块。凡是可能包裹 `el-dialog` / `el-drawer` / `el-popper` 的容器都**不能**加滤镜，否则浮层会被关进容器而不是视口——实测 `.el-overlay` 高度从 950px 掉到 802px，对话框底边落到 1005px。玻璃滤镜只加在叶子卡片、顶栏、首页控件与浮层自身上。

### 3.4 按钮、表单与外观定制

- **主次胶囊配对**：主行动使用实心 `--color-accent` 配 `--button-primary-text`；默认次级操作使用 `--color-surface` 配 `1px solid var(--control-border)`；弱操作用文字/幽灵样式。
- **表单控件**：`--material-control-fill` 配合 `1px` 全周内描边 `--control-border`，聚焦显示 `--color-primary` 边框配 `--focus-ring`。
- **外观设置**：提供三套皮肤切换（全息 HUD / 霓虹电路 / 流体玻璃），以及界面色系预设（默认、赭棕、墨松、深蓝、梅紫）与自定义颜色。色系只覆盖行动色（`--color-accent` / `--color-link` / `--home-primary` / 导航选中态 / 控件悬停描边），不改变画布、表面与背景层。
- **色系叠在皮肤之上**：`home-appearance` 写的是 `:root[data-home-accent='custom']`（0,2,0），会被 `:root[data-skin]` 同特异性压掉；皮肤层用 `:root[data-skin]:root[data-home-accent='custom']`（0,3,0）把行动色交还给用户预设。

## 4. 排版、比例与响应式布局

- **工作台首页布局**：容器 `max-width: 1120px` 居中，日期眉标置于 `clamp(28px, 3vw, 36px)` 主问候之上；桌面及宽平板（`> 960px`）采用 `1.58fr : 0.92fr` 非对称双栏。
- **移动端（`≤ 960px`）**：收敛为单栏，顺序为今日计划 → 快速记录 → 正在推进 → 继续学习 → 近期日历提醒 → 最近留下。
- **业务页宽度**：`PageShell` 标准/宽页上限 `1360px`，项目看板 `1248px`，阅读栏 `760px`；4K 屏幕保留 `2200px+` / `3200px+` 渐进拓宽。
- **圆角阶（当前不随皮肤变化）**：`--radius-surface: 20px`、`--radius-field: 14px`、`--radius-pill: 999px`。

## 5. 本轮范围与后续阶段

**本轮（颜色层）已完成**：皮肤轴与迁移、三套颜色 / 材质 token、背景层 `.bgfx`、外观设置皮肤选择器、色系叠加、导航选中态与顶栏材质 token 化。

**后续阶段（未做，不要在皮肤层里提前实现）**：

1. **形状语言**：圆角阶 token 化（当前只有 3 个 radius token，全站约 150 处字面量）、霓虹倒角（`clip-path` 会切掉 `border` / `box-shadow` / `outline`，需逐个处理 Element Plus 组件与 popper 箭头）。
2. **排版角色**：霓虹与 HUD 的等宽大写标签（全站当前 0 处 monospace 声明、`text-transform: uppercase` 仅 1 处）。
3. **HUD 壳层**：HUD 参考页的左侧刻度脊导航是结构差异（多一根侧轨、导航从顶部移到左侧），需要条件化 grid 模板与导航组件分支，不是 token 能覆盖的。

## 6. 实现入口与验收标准

- 核心样式入口：`web/src/skin-theme.css`（皮肤层）、`web/src/workspace-theme.css`、`web/src/glass-system.css`、`web/src/styles.css`、`web/src/library.css`。
- 皮肤轴：`web/src/theme.ts` + `web/index.html` 内联启动脚本（两处必须一致）。
- 背景层：`web/src/components/ambient/SkinBackdrop.vue`（样式在 `skin-theme.css`）。
- 修改后需通过 `npm --prefix web run typecheck`、`npm --prefix web run test`、`npm --prefix web run build:check`、`npm --prefix web run test:ui`、`e2e/ui-foundation.spec.ts`、`e2e/regression.spec.ts`、`e2e/workspace.spec.ts`，并使用真实浏览器检查**三套皮肤** × 桌面 / 移动端全站截图，确保零水平溢出、零控制台错误，且对比度按「表面合成到画布」的方式满足 WCAG ≥ 4.5:1。
