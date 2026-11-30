# LifeOS / LearnOS 当前设计规范

更新：2026-11-30。状态：全站采用 **Modern Studio Warm-Paper（现代工作室暖白纸面系统）**。适用：全站桌面与移动端、深浅主题。

本文是当前视觉与导航的统一规范。早期 Wope、冷调玻璃拟态与早期衬线/大面积暖桃色块试验只作历史过程，不覆盖本文；后续改动应同步更新本文。

## 0. 稳定约束与规则作用域

### 0.1 Token 语义与纸面体系（2026-11-30，Modern Studio Warm-Paper）

- **核心调性**：柔白/深炭工作室画布（`#f8f8f9` / `#0d0e11`）+ 纯净抬升内容卡（`#ffffff` / `#16171c`，1px 极细发丝边与轻柔工作室浮起阴影）+ 无框留白列表/动态流 + 克制暖桃微徽标点缀（`#fde7d9` / `#31231d` 配 `#7a3b20` / `#f2be9c`）。
- **字体与字重**：全站统一现代无衬线字体栈（`'Inter', 'PingFang SC', 'Microsoft YaHei UI', 'Microsoft YaHei', 'Noto Sans CJK SC', system-ui, -apple-system, sans-serif`），杜绝 Windows 下衬线字体回退至点阵宋体。页面主标题采用 `600` 半粗字重与紧凑负字距（`-0.025em` 至 `-0.03em`），业务页基准 `--font-page-title: 30px`，工作台首页采用 `clamp(28px, 3vw, 36px)`。
- **圆角语义**：`--radius-surface: 20px`（焦点舞台、登录卡、通用大卡片与弹层；学习卡/采集框/覆盖汇总卡 `18px`，列表网格卡 `16px`）、`--radius-field: 14px`（输入框、选择器、任务卡）、`--radius-pill: 999px`（主次胶囊按钮、导航药丸、微徽标）。
- **颜色角色**：`--color-accent`（浅色 `#17191c` / 深色 `#f4f3f0`）为主要行动墨色；`--steep-peach` / `--steep-sienna` 严格限用于微徽标、焦点标签与当前状态提示；`--color-success` / `--color-warning` / `--color-danger` 及其 `-soft` 变体严格保留给语义状态。
- **Token 加载顺序**：`styles.css` → `workspace-theme.css` → `glass-system.css`（见 `web/src/main.ts`），修改前核对最终覆盖关系。

### 0.2 通用稳定约束

- **拒绝重装饰回流**：全站不再恢复环境光渐变团块（`HomeLightField` 保持静面）、大面积模糊毛玻璃、卡片羽化遮罩（`::before` mask）或高饱和彩色光晕。所有主要内容卡片通过画布/卡片表面色阶差、1px 发丝边框与统一 `--studio-card-shadow` 建立轻盈浮起层次；仅顶栏导航保留 `backdrop-filter: blur(12px)` 半透明磨砂。
- **暖桃微徽标克制原则**：暖桃底色（`--steep-peach`）**禁止**铺满整张大卡片（如旧版整块焦点卡或整块 KPI 底板），仅用于 `今日焦点`、`焦点`、收件箱计数徽标、`想一想` 标签、图谱当前节点状态标与覆盖率领衔标签等微型胶囊，保持页面干净耐看。
- **高对比安全红线**：`--color-surface`、`--color-surface-subtle`、`--color-surface-hover` 与 `--color-accent-soft` 必须使用不透明实色 Hex，保证任意正文/次级文字在其上达到 WCAG ≥ 4.5:1 对比度。
- **唯一入口不复制**：日常执行流程见 [AGENTS.md](AGENTS.md)，核对项见 [设计评审清单](docs/DESIGN_REVIEW_CHECKLIST.md)，命令见 [本地开发说明](docs/LOCAL_DEV_NOTES.md)。

