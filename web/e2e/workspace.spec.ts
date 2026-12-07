import { expect, test, type Page, type Route } from '@playwright/test'
import type { InboxItem } from '../src/api/inbox'
import type { Project, ProjectTask } from '../src/api/projects'
import type { PlanningTask, WorkspaceHome, WorkspaceLearningItem, WorkspaceRecent, WorkspacePlanning } from '../src/api/workspace'

const timestamp = '2026-09-29T08:00:00Z'
const project: Project = { id: 7, title: 'LearnOS', description: '', status: 'active', icon: 'L', accent: '#3b82f6', archived_at: null, tasks: [], open_task_count: 1, next_task_count: 1, doing_task_count: 0, done_task_count: 0, created_at: timestamp, updated_at: timestamp }
const task: ProjectTask = { id: 41, project_id: 7, title: '整理看板交互', description: '', status: 'next', sort_order: 1024, priority: 'high', due_date: null, completed_at: null, created_at: timestamp, updated_at: timestamp }
const emptyPlanning: WorkspacePlanning = { items: [], due_today: [], overdue: [], previous_plan: [], summary: { planned: 0, due_today: 0, overdue: 0, previous_plan: 0, total: 0 } }
const emptyToday = { date: '2026-09-29', doing: [], due: [], next: [] }

interface MockOptions {
  recent?: WorkspaceRecent
  recentGate?: Promise<void>
  failRecentTimes?: number
  homeDelayMs?: number
  homeGate?: Promise<void>
  failHomeTimes?: number
  failCreateTimes?: number
  firstHomeOverrides?: Partial<WorkspaceHome>
}

type HomeOverrides = Partial<WorkspaceHome>
async function installWorkspaceMocks(page: Page, homeOverrides: HomeOverrides = {}, options: MockOptions = {}) {
  const inbox: InboxItem[] = [{ id: 9, user_id: 1, content: '研究 SQLite WAL backup', status: 'inbox', source_type: 'manual', source_url: '', processed_to_type: '', processed_to_id: null, created_at: timestamp, updated_at: timestamp, processed_at: null, archived_at: null }]
  let recentCalls = 0
  let homeCalls = 0
  let createFailures = 0
  await page.route('**/api/v1/**', async (route: Route) => {
    const { pathname } = new URL(route.request().url())
    const method = route.request().method()
    const reply = (data: unknown, status = 200) => route.fulfill({ status, contentType: 'application/json', body: JSON.stringify({ data }) })
    if (pathname === '/api/v1/auth/me') return reply({ id: 1, username: 'isolated-test', role: 'admin', status: 'active' })
    if (pathname === '/api/v1/workspace/recent') {
      recentCalls += 1
      if (options.recentGate) await options.recentGate
      if (recentCalls <= (options.failRecentTimes ?? 0)) return route.fulfill({ status: 503, contentType: 'application/json', body: JSON.stringify({ error: { code: 'RECENT_UNAVAILABLE', message: '最近内容暂时无法读取。', retryable: true } }) })
      return reply(options.recent ?? { library: [], events: [], goals: [], asset_date: '', errors: {} })
    }
    if (pathname === '/api/v1/workspace/home') {
      homeCalls += 1
      if (homeCalls === 1 && options.homeGate) await options.homeGate
      if (options.homeDelayMs) await new Promise(resolve => setTimeout(resolve, options.homeDelayMs))
      if (homeCalls <= (options.failHomeTimes ?? 0)) {
        return route.fulfill({
          status: 503,
          contentType: 'application/json',
          body: JSON.stringify({ error: { code: 'WORKSPACE_UNAVAILABLE', message: '工作区暂时无法加载，请重试。', retryable: true } }),
        })
      }
      const overrides = homeCalls === 1 && options.firstHomeOverrides ? options.firstHomeOverrides : homeOverrides
      return reply({
        date: '2026-09-29',
        focus: { kind: 'task', title: task.title, task_id: task.id, project_id: project.id, project_title: project.title, status: 'next', priority: 'high' },
        today: { date: '2026-09-29', doing: [], due: [], next: [task] },
        planning: structuredClone(emptyPlanning),
        projects: [project],
        learning: [],
        inbox: { count: inbox.filter(item => item.status === 'inbox').length, items: inbox.filter(item => item.status === 'inbox').slice(0, 3) },
        errors: {},
        ...overrides,
      })
    }
    if (pathname === '/api/v1/inbox' && method === 'GET') {
      return reply({
        items: inbox,
        counts: {
          inbox: inbox.filter(item => item.status === 'inbox').length,
          processed: inbox.filter(item => item.status === 'processed').length,
          archived: inbox.filter(item => item.status === 'archived').length,
        },
      })
    }
    if (pathname === '/api/v1/inbox' && method === 'POST') {
      if (createFailures < (options.failCreateTimes ?? 0)) {
        createFailures += 1
        return route.fulfill({
          status: 400,
          contentType: 'application/json',
          body: JSON.stringify({ error: { code: 'INBOX_INPUT_INVALID', message: '请检查收集内容。', retryable: false } }),
        })
      }
      const body = route.request().postDataJSON() as { content: string }
      const item: InboxItem = {
        id: Date.now(), user_id: 1, content: body.content, status: 'inbox',
        source_type: /^https?:\/\//.test(body.content) ? 'url' : 'manual',
        source_url: /^https?:\/\//.test(body.content) ? body.content : '',
        processed_to_type: '', processed_to_id: null,
        created_at: new Date().toISOString(), updated_at: new Date().toISOString(),
        processed_at: null, archived_at: null,
      }
      inbox.unshift(item)
      return reply(item, 201)
    }
    if (/^\/api\/v1\/inbox\/\d+\/convert-to-task$/.test(pathname) && method === 'POST') {
      const id = Number(pathname.split('/')[4])
      const index = inbox.findIndex(item => item.id === id)
      const item: InboxItem = { ...inbox[index], status: 'processed', processed_to_type: 'task', processed_to_id: task.id, processed_at: timestamp }
      inbox[index] = item
      return reply({ item, task }, 201)
    }
    if (pathname === '/api/v1/projects') return reply([project])
    if (pathname === '/api/v1/tasks' && method === 'GET') return reply([task])
    const taskByID = pathname.match(/^\/api\/v1\/tasks\/(\d+)$/)
    if (taskByID && method === 'GET') {
      if (taskByID[1] === '41') return reply(task)
      return route.fulfill({ status: 404, contentType: 'application/json', body: JSON.stringify({ error: { code: 'TASK_NOT_FOUND', message: '任务不存在。', retryable: false } }) })
    }
    if (pathname === '/api/v1/projects/today') return reply({ date: '2026-09-29', doing: [], due: [], next: [task] })
    return reply({})
  })
  return inbox
}

