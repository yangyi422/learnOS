<template>
  <el-container class="app-shell" :class="{ 'app-shell--home': route.path === '/' }">
    <el-container class="app-content" direction="vertical">
      <header class="home-topbar">
        <button ref="mobileMenuButton" type="button" class="mobile-menu-button" aria-label="打开导航" aria-controls="mobile-navigation" :aria-expanded="drawerOpen" @click="openDrawer"><WorkspaceIcon name="menu" /></button>
        <RouterLink to="/" class="home-brand" aria-label="LearnOS 工作区"><strong>LifeOS</strong><span>LearnOS</span></RouterLink>
        <NavSlider :items="homeNavigation" :active-path="activePath" class="home-topbar__nav" />
        <div id="home-header-actions" class="home-header-actions" />
        <button type="button" class="home-cmd-trigger" aria-label="打开快捷命令面板（Ctrl+K）" title="快捷命令与快速录入 (Ctrl/Cmd + K)" @click="commandOpen = true">
          <WorkspaceIcon name="search" />
          <kbd>{{ cmdShortcut }}</kbd>
        </button>
        <ThemeDots class="home-topbar__themes" />
        <el-dropdown trigger="click" class="home-account">
          <button type="button" class="home-account__button" aria-label="个人空间菜单"><span class="home-account__avatar">{{ Array.from(current?.display_name || current?.username || '我')[0] }}</span><span class="home-account__name">{{ current?.display_name || current?.username || '个人空间' }}</span><svg viewBox="0 0 16 16" aria-hidden="true"><path d="m4 6 4 4 4-4" /></svg></button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item @click="appearanceOpen = true">外观设置</el-dropdown-item>
              <el-dropdown-item v-if="current?.role === 'admin'" @click="router.push('/settings')">系统设置</el-dropdown-item>
              <el-dropdown-item v-if="current?.role === 'admin'" @click="router.push('/users')">用户管理</el-dropdown-item>
              <el-dropdown-item divided @click="signOut">退出登录</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </header>
      <el-main class="main-content">
        <router-view />
      </el-main>
    </el-container>

    <HomeAppearanceDialog v-model="appearanceOpen" />
    <CommandPalette v-model="commandOpen" :is-admin="current?.role === 'admin'" @open-appearance="appearanceOpen = true" />
    <el-drawer append-to-body
      v-model="drawerOpen"
      title="LearnOS"
      direction="ltr"
      size="280px"
      class="mobile-nav-drawer"
      :lock-scroll="false"
      :close-on-click-modal="true"
      :close-on-press-escape="true"
      destroy-on-close
      @opened="focusDrawer"
      @closed="restoreFocus"
    >
      <nav id="mobile-navigation" class="nav-menu mobile-nav-menu" aria-label="移动端主要导航">
        <RouterLink v-for="item in navigation" :key="item.to" :to="item.to" class="nav-link" :aria-current="activePath === item.to ? 'page' : undefined" @click="closeDrawerOnCurrentPage(item.to)">
          <WorkspaceIcon :name="item.icon" />{{ item.label }}
        </RouterLink>
      </nav>
      <div class="mobile-theme-picker">
        <span>胶片色系</span>
        <ThemeDots />
      </div>
      <el-button text @click="appearanceOpen = true; drawerOpen = false">外观设置</el-button>
      <el-button class="mobile-logout" text @click="signOut">退出登录</el-button>
    </el-drawer>
  </el-container>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { currentUser, logout, type User } from '@/api/auth'
import WorkspaceIcon from '@/components/WorkspaceIcon.vue'
import HomeAppearanceDialog from '@/components/HomeAppearanceDialog.vue'
import NavSlider from '@/components/nav/NavSlider.vue'
import ThemeDots from '@/components/nav/ThemeDots.vue'
import CommandPalette from '@/components/nav/CommandPalette.vue'

