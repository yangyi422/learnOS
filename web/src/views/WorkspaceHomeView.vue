<template>
  <PageShell class="workspace-home" :class="{ 'workspace-home--mobile-capture': showMobileCapture }" variant="wide">
    <PageHeader title="今天，按自己的节奏" :description="dateLabel" />

    <Teleport to="#home-header-actions" defer>
      <form class="home-search" role="search" @submit.prevent="openActiveSearchResult" @focusout="leaveSearch">
        <WorkspaceIcon name="search" />
        <input
          v-model="homeSearch"
          type="search"
          role="combobox"
          aria-autocomplete="list"
          aria-label="搜索当前工作区"
          placeholder="搜索工作区"
          aria-controls="home-search-results"
          :aria-expanded="searchListOpen"
          :aria-activedescendant="activeSearchId"
          autocomplete="off"
          @focus="searchFocused = true"
          @input="searchFocused = true"
          @keydown.down.prevent="moveSearch(1)"
          @keydown.up.prevent="moveSearch(-1)"
          @keydown.enter="onSearchEnter"
          @keydown.esc.prevent="searchFocused = false"
        >
        <div v-if="searchListOpen" id="home-search-results" class="home-search__results">
          <ul v-if="searchResults.length" role="listbox" aria-label="工作区搜索结果">
            <li
              v-for="(item, index) in searchResults"
              :id="`home-search-option-${item.key}`"
              :key="item.key"
              role="option"
              :aria-selected="index === activeSearchIndex"
              :class="{ 'is-active': index === activeSearchIndex }"
              @mousedown.prevent="openSearchResult(item)"
            ><span>{{ item.title }}</span><small>{{ item.group }}</small></li>
          </ul>
          <p v-else role="status">当前工作区没有匹配内容</p>
        </div>
      </form>
    </Teleport>

    <p v-if="loadError && home" class="workspace-home__refresh-error" role="status">
      工作区更新失败，仍显示上次内容。{{ loadError }}
      <button class="inline-action" type="button" @click="load">重试</button>
    </p>

    <div v-if="loading && !home" class="workspace-home__grid workspace-home__grid--loading" aria-label="正在整理工作区" aria-busy="true">
      <p v-if="slowLoad" class="home-slow-hint" role="status">仍在加载…如果长时间没有内容，请检查网络后重试。</p>
      <div class="home-left-lane">
        <section class="home-section home-section--skeleton today-section today-section--primary" aria-label="今日计划正在加载"><el-skeleton animated :rows="4" /></section>
        <section class="home-section home-section--skeleton projects-section" aria-label="项目正在加载"><el-skeleton animated :rows="3" /></section>
      </div>
      <div class="home-right-lane">
        <section class="home-section home-section--skeleton capture-section" aria-label="快速记录正在加载"><el-skeleton animated :rows="1" /></section>
        <section class="home-section home-section--skeleton learning-section" aria-label="学习位置正在加载"><el-skeleton animated :rows="2" /></section>
        <section class="home-section home-section--skeleton recent-section" aria-label="最近内容正在加载"><el-skeleton animated :rows="3" /></section>
      </div>
    </div>

    <div v-else-if="!home && loadError" class="workspace-home__fatal-error" role="alert">
      <EmptyState title="工作区暂时无法加载" :description="loadError" action-label="重试" @action="load" />
    </div>

    <div v-else-if="home" class="workspace-home__grid" :aria-busy="refreshing">
      <div class="home-left-lane">
        <section class="home-section today-section today-section--primary" aria-labelledby="today-title">
          <DailyPlanPanel :planning="home.planning" :date="currentDate" context="all" :loading="loading" :error="home.errors.planning" @open="openTask" @refresh="load" />
        </section>

        <section class="home-section projects-section" aria-labelledby="projects-title">
          <SectionHeader title="正在推进" id="projects-title">
            <template #actions>
              <span v-if="home.projects.length" class="section-count">{{ home.projects.length }} 个项目</span>
              <el-button text @click="router.push('/projects?view=list')">项目列表 →</el-button>
            </template>
          </SectionHeader>
          <div v-if="home.errors.projects" class="module-error" role="alert">
            <span>{{ home.errors.projects }}</span>
            <button class="inline-action" type="button" @click="load">重试</button>
          </div>
          <div v-else-if="home.projects.length" class="home-project-grid">
            <button
              v-for="project in home.projects.slice(0, 5)"
              :key="project.id"
              class="project-row"
              type="button"
              :aria-label="project.title + '，打开项目看板'"
              @click="openProject(project.id)"
            >
              <span class="project-row__accent" :style="{ color: project.accent || undefined, borderColor: project.accent || undefined }">{{ projectIcon(project) }}</span>
              <span class="project-row__text">
                <span class="project-row__heading"><strong>{{ project.title }}</strong><span class="project-row__arrow" aria-hidden="true">→</span></span>
                <small v-if="project.description">{{ project.description }}</small>
                <span v-if="projectTaskTotal(project)" class="project-row__progress-line">
                  <span class="project-row__progress" aria-hidden="true"><i :style="{ width: Math.min(100, project.done_task_count / projectTaskTotal(project) * 100) + '%' }" /></span>
                  <small class="project-row__counts" :title="'已完成 ' + project.done_task_count + ' 项，共 ' + projectTaskTotal(project) + ' 项任务'">{{ project.done_task_count }} / {{ projectTaskTotal(project) }}</small>
                </span>
              </span>
            </button>
          </div>
          <EmptyState
            v-else
            title="还没有进行中的项目"
            description="创建项目后，正在推进的任务会集中显示在这里。"
            action-label="查看项目"
            @action="router.push('/projects?view=list')"
          />
        </section>
      </div>

      <div class="home-right-lane">
        <section class="home-section capture-section" aria-label="快速记录">
          <div class="capture-section__bar">
            <RouterLink class="capture-inbox-link" to="/inbox">
              {{ home.errors.inbox ? '收集箱 →' : `收集箱 · ${home.inbox?.count ?? 0} 条 →` }}
            </RouterLink>
          </div>
          <form class="capture-entry" @submit.prevent="submitInlineCapture" @click="focusInlineCapture">
            <textarea
              ref="inlineCaptureInput"
              v-model="inlineCaptureContent"
              class="capture-entry__input"
              rows="1"
              maxlength="10000"
              :disabled="inlineCaptureSaving"
              aria-label="记下一个想法，或一条链接"
              placeholder="记下一个想法，或一条链接…"
              @keydown="inlineCaptureKeydown"
              @input="onInlineCaptureInput"
            />
            <button
              type="submit"
              class="capture-entry__submit"
              :disabled="inlineCaptureSaving || !inlineCaptureContent.trim()"
              :aria-busy="inlineCaptureSaving"
              aria-label="保存到收集箱"
              @click.stop
            ><span aria-hidden="true">{{ inlineCaptureSaving ? '…' : '+' }}</span></button>
          </form>
          <p v-if="inlineCaptureError" class="capture-entry__error" role="alert">{{ inlineCaptureError }}</p>
        </section>

        <CheckinHeatmap />

        <section v-if="learningVisible" class="home-section learning-section learning-section--compact" aria-labelledby="learning-title">
          <WorkspaceIcon name="courses" class="home-section__icon" />
          <SectionHeader title="继续学习" id="learning-title" />
          <div v-if="home.errors.learning" class="module-error" role="alert">
            <span>{{ home.errors.learning }}</span>
            <button class="inline-action" type="button" @click="load">重试</button>
          </div>
          <div v-else-if="home.learning[0]" class="learning-row">
            <span class="learning-row__text">
              <small class="learning-row__course">{{ home.learning[0].course_name }}</small>
              <strong>{{ home.learning[0].lesson_title || '选择下一段学习' }}</strong>
              <small class="learning-row__summary" :title="home.learning[0].core_question || home.learning[0].unit_title">{{ home.learning[0].core_question || home.learning[0].unit_title || (home.learning[0].has_current_lesson ? '当前学习单元' : '从知识地图选择一个主题') }}</small>
              <span class="learning-row__meta">
                <small class="learning-row__level">{{ levelLabel(home.learning[0].current_level) }} · {{ cognitiveStatusLabel(home.learning[0].cognitive_status) }}</small>
              </span>
            </span>
          </div>
          <EmptyState
            v-else
            title="还没有学习位置"
            description="创建一个学习领域后，这里会记住你最近学到哪里。"
            action-label="开始一个学习领域"
            @action="router.push('/domains/new')"
          />
          <RouterLink v-if="!home.errors.learning && home.learning[0]" :to="learningTarget(home.learning[0])" class="home-card-entry learning-card-entry" :aria-label="(home.learning[0].has_current_lesson ? '继续学习：' : '打开知识地图：') + (home.learning[0].lesson_title || home.learning[0].course_name)"><span aria-hidden="true">↗</span></RouterLink>
        </section>

        <section v-if="calendarReminders.length" class="home-section calendar-reminder-section" aria-labelledby="calendar-reminder-title">
          <SectionHeader title="近期日历提醒" id="calendar-reminder-title">
            <template #actions>
              <RouterLink class="capture-inbox-link" to="/life?view=calendar">生活日历 →</RouterLink>
            </template>
          </SectionHeader>
          <div class="calendar-reminder-list">
            <RouterLink
              v-for="rem in calendarReminders.slice(0, 4)"
              :key="rem.key"
              to="/life?view=calendar"
              class="calendar-reminder-item"
            >
              <span class="calendar-reminder-dot" :class="`is-${rem.kind}`" aria-hidden="true" />
              <span class="calendar-reminder-copy">
                <strong>{{ rem.title }}</strong>
                <small>{{ rem.subtitle }}</small>
              </span>
              <span class="home-muted" aria-hidden="true">→</span>
            </RouterLink>
          </div>
        </section>

        <section v-if="recentVisible" class="home-section recent-section" aria-labelledby="recent-title">
          <SectionHeader title="最近留下的" id="recent-title">
            <template #actions>
              <span v-if="recentItems.length" class="section-count">{{ recentItems.length }} 条</span>
            </template>
          </SectionHeader>
          <p v-if="recentLoading && !recent" class="home-muted" role="status">正在读取最近记录…</p>
          <div v-if="recentItems.length" class="home-recent-grid">
            <RouterLink v-for="item in recentItems" :key="item.key" :to="item.to" class="home-recent-row" :title="item.title">
              <span class="home-recent-icon" aria-hidden="true"><WorkspaceIcon name="life" /></span>
              <span class="home-recent-copy"><strong>{{ item.title }}</strong><small><span>{{ item.source }}</span><span class="home-recent-date">{{ item.dateLabel }}</span></small></span>
              <span class="home-muted" aria-hidden="true">→</span>
            </RouterLink>
          </div>
          <p v-if="recentError || recentProblems.length" class="module-error" role="status">
            <span>{{ recentError || recentProblems.join(' ') }}</span>
            <button class="inline-action" type="button" @click="loadRecent">重试最近内容</button>
          </p>
        </section>
      </div>
    </div>

    <MobileHomeCapture
      v-if="showMobileCapture"
      ref="mobileCapture"
      v-model="inlineCaptureContent"
      :saving="inlineCaptureSaving"
      :error="inlineCaptureError"
      @update:model-value="resetCaptureFeedback"
      @submit="submitInlineCapture"
      @closed="resizeInlineCapture"
    />
  </PageShell>