test('工作台可从主导航进入财务档案并查看物品价值', async ({ page }) => {
  await installWorkspaceMocks(page)
  await page.route('**/api/v1/finance/ledgers', route => route.fulfill({ contentType: 'application/json', body: JSON.stringify({ data: [] }) }))
  await page.goto('/')
  const entry = page.getByRole('navigation', { name: '主要导航' }).getByRole('link', { name: '财务', exact: true })
  await expect(entry).toHaveAttribute('href', '/life/finance')
  await entry.click()
  await expect(page.getByRole('heading', { name: '财务档案', exact: true })).toBeVisible()
  await expect(page.getByRole('tab', { name: '物品价值', exact: true })).toBeVisible()
})
for (const theme of ['light', 'dark']) for (const width of [1440, 1280, 1180, 1024, 390]) test(`顶部财务导航 ${theme} ${width}px`, async ({ page }, info) => {
  await installWorkspaceMocks(page)
  await page.addInitScript(t => localStorage.setItem('learnos-theme', t), theme)
  await page.clock.setFixedTime(new Date('2026-09-29T08:00:00+08:00'))
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await page.setViewportSize({ width, height: 950 })
  await page.goto('/')
  if (width >= 1180) {
    const nav = page.getByRole('navigation', { name: '主要导航' })
    await expect(nav.getByRole('link', { name: '财务', exact: true })).toHaveAttribute('href', '/life/finance')
    await expect(nav.locator('a > span:first-of-type')).toHaveText(['工作台', '学习', '项目', '生活', '财务', '收集箱', '资料库'])
    const navBox = (await nav.boundingBox())!, actions = (await page.locator('.home-header-actions').boundingBox())!, brand = (await page.locator('.home-brand').boundingBox())!
    await page.screenshot({ path: info.outputPath('header.png'), fullPage: false, animations: 'disabled' })
    expect(navBox.x + navBox.width).toBeLessThanOrEqual(actions.x)
    expect(brand.x + brand.width).toBeLessThanOrEqual(navBox.x)
  } else {
    await page.getByLabel('打开导航').click()
    await expect(page.locator('.mobile-nav-drawer').getByRole('link', { name: '财务', exact: true })).toBeVisible()
    await page.screenshot({ path: info.outputPath('mobile-menu.png'), fullPage: false, animations: 'disabled' })
  }
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
})
test('Workspace Home 保留核心区域并能从今日计划打开任务', async ({ page }, testInfo) => {
  await page.setViewportSize({ width: 1360, height: 900 })
  // 皮肤各自锁定明暗：先用流体玻璃（浅色），换皮肤必须重新加载。
  await page.addInitScript(() => { if (!localStorage.getItem('learnos-skin')) localStorage.setItem('learnos-skin', 'aurora') })
  const plannedTask: PlanningTask = { ...task, plan_date: '2026-09-29', project_title: project.title, effective_context: 'work' }
  await installWorkspaceMocks(page, { planning: { ...emptyPlanning, items: [plannedTask], summary: { ...emptyPlanning.summary, planned: 1, total: 1 } } })
  await page.goto('/')
  await expect(page.locator('html')).toHaveAttribute('data-skin', 'aurora')
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'light')
  await expect(page.locator('.daily-plan > .plan-task .plan-task__title')).toHaveText(task.title)
  await expect(page.getByRole('heading', { name: '今日计划', exact: true })).toBeVisible()
  await expect(page.getByRole('heading', { name: '正在推进' })).toBeVisible()
  await expect(page.getByRole('heading', { name: '继续学习' })).toBeVisible()
  await expect(page.getByRole('link', { name: '收集箱 · 1 条 →' })).toBeVisible()
  await expect(page.locator('.inbox-section')).toHaveCount(0)
  await expect(page.getByRole('textbox', { name: '快速记录到收集箱' })).toHaveCount(0)
  if (process.env.CAPTURE_VISUALS) await page.screenshot({ path: testInfo.outputPath('workspace-home-light.png'), fullPage: true })
  await page.evaluate(() => localStorage.setItem('learnos-skin', 'holo'))
  await page.reload()
  await expect(page.locator('html')).toHaveAttribute('data-skin', 'holo')
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark')
  if (process.env.CAPTURE_VISUALS) await page.screenshot({ path: testInfo.outputPath('workspace-home-dark.png'), fullPage: true })
  await page.locator('.daily-plan > .plan-task .plan-task__title').click()
  await expect(page.getByRole('dialog', { name: '任务详情' })).toBeVisible()
  if (process.env.CAPTURE_VISUALS) await page.screenshot({ path: testInfo.outputPath('workspace-task-drawer-dark.png'), fullPage: true })
})


test('Current Focus 使用最近学习位置作为回退', async ({ page }) => {
  const learning: WorkspaceLearningItem = {
    course_id: 21, course_name: '营养学', unit_title: '能量与能量平衡', lesson_id: 22,
    lesson_title: '能量摄入与消耗的三大出口', core_question: '能量平衡如何形成？',
    current_level: 'understand', cognitive_status: 'developing', last_learning_at: timestamp,
    has_current_lesson: true, updated_at: timestamp,
  }
  await installWorkspaceMocks(page, {
    focus: { kind: 'learning', title: learning.lesson_title, course_id: learning.course_id, course_name: learning.course_name, unit_title: learning.unit_title, lesson_id: learning.lesson_id, current_level: learning.current_level, cognitive_status: learning.cognitive_status },
    today: emptyToday,
    learning: [learning],
  })
  await page.goto('/')
  // Learning is a global entry in the right stream lane, never the action focus.
  const learningSection = page.locator('.home-right-lane .learning-section')
  await expect(learningSection).toContainText(learning.lesson_title)
  await expect(learningSection).toContainText(learning.course_name)
  await expect(learningSection.getByRole('link').first()).toBeVisible()
})

