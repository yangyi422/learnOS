import { createRouter, createWebHistory } from 'vue-router'
import { currentUser } from '@/api/auth'
import { APIRequestError } from '@/api/http'

const router = createRouter({
  history: createWebHistory(),
  // 换页面回到顶部；仅 query 变化（tab / 筛选）保持当前滚动位置；
  // 知识图谱自行恢复滚动位置（见 KnowledgeGraphView），用 keepScroll 让路。
  scrollBehavior(to, from, savedPosition) {
    if (savedPosition) return savedPosition
    if (to.meta.keepScroll || to.path === from.path) return false
    return { top: 0 }
  },
  routes: [
    { path: '/login', component: () => import('@/views/LoginView.vue'), meta: { title: '登录' } },
    {
      path: '/',
      component: () => import('@/views/WorkspaceHomeView.vue'),
      meta: { title: '工作区' },
    },
    { path: '/learn', component: () => import('@/views/DashboardView.vue'), meta: { title: '学习' } },
    { path: '/life', component: () => import('@/views/LifeView.vue'), meta: { title: '生活' } },
    { path: '/life/reviews', component: () => import('@/views/MonthlyReviewView.vue'), meta: { title: '月度回顾' } },
    { path: '/life/finance/value-items', redirect: to => ({ path: '/life/finance', query: { ...to.query, tab: 'value-items' } }) },
      { path: '/life/finance/value-items/:id', component: () => import('@/views/ValueItemDetailView.vue'), meta: { title: '物品详情' } },
    { path: '/life/finance', component: () => import('@/views/FinanceView.vue'), meta: { title: '财务档案' } },
    { path: '/inbox', component: () => import('@/views/InboxView.vue'), meta: { title: '收集箱' } },
    // 课程档案已并入「学习」页的列表视图，旧地址保留为跳转
    { path: '/courses', redirect: { path: '/learn', query: { view: 'list' } } },
    { path: '/domains/new', component: () => import('@/views/DomainInitializationView.vue'), meta: { title: '创建学习领域' } },
    {
      path: '/courses/:id/learn',
      component: () => import('@/views/LearningView.vue'),
      meta: { title: '正在学习' },
    },
    {
      path: '/courses/:id/archive',
      redirect: to => ({
        path: `/courses/${String(to.params.id)}/map`,
        query: { ...to.query, tab: to.query.tab === 'drafts' ? 'drafts' : 'archive' },
      }),
    },
    {
      path: '/courses/:id/map',
      component: () => import('@/views/KnowledgeGraphView.vue'),
      meta: { title: '课程结构', keepScroll: true },
    },
    {
      path: '/courses/:id/misconceptions',
      redirect: to => ({
        path: `/courses/${String(to.params.id)}/map`,
        query: { ...to.query, tab: 'misconceptions' },
      }),
    },
    {
      path: '/settings',
      component: () => import('@/views/SettingsView.vue'),
      meta: { title: '系统设置', requiresAdmin: true },
    },
    { path: '/users', component: () => import('@/views/UsersView.vue'), meta: { title: '用户管理', requiresAdmin: true } },
    { path: '/forbidden', component: () => import('@/views/ForbiddenView.vue'), meta: { title: '没有访问权限' } },
    { path: '/projects', component: () => import('@/views/ProjectsView.vue'), meta: { title: '项目' } },
    {
      path: '/exploration/questions',
      redirect: '/learn',
    },
    { path: '/explore/library/media', component: () => import('../views/MediaHubView.vue'), meta: { title: '媒体中心' } },
    { path: '/explore/library/media/books', component: () => import('../views/BookshelfView.vue'), meta: { title: '电子书' } },
    { path: '/explore/library/media/bookshelf', redirect: '/explore/library/media/books' },
  { path: '/explore/library/media/series/:externalID', component: () => import('../views/MediaSeriesView.vue'), meta: { title: '电视剧' } },
  { path: '/explore/library/media/games', component: () => import('../views/SteamGamesView.vue'), meta: { title: '游戏成就', requiresAdmin: true } },
  { path: '/explore/library/media/games/:appId', component: () => import('../views/SteamGameDetailView.vue'), meta: { title: '游戏成就详情', requiresAdmin: true } },
  { path: '/explore/library/media/:kind(movies|series)', component: () => import('../views/MediaCategoryView.vue'), meta: { title: '媒体分类' } },
    { path: '/explore/library', component: () => import('@/views/LibraryView.vue'), meta: { title: '我的资料库' } },
    { path: '/explore/library/:collection', redirect: '/explore/library' },
    { path: '/explore/library/:collection/pages/:page', redirect: '/explore/library' },
    { path: '/explore', redirect: '/learn' },
  ],
})

/**
 * Admin-only routes fail closed: any unknown error (network, 500, malformed
 * response) is treated as "no access". 401 keeps the existing redirect to /login
 * performed by the HTTP client, so the guard only aborts the navigation.
 */
router.beforeEach(async (to) => {
  if (!to.meta.requiresAdmin) return true
  try {
    const user = await currentUser()
    return user.role === 'admin' ? true : { path: '/forbidden' }
  } catch (error) {
    if (error instanceof APIRequestError && error.status === 401) return false
    return { path: '/forbidden' }
  }
})

router.afterEach((to) => {
  const title = typeof to.meta.title === 'string' ? to.meta.title : ''
  document.title = title ? `${title} · LearnOS` : 'LearnOS'
})

export default router