</template>

<script setup lang="ts">
import DailyPlanPanel from '@/components/workspace/DailyPlanPanel.vue'
import CheckinHeatmap from '@/components/workspace/CheckinHeatmap.vue'
import MobileHomeCapture from '@/components/workspace/MobileHomeCapture.vue'
import { subscribeTaskChanges } from '@/task-changes'
import PageShell from '@/components/PageShell.vue'
import WorkspaceIcon from '@/components/WorkspaceIcon.vue'
import { computed, onMounted, onBeforeUnmount, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { APIRequestError } from '@/api/http'
import { createInboxItem, type InboxItem } from '@/api/inbox'
import { ElMessage } from 'element-plus'
import type { Project, ProjectTask } from '@/api/projects'
import { getWorkspaceHome, getWorkspaceRecent, type WorkspaceRecent, type WorkspaceHome, type WorkspaceLearningItem } from '@/api/workspace'
import EmptyState from '@/components/EmptyState.vue'
import PageHeader from '@/components/PageHeader.vue'
import SectionHeader from '@/components/SectionHeader.vue'
import { domainLabel } from '@/api/life'
import { getLifeCalendarReminders, type CalendarReminder } from '@/api/lifeCalendar'
import { isDesktopShell } from '@/shell'

const router = useRouter()
const showMobileCapture = !isDesktopShell()
const mobileCapture = ref<InstanceType<typeof MobileHomeCapture> | null>(null)
const currentDate = ref(localDate())
const home = ref<WorkspaceHome | null>(null)
// `loading` 只表示「还没有任何数据可显示」；后台重查走 `refreshing`。
// 否则 window focus / visibilitychange / task-changes 触发的重查会让 DailyPlanPanel
// 把全部任务操作置为禁用，perform() 还会静默丢弃用户在这期间发起的写入。
const loading = ref(true)
const refreshing = ref(false)
const slowLoad = ref(false)
let slowTimer: ReturnType<typeof setTimeout> | undefined
const HOME_LOAD_TIMEOUT_MS = 20_000
const SLOW_HINT_MS = 6_000
const loadError = ref('')
const inlineCaptureInput = ref<HTMLTextAreaElement | null>(null)
const inlineCaptureContent = ref('')
const inlineCaptureSaving = ref(false)
const inlineCaptureError = ref('')
const inlineCaptureKey = ref('')
const homeSearch = ref(''), searchFocused = ref(false), activeSearchIndex = ref(-1)
const searchListOpen = computed(() => searchFocused.value && !!homeSearch.value.trim())
interface HomeSearchResult { key: string; title: string; group: string; open: () => void }
const recent = ref<WorkspaceRecent | null>(null)
const recentLoading = ref(true), recentError = ref('')
const calendarReminders = ref<CalendarReminder[]>([])
const recentProblems = computed(() => {
  const errors = recent.value?.errors ?? {}
  return Object.entries(errors)
    .filter(([key]) => key !== 'library')
    .map(([, value]) => value)
    .filter(Boolean)
})
const recentItems = computed(() => {
  const facts = recent.value
  if (!facts) return []
  // Calendar dates are interpreted at local midnight, never as UTC timestamps.
  const occurrence = (date: string) => new Date(date + 'T00:00:00').getTime()
  const events = (facts.events ?? []).map(item => ({
    key: 'event-' + item.id, title: item.title, source: '生活' + (domainLabel(item.primary_domain) ? ' · ' + domainLabel(item.primary_domain) : ''),
    dateLabel: '发生 ' + formatShortDate(item.occurred_on), sort: occurrence(item.occurred_on),
    to: { path: '/life', query: { event: String(item.id) } },
  }))
  const goals = (facts.goals ?? []).map(item => ({
    key: 'goal-' + item.id, title: item.content || '阶段变化', source: '长期目标 · ' + item.goal_title,
    dateLabel: '变化 ' + formatShortDate(item.occurred_on), sort: occurrence(item.occurred_on),
    to: { path: '/life', query: { view: 'goals', goal: String(item.goal_id) } },
  }))
  return [...events, ...goals].sort((a, b) => b.sort - a.sort || a.key.localeCompare(b.key)).slice(0, 6)
})

let homeRequest: AbortController | undefined, recentRequest: AbortController | undefined, reminderRequest: AbortController | undefined
let disposed = false
const dateLabel = computed(() => new Intl.DateTimeFormat('zh-CN', { year: 'numeric', month: 'long', day: 'numeric', weekday: 'long' }).format(new Date(currentDate.value + 'T12:00:00')))

function projectIcon(project: Pick<Project, 'title'> & { icon?: string | null }) {
  const icon = project.icon?.trim()
  return icon && !/^[·•.。∙⋅…]+$/u.test(icon) ? icon : Array.from(project.title.trim())[0] || '项'
}

const recentVisible = computed(() => recentItems.value.length > 0 || recentLoading.value || !!recentError.value || recentProblems.value.length > 0)
const learningVisible = computed(() => (home.value?.learning.length ?? 0) > 0 || !!home.value?.errors.learning || (!recentVisible.value && !recentLoading.value && !recentError.value))

function projectTaskTotal(project: Project) { return Math.max(0, project.open_task_count + project.done_task_count) }
const searchResults = computed<HomeSearchResult[]>(() => {
  const query = homeSearch.value.trim().toLocaleLowerCase()
  if (!query || !home.value) return []
  const entries: HomeSearchResult[] = []
  const tasks = [...(home.value.planning?.items ?? []), ...(home.value.planning?.due_today ?? []), ...(home.value.planning?.overdue ?? []), ...(home.value.planning?.previous_plan ?? []), ...(home.value.today?.doing ?? []), ...(home.value.today?.due ?? []), ...(home.value.today?.next ?? [])]
  for (const task of new Map(tasks.map(task => [task.id, task])).values()) {
    entries.push({ key: 'task-' + task.id, title: task.title, group: '任务', open: () => openTask(task) })
  }
  for (const project of home.value.projects) entries.push({ key: 'project-' + project.id, title: project.title, group: '项目', open: () => openProject(project.id) })
  for (const item of home.value.learning) entries.push({ key: 'learning-' + item.course_id, title: item.course_name + '：' + (item.lesson_title || item.unit_title), group: '学习', open: () => openLearning(item) })
  for (const item of recentItems.value) entries.push({ key: item.key, title: item.title, group: '最近记录', open: () => { void router.push(item.to) } })
  return entries.filter(item => item.title.toLocaleLowerCase().includes(query)).slice(0, 8)
})
const activeSearchId = computed(() => {
  const item = searchResults.value[activeSearchIndex.value]
  return item ? `home-search-option-${item.key}` : undefined
})
watch([homeSearch, searchResults], () => { activeSearchIndex.value = -1 })
function openSearchResult(item?: HomeSearchResult) { if (item) { searchFocused.value = false; activeSearchIndex.value = -1; item.open() } }
function moveSearch(delta: number) {
  const total = searchResults.value.length
  if (!total) return
  searchFocused.value = true
  const current = activeSearchIndex.value
  // 还没有高亮项时：↓ 落到第一项，↑ 落到最后一项。
  activeSearchIndex.value = current < 0
    ? (delta > 0 ? 0 : total - 1)
    : (current + delta + total) % total
}
function openActiveSearchResult() { openSearchResult(searchResults.value[activeSearchIndex.value] ?? searchResults.value[0]) }
function onSearchEnter(event: KeyboardEvent) {
  // 输入法组字期间的 Enter 属于输入法，不属于搜索。
  if (event.isComposing || event.keyCode === 229) return
  event.preventDefault()
  openActiveSearchResult()
}
function leaveSearch(event: FocusEvent) {
  if (!(event.relatedTarget instanceof Node) || !(event.currentTarget as HTMLElement).contains(event.relatedTarget)) searchFocused.value = false
}
function localDate() {
  const date = new Date()
  return date.getFullYear() + '-' + String(date.getMonth() + 1).padStart(2, '0') + '-' + String(date.getDate()).padStart(2, '0')
}
function levelLabel(level: string) {
  return ({ unseen: '未接触', exposed: '初见', recognize: '识别', understand: '理解', apply: '应用', transfer: '迁移' } as Record<string, string>)[level] ?? '未接触'
}
function cognitiveStatusLabel(status?: string) {
  return ({ unknown: '尚无证据', developing: '发展中', stable: '稳定', needs_review: '待复核' } as Record<string, string>)[status ?? ''] ?? '尚无证据'
}
function formatShortDate(value: string) {
  const [year, month, day] = value.split('-')
  return year + '年' + Number(month) + '月' + Number(day) + '日'
}
function safeMessage(reason: unknown, fallback: string) {
  return reason instanceof APIRequestError ? reason.message : fallback
}

watch(currentDate, () => {
  void load()
  void loadCalendarReminders()
})

async function load() {
  homeRequest?.abort()
  const controller = homeRequest = new AbortController()
  loading.value = !home.value
  refreshing.value = true
  loadError.value = ''
  slowLoad.value = false
  clearTimeout(slowTimer)
  slowTimer = setTimeout(() => { slowLoad.value = true }, SLOW_HINT_MS)
  const startedAt = performance.now()
  let timedOut = false
  const timeoutId = setTimeout(() => { timedOut = true; controller.abort() }, HOME_LOAD_TIMEOUT_MS)
  try {
    const requestedDate = currentDate.value
    const result = await getWorkspaceHome(requestedDate, controller.signal, 'all')
    if (!disposed && controller === homeRequest && requestedDate === currentDate.value) {
      home.value = result
    }
  } catch (reason) {
    if (!disposed && controller === homeRequest) {
      if (timedOut) loadError.value = '加载超时，请检查网络后重试。'
      else if (!controller.signal.aborted) loadError.value = safeMessage(reason, '工作区暂时无法加载，请检查连接后重试。')
    }
  } finally {
    clearTimeout(timeoutId)
    clearTimeout(slowTimer)
    slowLoad.value = false
    if (!disposed && controller === homeRequest) { loading.value = false; refreshing.value = false }
    if (import.meta.env.DEV) console.info(`[home] load ${Math.round(performance.now() - startedAt)}ms${timedOut ? ' (timeout)' : ''}`)
  }
}

async function loadRecent() {
  recentRequest?.abort()
  const controller = recentRequest = new AbortController()
  recentLoading.value = true
  recentError.value = ''
  recent.value = null
  try {
    const result = await getWorkspaceRecent(controller.signal)
    if (!disposed && controller === recentRequest) recent.value = result
  } catch (reason) {
    if (!disposed && !controller.signal.aborted) recentError.value = safeMessage(reason, '最近内容暂时无法读取，其他功能仍可使用。')
  } finally {
    if (!disposed && controller === recentRequest) recentLoading.value = false
  }
}

async function loadCalendarReminders() {
  reminderRequest?.abort()
  const controller = reminderRequest = new AbortController()
  try {
    const rows = await getLifeCalendarReminders(currentDate.value, controller.signal)
    if (!disposed && controller === reminderRequest) {
      calendarReminders.value = Array.isArray(rows) ? rows : []
    }
  } catch {
    if (!disposed && controller === reminderRequest) calendarReminders.value = []
  }
}

function focusInlineCapture() {
  inlineCaptureInput.value?.focus()
}
function resizeInlineCapture() {
  const el = inlineCaptureInput.value
  if (!el) return
  el.style.height = 'auto'
  el.style.height = Math.min(el.scrollHeight, 120) + 'px'
}
function resetCaptureFeedback() {
  inlineCaptureError.value = ''
  inlineCaptureKey.value = ''
}
function onInlineCaptureInput() {
  resetCaptureFeedback()
  resizeInlineCapture()
}
function inlineCaptureKeydown(event: KeyboardEvent) {
  if (event.key !== 'Enter' || event.shiftKey || event.isComposing || event.keyCode === 229) return
  event.preventDefault()
  void submitInlineCapture()
}
async function submitInlineCapture() {
  if (inlineCaptureSaving.value || !inlineCaptureContent.value.trim()) return
  inlineCaptureSaving.value = true
  inlineCaptureError.value = ''
  inlineCaptureKey.value ||= crypto.randomUUID?.() || `capture-${Date.now()}-${Math.random().toString(36).slice(2)}`
  try {
    const item = await createInboxItem(inlineCaptureContent.value, inlineCaptureKey.value)
    inlineCaptureContent.value = ''
    inlineCaptureKey.value = ''
    if (inlineCaptureInput.value) inlineCaptureInput.value.style.height = ''
    mobileCapture.value?.close()
    captured(item)
    window.dispatchEvent(new CustomEvent('learnos:inbox-changed'))
    ElMessage.success('已保存到收集箱')
  } catch (reason) {
    inlineCaptureError.value = reason instanceof Error ? reason.message : '保存失败，请重试。'
  } finally {
    inlineCaptureSaving.value = false
  }
}

function captured(item: InboxItem) {
  if (home.value?.inbox && item.status === 'inbox' && !home.value.inbox.items.some(existing => existing.id === item.id)) {
    home.value.inbox.items = [item, ...home.value.inbox.items.filter(existing => existing.id !== item.id)].slice(0, 3)
    home.value.inbox.count += 1
  }
  void load()
}
function openTask(task: ProjectTask) {
  router.push({ path: '/projects', query: { project: String(task.project_id), view: 'board', task: String(task.id) } })
}
function openProject(projectID: number) {
  router.push({ path: '/projects', query: { project: String(projectID), view: 'board' } })
}
function learningTarget(item: WorkspaceLearningItem) { return '/courses/' + item.course_id + (item.has_current_lesson ? '/learn' : '/map') }
function openLearning(item: WorkspaceLearningItem) { void router.push(learningTarget(item)) }

let stopTaskChanges: (() => void) | undefined
let calendarTimer: ReturnType<typeof setTimeout> | undefined
function refreshCalendarDate() {
  const nextDate = localDate()
  if (nextDate !== currentDate.value) currentDate.value = nextDate
}
function scheduleCalendarRefresh() {
  clearTimeout(calendarTimer)
  refreshCalendarDate()
  const now = new Date()
  const midnight = new Date(now.getFullYear(), now.getMonth(), now.getDate() + 1)
  calendarTimer = setTimeout(scheduleCalendarRefresh, Math.min(60_000, midnight.getTime() - now.getTime() + 25))
}
function resumeWorkspace() {
  if (document.visibilityState === 'hidden') return
  const previous = currentDate.value
  refreshCalendarDate()
  if (previous === currentDate.value) void load()
  scheduleCalendarRefresh()
}
onMounted(() => {
  stopTaskChanges = subscribeTaskChanges(() => { void load() })
  document.addEventListener('visibilitychange', resumeWorkspace)
  window.addEventListener('focus', resumeWorkspace)
  scheduleCalendarRefresh()
  void loadRecent()
  void loadCalendarReminders()
  void load()
})
onBeforeUnmount(() => {
  disposed = true; homeRequest?.abort(); recentRequest?.abort(); reminderRequest?.abort(); stopTaskChanges?.(); clearTimeout(calendarTimer)
  document.removeEventListener('visibilitychange', resumeWorkspace)
  window.removeEventListener('focus', resumeWorkspace)
})
</script>

<style scoped>
/* 工作台首页视觉规范：两级表面 + 5 档字号 + 单一间距/圆角档位。
   1) 焦点块只有「今日计划」（纸面 + --radius-surface，无描边无阴影）；
      打卡热力图、最近记录、项目、快速捕获、继续学习、日历提醒都直接落在画布上，
      靠留白与字阶分组，不再有卡片套卡片。
   2) 区块标题走 --font-section-title（20px 衬线），正文 16 / 次级 13 / 微标 12；
      半档字号（11.5 / 12.5 / 13.5 / 14.5）全部清零。 */
.workspace-home {
  --text-primary: var(--home-ink);
  --text-secondary: var(--home-secondary);
  --text-tertiary: var(--home-muted);
  --color-primary: var(--home-link);
  --color-focus: var(--home-link);
  --bg-surface: var(--home-panel);
  --bg-subtle: var(--home-tint);
  --border-default: var(--home-edge);
  color: var(--home-ink);
  max-width: var(--width-wide);
  margin-inline: auto;
}
.workspace-home :deep(.page-header) { margin-bottom: var(--page-header-gap); }
.workspace-home :deep(.page-header__copy) { display: flex; flex-direction: column-reverse; gap: var(--space-2); }
.workspace-home :deep(.page-header h1) { font-family: var(--font-display); font-size: var(--font-page-title); font-weight: 600; line-height: 1.25; letter-spacing: -.02em; color: var(--color-text); }
.workspace-home :deep(.page-header__description) { margin-top: 0; font-family: var(--font-numeric); font-variant-numeric: tabular-nums; font-size: var(--font-meta); font-weight: 500; letter-spacing: .01em; color: var(--color-text-secondary); }

/* 两栏：左「行动」右「静流」 */
.workspace-home__grid { position: relative; isolation: isolate; display: grid; grid-template-columns: minmax(0, 1.58fr) minmax(300px, .92fr); align-items: start; gap: var(--space-6) var(--space-8); }
.home-left-lane, .home-right-lane { display: flex; flex-direction: column; gap: var(--space-6); min-width: 0; }

/* 画布分区：本身不带表面；只有今日计划升级为纸面焦点块 */
.home-section { position: relative; min-width: 0; padding: 0; border: 0; border-radius: 0; background: transparent; box-shadow: none; }
.today-section--primary { padding: var(--card-padding) var(--space-8); border-radius: var(--radius-surface); background: var(--color-surface); }

/* 区块头：标题回到 --font-section-title（20px 衬线），右侧计数与动作走次级色 */
.home-section :deep(.section-header) { padding-left: 0; margin-bottom: var(--space-4); display: flex; flex-direction: row; align-items: baseline; justify-content: space-between; text-align: left; }
.calendar-reminder-section :deep(.section-header) { margin-bottom: var(--space-3); }
.home-section :deep(.section-header__actions) { justify-content: flex-end; }
.section-count { font-family: var(--font-numeric); font-variant-numeric: tabular-nums; font-size: var(--font-meta); line-height: 1.4; color: var(--color-text-secondary); }
.home-section :deep(.section-header__actions .el-button) { padding: 0; height: auto; font-size: var(--font-meta); color: var(--color-text-secondary); }
.home-section :deep(.section-header__actions .el-button:hover) { color: var(--color-text); }

/* 空态：直接落在画布上，不再套一层虚线卡片 */
.home-section :deep(.empty-state) { padding: var(--space-2) 0; justify-items: start; text-align: left; border: 0; background: transparent; }
.home-section :deep(.empty-state h3) { margin: 0 0 var(--space-2); font-size: var(--font-card-title); font-weight: 600; color: var(--color-text); }
.home-section :deep(.empty-state p) { margin: 0 0 var(--space-4); font-size: var(--font-meta); color: var(--color-text-secondary); line-height: 1.75; }
.home-section :deep(.empty-state .el-button) { background: transparent; border-color: var(--control-border); color: var(--color-text); border-radius: var(--radius-pill); }
.home-section :deep(.empty-state .el-button:hover) { background: var(--color-surface-hover); border-color: var(--control-border-hover); }

/* 近期日历提醒 */
.calendar-reminder-list { display: grid; gap: var(--space-1); }
.calendar-reminder-item { display: grid; grid-template-columns: var(--space-2) minmax(0, 1fr) var(--space-3); align-items: center; gap: var(--space-3); padding: var(--space-2); margin-inline: calc(var(--space-2) * -1); border-radius: var(--radius-field); text-decoration: none; color: var(--color-text); transition: background-color var(--motion-fast) var(--motion-ease-standard); }
.calendar-reminder-item:hover { background: var(--color-surface-hover); }
.calendar-reminder-dot { width: var(--space-2); height: var(--space-2); border-radius: var(--radius-pill); background: var(--color-accent); }
.calendar-reminder-dot.is-period { background: var(--color-accent-2); }
.calendar-reminder-copy { display: grid; gap: var(--space-1); min-width: 0; }
.calendar-reminder-copy strong { font-size: var(--font-body); font-weight: 600; line-height: 1.5; overflow-wrap: anywhere; }
.calendar-reminder-copy small { font-size: var(--font-meta); color: var(--color-text-secondary); }

/* 快速捕获：分区落在画布上，输入框是这一块唯一的控件表面 */
.capture-section__bar { display: flex; justify-content: flex-end; margin-bottom: var(--space-2); }
.capture-inbox-link { font-size: var(--font-meta); font-weight: 500; color: var(--color-text-secondary); text-decoration: none; font-variant-numeric: tabular-nums; transition: color var(--motion-fast) var(--motion-ease-standard); }
.capture-inbox-link:hover { color: var(--color-link); }
.capture-inbox-link:focus-visible { outline: 2px solid var(--color-focus); outline-offset: 3px; border-radius: var(--radius-pill); }
.capture-entry { display: flex; align-items: center; justify-content: space-between; gap: var(--space-3); width: 100%; min-height: var(--space-12); scroll-margin-bottom: calc(var(--space-12) + var(--space-10)); padding: var(--space-2) var(--space-3) var(--space-2) var(--space-4); border: 1px solid var(--control-border); border-radius: var(--radius-field); background: var(--color-surface); color: var(--color-text); cursor: text; transition: border-color var(--motion-fast) var(--motion-ease-standard); }
.capture-entry:hover { border-color: var(--control-border-hover); }
.capture-entry:focus-within { border-color: var(--color-focus); outline: 2px solid var(--color-focus); outline-offset: 2px; }
.capture-entry__input { flex: 1 1 auto; min-width: 0; width: 100%; max-height: 120px; padding: var(--space-1) 0; border: 0; outline: none; resize: none; background: transparent; color: var(--color-text); font: inherit; font-size: var(--font-body); line-height: 1.5; overflow-y: auto; }
.capture-entry__input::placeholder { color: var(--color-text-muted); }
.capture-entry__input:focus-visible { outline: none; }
.capture-entry__submit { flex: none; align-self: flex-end; display: grid; place-items: center; width: var(--space-8); height: var(--space-8); padding: 0; border: 0; border-radius: var(--radius-pill); background: var(--color-accent); color: var(--button-primary-text); font: inherit; font-size: var(--font-body); font-weight: 500; line-height: 1; cursor: pointer; transition: opacity var(--motion-fast) var(--motion-ease-standard), background-color var(--motion-fast) var(--motion-ease-standard); }
.capture-entry__submit:hover:not(:disabled) { background: var(--color-accent-hover); }
.capture-entry__submit:disabled { opacity: .45; cursor: default; }
.capture-entry__error { margin: var(--space-2) var(--space-1) 0; color: var(--color-danger); font-size: var(--font-meta); line-height: 1.5; }

/* 继续学习：分区落在画布上，图标贴在标题左侧 */
.learning-section .home-section__icon { position: absolute; top: var(--space-2); left: 0; width: 16px; height: 16px; color: var(--color-accent); }
.learning-section :deep(.section-header) { padding-left: var(--space-6); margin-bottom: var(--space-3); gap: var(--space-2); flex-direction: row; flex-wrap: wrap; align-items: baseline; text-align: left; }
.learning-row { display: block; width: 100%; min-width: 0; padding: 0; color: var(--color-text); }
.learning-row__text { display: flex; flex-direction: column; align-items: stretch; gap: var(--space-2); min-width: 0; }
.learning-row__course { color: var(--color-text-secondary); font-size: var(--font-meta); line-height: 1.5; }
.learning-row__text strong { font-size: var(--font-card-title); font-weight: 600; line-height: 1.45; letter-spacing: -.01em; overflow-wrap: anywhere; }
.learning-row__summary { display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; color: var(--color-text-secondary); font-size: var(--font-meta); line-height: 1.65; }
.learning-row__meta { display: flex; flex-wrap: wrap; gap: var(--space-1) var(--space-3); margin-top: var(--space-1); color: var(--color-text-secondary); font-size: var(--font-caption); line-height: 1.5; }
.learning-row__meta small { font-size: inherit; }
.home-card-entry { position: absolute; inset: -1px; z-index: 1; border-radius: inherit; color: var(--color-text-muted); text-decoration: none; }
.home-card-entry > span { position: absolute; top: var(--space-5); right: var(--space-5); font-size: var(--font-body); line-height: 20px; transition: transform var(--motion-fast) var(--motion-ease-standard), color var(--motion-fast) var(--motion-ease-standard); }
.learning-section:hover .home-card-entry > span { color: var(--color-text); transform: translate(2px, -2px); }
.home-card-entry:focus-visible { outline: 2px solid var(--color-focus); outline-offset: 4px; }

/* 项目：分区落在画布上，每条项目是一张独立纸面卡 */
.projects-section, .today-section { flex: none; }
.home-project-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--space-4); }
.project-row { display: grid; grid-template-columns: 28px minmax(0, 1fr); gap: var(--space-3); align-items: start; width: 100%; min-width: 0; padding: var(--space-3) var(--space-4); border: 0; border-radius: var(--radius-surface); background: var(--color-surface); box-shadow: none; color: var(--color-text); text-align: left; cursor: pointer; transition: background-color var(--motion-base) var(--motion-ease-standard), box-shadow var(--motion-base) var(--motion-ease-standard), transform var(--motion-spring) var(--ease-spring); }
@media (hover: hover) {
  .project-row:hover { background: var(--color-surface-hover); box-shadow: var(--studio-card-shadow-hover); transform: translateY(-2px); }
}
.project-row__accent { display: grid; width: 28px; height: 28px; place-items: center; border-radius: var(--radius-pill); background: var(--color-surface-subtle); font-size: var(--font-caption); font-weight: 600; }
.project-row__text { display: grid; min-width: 0; gap: var(--space-1); }
.project-row__heading { display: flex; align-items: baseline; justify-content: space-between; gap: var(--space-2); min-width: 0; }
.project-row__heading strong { min-width: 0; font-size: var(--font-card-title); line-height: 1.45; font-weight: 600; overflow-wrap: anywhere; }
.project-row__arrow { flex: none; color: var(--color-text-muted); font-size: var(--font-caption); }
.project-row__text > small { display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; font-size: var(--font-meta); color: var(--color-text-secondary); line-height: 1.6; white-space: pre-line; }
.project-row__progress-line { display: flex; align-items: center; gap: var(--space-3); margin-top: var(--space-1); }
.project-row__progress { height: 4px; border-radius: var(--radius-pill); background: var(--color-surface-subtle); flex: 1; overflow: hidden; }
.project-row__progress i { display: block; height: 100%; border-radius: inherit; background: var(--color-accent); opacity: .78; }
.project-row__counts { flex: none; font-family: var(--font-numeric); font-variant-numeric: tabular-nums; font-size: var(--font-meta); color: var(--color-text-secondary); }
.project-row:hover strong { color: var(--color-link); }