const route = useRoute()
const router = useRouter()
const homeNavigation = [
  { to: '/', label: '工作台', icon: 'home' as const },
  { to: '/learn', label: '学习', icon: 'courses' as const },
  { to: '/projects', label: '项目', icon: 'projects' as const },
  { to: '/life', label: '生活', icon: 'life' as const },
  { to: '/life/finance', label: '财务', icon: 'finance' as const },
  { to: '/inbox', label: '收集箱', icon: 'inbox' as const },
  { to: '/explore/library', label: '资料库', icon: 'courses' as const },
]
const current = ref<User | null>(null)
const baseNavigation: { to: string; label: string; icon: 'life' | 'finance' | 'home' | 'inbox' | 'courses' | 'projects' | 'explore' | 'settings' | 'users' }[] = [
  { to: '/', label: '工作台', icon: 'home' },
  { to: '/learn', label: '学习', icon: 'courses' },
  { to: '/life', label: '生活', icon: 'life' },
  { to: '/life/finance', label: '财务', icon: 'finance' },
  { to: '/projects', label: '项目', icon: 'projects' },
  { to: '/inbox', label: '收集箱', icon: 'inbox' },
  { to: '/explore/library', label: '资料库', icon: 'courses' },
  { to: '/settings', label: '系统设置', icon: 'settings' },
  { to: '/users', label: '用户管理', icon: 'users' },
]
const navigation = computed(() => current.value?.role === 'admin'
  ? baseNavigation
  : baseNavigation.filter(item => item.to !== '/users' && item.to !== '/settings'))
const drawerOpen = ref(false)
const appearanceOpen = ref(false)
const commandOpen = ref(false)
const cmdShortcut = typeof navigator !== 'undefined' && /mac|iphone|ipad/i.test(navigator.platform || navigator.userAgent) ? '⌘K' : 'Ctrl K'
const mobileMenuButton = ref<HTMLElement | { $el: HTMLElement } | null>(null)
let focusAfterClose: 'button' | 'heading' = 'button'
const activePath = computed(() => {
  if (route.path === '/learn') return '/learn'
  if (route.path.startsWith('/courses')) return '/learn'
  if (route.path === '/life/finance' || route.path.startsWith('/life/finance/')) return '/life/finance'
  if (route.path.startsWith('/life')) return '/life'
  if (route.path.startsWith('/inbox')) return '/inbox'
  if (route.path.startsWith('/projects')) return '/projects'
  if (route.path.startsWith('/explore/library')) return '/explore/library'
  if (route.path.startsWith('/domains') || route.path.startsWith('/exploration') || route.path.startsWith('/explore')) return '/learn'
  if (route.path.startsWith('/settings')) return '/settings'
  if (route.path.startsWith('/users')) return '/users'
  return '/'
})

function openDrawer() {
  focusAfterClose = 'button'
  drawerOpen.value = true
}

async function signOut() {
  try { await logout() } finally { current.value = null; await router.replace('/login') }
}

onMounted(async () => {
  try { current.value = await currentUser() } catch { current.value = null }
})

function focusDrawer() {
  void nextTick(() => document.querySelector<HTMLElement>('.mobile-nav-drawer .nav-link')?.focus())
}

function closeDrawerOnCurrentPage(path: string) {
  // Other links close the drawer after the router resolves the new page.
  if (route.fullPath !== path) return
  focusAfterClose = 'heading'
  drawerOpen.value = false
}

function menuButtonElement() {
  const target = mobileMenuButton.value
  return target instanceof HTMLElement ? target : target?.$el ?? null
}

function restoreFocus() {
  void nextTick(() => {
    if (focusAfterClose === 'heading') {
      const heading = document.querySelector<HTMLElement>('.main-content h1')
      if (heading) {
        heading.focus()
        return
      }
    }
    menuButtonElement()?.focus()
  })
}

watch(() => route.fullPath, () => {
  if (!drawerOpen.value) return
  focusAfterClose = 'heading'
  drawerOpen.value = false
})
</script>


<style scoped>
/* 根滚动条保持可见：全站隐藏会让长页面失去位置指示；而且 scrollbar-width 是可继承属性，
   html 上的 none 会被内层滚动容器继承，导致对话框候选列表、搜索结果、看板列等内部滚动区也没有滚动条
   （ValueItemsArchive.vue 已局部写回 thin 绕过）。 */
:global(html) { scrollbar-width: thin; scrollbar-color: var(--color-border-strong) transparent; }
.app-shell { --sidebar-width: 0px; }
/* The document scrolls; this separate, non-interactive layer stays in the content viewport. */
.app-shell .app-content { isolation: isolate; background: var(--home-canvas); }
.app-shell .main-content { position: relative; background: transparent; }
/* One horizontal frame across all authenticated routes. */
.app-shell--home { --sidebar-width: 0px; }
.app-shell--home .app-content { background: var(--home-canvas); }
/* 全站铺底图：所有已登录路由共用，固定在视口、不参与滚动与交互。图片与不透明度按主题在
   theme.css 里给（--home-backdrop-image / --home-backdrop-opacity），这里只负责铺放。
   app-content 已 isolation: isolate，z-index: -1 让它落在画布底色之上、内容之下。
   图片是极低对比的纸面 / 灰泥 / 亚麻 / 压花纹理，主体不进入阅读区，所以全屏铺底、不加遮罩。
   直接落在画布上的文字必须用正文色（--color-text / --home-ink），--color-text-muted 在铺底图上会跌破 4.5:1。 */