test('今日计划只展示主动安排，截止提醒单独呈现', async ({ page }) => {
  await page.clock.install({ time: new Date('2026-09-29T10:00:00') })
  const planned = { ...task, title: '主动安排', plan_date: '2026-09-29', due_date: '2026-09-29', project_title: project.title, effective_context: 'work' as const }
  const overdue = { ...planned, id: 62, title: '逾期提醒', plan_date: null, due_date: '2026-09-27' }
  await installWorkspaceMocks(page, { planning: { ...emptyPlanning, items: [planned], overdue: [overdue], summary: { ...emptyPlanning.summary, planned: 1, overdue: 1, total: 2 } } })
  await page.goto('/')
  await expect(page.locator('.daily-plan > .plan-task .plan-task__title')).toHaveText(['主动安排'])
  await expect(page.locator('.daily-plan > .plan-task')).toContainText('今天截止')
  await page.locator('.plan-reminders summary').click()
  await expect(page.locator('.plan-reminders .plan-task__title')).toHaveText(['逾期提醒'])
  await page.locator('.daily-plan > .plan-task .plan-task__title').click()
  await expect(page.getByRole('dialog', { name: '任务详情' })).toBeVisible()
})

test('项目列表最多显示五项，点击整行进入对应看板', async ({ page }) => {
  const projects = Array.from({ length: 6 }, (_, index) => ({ ...project, id: index + 7, title: '项目 ' + (index + 1) }))
  await installWorkspaceMocks(page, { projects })
  await page.goto('/')
  await expect(page.locator('.project-row')).toHaveCount(5)
  await page.locator('.project-row').first().click()
  await expect(page).toHaveURL(/\/projects\?project=7&view=board$/)
})

test('Continue Learning 展示最近课程并提供继续入口', async ({ page }, testInfo) => {
  const learning: WorkspaceLearningItem = {
    course_id: 21, course_name: '营养学', unit_title: '能量与能量平衡', lesson_id: 22,
    lesson_title: '能量摄入与消耗的三大出口', core_question: '身体如何分配能量？',
    current_level: 'understand', cognitive_status: 'stable', last_learning_at: timestamp,
    has_current_lesson: true, updated_at: timestamp,
  }
  await page.setViewportSize({ width: 1360, height: 900 })
  // 皮肤各自锁定明暗：先用流体玻璃（浅色），换皮肤必须重新加载。
  await page.addInitScript(() => { if (!localStorage.getItem('learnos-skin')) localStorage.setItem('learnos-skin', 'aurora') })
  await installWorkspaceMocks(page, { learning: [learning] })
  await page.goto('/')
  await expect(page.locator('html')).toHaveAttribute('data-skin', 'aurora')
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'light')
  await expect(page.locator('.learning-row')).toContainText('营养学')
  await expect(page.locator('.learning-row')).toContainText(learning.core_question)
  if (process.env.CAPTURE_VISUALS) await page.screenshot({ path: testInfo.outputPath('workspace-home-learning-light.png'), fullPage: true })
  await page.evaluate(() => localStorage.setItem('learnos-skin', 'holo'))
  await page.reload()
  await expect(page.locator('html')).toHaveAttribute('data-skin', 'holo')
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark')
  if (process.env.CAPTURE_VISUALS) await page.screenshot({ path: testInfo.outputPath('workspace-home-learning-dark.png'), fullPage: true })
  await page.locator('.learning-card-entry').focus()
  await page.keyboard.press('Enter')
  await expect(page).toHaveURL('/courses/21/learn')
})

test('没有当前 Lesson 的学习领域仍提供打开知识地图入口', async ({ page }) => {
  const learning: WorkspaceLearningItem = {
    course_id: 21, course_name: '心理学', unit_title: '', lesson_id: 0,
    lesson_title: '', core_question: '', current_level: 'unseen', cognitive_status: 'unknown',
    last_learning_at: null, has_current_lesson: false, updated_at: timestamp,
  }
  await installWorkspaceMocks(page, { learning: [learning] })
  await page.goto('/')
  await expect(page.locator('.learning-row')).toContainText('选择下一段学习')
  await expect(page.locator('.learning-card-entry')).toHaveAccessibleName(/打开知识地图/)
  await page.locator('.learning-card-entry').focus()
  await page.keyboard.press('Enter')
  await expect(page).toHaveURL('/courses/21/map')
})

test('首页显示各区骨架，首屏请求失败后可重试', async ({ page }) => {
  let release!: () => void
  const homeGate = new Promise<void>(resolve => { release = resolve })
  await installWorkspaceMocks(page, {}, { homeGate, failHomeTimes: 1 })
  await page.goto('/')
  await expect(page.locator('.home-section--skeleton')).toHaveCount(5)
  release()
  await expect(page.locator('.workspace-home__fatal-error')).toBeVisible()
  await page.getByRole('button', { name: '重试' }).click()
  await expect(page.getByRole('heading', { name: '今天，按自己的节奏' })).toBeVisible()})

test('首页分区错误可重试且不会遮盖其它区域', async ({ page }) => {
  await installWorkspaceMocks(page, {}, { firstHomeOverrides: { errors: { projects: '项目数据暂时无法加载。' } } })
  await page.goto('/')
  await expect(page.locator('.project-row')).toHaveCount(0)
  await expect(page.locator('.module-error')).toContainText('项目数据暂时无法加载')
  await expect(page.locator('.today-section .plan-summary')).toBeVisible()
  await page.locator('.projects-section .module-error .inline-action').click()
  await expect(page.locator('.project-row')).toHaveCount(1)
})

test('窄屏核心区域顺序保持，快速记录弹层可用', async ({ page }) => {
  await page.setViewportSize({ width: 375, height: 812 })
  const learning: WorkspaceLearningItem = {
    course_id: 21, course_name: '心理学', unit_title: '', lesson_id: 0,
    lesson_title: '', core_question: '', current_level: 'unseen', cognitive_status: 'unknown',
    last_learning_at: null, has_current_lesson: false, updated_at: timestamp,
  }
  await installWorkspaceMocks(page, { learning: [learning] }, { recent: recentFacts })
  await page.goto('/')
  await expect(page.locator('.home-section--skeleton')).toHaveCount(0)
  await expect(page.locator('.today-section .plan-summary')).toBeVisible()
  await expect(page.locator('.learning-section .learning-row')).toBeVisible()
  await expect(page.locator('.recent-section .home-recent-row')).toHaveCount(3)
  const layout = await page.evaluate(() => ({
    width: document.documentElement.scrollWidth,
    viewport: window.innerWidth,
    today: document.querySelector('.today-section')!.getBoundingClientRect().top + window.scrollY,
    learning: document.querySelector('.learning-section')!.getBoundingClientRect().top + window.scrollY,
    projects: document.querySelector('.projects-section')!.getBoundingClientRect().top + window.scrollY,
    recent: document.querySelector('.recent-section')!.getBoundingClientRect().top + window.scrollY,
  }))
  expect(layout.width).toBeLessThanOrEqual(layout.viewport)
  expect(layout.today).toBeLessThan(layout.projects)
  expect(layout.projects).toBeLessThan(layout.learning)
  expect(layout.learning).toBeLessThan(layout.recent)
  await page.getByRole('button', { name: '快速记录', exact: true }).click()
  const capture = page.getByRole('dialog', { name: '快速记录' })
  await expect(capture.getByRole('textbox', { name: '记录内容' })).toBeVisible()
  await expect(capture.getByRole('button', { name: '保存到收集箱' })).toBeVisible()
})