| 范围 | 复用入口 | 局部修改边界 |
| --- | --- | --- |
| 共享语义、阴影与 Element Plus 映射 | `web/src/workspace-theme.css`、`web/src/glass-system.css` | 不为修一页改根级变量或全局 `.el-*`，先检查共享别名与 cascade |
| 页面结构 | `AppShell`、`PageShell`、`PageHeader`、`SectionHeader` | 先用既有 props / slots；不另建框架或为局部样式改全站壳 |
| 首页材质、控件与布局 | `WorkspaceHomeView.vue` 与 `.app-shell--home` tokens | `1120px` 非对称双栏舞台；重点卡片浮起、计划与动态流保持无框节奏 |
| 首页背景 | `HomeAmbient` 宿主与静态 `HomeLightField` | 保持纯静纸面底，不新增 Canvas、Shader 或辐射光团 |

## 1. 产品与视觉原则

LifeOS / LearnOS 是每天使用的个人长期学习与生活管理工作台。视觉语言追求「现代编辑工作室」的克制质感：柔白/深炭安静画布托起清晰的工作卡片，重点行动卡片通过微阴影与 1px 发丝边聚焦视线，高频清单与最近动态保持无框轻量排版，让阅读、记录与推进始终先于装饰。

## 2. 全站导航与页面框架

- 所有已登录页面使用同一条顶部导航（`.home-topbar`），桌面高 `64px`，移动端（`≤ 700px`）高 `60px`。
- 顶栏采用半透明磨砂纸面（浅色 `rgba(248, 248, 249, .86)` / 深色 `rgba(13, 14, 17, .86)`、`backdrop-filter: blur(12px)`）配 `1px` 底部分割线；左侧几何无衬线 `LifeOS` 标志，中央纯文字无图标导航药丸（`1180px` 以上居中对齐，当前页呈白底微阴影/深色微亮胶囊），右侧集成本页搜索、快速记录与账号菜单。宽度小于 `1180px` 时收起横向栏目为抽屉菜单。
- 各功能页面沿用最适合自身密度的结构（看板列、时间线、列表、双栏阅读、表格、知识路径图），共享统一的表面、圆角、边框、阴影与按钮语法。

## 3. 主题色阶、表面分级与控件规范

### 3.1 核心色彩（深浅主题均满足 WCAG ≥ 4.5:1 对比度）

| 角色 / Token | Light（暖白纸面） | Dark（深炭黑纸面） | 用途 |
| --- | --- | --- | --- |
| 主画布 `--color-canvas` / `--home-canvas` | `#f8f8f9` | `#0d0e11` | 页面全局画布 |
| 抬升主卡面 `--color-surface` / `--home-panel` | `#ffffff` | `#16171c` | 焦点卡、业务卡片、阅读区、输入框、看板卡 |
| 凹槽/分段底 `--color-surface-subtle` / `--home-tint` | `#f0f1f4` | `#1e2026` | 场景切换槽、看板列轨、标签底色、嵌套说明块 |
| 悬停表面 `--color-surface-hover` | `#e8e9ee` | `#262830` | 表格行、中性列表交互悬停 |
| 微徽标暖桃 `--steep-peach` / `--color-accent-soft` | `#fde7d9` | `#31231d` | 焦点微徽标、图谱当前节点标识、学习引导标签 |
| 焦点赭棕 `--steep-sienna` / `--color-link` | `#7a3b20` | `#f2be9c` | 微徽标文字、链接、当前节点描边与焦点轮廓 |
| 墨黑主按钮 `--color-text` / `--color-accent` | `#17191c` | `#f4f3f0` | 标题、正文、主行动实心胶囊按钮 |
| 次级 / 辅助文字 `--color-text-secondary` / `--muted` | `#525661` / `#5a5e69` | `#c6c4c0` / `#9d9b98` | 说明文案、元信息、时间戳 |
| 细边与控件描边 `--color-border` / `--control-border` | `rgba(23,25,28,.08)` / `.12` | `rgba(255,255,255,.08)` / `.13` | 卡片发丝边、分割线、输入框/默认按钮外框 |

