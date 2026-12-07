# 首页设计规范 · Modern Studio Warm-Paper Workbench

首页（`/`，工作台）是 LifeOS 的入口页。本文记录它**当前已实现**的设计理念、取值与验收方法；数值以仓库代码为准，不描述未实现的设想。

- 实现：[`web/src/views/WorkspaceHomeView.vue`](../web/src/views/WorkspaceHomeView.vue)、[`web/src/workspace-theme.css`](../web/src/workspace-theme.css)、[`web/src/components/AppShell.vue`](../web/src/components/AppShell.vue)、[`web/src/components/ambient/HomeAmbient.vue`](../web/src/components/ambient/HomeAmbient.vue)
- 全局规范见根目录 [`design.md`](../design.md)；本文只把首页这一层的规则讲细，不重复全站条款。
- 回归入口：`web/e2e/workspace.spec.ts`、`web/e2e/home-material.spec.ts`、`web/e2e/visual-audit.spec.ts`（`npm run test:ui` 即后两者）

> **2026-12-04 修订**：本文此前描述的「三栏 + 中栏今日焦点主卡 + 场景切换器 + 页脚快捷入口 + Soft Mist Glass 材质」均已下线。当前实现是**双栏非对称**布局，材质为 **Modern Studio Warm-Paper**（实色卡面 + 1px 发丝边 + `--studio-card-shadow`）。以本文与 `design.md` 为准。

---

## 1. 设计理念

四句话概括首页的取舍：

1. **左栏是行动舞台**：今日计划是唯一的主行动区；右栏是上下文，不抢视线。
2. **同一种材质，不是卡片泥潭**：六个模块共享同一套表面与边框语法，靠留白和字号分层，不靠彩色块。
3. **边界靠发丝边 + 落影**：卡片轮廓由 `1px` 极细边与 `--studio-card-shadow` 建立。
4. **安静但有信息**：默认几乎无动效；只有状态变化（hover、保存、加载）才动，幅度小、时间短。

不做的事：首页不放图表仪表盘、不放统计大数字、不放装饰插画、不放场景切换器；空状态用一句话说明可做的动作，不虚构示例数据。

---

## 2. 结构与信息层级

### 2.1 页面骨架

```
AppShell（顶栏：品牌 / 导航药丸 / Teleport 进来的搜索框 / 账号菜单）
└─ PageShell variant="wide"（.workspace-home，max-width: 1120px 居中）
   └─ PageHeader（h1「今天，按自己的节奏」+ 日期眉标）
   └─ .workspace-home__grid（双栏）
      ├─ .home-left-lane
      │   ├─ .today-section--primary   今日计划主卡（浮起卡面）
      │   └─ .projects-section         正在推进（无框 + 2 列项目卡）
      └─ .home-right-lane
          ├─ .capture-section          快速记录（浮动胶囊输入）
          ├─ .learning-section         继续学习（紧凑卡）
          ├─ .calendar-reminder-section 近期日历提醒（仅在有提醒时出现）
          └─ .recent-section           最近留下的（无框时间流）
```

- 桌面与宽平板（`> 960px`）：`grid-template-columns: minmax(0, 1.58fr) minmax(300px, .92fr)`，`gap: 28px 36px`。
- **`≤ 960px`**：`display: flex; flex-direction: column`，两个 lane 用 `display: contents` 拍平，顺序由显式 `order` 决定：今日计划 1 → 快速记录 2 → 正在推进 3 → 继续学习 4 → 近期日历提醒 5 → 最近留下 6。**新增分区必须显式给 `order`**，否则按 0 排到最前。
- **`≤ 700px`**：顶栏搜索框隐藏（`display: none`），快速记录改用 `MobileHomeCapture` 底部输入栏，控件高度 ≥ 44px。

### 2.2 层级手段（按优先级）

| 层级 | 手段 | 取值 |
|---|---|---|
| 页面标题 | `clamp(28px, 3vw, 36px)` / 600 / `-0.03em` | `--home-ink` |
| 日期眉标 | 13px / 500，次级色 | `--home-muted` |
| 模块标签 | 13px / 600，像"路标"而非标题 | `--home-muted` |
| 卡片内主文案 | 15–17px，加深 | `--home-ink` |
| 次要说明 | 12–13px，次级色 | `--home-secondary` / `--home-muted` |
| 计数、角标 | 与标签同排、右对齐，作为扫描锚点 | `--home-muted` |