test('空工作区不虚构数据，收集箱与最近内容没有大型空块', async ({ page }) => {
  await installWorkspaceMocks(page, {
    focus: { kind: 'empty', title: '' },    today: emptyToday,
    projects: [],
    learning: [],
    inbox: { count: 0, items: [] },
  })
  await page.goto('/')
  await expect(page.getByRole('heading', { name: '今天还没有安排' })).toBeVisible()
  await expect(page.getByRole('button', { name: '查看项目' })).toBeVisible()
  await expect(page.getByRole('button', { name: '开始一个学习领域' })).toBeVisible()
  await expect(page.getByRole('textbox', { name: '记下一个想法，或一条链接' })).toBeVisible()
  await expect(page.getByRole('heading', { name: '收集箱是空的' })).toHaveCount(0)
  await expect(page.locator('.recent-section')).toHaveCount(0)
  await expect(page.getByRole('link', { name: '收集箱 · 0 条 →' })).toBeVisible()
  await expect(page.locator('.home-task')).toHaveCount(0)
  await expect(page.locator('.project-row')).toHaveCount(0)
  await expect(page.locator('.learning-row')).toHaveCount(0)
  await expect(page.locator('.inbox-row')).toHaveCount(0)
})

test('Inbox 管理页快速记录和转换为任务仍可用', async ({ page }) => {
  await installWorkspaceMocks(page)
  await page.goto('/inbox')
  await page.getByRole('button', { name: '快速记录' }).click()
  const capture = page.getByRole('dialog', { name: '快速记录' })
  await capture.getByRole('textbox').fill('记下一个新的想法')
  await page.keyboard.press('Control+Enter')
  await expect(page.getByText('已保存到收集箱')).toBeVisible()
  await expect(page.getByText('记下一个新的想法')).toBeVisible()

  await page.getByRole('button', { name: '转为任务' }).first().click()
  const convert = page.getByRole('dialog', { name: '整理为项目任务' })
  await convert.locator('.el-form-item').filter({ hasText: '所属项目' }).locator('.el-select__wrapper').click()
  await page.getByRole('option', { name: project.title }).click()
  await convert.getByRole('button', { name: '转换为任务' }).click()
  await expect(page).toHaveURL(/\/projects\?project=7&view=board$/)
  await expect(page.getByRole('dialog', { name: '任务详情' })).toBeVisible()
})

const imageID = 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa'
const recentFacts: WorkspaceRecent = {
  library: [{ id: 6, collection_id: 5, title: '合成菜谱页面', collection_name: '自己的菜谱', display_mode: 'list', cover_url: `/api/v1/library/images/${imageID}`, updated_at: '2026-10-11T08:00:00Z' }],
  events: [{ id: 12, title: '最近的生活经历', occurred_on: '2026-10-12', primary_domain: 'experiences' }, { id: 13, title: '补录九月经历', occurred_on: '2026-09-01', primary_domain: '' }],
  goals: [{ id: 21, goal_id: 8, goal_title: '长期愿望', content: '重新评估下一步', occurred_on: '2026-10-10' }],
  asset_date: '2026-10-01', errors: {},
}
async function installRecentSourceMocks(page: Page) {
  await page.route('**/api/v1/life/**', route => {
    const path = new URL(route.request().url()).pathname
    let data: unknown = []
    if (path === '/api/v1/life/events/12') data = { ...recentFacts.events[0], description: '原始生活事件', milestone: false, source_type: '', created_at: timestamp, updated_at: timestamp }
    if (path === '/api/v1/life/goals/8') data = { goal: { id: 8, title: '长期愿望', why: '', current_note: '', status: 'active', domain: '', created_at: timestamp, updated_at: timestamp }, entries: [{ ...recentFacts.goals[0], content: '重新评估下一步' }], events: [] }
    return route.fulfill({ contentType: 'application/json', body: JSON.stringify({ data }) })
  })
}