### 3.2 表面与浮层分级

| 表面角色 | 实现要求 |
| --- | --- |
| 焦点与主操作卡（`.focus-card`, `.learning-section`, `.capture-entry`, `.el-card`, `.current-focus`, `.domain-tile`, `.discovery-card`, `.project-row`, `.project-list-card`, `.life-event-card`, `.life-goal-card`, `.library-*`, `.media-*`, `.guiding-question`, `.coverage-summary`, `.knowledge-flow-node`, `.knowledge-tree-node`） | 实色 `--color-surface`（`#ffffff` / `#16171c`）+ `1px solid var(--color-border)` + `--studio-card-shadow`；悬停过渡至 `--control-border-hover` 与 `--studio-card-shadow-hover` |
| 轻量清单/流区（`.today-section`, `.projects-section`, `.recent-section`） | 透明无框直接落在画布上，以标题与行分割线组织内容；空白态保留虚线白底框 |
| 工作台长文与看板列（`.inbox-list`, `.finance-content`, `.library-reader`, `.life-note-editor`） | 实色 `--color-surface` 配 `1px` 细边与 `--studio-card-shadow`；学习流 `.editorial-flow` 保持开放无框排版避免嵌套重框 |
| 浮层与底部输入栏（`.learning-composer`, `.el-dialog`, `.el-drawer`, `.home-search__results`） | 实色 `--color-surface` + `1px` 细边 + `--shadow-popover` / `--shadow-modal` |

### 3.3 按钮、表单与外观定制

- **主次胶囊配对**：主行动使用实心胶囊按钮（浅色 `#17191c` 白字，深色 `#f4f3f0` 黑字）；默认次级操作使用纯净白/炭黑胶囊（`border: 1px solid var(--control-border)`），弱操作用文字/幽灵样式。
- **表单控件**：白底/深炭底配合 `1px` 全周内描边 `--control-border`，聚焦显示 `--color-primary` 边框配 `--focus-ring`。
- **外观设置**：新用户默认浅色，支持浅色 / 深色 / 跟随系统及暖调主题色预设（默认、赭棕、墨松、深蓝、梅紫）或自定义主题色；仅影响主行动与链接高亮，不破坏纸面质感。

## 4. 排版、比例与响应式布局

- **工作台首页布局**：容器 `max-width: 1120px` 居中，日期眉标置于 `clamp(28px, 3vw, 36px)` 主问候之上；桌面及宽平板（`> 960px`）采用 `1.58fr : 0.92fr` 非对称双栏：
  - 左栏行动舞台：今日焦点舞台（双焦点在「全部」场景下并排展示）+「继续上次」胶囊行 → 今日计划无框列表 → 正在推进 2 列项目卡片；
  - 右栏静默信息流：浮动快速记录胶囊 → 继续学习紧凑卡片 → 最近留下的无框时间流；
  - 底部：个人档案快捷链接行。
- **移动端（`≤ 960px`）**：收敛为单栏，顺序为今日焦点 → 快速记录 → 今日计划 → 项目 → 继续学习 → 最近留下 → 个人档案。
- **业务页宽度**：`PageShell` 标准/宽页上限 `1360px`，项目看板 `1248px`，阅读栏 `760px`；4K 屏幕保留 `2200px+` / `3200px+` 渐进拓宽。

## 5. 实现入口与验收标准

- 核心样式入口：`web/src/workspace-theme.css`、`web/src/glass-system.css`、`web/src/styles.css`、`web/src/library.css`。
- 修改后需通过 `npm --prefix web run typecheck`、`npm --prefix web run test`、`npm --prefix web run build:check`、`npm --prefix web run test:ui`、`e2e/ui-foundation.spec.ts`、`e2e/regression.spec.ts` 与 `e2e/workspace.spec.ts`，并使用真实浏览器检查浅/深主题 × 桌面/移动端全站截图，确保零水平溢出、对比度符合 WCAG ≥ 4.5:1 且卡片层次统一。