/* 最近记录：直接落在画布上 */
.home-recent-grid { display: grid; gap: var(--space-1); }
.home-recent-row { display: grid; grid-template-columns: 20px minmax(0, 1fr) var(--space-3); align-items: start; gap: var(--space-3); min-width: 0; padding: var(--space-2); margin-inline: calc(var(--space-2) * -1); border-radius: var(--radius-field); text-decoration: none; color: var(--color-text); transition: background-color var(--motion-fast) var(--motion-ease-standard); }
.home-recent-row:hover { background: var(--color-surface-hover); }
.home-recent-icon { display: grid; place-items: center; width: 20px; height: 20px; color: var(--color-text-muted); }
.home-recent-icon svg { width: 16px; height: 16px; }
.home-recent-copy { display: grid; gap: var(--space-1); min-width: 0; }
.home-recent-copy strong { font-size: var(--font-body); line-height: 1.55; font-weight: 500; overflow-wrap: anywhere; }
.home-recent-copy small { display: flex; flex-wrap: wrap; gap: var(--space-1) var(--space-2); font-size: var(--font-meta); line-height: 1.5; color: var(--color-text-secondary); }
.home-recent-date { font-variant-numeric: tabular-nums; }
.home-muted { color: var(--color-text-secondary); font-size: var(--font-meta); }
.home-recent-row:hover strong { color: var(--color-link); }