for (const width of [1920, 1440, 390]) {
  test(`首页轻量聚合真实时间与最近内容，${width}px 布局可用`, async ({ page }, info) => {
    await page.setViewportSize({ width, height: 960 })
    await installWorkspaceMocks(page, {}, { recent: recentFacts })
    await installRecentSourceMocks(page)
    const homeRequests: string[] = []
    page.on('request', request => {
      if (request.url().includes('/workspace/')) homeRequests.push(new URL(request.url()).pathname)
    })
    await page.goto('/')
    const rows = page.locator('.home-recent-row')
    await expect(rows).toHaveCount(3)
    await expect(rows.first()).toContainText('最近的生活经历')
    await expect(rows.nth(1)).toContainText('重新评估下一步')
    await expect(rows.last()).toContainText('发生 2026年9月1日')
    await expect(rows.first()).toHaveAttribute('href', '/life?event=12')
    await expect(rows.nth(1)).toHaveAttribute('href', '/life?view=goals&goal=8')
    await page.locator('.recent-section').scrollIntoViewIfNeeded()
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1)).toBe(true)
    expect(homeRequests.filter(path => path.endsWith('/home'))).toHaveLength(1)
    expect(homeRequests.filter(path => path.endsWith('/recent'))).toHaveLength(1)
    if (process.env.CAPTURE_VISUALS) {
      await page.evaluate(() => { window.scrollTo(0, 0); document.querySelector('.main-content')?.scrollTo(0, 0) })
      await expect(page.getByRole('textbox', { name: '记下一个想法，或一条链接' })).toBeInViewport()
      await page.screenshot({ path: info.outputPath(`home-v02-${width}.png`), fullPage: true })
    }
  })
}
test('最近内容直达生活详情', async ({ page }) => {
  await installWorkspaceMocks(page, {}, { recent: recentFacts })
  await installRecentSourceMocks(page)
  await page.goto('/')
  await page.getByRole('link', { name: /最近的生活经历/ }).click()
  // 生活页打开事件后会立刻从地址栏移除定位参数，弹窗本身仍然是入口。
  await expect(page).toHaveURL(/\/life$/)
  await expect(page.getByRole('dialog')).toContainText('原始生活事件')
})
test('次要模块慢或失败不阻塞首页，重试与部分错误保留其他来源', async ({ page }) => {
  let release!: () => void
  const recentGate = new Promise<void>(resolve => { release = resolve })
  await installWorkspaceMocks(page, {}, { recent: { ...recentFacts, library: [], errors: { library: '最近资料暂时无法读取。' } }, recentGate, failRecentTimes: 1 })
  await page.goto('/')
  await expect(page.locator('.today-section')).toBeVisible()
  await expect(page.locator('.recent-section')).toContainText('正在读取最近记录')
  release()
  await expect(page.locator('.recent-section')).toContainText('最近内容暂时无法读取')
  await page.getByRole('button', { name: '重试最近内容' }).click()
  await expect(page.locator('.home-recent-row')).toHaveCount(3)
  // 资料库已不是首页最近内容的来源，它的局部错误不再打扰首页。
  await expect(page.locator('.recent-section')).not.toContainText('最近资料暂时无法读取')
  await expect(page.locator('.today-section')).toBeVisible()
})
test('离开收集箱时确认未保存记录，继续编辑保留输入，放弃不创建条目', async ({ page }) => {
  const inbox = await installWorkspaceMocks(page)
  await page.goto('/')
  await page.getByRole('navigation', { name: '主要导航' }).getByRole('link', { name: '收集箱', exact: true }).click()
  await expect(page).toHaveURL(/\/inbox$/)
  await page.getByRole('button', { name: '快速记录', exact: true }).click()
  const capture = page.getByRole('dialog', { name: '快速记录', exact: true })
  await capture.getByRole('textbox').fill('导航时不要丢失')
  await page.evaluate(() => history.back())
  await expect(page.getByText('放弃未保存的记录？', { exact: true })).toBeVisible()
  await page.getByRole('button', { name: '继续编辑', exact: true }).click()
  await expect(page.getByRole('button', { name: '继续编辑', exact: true })).toHaveCount(0)
  await expect(page).toHaveURL(/\/inbox$/)
  await expect(capture.getByRole('textbox')).toHaveValue('导航时不要丢失')
  await page.evaluate(() => history.back())
  await page.getByRole('button', { name: '放弃记录', exact: true }).click()
  await expect(page).toHaveURL(/\/$/)
  expect(inbox).toHaveLength(1)
})

for (const theme of ['light', 'dark'] as const) for (const width of [1920, 1440, 1280, 1180, 1024, 390]) {
  test(`Prismatic B ${theme} at ${width}px`, async ({ page }, info) => {
    await page.setViewportSize({ width, height: 1080 })
    await page.addInitScript(theme => localStorage.setItem('learnos-theme', theme), theme)
    const focusTask = { ...task, title: '完成个人知识库首页', description: '整理导航与内容层级，让每条记录都有去处。' }
    const learning: WorkspaceLearningItem = { course_id: 21, course_name: '认知科学', unit_title: '认知偏差', lesson_id: 22, lesson_title: '为什么我们会高估自己的判断？', core_question: '从真实判断中识别直觉与证据，重新审视自己的结论。', current_level: 'understand', cognitive_status: 'stable', last_learning_at: timestamp, has_current_lesson: true, updated_at: timestamp }
    await installWorkspaceMocks(page, {
      focus: { kind: 'task', title: focusTask.title, task_id: task.id, project_id: project.id, project_title: '个人知识库', status: 'next', priority: 'high' },
      projects: [{ ...project, title: '个人知识库', open_task_count: 4, done_task_count: 6 }, { ...project, id: 8, title: '阅读与写作', icon: '写', open_task_count: 5, done_task_count: 3 }, { ...project, id: 9, title: '城市漫游', icon: '城', open_task_count: 3, done_task_count: 2 }],
      learning: [learning],
      today: { ...emptyToday, doing: [{ ...task, id: 42, title: '阅读《思考，快与慢》', status: 'doing' }], due: [{ ...task, id: 43, title: '整理周末出行安排', due_date: '2026-09-29' }], next: [focusTask] },
    }, { recent: recentFacts })
    await installRecentSourceMocks(page)
    const errors: string[] = []
    page.on('pageerror', error => errors.push(error.message))
    await page.goto('/')
    await expect(page.locator('.home-section--skeleton')).toHaveCount(0)
    await expect(page.locator('.learning-section button')).toHaveCount(0)
    await expect(page.locator('.learning-card-entry')).toHaveAttribute('href', '/courses/21/learn')
    await expect(page.locator('.project-row__counts')).toHaveText(['6 / 10', '3 / 8', '2 / 5'])
    await expect(page.locator('.home-recent-row')).toHaveCount(3)
    await expect(page.locator('.sidebar')).toHaveCount(0)
    await expect(page.locator('.home-light-field')).toHaveCount(1)
    await expect(page.locator('.home-light-field')).toHaveAttribute('aria-hidden', 'true')
    const rect = async (selector: string) => (await page.locator(selector).boundingBox())!
    const projects = await rect('.projects-section'), today = await rect('.today-section'), capture = await rect('.capture-section'), lesson = await rect('.learning-section'), recent = await rect('.recent-section')
    if (width >= 1180) {
      await expect(page.getByRole('navigation', { name: '主要导航' })).toBeVisible()
      const nav = await rect('.home-topnav')
      const bar = await rect('.home-topbar')
      expect(Math.abs(nav.x + nav.width / 2 - bar.x - bar.width / 2)).toBeLessThan(2)
      const actions = await rect('.home-header-actions')
      expect(nav.x + nav.width).toBeLessThanOrEqual(actions.x)
    } else {
      await expect(page.getByLabel('打开导航')).toBeVisible()
    }
    // 焦点卡已下线；跨栏顺序不再是契约，只守住今日计划在「正在推进」之上。
    expect(today.y).toBeLessThan(projects.y)
    const material = await page.evaluate(() => {
      const elevated = ['.today-section--primary', '.learning-section', '.capture-entry'].map(s => document.querySelector(s)!)
      const frameless = ['.projects-section', '.recent-section'].map(s => document.querySelector(s)!)
      const elevatedStyles = elevated.map(el => getComputedStyle(el))
      const framelessStyles = frameless.map(el => getComputedStyle(el))
      return {
        opacity: [...elevatedStyles, ...framelessStyles].map(s => s.opacity),
        elevatedBgs: elevatedStyles.map(s => s.backgroundColor),
        elevatedShadows: elevatedStyles.map(s => s.boxShadow),
        elevatedBlurs: elevatedStyles.map(s => s.backdropFilter),
        framelessBgs: framelessStyles.map(s => s.backgroundColor),
        framelessShadows: framelessStyles.map(s => s.boxShadow),
        light: getComputedStyle(document.querySelector('.home-light-field')!, '::before').backgroundImage,
        pointer: getComputedStyle(document.querySelector('.home-light-field')!).pointerEvents,
        overflow: document.documentElement.scrollWidth > innerWidth,
        ambient: getComputedStyle(document.querySelector('.home-ambient-host')!).backgroundImage,
      }
    })
    expect(material.opacity.every(value => value === '1')).toBe(true)
    // 皮肤表面是半透明的：不再钉死旧纸面色，只要求抬起的卡片共用同一层表面且不是透明的。
    expect(new Set(material.elevatedBgs).size).toBe(1)
    expect(material.elevatedBgs.every(value => value !== 'rgba(0, 0, 0, 0)')).toBe(true)
    expect(material.elevatedShadows.every(value => value !== 'none')).toBe(true)
    // 磨砂强度跟随皮肤，同一套皮肤里三张卡片必须一致。
    expect(new Set(material.elevatedBlurs).size).toBe(1)
    expect(material.framelessBgs.every(value => value === 'rgba(0, 0, 0, 0)')).toBe(true)
    expect(material.framelessShadows.every(value => value === 'none')).toBe(true)
    expect(material.light).toBe('none')
    expect(material.pointer).toBe('none')
    expect(material.ambient).toBe('none')
    expect(material.overflow).toBe(false)
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await page.mouse.move(0, 0)
    await page.evaluate(() => window.scrollTo(0, 0))
    await page.screenshot({ path: info.outputPath(`selected-b-${theme}-${width}.png`), fullPage: true })
    await page.screenshot({ path: info.outputPath(`selected-b-${theme}-${width}-viewport.png`) })
    // Compare hierarchy with the decoration removed; content and geometry must survive.
    const noBacklight = await page.addStyleTag({ content: '.home-light-field { display: none !important; }' })
    await expect(page.locator('.today-section')).toBeVisible()
    expect(await rect('.today-section')).toEqual(today)
    await page.screenshot({ path: info.outputPath(`quiet-b-${theme}-${width}-no-backlight.png`) })
    await noBacklight.evaluate(element => element.parentNode?.removeChild(element))
    // The art layer must never block the real task/capture controls.
    await expect(page.getByRole('textbox', { name: '记下一个想法，或一条链接' })).toBeVisible()
    await expect(page.getByRole('button', { name: '保存到收集箱' })).toBeVisible()
    await page.goto('/explore/library')
    await expect(page).toHaveURL(/\/explore\/library$/)
    await expect(page.locator('.home-light-field')).toHaveCount(1)
    await expect(page.locator('.home-topbar')).toHaveCount(1)
    await expect(page.locator('.sidebar')).toHaveCount(0)
    expect(errors).toEqual([])
  })
}