原则：**先内容、再字阶、再分组**；不用底色块或描边来分主次。

---

## 3. 材质：Modern Studio Warm-Paper

六个模块与顶部控件共用同一套材质 token（`home-material.spec.ts` 会校验），任何一处改动必须同时生效。

### 3.1 卡面配方

| 组成 | Token | 说明 |
|---|---|---|
| 卡片表面 | `--home-card-bg` / `--color-surface` | 浅色 `#ffffff` / 深色 `#16171c`，**不透明实色** |
| 卡片边框 | `--home-card-border` / `--color-border` | `1px` 发丝边 |
| 落影 | `--home-card-shadow` → hover `--home-card-shadow-hover` | 工作室浮起阴影 |
| 圆角 | 主卡 20px、紧凑卡 18px、列表网格卡 16px | `--radius-surface` / 局部值 |
| 画布 | `--home-canvas` | 浅色 `#f8f8f9` / 深色 `#0d0e11` |

**关键点**：边框只做"一丝"提示，层次主要靠画布与卡面的色阶差 + 落影。需要更清楚的轮廓时优先加深落影，而不是加粗边框。

- `today-section--primary` 与 `learning-section` 是**有框浮起卡**；`projects-section`、`recent-section`、`capture-section` 是**透明无框**，直接落在画布上。
- 顶栏是唯一保留 `backdrop-filter: blur(12px)` 的位置。

### 3.2 环境光场

- 背景由 `HomeAmbient` / 静态 `HomeLightField` 提供（`--home-environment`），保持纯静纸面底。
- WebGL 环境层是可选项：`prefers-reduced-motion`、WebGL2 不可用、上下文丢失时**自动回退**到静态 CSS 光场，两者从不叠加；切走路由后停止渲染循环。
- 组件一律使用语义 token，不直接写死颜色。

### 3.3 文字与控件色

首页在 `.workspace-home` 作用域内把通用语义变量重定向到首页 token（`--text-primary → --home-ink`、`--color-primary → --home-link` 等），因此子组件不需要知道自己在首页。

对比度按 WCAG AA 校准；深浅两套独立取色，不靠一个值反转。

---

## 4. 状态与反馈

| 状态 | 表现 | 规则 |
|---|---|---|
| 首次加载 | 五处骨架屏，保持最终布局的占位几何 | 骨架高度与真实卡片一致，避免加载完成后跳动 |
| 慢加载 | 6s 后骨架区出现「仍在加载…」提示 | 不让用户怀疑页面卡死 |
| 加载超时 | 20s 后换成错误 + 重试按钮 | 任何请求都必须有出口；不允许无限骨架 |
| **后台刷新** | 网格 `aria-busy="true"`，**不禁用任何操作** | 见下方说明 |
| 分区失败 | 该区显示错误与重试，**不遮挡其它区域** | 次要模块失败不阻塞今日计划 |
| 空状态 | 一句话说明能做什么，不放假数据 | 空工作区不虚构项目/任务 |
| 成功保存 | 顶部快速记录清空 + 收集箱计数即时更新 | 乐观更新后以服务端聚合回填为准 |

### 4.1 首次加载 vs 后台刷新（重要）

首页有三类重查来源：`window focus`、`visibilitychange`、以及 `task-changes` 失效令牌（其它页面改任务时触发）。它们都是**后台刷新**，不是首次加载。

- `loading` 只在「还没有任何数据可显示」时为真（`loading.value = !home.value`），此时渲染骨架屏。
- `refreshing` 在任何一次 `load()` 期间为真，只用于 `aria-busy`。
- `DailyPlanPanel` 的 `loading` prop 只接收 `loading`（首次加载）。**不要**把 `refreshing` 传进去：`perform()` 会在 `props.loading` 为真时**静默 return**，用户点「完成」会毫无反应。

写入与刷新并发是安全的：`load()` 开头会 `abort()` 上一个请求并用 `controller === homeRequest` 校验，新发起的 GET 一定晚于 `updateTask` 的提交。

---

## 5. 交互与动效