/* 状态与错误 */
.module-error { display: flex; align-items: center; flex-wrap: wrap; gap: var(--space-2) var(--space-3); font-size: var(--font-meta); line-height: 1.7; color: var(--color-text-secondary); padding: var(--space-3) 0; }
.inline-action { padding: 0; border: 0; background: transparent; color: var(--color-link); font: inherit; cursor: pointer; }
.workspace-home__refresh-error { display: flex; flex-wrap: wrap; gap: var(--space-2); color: var(--color-warning); font-size: var(--font-meta); margin: calc(var(--space-3) * -1) 0 var(--space-5); }
.workspace-home__fatal-error { max-width: 560px; margin: 8vh auto; }
.home-section--skeleton { min-height: 140px; }
.home-slow-hint { grid-column: 1 / -1; margin: 0 0 var(--space-1); color: var(--color-text-secondary); font-size: var(--font-meta); line-height: 1.6; }

/* 顶栏搜索（Teleport 到全站顶栏） */
.home-search { position: relative; display: flex; align-items: center; gap: var(--space-2); width: 168px; height: 34px; padding: 0 var(--space-3); border: 1px solid var(--home-control-edge); border-radius: var(--radius-pill); background: var(--home-control-fill); color: var(--color-text-muted); }
.home-search > svg { flex: none; width: 15px; height: 15px; }
.home-search input { min-width: 0; width: 100%; padding: 0; border: 0; outline: none; background: transparent; font: inherit; font-size: var(--font-meta); color: var(--color-text); }
.home-search input::placeholder { color: var(--color-text-muted); }
.home-search:focus-within { outline: 2px solid var(--color-focus); outline-offset: 2px; }
.home-search__results { position: absolute; top: 42px; right: 0; width: 360px; max-width: calc(100vw - 32px); max-height: 420px; overflow-y: auto; padding: var(--space-2); background: var(--color-surface); border: 1px solid var(--color-border); border-radius: var(--radius-surface); box-shadow: var(--shadow-popover); color: var(--color-text); }
.home-search__results ul { list-style: none; padding: 0; margin: 0; }
.home-search__results li { display: flex; gap: var(--space-3); justify-content: space-between; align-items: start; width: 100%; min-height: 44px; padding: var(--space-3); border: 0; border-radius: var(--radius-field); background: transparent; text-align: left; color: var(--color-text); font-size: var(--font-body); cursor: pointer; }
.home-search__results li:hover, .home-search__results li.is-active { background: var(--color-surface-hover); }
.home-search__results li > span { min-width: 0; overflow-wrap: anywhere; }
.home-search__results small { flex: none; font-size: var(--font-caption); color: var(--color-text-muted); }
.home-search__results p { margin: var(--space-2); font-size: var(--font-meta); }