test('工作区搜索只检索当前真实内容，支持方向键高亮、Escape 与键盘直达任务', async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 900 })
  await installWorkspaceMocks(page)
  await page.goto('/')
  const search = page.getByRole('combobox', { name: '搜索当前工作区' })
  await search.fill('看板')
  const results = page.getByRole('listbox', { name: '工作区搜索结果' })
  await expect(results).toContainText(task.title)
  await search.press('ArrowDown')
  await expect(search).toHaveAttribute('aria-activedescendant', /home-search-option-/)
  await expect(results.getByRole('option').first()).toHaveAttribute('aria-selected', 'true')
  await page.keyboard.press('Escape')
  await expect(page.locator('#home-search-results')).toHaveCount(0)
  await search.fill('不存在的内容')
  await expect(page.getByRole('status')).toContainText('当前工作区没有匹配内容')
  await search.fill('看板')
  await page.keyboard.press('Enter')
  await expect(page).toHaveURL(/\/projects\?project=7&view=board/)
  await expect(page.getByRole('dialog', { name: '任务详情' })).toBeVisible()
})

for (const theme of ['light', 'dark'] as const) for (const width of [1920, 1440, 1024, 390]) for (const count of [0, 1]) {
  test(`Home content density ${theme} ${width}px ${count} projects`, async ({ page }, info) => {
    await page.setViewportSize({ width, height: 900 })
    await page.addInitScript(theme => localStorage.setItem('learnos-theme', theme), theme)
    await installWorkspaceMocks(page, { projects: count ? [{ ...project, title: '把分散的个人攻略和实际生活经验整理成能够长期查阅的知识专题', description: '整理下一篇攻略，保留自己的实测结论。' }] : [], learning: [] })
    await page.goto('/')
    const projects = page.locator('.projects-section')
    await expect(projects).toBeVisible()
    await expect(page.locator('.project-row')).toHaveCount(count)
    const box = (await projects.boundingBox())!
    // Keep the compact empty-state floor that stabilizes scene switching.
    expect(box.height).toBeLessThanOrEqual(320)
    if (count) {
      await expect(projects).toContainText('整理下一篇攻略')
      const title = await page.locator('.project-row__text strong').boundingBox()
      const arrow = await page.locator('.project-row__arrow').boundingBox()
      expect(arrow!.x - (title!.x + title!.width)).toBeLessThanOrEqual(9)
      await page.screenshot({ path: info.outputPath(`density-${theme}-${width}-${count}.png`), fullPage: true })
      const row = page.locator('.project-row')
      await row.scrollIntoViewIfNeeded()
      await row.click()
      await expect(page).toHaveURL(/\/projects\?project=7/)
    } else {
      await expect(projects).toContainText('还没有进行中的项目')
      await expect(page.locator('.learning-section')).toContainText('还没有学习位置')
      expect(await page.locator('.recent-section').count()).toBe(0)
      await page.screenshot({ path: info.outputPath(`density-${theme}-${width}-${count}.png`), fullPage: true })
      const viewProjects = projects.getByRole('button', { name: '查看项目', exact: true })
      await viewProjects.scrollIntoViewIfNeeded()
      await viewProjects.click()
      await expect(page).toHaveURL(/\/projects\?view=list/)
    }
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1)).toBe(true)
  })
}