.app-shell .app-content::before { content: ''; position: fixed; inset: 0; z-index: -1; pointer-events: none; background-image: var(--home-backdrop-image); background-size: cover; background-position: center; background-repeat: no-repeat; opacity: var(--home-backdrop-opacity, 0);  }
.home-topbar { position: sticky; top: 0; z-index: 30; display: flex; align-items: center; gap: 16px; height: 64px; flex: none; padding: 0 var(--home-gutter, 32px); background: var(--home-bar); -webkit-backdrop-filter: var(--home-bar-filter); backdrop-filter: var(--home-bar-filter); border-bottom: 0; color: var(--home-ink); }
.home-brand { display: flex; align-items: baseline; gap: 8px; text-decoration: none; color: var(--home-ink); flex: none; }
.home-brand strong { font-family: var(--font-display); font-size: 19px; font-weight: 600; letter-spacing: -.02em; }
.home-brand > span { font-size: 11px; color: var(--home-muted); opacity: .65; }
.home-topbar__nav { position: absolute; left: 50%; transform: translateX(-50%); width: max-content; }
.home-header-actions { display: flex; align-items: center; gap: 10px; margin-left: auto; min-width: 0; }
.home-cmd-trigger { display: inline-flex; align-items: center; gap: 6px; height: 30px; padding: 0 10px; border: 0; border-radius: 999px; background: color-mix(in srgb, var(--color-text) 4%, transparent); color: var(--home-secondary); cursor: pointer; font: inherit; font-size: 12px; transition: background-color 150ms ease, color 150ms ease, transform var(--motion-fast) var(--ease-spring); flex: none; }
.home-cmd-trigger:hover { background: var(--home-tint); color: var(--home-ink); }
.home-cmd-trigger:active { transform: scale(.96); }
.home-cmd-trigger :deep(svg) { width: 13px; height: 13px; }
.home-cmd-trigger kbd { font-family: var(--font-numeric); font-size: 11px; font-variant-numeric: tabular-nums; }
.home-topbar__themes { flex: none; }
.mobile-theme-picker { display: flex; align-items: center; justify-content: space-between; gap: 12px; margin: 16px 0 8px; padding: 10px 4px; color: var(--text-secondary); font-size: 13px; }
.home-account { color: var(--home-ink); flex: none; }
.home-account__button { display: flex; align-items: center; gap: 8px; padding: 0; border: 0; background: transparent; color: var(--home-ink); cursor: pointer; font: inherit; }
.home-account__button > svg { width: 12px; height: 12px; fill: none; stroke: currentColor; stroke-width: 1.5; }
.home-account__avatar { display: grid; place-items: center; width: 30px; height: 30px; border-radius: 50%; border: 0; background: var(--color-surface); box-shadow: var(--studio-card-shadow); color: var(--home-ink); font-size: 12px; font-weight: 600; }
.home-account__name { max-width: 88px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 13px; }
.home-topbar .mobile-menu-button { background: transparent; color: var(--home-ink); border-color: transparent; }
@media (max-width: 1599px) { .home-account__name { display: none; } }
@media (max-width: 1399px) { .home-header-actions :deep(.home-search) { width: 112px; } .home-topbar { gap: 12px; padding-inline: 24px; } .home-account__name { display: none; } }
@media (max-width: 1279px) { .home-topbar__nav { display: none; } .home-topbar .mobile-menu-button { display: grid; } .home-brand { margin-right: auto; } }
@media (max-width: 700px) {
  .home-topbar { height: 60px; padding-inline: 16px; gap: 10px; }
  .home-brand strong { font-size: 17px; }
  .home-brand > span { display: none; }
  .home-header-actions { margin-left: 0; }
  .home-cmd-trigger kbd { display: none; }
  .home-topbar__themes { display: none; }
  .home-account__button { gap: 4px; }
  .home-account__button > svg { display: none; }
  .app-shell--home .main-content { padding: 24px 16px; }
}
</style>