@media (max-width: 960px) {
  .workspace-home { max-width: 720px; }
  .workspace-home__grid { display: flex; flex-direction: column; align-items: stretch; gap: var(--space-6); }
  .home-left-lane, .home-right-lane { display: contents; }
  .today-section { order: 1; }
  .capture-section { order: 2; }
  .projects-section { order: 3; }
  .learning-section { order: 4; }
  /* 缺 order 的 flex 项按 0 排序，会排到「今日计划」之前；必须显式给出。 */
  .calendar-reminder-section { order: 5; }
  .recent-section { order: 6; }
}
@media (max-width: 700px) {
  /* 悬浮「快速记录」按钮占住视口底部：页面留出它的位置，输入框才不会被压住。 */
  .workspace-home--mobile-capture { padding-block-end: calc(var(--space-12) + var(--space-10) + env(safe-area-inset-bottom, 0px)); }
  .workspace-home--mobile-capture:has(.capture-entry__input:focus) :deep(.home-mobile-capture) { visibility: hidden; }
  .workspace-home--mobile-capture .capture-entry__input { font-size: var(--font-body); }
  .workspace-home :deep(.page-header) { margin-bottom: var(--space-7); }
  .home-project-grid { grid-template-columns: minmax(0, 1fr); }
  .today-section--primary { padding: var(--space-5) var(--space-4); }
  .home-search { display: none; }
}
@media (prefers-reduced-motion: reduce) {
  .today-section--primary, .learning-section, .project-row, .capture-entry, .capture-entry__submit, .home-recent-row, .calendar-reminder-item { transition: none; }
}
</style>