for (const theme of ['light', 'dark'] as const) {
  test(`Home final details ${theme}: icon fallback and grouped counts`, async ({ page }, info) => {
    await page.setViewportSize({ width: 1440, height: 900 })
    await page.addInitScript(theme => localStorage.setItem('learnos-theme', theme), theme)
    // Real API boundaries can contain null/missing icons despite the legacy TS string type.
    const projects = [
      { title: '空白图标', icon: '  ' }, { title: '未设置图标', icon: null },
      { title: '圆点占位', icon: '·' }, { title: '保留原图', icon: '🎮' }, { title: '🍳 我的菜谱', icon: undefined },
    ].map((item, index) => ({ ...project, ...item, id: index + 10 } as unknown as Project))
    await installWorkspaceMocks(page, {
      projects,
      today: { ...emptyToday, doing: [{ ...task, id: 44, status: 'doing' }], due: [{ ...task, id: 42, due_date: '2026-09-28' }], next: [task, { ...task, id: 43 }] },
    })
    await page.goto('/')
    await expect(page.locator('.project-row__accent')).toHaveText(['空', '未', '圆', '🎮', '🍳'])
    await expect(page.locator('.plan-summary')).toHaveText('已安排 0 项')
    await expect(page.locator('.daily-plan > .plan-task')).toHaveCount(0)
    await page.screenshot({ path: info.outputPath(`details-${theme}.png`), fullPage: true })
  })
}

test.describe('Home border continuity', () => {
  test.use({ deviceScaleFactor: 2 })
  for (const theme of ['light', 'dark'] as const) {
    test(`complete base outlines in ${theme}`, async ({ page }, info) => {
      await page.setViewportSize({ width: 1440, height: 1000 })
      await page.addInitScript(theme => localStorage.setItem('learnos-theme', theme), theme)
      const learning: WorkspaceLearningItem = {
        course_id: 21, course_name: '认知科学', unit_title: '认知偏差', lesson_id: 22,
        lesson_title: '为什么我们会高估自己的判断？', core_question: '从真实判断中识别直觉与证据。',
        current_level: 'understand', cognitive_status: 'stable', last_learning_at: timestamp,
        has_current_lesson: true, updated_at: timestamp,
      }
      await installWorkspaceMocks(page, { learning: [learning] }, { recent: recentFacts })
      await installRecentSourceMocks(page)
      await page.goto('/')
      await expect(page.locator('.home-recent-row')).toHaveCount(3)
      await page.emulateMedia({ reducedMotion: 'reduce' })
      const expectedCards: [string, string][] = [
        ['.learning-section', '18px'],
        ['.capture-entry', '18px'],
        ['.project-row', '16px'],
      ]
      for (const [selector, radius] of expectedCards) {
        const card = page.locator(selector).first()
        await card.scrollIntoViewIfNeeded()
        await page.mouse.move(0, 0)
        const base = await card.evaluate(el => {
          const s = getComputedStyle(el)
          return {
            colors: [s.borderTopColor, s.borderRightColor, s.borderBottomColor, s.borderLeftColor],
            widths: [s.borderTopWidth, s.borderRightWidth, s.borderBottomWidth, s.borderLeftWidth],
            radii: [s.borderTopLeftRadius, s.borderTopRightRadius, s.borderBottomRightRadius, s.borderBottomLeftRadius],
            opacity: s.opacity, outline: s.outlineStyle,
          }
        })
        expect(new Set(base.colors).size).toBe(1)
        expect(base.colors[0]).not.toBe('rgba(0, 0, 0, 0)')
        expect(base.widths).toEqual(['1px', '1px', '1px', '1px'])
        expect(base.radii).toEqual([radius, radius, radius, radius])
        expect(base.opacity).toBe('1')
        expect(base.outline).toBe('none')
        expect(await card.evaluate(el => getComputedStyle(el).backgroundImage)).toBe('none')
        const bounds = (await card.boundingBox())!
        const name = selector.slice(1)
        await card.screenshot({ path: info.outputPath(`border-${theme}-${name}-default-2x.png`) })
        await card.hover()
        await expect.poll(() => card.evaluate(el => getComputedStyle(el).borderTopColor)).not.toBe(base.colors[0])
        expect(await card.boundingBox()).toEqual(bounds)
        expect(await card.evaluate(el => getComputedStyle(el).borderBottomColor)).toBe(await card.evaluate(el => getComputedStyle(el).borderTopColor))
        await card.screenshot({ path: info.outputPath(`border-${theme}-${name}-hover-2x.png`) })
      }
      await expect(page.locator('.home-light-field')).toHaveCount(1)
      expect(await page.locator('.home-light-field').evaluate(el => getComputedStyle(el).pointerEvents)).toBe('none')
      await page.mouse.move(0, 0)
      await page.evaluate(() => window.scrollTo(0, 0))
      await page.screenshot({ path: info.outputPath(`border-${theme}-page.png`) })
      await expect(page.getByRole('textbox', { name: '记下一个想法，或一条链接' })).toBeVisible()
    })
  }
})