- 动效 token：`--motion-instant: 100ms`、`--motion-fast: 160ms`、`--motion-base: 180ms`、`--motion-slow: 300ms`；缓动 `--motion-ease-standard / -enter / -exit`。
- 只有三类东西会动：边框/阴影的 hover 过渡、保存后的状态提示、加载骨架。
- `prefers-reduced-motion: reduce` 时所有 motion token 归零（`0.01ms`），保留状态变化但去掉位移。
- 键盘：
  - 搜索框是 `role="combobox"` + `aria-autocomplete="list"` + `aria-controls` + `aria-expanded` + `aria-activedescendant`；`↓` / `↑` 在结果间移动（无高亮时 `↓` 落第一项、`↑` 落最后一项），`Enter` 打开高亮项（无高亮时打开第一项），`Escape` 关闭。输入法组字期间（`isComposing` / `keyCode 229`）的 `Enter` 属于输入法，不触发打开。
  - 快速记录：`Enter` 保存、`Shift+Enter` 换行。
- 鼠标 hover 只在 `@media (hover: hover)` 下生效，避免触屏粘住 hover 态。

---

## 6. 响应式与高分屏

| 视口 | 布局 | 说明 |
|---|---|---|
| `≤ 700px` | 单栏 | 搜索框隐藏；快速记录走 `MobileHomeCapture`；控件高度 ≥ 44px；主标题 26px |
| `701–960px` | 单栏 | 六分区按 `order` 纵向排列 |
| `> 960px` | 双栏 `1.58fr : 0.92fr` | 容器 `max-width: 1120px` 居中 |
| `≥ 2200px` / `≥ 3200px` | 同上 | 由全站 `PageShell` 渐进拓宽，首页自身 `max-width` 不变 |

字体与控件高度**不随视口放大**：物理字号交给操作系统缩放，避免与 150%/200% 叠加。

---

## 7. 无障碍

- 每个分区是带 `aria-labelledby` 的 `<section>`，模块标签即标题；骨架区用 `aria-busy` + `aria-label` 说明正在加载的内容。
- 状态提示用 `role="status"`，错误用 `role="alert"`。
- 搜索结果列表是 `role="listbox"` + `role="option"` + `aria-selected`，焦点始终留在输入框，由 `aria-activedescendant` 指向前台项；鼠标用 `mousedown.prevent` 打开，避免 `focusout` 先把列表关掉。
- 顶栏搜索框 Teleport 到 `#home-header-actions`，`aria-label` 为「搜索当前工作区」。

---

## 8. 验收方法

改首页后按顺序跑：

```bash
cd web
npm run typecheck
npm run test          # 单元测试（含 api/主题/首页偏好）
npm run build:check   # 隔离输出到 ../.tmp/dist-check，不覆盖 internal/webassets/dist
npm run test:ui       # Playwright：截图 + 材质/边框/响应式回归
npm run test:e2e -- e2e/workspace.spec.ts e2e/planning.spec.ts
```

`test:ui` 覆盖的关键断言：

- 六分区同材质、内容不被遮罩吞掉、材质不泄漏到其他路由（light/dark × 1440/390）
- 边框四边颜色一致、hover 与常态不同（`Home border continuity`）
- 首页光场可见且 CSS/WebGL 不重复叠加、离开首页无残留渲染循环
- 骨架 → 内容、错误 → 重试
- 1920/1440/1280/1024/390 五档布局与色系自定义

**视觉复核**不等同于测试通过：仍需用真实浏览器看 1440 与 390 的浅/深两套截图，确认层级、留白和边框观感。

---

## 9. 已知边界

- 首页材质是"暖白纸面"的克制版本：不做折射/色散，不用 WebGL 做卡片本身。
- 深色主题的落影比浅色弱，因为深色背景上落影几乎不可见，边界主要靠 1px 发丝边。
- 大屏规则只调整宽度、栏距与留白，不动字号；这是有意为之，见 §6。
- 「今日焦点」双槽位卡片、场景切换器与页脚快捷入口条已按 [ROADMAP](ROADMAP.md) 精简移除；后端 `daily_focuses` 表与接口保留，详见 [DAILY_FOCUS.md](DAILY_FOCUS.md)。
