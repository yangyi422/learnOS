<template>
  <el-container class="app-shell" :class="{ 'app-shell--home': route.path === '/' }">
    <el-container class="app-content" direction="vertical">
      <div class="home-ambient" aria-hidden="true"><HomeAmbient /></div>
      <header class="home-topbar">
        <button ref="mobileMenuButton" type="button" class="mobile-menu-button" aria-label="打开导航" aria-controls="mobile-navigation" :aria-expanded="drawerOpen" @click="openDrawer"><WorkspaceIcon name="menu" /></button>
        <RouterLink to="/" class="home-brand" aria-label="LearnOS 工作区"><strong>LifeOS</strong><span>LearnOS</span></RouterLink>
        <nav class="home-topnav" aria-label="主要导航">
          <RouterLink v-for="item in homeNavigation" :key="item.to" :to="item.to" :aria-current="activePath === item.to ? 'page' : undefined"><WorkspaceIcon :name="item.icon" /><span>{{ item.label }}</span></RouterLink>
        </nav>
        <div id="home-header-actions" class="home-header-actions" />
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
import HomeAmbient from '@/components/ambient/HomeAmbient.vue'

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
.home-ambient {
  position: fixed; inset: 76px 0 0; z-index: -1;
  pointer-events: none; overflow: hidden;
  background: var(--home-environment);
}
.app-shell .main-content { position: relative; background: transparent; }
/* One horizontal frame across all authenticated routes. */
.app-shell--home { --sidebar-width: 0px; }
.app-shell--home .app-content { background: var(--home-canvas); }
.app-shell--home .home-ambient { inset: 76px 0 0; background: var(--home-environment); }
.home-topbar { position: sticky; top: 0; z-index: 30; display: flex; align-items: center; gap: 20px; height: 64px; flex: none; padding: 0 var(--home-gutter, 32px); background: var(--home-bar); -webkit-backdrop-filter: blur(12px); backdrop-filter: blur(12px); border-bottom: 1px solid var(--home-edge); color: var(--home-ink); }
.home-brand { display: flex; align-items: baseline; gap: 8px; text-decoration: none; color: var(--home-ink); flex: none; }
.home-brand strong { font-family: var(--font-ui); font-size: 18px; font-weight: 700; letter-spacing: -.04em; }
.home-brand > span { font-size: 11px; color: var(--home-muted); opacity: .65; }
.home-topnav { position: absolute; left: 50%; transform: translateX(-50%); display: flex; gap: 2px; width: max-content; justify-content: center; }
.home-topnav > a { display: flex; align-items: center; gap: 6px; position: relative; flex: none; height: 34px; padding: 0 13px; border-radius: 999px; color: var(--home-secondary); text-decoration: none; font-size: 13.5px; font-weight: 500; transition: background-color 150ms ease, color 150ms ease; }
.home-topnav > a:not([aria-current='page']):hover { background: var(--home-tint); color: var(--home-ink); box-shadow: none; }
.home-topnav > a[aria-current='page'] { background: var(--color-surface); color: var(--home-ink); box-shadow: 0 1px 2px rgba(0, 0, 0, .06); }
:global([data-theme='dark']) .home-topnav > a[aria-current='page'] { background: rgba(255, 255, 255, .09); box-shadow: none; }
.home-topnav svg { display: none; }
.home-header-actions { display: flex; align-items: center; gap: 10px; margin-left: auto; min-width: 0; }
.home-account { color: var(--home-ink); flex: none; }
.home-account__button { display: flex; align-items: center; gap: 8px; padding: 0; border: 0; background: transparent; color: var(--home-ink); cursor: pointer; font: inherit; }
.home-account__button > svg { width: 12px; height: 12px; fill: none; stroke: currentColor; stroke-width: 1.5; }
.home-account__avatar { display: grid; place-items: center; width: 30px; height: 30px; border-radius: 50%; border: 1px solid var(--home-edge); background: var(--color-surface); color: var(--home-ink); font-size: 12px; font-weight: 600; }
.home-account__name { max-width: 88px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 13px; }
.home-topbar .mobile-menu-button { background: transparent; color: var(--home-ink); border-color: var(--home-edge); }
@media (max-width: 1599px) { .home-account__name { display: none; } }
@media (max-width: 1399px) { .home-header-actions :deep(.home-search) { width: 112px; } .home-topbar { gap: 14px; padding-inline: 24px; } .home-topnav > a { padding-inline: 11px; } .home-account__name { display: none; } }
@media (min-width: 1180px) and (max-width: 1279px) { .home-topnav { gap: 1px; } .home-topnav > a { padding-inline: 9px; } }
@media (max-width: 1179px) { .home-topnav { display: none; } .home-topbar .mobile-menu-button { display: grid; } .home-brand { margin-right: auto; } }
@media (max-width: 700px) {
  .home-topbar { height: 60px; padding-inline: 16px; gap: 10px; }
  .home-brand strong { font-size: 17px; }
  .home-brand > span { display: none; }
  .home-header-actions { margin-left: 0; }
  .home-account__button { gap: 4px; }
  .home-account__button > svg { display: none; }
  .app-shell .home-ambient { inset-block-start: 60px; }
  .app-shell--home .main-content { padding: 24px 16px; }
}
</style>