test('首页色系支持自定义、刷新保留、主题切换与恢复默认', async ({ page }, info) => {
  await page.setViewportSize({ width: 1440, height: 1080 })
  await installWorkspaceMocks(page)
  await page.goto('/')
  async function openAppearance() {
    await page.getByRole('button', { name: '个人空间菜单' }).click()
    await page.getByRole('menuitem', { name: '外观设置', exact: true }).click()
    await expect(page.getByRole('dialog', { name: '外观设置' })).toBeVisible()
  }
  await openAppearance()
  const dialog = page.getByRole('dialog', { name: '外观设置' })
  await dialog.getByRole('button', { name: '流体玻璃' }).click()
  await dialog.getByRole('button', { name: '梅紫色系', exact: true }).click()
  await expect(page.locator('html')).toHaveAttribute('data-home-accent', 'custom')
  await expect(dialog.getByRole('button', { name: '梅紫色系' })).toHaveAttribute('aria-pressed', 'true')
  await expect(page.locator('html')).toHaveCSS('--home-primary', '#6b3fa0')
  await page.screenshot({ path: info.outputPath('appearance-desktop.png') })
  await dialog.getByRole('button', { name: '完成', exact: true }).click()
  await page.reload()
  await expect(page.locator('html')).toHaveCSS('--home-primary', '#6b3fa0')
  await openAppearance()
  await dialog.getByLabel('自定义界面颜色').fill('#ffff00')
  await expect(page.locator('html')).toHaveCSS('--home-user-foreground', '#000000')
  await dialog.getByRole('button', { name: '霓虹电路' }).click()
  await expect(page.locator('html')).toHaveAttribute('data-skin', 'neon')
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark')
  await expect(page.locator('html')).toHaveCSS('--home-primary', '#ffff00')
  await page.setViewportSize({ width: 390, height: 844 })
  await expect.poll(() => page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
  await page.screenshot({ path: info.outputPath('appearance-mobile.png') })
  await dialog.getByRole('button', { name: '恢复默认色系' }).click()
  await expect(page.locator('html')).not.toHaveAttribute('data-home-accent')
  // 恢复默认色系后回到当前皮肤（霓虹电路）的强调色。
  await expect(page.locator('html')).toHaveCSS('--home-primary', '#3ef0e0')
  await dialog.getByRole('button', { name: '完成', exact: true }).click()
  await page.reload()
  await expect(page.locator('html')).not.toHaveAttribute('data-home-accent')
  await openAppearance()
  await expect(dialog.getByRole('button', { name: '默认色系', exact: true })).toHaveAttribute('aria-pressed', 'true')
})


test('损坏的色系偏好回退默认', async ({ page }) => {
  await page.addInitScript(() => localStorage.setItem('learnos-home-accent', '#bad;display:none'))
  await installWorkspaceMocks(page)
  await page.goto('/')
  await expect(page.getByRole('heading', { name: '今天，按自己的节奏' })).toBeVisible()
  await expect(page.locator('html')).not.toHaveAttribute('data-home-accent')})

test('普通用户可调色，存储不可用时仍即时生效并提示', async ({ page }) => {
  await page.addInitScript(() => {
    const original = Storage.prototype.setItem
    Storage.prototype.setItem = function(key, value) {
      if (key === 'learnos-home-accent') throw new DOMException('Unavailable', 'QuotaExceededError')
      original.call(this, key, value)
    }
  })
  await installWorkspaceMocks(page)
  await page.route('**/api/v1/auth/me', route => route.fulfill({ json: { data: { id: 1, username: 'reader', role: 'user', status: 'active' } } }))
  await page.goto('/')
  await page.getByRole('button', { name: '个人空间菜单' }).click()
  await page.getByRole('menuitem', { name: '外观设置', exact: true }).click()
  const dialog = page.getByRole('dialog', { name: '外观设置' })
  await dialog.getByRole('button', { name: '深蓝色系', exact: true }).click()
  await expect(page.locator('html')).toHaveCSS('--home-primary', '#1f4a7c')
  await expect(dialog.getByRole('status')).toContainText('未允许保存')
})

test('今日计划区分工作与生活数量', async ({ page }) => {
  const workTask: PlanningTask = { ...task, id: 71, title: '工作安排', plan_date: '2026-09-29', project_title: project.title, effective_context: 'work' }
  const lifeTask: PlanningTask = { ...task, id: 72, title: '生活安排', plan_date: '2026-09-29', project_title: '城市漫游计划', effective_context: 'life' }
  await installWorkspaceMocks(page, { planning: { ...emptyPlanning, items: [workTask, lifeTask], summary: { ...emptyPlanning.summary, planned: 2, total: 2 } } })
  await page.goto('/')
  await expect(page.locator('.plan-summary')).toHaveText('已安排 2 项（工作 1 项、生活 1 项）')
  const rows = page.locator('.daily-plan > .plan-task')
  await expect(rows).toHaveCount(2)
  await expect(rows.nth(0)).toContainText('工作')
  await expect(rows.nth(1)).toContainText('生活')
})


test('右栏的快速记录支持直接输入保存且不弹窗', async ({ page }) => {
  const inbox = await installWorkspaceMocks(page, {}, { failCreateTimes: 1 })
  await page.goto('/')
  const section = page.locator('.home-right-lane .capture-section')
  await expect(section).toBeVisible()
  const input = section.getByRole('textbox', { name: '记下一个想法，或一条链接' })
  await expect(input).toBeVisible()
  const submit = section.getByRole('button', { name: '保存到收集箱' })
  await expect(submit).toBeDisabled()

  // Failed write keeps input text and shows error inline without opening a dialog.
  await input.fill('需要保留的记录')
  await expect(submit).toBeEnabled()
  await input.press('Enter')
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await expect(section.getByRole('alert')).toContainText('请检查收集内容')
  await expect(input).toHaveValue('需要保留的记录')

  // Retrying via Enter saves, clears draft, and refreshes inbox count.
  await input.press('Enter')
  await expect(page.getByRole('dialog')).toHaveCount(0)
  const toast = page.locator('.el-message').last()
  await expect(toast).toContainText('已保存到收集箱')
  await expect(toast).toHaveCSS('top', '76px')
  const toastBox = (await toast.boundingBox())!
  const topbarBox = (await page.locator('.home-topbar').boundingBox())!
  expect(toastBox.y).toBeGreaterThanOrEqual(topbarBox.y + topbarBox.height)
  await expect(input).toHaveValue('')
  await expect(section.getByRole('link', { name: '收集箱 · 2 条 →', exact: true })).toBeVisible()
  expect(inbox[0]?.content).toBe('需要保留的记录')

  // Shift+Enter inserts newline without submitting; submitting via + saves URL.
  await input.click()
  await input.type('https://example.com/note')
  await input.press('Shift+Enter')
  await input.type('第二行说明')
  await expect(input).toHaveValue('https://example.com/note\n第二行说明')
  await submit.click()
  await expect(input).toHaveValue('')
  await expect(section.getByRole('link', { name: '收集箱 · 3 条 →', exact: true })).toBeVisible()
})

test('全局学习与最近内容固定在右栏且顺序稳定', async ({ page }) => {
  const learning: WorkspaceLearningItem = {
    course_id: 21, course_name: '认知科学', unit_title: '认知偏差', lesson_id: 22,
    lesson_title: '为什么我们会高估自己的判断？', core_question: '从真实判断中识别直觉与证据。',
    current_level: 'understand', cognitive_status: 'stable', last_learning_at: timestamp,
    has_current_lesson: true, updated_at: timestamp,
  }
  await installWorkspaceMocks(page, { learning: [learning] }, { recent: recentFacts })
  await installRecentSourceMocks(page)
  await page.goto('/')
  const learningSection = page.locator('.home-right-lane .learning-section')
  const recentSection = page.locator('.home-right-lane .recent-section')
  await expect(learningSection).toBeVisible()
  await expect(recentSection).toBeVisible()
  await expect(page.locator('.home-left-lane .learning-section')).toHaveCount(0)
  await expect(page.locator('.home-left-lane .recent-section')).toHaveCount(0)
  const learningBox = (await learningSection.boundingBox())!
  const recentBox = (await recentSection.boundingBox())!
  expect(learningBox.y).toBeLessThan(recentBox.y)
})
