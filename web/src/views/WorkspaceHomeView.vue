<template>
  <PageShell class="workspace-home" variant="wide">
    <PageHeader :title="pageTitle" :description="dateLabel">
      <template #actions>
        <div class="workspace-context-bar">
          <el-radio-group v-model="scene" :disabled="!contextReady" aria-label="工作台场景" class="workspace-context-switch">
            <el-radio-button value="all">全部</el-radio-button>
            <el-radio-button value="work">工作</el-radio-button>
            <el-radio-button value="life">生活</el-radio-button>
          </el-radio-group>
          <RouterLink v-if="scene === 'all' && !home?.errors.projects && (home?.unclassified_count ?? 0) > 0" class="workspace-context-organize" to="/projects?view=list&classify=unclassified">整理未分类项目（{{ home?.unclassified_count }}）</RouterLink>
          <span v-if="!contextCanPersist" class="home-muted workspace-context-notice" role="status">当前场景可用，但无法保存到浏览器。</span>
        </div>
      </template>
    </PageHeader>
    <Teleport to="#home-header-actions" defer>
      <form class="home-search" role="search" @submit.prevent="openSearchResult(searchResults[0])" @focusout="leaveSearch" @keydown.esc.prevent="searchFocused = false">
        <WorkspaceIcon name="search" />
        <input v-model="homeSearch" type="search" aria-label="搜索当前工作区" placeholder="搜索工作区" aria-controls="home-search-results" :aria-expanded="searchFocused && !!homeSearch.trim()" autocomplete="off" @focus="searchFocused = true" @input="searchFocused = true">
        <div v-if="searchFocused && homeSearch.trim()" id="home-search-results" class="home-search__results">
          <ul v-if="searchResults.length" aria-label="工作区搜索结果">
            <li v-for="item in searchResults" :key="item.key"><button type="button" @click="openSearchResult(item)"><span>{{ item.title }}</span><small>{{ item.group }}</small></button></li>
          </ul>
          <p v-else role="status">当前工作区没有匹配内容</p>
        </div>
      </form>
      <el-button class="home-capture-button" @click="captureOpen = true"><WorkspaceIcon name="inbox" />快速记录</el-button>
    </Teleport>

    <p v-if="loadError && home" class="workspace-home__refresh-error" role="status">
      {{ isSwitching ? '该场景暂时无法加载。' : '工作区更新失败，仍显示上次内容。' }}{{ loadError }}
      <button class="inline-action" type="button" @click="load">重试</button>
    </p>

    <div v-if="loading && !home" class="workspace-home__grid workspace-home__grid--loading" aria-label="正在整理工作区" aria-busy="true">
      <p v-if="slowLoad" class="home-slow-hint" role="status">仍在加载…如果长时间没有内容，请检查网络后重试。</p>
      <div class="home-left-lane">
        <div ref="focusFrame" class="focus-card-frame">
          <section class="focus-card focus-card--skeleton daily-focus-card--skeleton" aria-label="今日焦点正在加载">
            <el-skeleton animated :rows="3" />
          </section>
        </div>
        <section class="home-section home-section--skeleton today-section" aria-label="今日计划正在加载"><el-skeleton animated :rows="3" /></section>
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

    <div v-else-if="home" class="workspace-home__grid" :class="{ 'workspace-home__grid--switching': isSwitching }" :aria-busy="loading">
      <span v-if="isSwitching" class="sr-only" role="status">{{ loadError || '正在切换场景…' }}</span>
      <div ref="focusLane" class="home-left-lane" :style="focusLaneStyle">
        <div ref="focusCluster" class="focus-cluster" :style="focusClusterStyle">
          <div ref="focusFrame" class="focus-card-frame">
            <DailyFocusCard
              class="daily-focus-card glass-tier"
              :class="{ 'is-empty': focusEmpty }"
              :style="focusCardStyle"
              :scene="scene"
              :date="currentDate"
              :focuses="focusViews"
              :busy="focusBusy"
              :errors="focusErrors"
              :conflicts="focusConflicts"
              :load-error="home.errors.daily_focus ?? ''"
              :switching="isSwitching"
              @pick="openFocusPicker"
              @clear="clearFocus"
              @complete="completeFocus"
              @retry="retryFocus"
              @reload="load"
            />
          </div>
          <div v-if="showSuggestion" class="continue-focus">
            <span class="continue-focus__label">继续上次</span>
            <RouterLink v-if="suggestionTarget" :to="suggestionTarget" class="continue-focus__link" :aria-label="'继续上次：' + suggestionTitle">{{ suggestionTitle }}</RouterLink>
            <strong v-else class="continue-focus__link">{{ suggestionTitle }}</strong>
            <small v-if="suggestionNote" class="continue-focus__note">{{ suggestionNote }}</small>
          </div>
        </div>

        <section ref="todayCard" class="home-section today-section glass-tier" :inert="isSwitching" :style="{ minHeight: sceneGeometry.today ? sceneGeometry.today + 'px' : undefined }" aria-labelledby="today-title">
          <WorkspaceIcon name="calendar" class="home-section__icon" />
          <DailyPlanPanel :planning="home.planning" :date="currentDate" :context="scene" :focus-task-ids="focusTaskIds" :loading="loading || isSwitching" :error="home.errors.planning" @open="openTask" @refresh="load" />
        </section>

        <section ref="projectsCard" class="home-section projects-section glass-tier" :inert="isSwitching" :style="{ minHeight: sceneGeometry.projects ? sceneGeometry.projects + 'px' : undefined }" aria-labelledby="projects-title">
          <WorkspaceIcon name="projects" class="home-section__icon" />
          <SectionHeader :title="projectsSectionTitle" id="projects-title">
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
            :title="projectEmptyTitle"
            :description="projectEmptyDescription"
            action-label="查看项目"
            @action="router.push('/projects?view=list')"
          />
        </section>
      </div>

      <div class="home-right-lane">
        <section class="home-section capture-section glass-tier" aria-labelledby="capture-title">
          <WorkspaceIcon name="inbox" class="home-section__icon" />
          <SectionHeader title="快速记录" id="capture-title" />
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

        <section v-if="learningVisible" class="home-section learning-section learning-section--compact glass-tier" aria-labelledby="learning-title">
          <WorkspaceIcon name="courses" class="home-section__icon" />
          <SectionHeader title="继续学习 · 全局" id="learning-title" />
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

        <section v-if="recentVisible" class="home-section recent-section glass-tier" aria-labelledby="recent-title">
          <WorkspaceIcon name="inbox" class="home-section__icon" />
          <SectionHeader title="最近留下的 · 全局" id="recent-title">
            <template #actions>
              <span v-if="recentItems.length" class="section-count">{{ recentItems.length }} 条</span>
            </template>
          </SectionHeader>
          <p v-if="recentLoading && !recent" class="home-muted" role="status">正在读取最近记录…</p>
          <div v-if="recentItems.length" class="home-recent-grid">
          <RouterLink v-for="item in recentItems" :key="item.key" :to="item.to" class="home-recent-row" :title="item.title">
            <span v-if="item.cover" class="home-recent-cover"><img :src="item.cover" alt="" loading="lazy" decoding="async" referrerpolicy="no-referrer" @error="hideFailedImage" /></span>
            <span v-else class="home-recent-icon" aria-hidden="true"><WorkspaceIcon :name="item.key.startsWith('library-') ? 'courses' : 'life'" /></span>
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

      <nav class="home-shortcuts" aria-label="个人档案快捷入口">
        <span class="home-shortcuts__label">个人档案</span>
        <RouterLink to="/inbox">收集箱 · {{ home.errors.inbox ? '数量暂不可用' : (home.inbox?.count ?? 0) + ' 条待整理' }}</RouterLink>
        <button v-if="home.errors.inbox" class="inline-action" type="button" @click="load">重试收集箱</button>
        <RouterLink to="/explore/library">我的资料库</RouterLink>
        <RouterLink to="/life">生活档案</RouterLink>
        <RouterLink to="/life/finance">财务档案<small v-if="recent?.asset_date"> · 最近快照 {{ formatShortDate(recent.asset_date) }}</small></RouterLink>
      </nav>
    </div>

    <FocusPickerDialog
      v-model="pickerOpen"
      :date="currentDate"
      :context="pickerContext ?? 'work'"
      :current="pickerFocus"
      @saved="applyPickedFocus"
      @conflict="load"
    />
    <QuickCaptureDialog v-model="captureOpen" @created="captured" />
  </PageShell>
</template>

<script setup lang="ts">
import DailyPlanPanel from '@/components/workspace/DailyPlanPanel.vue'
import DailyFocusCard from '@/components/workspace/DailyFocusCard.vue'
import FocusPickerDialog from '@/components/workspace/FocusPickerDialog.vue'
import { subscribeTaskChanges } from '@/task-changes'
import { currentUser } from '@/api/auth'
import { readWorkspaceContext, saveWorkspaceContext, type WorkspaceContext } from '@/workspace-context'
import PageShell from '@/components/PageShell.vue'
import WorkspaceIcon from '@/components/WorkspaceIcon.vue'
import { computed, onMounted, onBeforeUnmount, reactive, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { APIRequestError } from '@/api/http'
import { createInboxItem, type InboxItem } from '@/api/inbox'
import { ElMessage } from 'element-plus'
import { emptyDailyFocus, setDailyFocus, dailyFocusTaskRoute, type DailyFocusContext, type DailyFocusView, type WorkspaceDailyFocus } from '@/api/dailyFocus'
import { getTask, updateTask, type Project, type ProjectTask } from '@/api/projects'
import { getWorkspaceHome, getWorkspaceRecent, type WorkspaceRecent, type WorkspaceHome, type WorkspaceLearningItem } from '@/api/workspace'
import EmptyState from '@/components/EmptyState.vue'
import PageHeader from '@/components/PageHeader.vue'
import SectionHeader from '@/components/SectionHeader.vue'
import QuickCaptureDialog from '@/components/QuickCaptureDialog.vue'
import { libraryCardImageURL, localLibraryImage } from '@/utils/libraryMarkdown'
import { safeExternalLink } from '@/utils/externalLinks'
import { domainLabel } from '@/api/life'

const router = useRouter()
const scene = ref<WorkspaceContext>('all')
const currentDate = ref(localDate())
const loadedRequestDate = ref('')
const contextCanPersist = ref(true)
const contextReady = ref(false)
let contextUserID: number | undefined
const loadedScene = ref<WorkspaceContext>()
const focusLane = ref<HTMLElement | null>(null)
const focusCluster = ref<HTMLElement | null>(null)
const focusFrame = ref<HTMLElement | null>(null)
const projectsCard = ref<HTMLElement | null>(null)
const todayCard = ref<HTMLElement | null>(null)
const sceneGeometry = ref({ focus: 0, focusCluster: 0, focusLane: 0, projects: 0, today: 0 })
function preserveSceneGeometry() {
  // Keep the space already used in this viewport; longer content can still grow.
  // The focus lane and its card+suggestion cluster are recorded separately:
  // a scene switch can remove the secondary suggestion row, and the reserved
  // heights keep the learning/today/projects positions stable without shrinking.
  sceneGeometry.value = {
    focus: Math.max(sceneGeometry.value.focus, focusFrame.value?.getBoundingClientRect().height ?? 0),
    focusCluster: Math.max(sceneGeometry.value.focusCluster, focusCluster.value?.getBoundingClientRect().height ?? 0),
    focusLane: Math.max(sceneGeometry.value.focusLane, focusLane.value?.getBoundingClientRect().height ?? 0),
    projects: Math.max(sceneGeometry.value.projects, projectsCard.value?.getBoundingClientRect().height ?? 0),
    today: Math.max(sceneGeometry.value.today, todayCard.value?.getBoundingClientRect().height ?? 0),
  }
}
let sceneViewportWidth = 0
function resetSceneGeometry() {
  if (sceneViewportWidth === window.innerWidth) return
  sceneViewportWidth = window.innerWidth
  sceneGeometry.value = { focus: 0, focusCluster: 0, focusLane: 0, projects: 0, today: 0 }
}
watch([scene, currentDate], () => {
 if (contextUserID !== undefined) contextCanPersist.value = saveWorkspaceContext(contextUserID, scene.value)
 resetFocusWriteState()
 preserveSceneGeometry()
 void load()
}, { flush: 'sync' })
const home = ref<WorkspaceHome | null>(null)
const isSwitching = computed(() => home.value !== null && (loadedScene.value !== scene.value || loadedRequestDate.value !== currentDate.value))
const loading = ref(true)
const slowLoad = ref(false)
let slowTimer: ReturnType<typeof setTimeout> | undefined
// First paint must never wait forever: a hung request leaves an infinite
// skeleton with no way out, which is what users see as "一直加载".
const HOME_LOAD_TIMEOUT_MS = 20_000
const AUTH_BOOT_TIMEOUT_MS = 10_000
const SLOW_HINT_MS = 6_000
const loadError = ref('')
const captureOpen = ref(false)
const inlineCaptureInput = ref<HTMLTextAreaElement | null>(null)
const inlineCaptureContent = ref('')
const inlineCaptureSaving = ref(false)
const inlineCaptureError = ref('')
const inlineCaptureKey = ref('')
const homeSearch = ref(''), searchFocused = ref(false)
interface HomeSearchResult { key: string; title: string; group: string; open: () => void }
const recent = ref<WorkspaceRecent | null>(null)
const recentLoading = ref(true), recentError = ref('')
const recentProblems = computed(() => Object.values(recent.value?.errors ?? {}))
const recentItems = computed(() => {
  const facts = recent.value
  if (!facts) return []
  const library = (facts.library ?? []).map(item => ({
    key: 'library-' + item.id, title: item.title, source: '资料库 · ' + item.collection_name,
    dateLabel: '更新 ' + formatDate(item.updated_at), sort: new Date(item.updated_at).getTime(),
    to: { path: `/explore/library/${item.collection_id}/pages/${item.id}`, query: { view: item.display_mode } },
    cover: localLibraryImage(item.cover_url) || (/^https?:\/\//i.test(item.cover_url) && safeExternalLink(item.cover_url)) ? libraryCardImageURL(item.cover_url) : '',
  }))
  // Calendar dates are interpreted at local midnight, never as UTC timestamps.
  const occurrence = (date: string) => new Date(date + 'T00:00:00').getTime()
  const events = (facts.events ?? []).map(item => ({
    key: 'event-' + item.id, title: item.title, source: '生活' + (domainLabel(item.primary_domain) ? ' · ' + domainLabel(item.primary_domain) : ''),
    dateLabel: '发生 ' + formatShortDate(item.occurred_on), sort: occurrence(item.occurred_on),
    to: { path: '/life', query: { event: String(item.id) } }, cover: '',
  }))
  const goals = (facts.goals ?? []).map(item => ({
    key: 'goal-' + item.id, title: item.content || '阶段变化', source: '长期目标 · ' + item.goal_title,
    dateLabel: '变化 ' + formatShortDate(item.occurred_on), sort: occurrence(item.occurred_on),
    to: { path: '/life', query: { view: 'goals', goal: String(item.goal_id) } }, cover: '',
  }))
  return [...library, ...events, ...goals].sort((a, b) => b.sort - a.sort || a.key.localeCompare(b.key)).slice(0, 6)
})
let homeRequest: AbortController | undefined, recentRequest: AbortController | undefined
let disposed = false
const dateLabel = computed(() => new Intl.DateTimeFormat('zh-CN', { year: 'numeric', month: 'long', day: 'numeric', weekday: 'long' }).format(new Date(currentDate.value + 'T12:00:00')))
// Scene-specific but restrained: the title describes the working mode, never
// the amount of work. The date stays the same line in every scene.
const pageTitle = computed(() => {
  if (scene.value === 'work') return '今天，专注重要的事'
  if (scene.value === 'life') return '留一点时间给自己'
  return '今天，按自己的节奏'
})
const projectsSectionTitle = computed(() => {
  if (scene.value === 'work') return '正在推进的工作项目'
  if (scene.value === 'life') return '生活里正在做的事'
  return '正在推进'
})
const projectEmptyTitle = computed(() => {
  if (scene.value === 'work') return '还没有进行中的工作项目'
  if (scene.value === 'life') return '还没有个人的项目'
  return '当前场景还没有进行中的项目'
})
const projectEmptyDescription = computed(() => {
  if (scene.value === 'work') return '创建项目并拆出下一步，推进中的工作会集中在这里。'
  if (scene.value === 'life') return '生活不需要被项目填满；想整理时再创建一个。'
  return '创建项目后，正在推进的任务会集中显示在这里。'
})
const suggestion = computed(() => home.value?.focus)
function projectIcon(project: Pick<Project, 'title'> & { icon?: string | null }) {
  const icon = project.icon?.trim()
  return icon && !/^[·•.。∙⋅…]+$/u.test(icon) ? icon : Array.from(project.title.trim())[0] || '项'
}
// Daily focus is the user's explicit choice for each scene. It only changes
// after the server confirms the write; failed writes keep the last confirmed
// view (no optimistic UI) and expose a retry.
const focusViews = ref<WorkspaceDailyFocus>(emptyDailyFocus())
const focusBusy = reactive<Record<DailyFocusContext, boolean>>({ work: false, life: false })
const focusErrors = reactive<Record<DailyFocusContext, string>>({ work: '', life: '' })
const focusConflicts = reactive<Record<DailyFocusContext, boolean>>({ work: false, life: false })
type FocusAttempt = { kind: 'clear' } | { kind: 'set'; taskID: number } | { kind: 'complete' }
const focusAttempts = reactive<Record<DailyFocusContext, FocusAttempt | null>>({ work: null, life: null })
const pickerContext = ref<DailyFocusContext | null>(null)
const pickerOpen = computed({
  get: () => pickerContext.value !== null,
  set: value => { if (!value) pickerContext.value = null },
})
const pickerFocus = computed(() => (pickerContext.value ? focusViews.value[pickerContext.value] : null))
const focusCardStyle = computed(() => (sceneGeometry.value.focus ? { minHeight: sceneGeometry.value.focus + 'px' } : {}))
const focusClusterStyle = computed(() => (sceneGeometry.value.focusCluster ? { minHeight: sceneGeometry.value.focusCluster + 'px' } : {}))
const focusLaneStyle = computed(() => (sceneGeometry.value.focusLane ? { minHeight: sceneGeometry.value.focusLane + 'px' } : {}))
function resetFocusWriteState() {
  for (const context of ['work', 'life'] as const) {
    focusBusy[context] = false
    focusErrors[context] = ''
    focusConflicts[context] = false
    focusAttempts[context] = null
  }
  pickerContext.value = null
}
function applyDailyFocus(source?: WorkspaceDailyFocus | null) {
  focusViews.value = { work: source?.work ?? null, life: source?.life ?? null }
}
const focusTaskIds = computed<Set<number>>(() => {
  const ids = new Set<number>()
  for (const focus of Object.values(focusViews.value)) {
    if (focus?.task_id) ids.add(focus.task_id)
  }
  return ids
})
const focusEmpty = computed(() => {
  if (scene.value === 'all') return !focusViews.value.work && !focusViews.value.life
  return !focusViews.value[scene.value as DailyFocusContext]
})
// The secondary "continue last" row is a resume shortcut, never a disguised
// focus: it disappears when the suggestion is already one of today's focuses.
const showSuggestion = computed(() => {
  const value = suggestion.value
  return value?.kind === 'task' && !!value.task_id && !focusTaskIds.value.has(value.task_id)
})
const suggestionTitle = computed(() => suggestion.value?.title ?? '')
const recentVisible = computed(() => recentItems.value.length > 0 || recentLoading.value || !!recentError.value || recentProblems.value.length > 0)
const learningVisible = computed(() => (home.value?.learning.length ?? 0) > 0 || !!home.value?.errors.learning || (!recentVisible.value && !recentLoading.value && !recentError.value))
function focusScopeKey() { return `${scene.value}:${currentDate.value}` }
function openFocusPicker(context: DailyFocusContext) {
  focusErrors[context] = ''
  focusConflicts[context] = false
  pickerContext.value = context
}
function applyPickedFocus(focus: DailyFocusView) {
  focusViews.value = { ...focusViews.value, [focus.context]: focus }
  focusErrors[focus.context] = ''
  focusConflicts[focus.context] = false
  focusAttempts[focus.context] = null
  pickerContext.value = null
}
function findHomeTask(taskID: number): ProjectTask | undefined {
  const data = home.value
  if (!data) return undefined
  const pools = [data.planning?.items, data.planning?.due_today, data.planning?.overdue, data.planning?.previous_plan, data.today?.doing, data.today?.due, data.today?.next, ...data.projects.map(project => project.tasks)]
  for (const pool of pools) {
    const match = pool?.find(task => task.id === taskID)
    if (match) return match
  }
  return undefined
}
async function resolveFocusTask(focus: DailyFocusView): Promise<ProjectTask> {
  if (!focus.task_id) throw new APIRequestError({ code: 'DAILY_FOCUS_TASK_INVALID', message: '焦点任务已不存在，请刷新后重试。', retryable: true })
  return findHomeTask(focus.task_id) ?? await getTask(focus.task_id)
}
async function runFocusAttempt(context: DailyFocusContext, attempt: FocusAttempt) {
  if (focusBusy[context]) return
  const scope = focusScopeKey()
  focusBusy[context] = true
  focusErrors[context] = ''
  focusConflicts[context] = false
  focusAttempts[context] = attempt
  try {
    if (attempt.kind === 'complete') {
      const focus = focusViews.value[context]
      if (!focus?.task_id) return
      // The focus view carries the task's updated_at; only older payloads need
      // the extra lookup, so the normal path never issues an extra GET.
      const expectedUpdatedAt = focus.task_updated_at ?? (await resolveFocusTask(focus)).updated_at
      const saved = await updateTask(focus.task_id, { status: 'done', expected_updated_at: expectedUpdatedAt })
      if (disposed || scope !== focusScopeKey()) return
      focusViews.value = {
        ...focusViews.value,
        [context]: { ...focus, state: 'completed', task_status: 'done', completed_at: saved.completed_at ?? new Date().toISOString(), task_updated_at: saved.updated_at, updated_at: saved.updated_at },
      }
      focusAttempts[context] = null
      return
    }
    const current = focusViews.value[context]
    const result = await setDailyFocus(currentDate.value, context, attempt.kind === 'set' ? attempt.taskID : null, current?.revision ?? 0)
    if (disposed || scope !== focusScopeKey()) return
    focusViews.value = { ...focusViews.value, [context]: result.focus }
    focusAttempts[context] = null
  } catch (reason) {
    if (disposed || scope !== focusScopeKey()) return
    if (reason instanceof APIRequestError && reason.status === 409) {
      focusConflicts[context] = true
      focusErrors[context] = '内容刚刚在别处更新，已重新加载最新状态，请重试。'
      void load()
    } else {
      focusErrors[context] = safeMessage(reason, attempt.kind === 'complete' ? '任务没有完成，焦点保持原状态。' : '焦点没有保存，仍保持之前确认的状态。')
    }
  } finally {
    focusBusy[context] = false
  }
}
function clearFocus(context: DailyFocusContext) { void runFocusAttempt(context, { kind: 'clear' }) }
function completeFocus(focus: DailyFocusView) { void runFocusAttempt(focus.context, { kind: 'complete' }) }
function retryFocus(context: DailyFocusContext) {
  const attempt = focusAttempts[context]
  if (attempt) void runFocusAttempt(context, attempt)
}

function projectTaskTotal(project: Project) { return Math.max(0, project.open_task_count + project.done_task_count) }
const searchResults = computed<HomeSearchResult[]>(() => {
  const query = homeSearch.value.trim().toLocaleLowerCase()
  if (!query || !home.value || isSwitching.value) return []
  const entries: HomeSearchResult[] = []
  for (const context of ['work', 'life'] as const) {
    const focus = focusViews.value[context]
    if (!focus?.title) continue
    entries.push({
      key: 'daily-focus-' + context,
      title: focus.title,
      group: '今日焦点',
      open: () => {
        const target = dailyFocusTaskRoute(focus)
        if (target) void router.push(target)
        else openFocusPicker(context)
      },
    })
  }
  if (showSuggestion.value) entries.push({ key: 'suggestion', title: suggestionTitle.value, group: '继续上次', open: openSuggestion })
  const focusTasks = new Set(Object.values(focusViews.value).filter((focus): focus is DailyFocusView => focus !== null).map(focus => focus.task_id))
  const tasks = [...(home.value.planning?.items ?? []), ...(home.value.planning?.due_today ?? []), ...(home.value.planning?.overdue ?? []), ...(home.value.planning?.previous_plan ?? []), ...(home.value.today?.doing ?? []), ...(home.value.today?.due ?? []), ...(home.value.today?.next ?? [])]
  for (const task of new Map(tasks.map(task => [task.id, task])).values()) {
    if (focusTasks.has(task.id)) continue
    entries.push({ key: 'task-' + task.id, title: task.title, group: '任务', open: () => openTask(task) })
  }
  for (const project of home.value.projects) entries.push({ key: 'project-' + project.id, title: project.title, group: '项目', open: () => openProject(project.id) })
  for (const item of home.value.learning) entries.push({ key: 'learning-' + item.course_id, title: item.course_name + '：' + (item.lesson_title || item.unit_title), group: '学习', open: () => openLearning(item) })
  for (const item of recentItems.value) entries.push({ key: item.key, title: item.title, group: '最近记录', open: () => { void router.push(item.to) } })
  return entries.filter(item => item.title.toLocaleLowerCase().includes(query)).slice(0, 8)
})
function openSearchResult(item?: HomeSearchResult) { if (item) { searchFocused.value = false; item.open() } }
function leaveSearch(event: FocusEvent) {
  if (!(event.relatedTarget instanceof Node) || !(event.currentTarget as HTMLElement).contains(event.relatedTarget)) searchFocused.value = false
}
function localDate() {
  const date = new Date()
  return date.getFullYear() + '-' + String(date.getMonth() + 1).padStart(2, '0') + '-' + String(date.getDate()).padStart(2, '0')
}
function taskStatusLabel(status?: string) {
  return ({ doing: '进行中', next: '下一步', inbox: '待整理' } as Record<string, string>)[status ?? ''] ?? '项目任务'
}
function levelLabel(level: string) {
  return ({ unseen: '未接触', exposed: '初见', recognize: '识别', understand: '理解', apply: '应用', transfer: '迁移' } as Record<string, string>)[level] ?? '未接触'
}
function cognitiveStatusLabel(status?: string) {
  return ({ unknown: '尚无证据', developing: '发展中', stable: '稳定', needs_review: '待复核' } as Record<string, string>)[status ?? ''] ?? '尚无证据'
}
function relativeTime(value: string) {
  const timestamp = new Date(value).getTime()
  if (!Number.isFinite(timestamp)) return '最近'
  const elapsed = Math.max(0, Date.now() - timestamp)
  if (elapsed < 60_000) return '刚刚'
  if (elapsed < 3_600_000) return Math.floor(elapsed / 60_000) + ' 分钟前'
  if (elapsed < 86_400_000) return Math.floor(elapsed / 3_600_000) + ' 小时前'
  return Math.floor(elapsed / 86_400_000) + ' 天前'
}
function formatDate(value: string) {
  return new Intl.DateTimeFormat('zh-CN', { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' }).format(new Date(value))
}
function formatShortDate(value: string) {
  const [year, month, day] = value.split('-')
  return year + '年' + Number(month) + '月' + Number(day) + '日'
}
function safeMessage(reason: unknown, fallback: string) {
  return reason instanceof APIRequestError ? reason.message : fallback
}
async function load() {
  homeRequest?.abort()
  const controller = homeRequest = new AbortController()
  loading.value = true
  loadError.value = ''
  slowLoad.value = false
  clearTimeout(slowTimer)
  slowTimer = setTimeout(() => { slowLoad.value = true }, SLOW_HINT_MS)
  const startedAt = performance.now()
  let timedOut = false
  const timeoutId = setTimeout(() => { timedOut = true; controller.abort() }, HOME_LOAD_TIMEOUT_MS)
  try {
    const requestedScene = scene.value
    const requestedDate = currentDate.value
    const result = await getWorkspaceHome(requestedDate, controller.signal, requestedScene)
    if (!disposed && controller === homeRequest && requestedScene === scene.value && requestedDate === currentDate.value) {
      home.value = result
      applyDailyFocus(result.daily_focus)
      loadedScene.value = requestedScene
      loadedRequestDate.value = requestedDate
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
    if (!disposed && controller === homeRequest) loading.value = false
    // Keep boot timings visible in the console: a slow or stalled API call is
    // otherwise indistinguishable from a render bug.
    if (import.meta.env.DEV) console.info(`[home] load ${Math.round(performance.now() - startedAt)}ms${timedOut ? ' (timeout)' : ''}`)
  }
}
async function loadRecent() {
  recentRequest?.abort()
  const controller = recentRequest = new AbortController()
  recentLoading.value = true
  recentError.value = ''
  // Clear transient recent links on refresh so removed sources are not retained.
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
function hideFailedImage(event: Event) {
  if (event.target instanceof HTMLImageElement) event.target.hidden = true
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
function onInlineCaptureInput() {
  inlineCaptureError.value = ''
  inlineCaptureKey.value = ''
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
    captured(item)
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
// The former auto-suggestion is secondary now: it never writes daily focus.
const suggestionTarget = computed(() => {
  const focus = home.value?.focus
  if (focus?.kind === 'task' && focus.task_id) return { path: '/projects', query: { project: String(focus.project_id ?? 'all'), view: 'board', task: String(focus.task_id) } }
  if (focus?.kind === 'learning' && focus.course_id) return focus.lesson_id ? '/courses/' + focus.course_id + '/learn' : '/courses/' + focus.course_id + '/map'
  return null
})
const suggestionNote = computed(() => {
  const focus = home.value?.focus
  if (!focus || focus.kind === 'empty') return ''
  if (focus.kind === 'learning') return ['学习位置', focus.course_name, focus.unit_title].filter(Boolean).join(' · ')
  return [focus.project_title || '项目任务', taskStatusLabel(focus.status)].filter(Boolean).join(' · ')
})
function openSuggestion() { if (suggestionTarget.value) void router.push(suggestionTarget.value) }
function learningTarget(item: WorkspaceLearningItem) { return '/courses/' + item.course_id + (item.has_current_lesson ? '/learn' : '/map') }
function openLearning(item: WorkspaceLearningItem) { void router.push(learningTarget(item)) }
// Navigation stays cleanly centered at 50% across the 2-column studio grid.
let axisObserver: ResizeObserver | undefined
let axisShell: HTMLElement | null = null
function updateNavigationAxis() {
  axisShell = focusFrame.value?.closest('.app-shell--home') as HTMLElement | null
  axisShell?.style.removeProperty('--home-focus-axis')
}
watch(focusFrame, frame => {
  axisObserver?.disconnect()
  if (!frame) return
  axisObserver = new ResizeObserver(updateNavigationAxis)
  axisObserver.observe(frame)
  const main = frame.closest('.main-content')
  if (main) axisObserver.observe(main)
  updateNavigationAxis()
}, { flush: 'post' })
onMounted(() => {
  sceneViewportWidth = window.innerWidth
  window.addEventListener('resize', updateNavigationAxis)
  window.addEventListener('resize', resetSceneGeometry)
})
onBeforeUnmount(() => {
  axisObserver?.disconnect()
  window.removeEventListener('resize', updateNavigationAxis)
  window.removeEventListener('resize', resetSceneGeometry)
  axisShell?.style.removeProperty('--home-focus-axis')
})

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
  if (previous === currentDate.value && contextReady.value) void load()
  scheduleCalendarRefresh()
}
onMounted(() => {
  stopTaskChanges = subscribeTaskChanges(() => { if (contextReady.value) void load() })
  document.addEventListener('visibilitychange', resumeWorkspace)
  window.addEventListener('focus', resumeWorkspace)
  scheduleCalendarRefresh()
  void loadRecent()
  void initializeContext()
})
async function initializeContext() {
  try {
    const user = await withTimeout(currentUser(), AUTH_BOOT_TIMEOUT_MS, 'auth/me')
    if (disposed) return
    contextUserID = user.id
    contextReady.value = true
    const saved = readWorkspaceContext(user.id)
    if (saved !== scene.value) { scene.value = saved; return }
  } catch {
    // 401 is handled by the HTTP client (redirect to /login). A timeout or
    // network failure must still release the skeleton, so fall through to load()
    // which surfaces its own error and retry.
    if (disposed) return
    contextCanPersist.value = false
    contextReady.value = true
  }
  if (!disposed) void load()
}

/** Bounds a boot request so a stalled fetch cannot hold the first paint. */
async function withTimeout<T>(task: Promise<T>, ms: number, label: string): Promise<T> {
  let timer: ReturnType<typeof setTimeout> | undefined
  const expiry = new Promise<never>((_, reject) => {
    timer = setTimeout(() => reject(new Error(`${label} timed out after ${ms}ms`)), ms)
  })
  try {
    return await Promise.race([task, expiry])
  } finally {
    clearTimeout(timer)
  }
}
onBeforeUnmount(() => {
  disposed = true; homeRequest?.abort(); recentRequest?.abort(); stopTaskChanges?.(); clearTimeout(calendarTimer)
  document.removeEventListener('visibilitychange', resumeWorkspace)
  window.removeEventListener('focus', resumeWorkspace)
})
</script>

<style scoped>
.workspace-home__grid--switching :is(.focus-card,.projects-section,.today-section) > * { visibility: hidden; }
.workspace-home__grid--switching :is(.focus-card,.projects-section,.today-section)::after { content: '正在加载…'; position: absolute; inset: 0; display: flex; align-items: center; justify-content: center; color: var(--home-muted); font-size: 14px; pointer-events: none; }

.workspace-context-bar { position: relative; display: flex; flex-direction: column; align-items: flex-end; gap: 8px; min-width: 0; }
.workspace-context-switch { display: inline-flex; flex-wrap: nowrap; gap: 2px; padding: 3px; border: 1px solid var(--home-edge); border-radius: 999px; background: var(--home-tint); box-shadow: none; }
.workspace-context-switch :deep(.el-radio-button__inner) { min-height: 32px; display: flex; align-items: center; padding: 0 16px; border: 0; outline: 0; border-radius: 999px; background: transparent; color: var(--home-secondary); font-family: var(--font-ui); font-size: 14px; font-weight: 500; line-height: 1.4; box-shadow: none; transition: background-color 160ms ease, color 160ms ease; }
.workspace-context-switch :deep(.el-radio-button.is-active .el-radio-button__original-radio:not(:disabled) + .el-radio-button__inner) { background: var(--home-control-selected); color: var(--home-control-selected-text); box-shadow: 0 1px 3px rgba(0, 0, 0, .08); }
.workspace-context-switch :deep(.el-radio-button__inner:hover) { color: var(--home-ink); }
.workspace-context-switch :deep(.el-radio-button__original-radio:focus-visible + .el-radio-button__inner) { outline: 2px solid var(--home-link); outline-offset: 3px; }
.workspace-context-organize { position: absolute; top: calc(100% + 6px); right: 0; white-space: nowrap; color: var(--home-muted); font-size: 12px; line-height: 1.4; text-underline-offset: 3px; }
.workspace-context-organize:hover { color: var(--home-link); }
.workspace-context-notice { max-width: 280px; text-align: right; }
.workspace-home :deep(.page-header__row) { align-items: flex-end; }
.workspace-home :deep(.page-header__actions) { justify-content: flex-end; margin-left: auto; }
@media (max-width: 700px) { .workspace-context-switch :deep(.el-radio-button__inner) { min-height: 40px; } }
@media (prefers-reduced-motion: reduce) { .workspace-context-switch :deep(.el-radio-button__inner) { transition: none; } }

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
  max-width: 1120px;
  margin-inline: auto;
}
.workspace-home :deep(.page-header) { margin-bottom: 36px; }
.workspace-home :deep(.page-header__copy) { display: flex; flex-direction: column-reverse; gap: 6px; }
.workspace-home :deep(.page-header h1) { font-family: var(--font-ui); font-size: clamp(28px, 3vw, 36px); font-weight: 600; line-height: 1.2; letter-spacing: -.03em; color: var(--home-ink); }
.workspace-home :deep(.page-header__description) { margin-top: 0; font-size: 13px; font-weight: 500; letter-spacing: .01em; color: var(--home-muted); }

/* Asymmetric 2-Column Editorial Studio: Action Stage (left) + Quiet Stream (right) */
.workspace-home__grid { position: relative; isolation: isolate; display: grid; grid-template-columns: minmax(0, 1.58fr) minmax(300px, .92fr); align-items: start; gap: 28px 36px; }
.home-left-lane { display: flex; flex-direction: column; gap: 28px; min-width: 0; }
.home-right-lane { display: flex; flex-direction: column; gap: 20px; min-width: 0; }

.focus-cluster { display: flex; flex-direction: column; gap: 14px; min-width: 0; }
.focus-card-frame { position: relative; min-width: 0; }
.focus-card {
  position: relative;
  min-width: 0;
  min-height: 264px;
  padding: 26px 28px;
  display: flex;
  flex-direction: column;
  gap: 18px;
  border: 1px solid var(--home-card-border);
  border-radius: 20px;
  background: var(--home-card-bg);
  box-shadow: var(--home-card-shadow);
  transition: border-color var(--motion-base) var(--motion-ease-standard), box-shadow var(--motion-base) var(--motion-ease-standard);
}
@media (hover: hover) {
  .focus-card:hover { border-color: var(--home-surface-edge-hover); box-shadow: var(--home-card-shadow-hover); }
}

.home-section { position: relative; min-width: 0; }
/* Frameless canvas sections: Today agenda, Projects showcase header, Recent stream */
.today-section, .projects-section, .recent-section {
  padding: 4px 0 0;
  border: 0;
  border-radius: 0;
  background: transparent;
  box-shadow: none;
}
.today-section > .home-section__icon,
.projects-section > .home-section__icon,
.recent-section > .home-section__icon { display: none; }
.today-section :deep(.section-header),
.projects-section :deep(.section-header),
.recent-section :deep(.section-header) { padding-left: 0; margin-bottom: 14px; display: flex; flex-direction: row; align-items: center; justify-content: space-between; text-align: left; }

/* Standalone Floating Capture Composer */
.capture-section { padding: 0; border: 0; background: transparent; box-shadow: none; }
.capture-section > .home-section__icon,
.capture-section :deep(.section-header) { position: absolute; width: 1px; height: 1px; margin: 0; padding: 0; overflow: hidden; clip-path: inset(50%); white-space: nowrap; }
.capture-entry {
  display: flex; align-items: center; justify-content: space-between; gap: 10px;
  width: 100%; min-height: 54px; padding: 10px 12px 10px 18px;
  border: 1px solid var(--control-border); border-radius: 18px;
  background: var(--home-card-bg); color: var(--home-ink);
  box-shadow: var(--home-card-shadow);
  cursor: text;
  transition: border-color 160ms ease, box-shadow 160ms ease;
}
.capture-entry:hover { border-color: var(--control-border-hover); box-shadow: var(--home-card-shadow-hover); }
.capture-entry:focus-within { border-color: var(--home-link); outline: 2px solid var(--home-link); outline-offset: 2px; }
.capture-entry__input {
  flex: 1 1 auto; min-width: 0; width: 100%; max-height: 120px; padding: 4px 0;
  border: 0; outline: none; resize: none; background: transparent;
  color: var(--home-ink); font: inherit; font-size: 14px; line-height: 1.5; overflow-y: auto;
}
.capture-entry__input::placeholder { color: var(--home-muted); }
.capture-entry__input:focus-visible { outline: none; }
.capture-entry__submit {
  flex: none; align-self: flex-end; display: grid; place-items: center; width: 30px; height: 30px;
  padding: 0; border: 0; border-radius: 999px;
  background: var(--home-primary); color: var(--home-primary-text);
  font: inherit; font-size: 17px; font-weight: 500; line-height: 1; cursor: pointer;
  transition: opacity 150ms ease, background-color 150ms ease;
}
.capture-entry__submit:hover:not(:disabled) { background: var(--home-primary-hover); }
.capture-entry__submit:disabled { opacity: .45; cursor: default; }
.capture-entry__error { margin: 8px 4px 0; color: var(--color-danger); font-size: 12.5px; line-height: 1.5; }

/* Elevated Compact Learning Card */
.learning-section {
  padding: 20px 22px;
  border: 1px solid var(--home-card-border);
  border-radius: 18px;
  background: var(--home-card-bg);
  box-shadow: var(--home-card-shadow);
  transition: border-color var(--motion-base) var(--motion-ease-standard), box-shadow var(--motion-base) var(--motion-ease-standard);
}
@media (hover: hover) {
  .learning-section:hover { border-color: var(--home-surface-edge-hover); box-shadow: var(--home-card-shadow-hover); }
}
.learning-section .home-section__icon { position: absolute; top: 22px; left: 22px; width: 16px; height: 16px; color: var(--steep-sienna); }
.learning-section :deep(.section-header) { padding-left: 24px; margin-bottom: 12px; gap: 8px; flex-direction: row; flex-wrap: wrap; align-items: center; text-align: left; }

.home-section :deep(.section-header__actions) { justify-content: flex-end; }
.home-section :deep(.section-header h2) { font-size: var(--home-label-size, 13px); font-weight: 600; line-height: 1.5; letter-spacing: var(--home-label-tracking, .02em); color: var(--home-muted); }
.section-count { font-size: 12px; line-height: 1.4; letter-spacing: .04em; font-variant-numeric: tabular-nums; color: var(--home-muted); }
.home-section :deep(.section-header__actions .el-button) { padding: 0; height: auto; font-size: 12.5px; color: var(--home-muted); }
.home-section :deep(.section-header__actions .el-button:hover) { color: var(--home-ink); }
.home-section :deep(.empty-state) { padding: 8px 0; justify-items: start; text-align: left; border: 0; background: transparent; }
:is(.today-section, .projects-section) :deep(.empty-state) { padding: 20px 22px; border: 1px dashed var(--control-border); border-radius: 16px; background: var(--home-card-bg); }
.home-section :deep(.empty-state h3) { margin: 0 0 8px; font-size: 15px; font-weight: 600; color: var(--home-ink); }
.home-section :deep(.empty-state p) { margin: 0 0 14px; font-size: 13px; color: var(--home-muted); line-height: 1.75; }
.home-section :deep(.empty-state .el-button) { background: transparent; border-color: var(--control-border); color: var(--home-ink); border-radius: 999px; }
.home-section :deep(.empty-state .el-button:hover) { background: var(--home-tint); border-color: var(--control-border-hover); }

.projects-section, .today-section { flex: none; }
.home-project-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 14px; }
.project-row {
  display: grid; grid-template-columns: 28px minmax(0, 1fr); gap: 12px; align-items: start;
  width: 100%; min-width: 0; padding: 16px 18px;
  border: 1px solid var(--home-card-border); border-radius: 16px;
  background: var(--home-card-bg); box-shadow: var(--home-card-shadow);
  color: var(--home-ink); text-align: left; cursor: pointer;
  transition: border-color 160ms ease, box-shadow 160ms ease;
}
.project-row:hover { border-color: var(--home-surface-edge-hover); box-shadow: var(--home-card-shadow-hover); }
.project-row__accent { display: grid; width: 28px; height: 28px; place-items: center; border-radius: 8px; background: var(--home-tint); font-size: 13px; font-weight: 600; }
.project-row__text { display: grid; min-width: 0; gap: 5px; }
.project-row__heading { display: flex; align-items: baseline; justify-content: space-between; gap: 8px; min-width: 0; }
.project-row__heading strong { min-width: 0; font-size: 15px; line-height: 1.45; font-weight: 600; overflow-wrap: anywhere; }
.project-row__arrow { flex: none; color: var(--home-muted); font-size: 12px; }
.project-row__text > small { display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; font-size: 12.5px; color: var(--home-muted); line-height: 1.6; white-space: pre-line; }
.project-row__progress-line { display: flex; align-items: center; gap: 10px; margin-top: 4px; }
.project-row__progress { height: 4px; border-radius: 99px; background: var(--home-tint); flex: 1; overflow: hidden; }
.project-row__progress i { display: block; height: 100%; border-radius: inherit; background: var(--home-primary); opacity: .78; }
.project-row__counts { flex: none; font-size: 12px; color: var(--home-secondary); font-variant-numeric: tabular-nums; }
.project-row:hover strong { color: var(--home-link); }

.learning-row { display: block; width: 100%; min-width: 0; padding: 0; color: var(--home-ink); }
.home-card-entry { position: absolute; inset: -1px; z-index: 1; border-radius: inherit; color: var(--home-muted); text-decoration: none; }
.home-card-entry > span { position: absolute; top: 20px; right: 20px; font-size: 16px; line-height: 20px; transition: transform 150ms ease, color 150ms ease; }
.learning-section:hover .home-card-entry > span { color: var(--home-ink); transform: translate(2px, -2px); }
.home-card-entry:focus-visible { outline: 2px solid var(--home-link); outline-offset: 4px; }
.learning-section:focus-within { border-color: var(--home-surface-edge-focus); }
.focus-card:focus-within { border-color: var(--home-surface-edge-focus); }
.daily-focus-card--skeleton { min-height: 240px; }

/* Secondary suggestion row tucked neatly beneath the Focus stage. */
.continue-focus { display: inline-flex; align-items: center; flex-wrap: wrap; gap: 6px 10px; padding: 4px 2px 0; color: var(--home-muted); font-size: 13px; line-height: 1.6; }
.continue-focus__label { flex: none; padding: 1px 8px; border-radius: 999px; background: var(--home-tint); font-size: 11.5px; font-weight: 500; color: var(--home-secondary); }
.continue-focus__link { min-width: 0; color: var(--home-ink); font-size: 13.5px; font-weight: 500; text-decoration: none; overflow-wrap: anywhere; }
a.continue-focus__link:hover { color: var(--home-link); text-decoration: underline; text-underline-offset: 3px; }
a.continue-focus__link:focus-visible { outline: 2px solid var(--home-link); outline-offset: 3px; border-radius: 4px; }
.continue-focus__note { color: var(--home-muted); font-size: 12px; }

.learning-row__text { display: flex; flex-direction: column; align-items: stretch; gap: 6px; min-width: 0; }
.learning-row__course { color: var(--home-muted); font-size: 12.5px; line-height: 1.5; }
.learning-row__text strong { font-size: 17px; font-weight: 600; line-height: 1.45; letter-spacing: -.01em; overflow-wrap: anywhere; }
.learning-row__summary { display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; color: var(--home-secondary); font-size: 13px; line-height: 1.65; }
.learning-row__meta { display: flex; flex-wrap: wrap; gap: 4px 10px; margin-top: 2px; color: var(--home-muted); font-size: 12px; line-height: 1.5; }
.learning-row__meta small { font-size: inherit; }

.home-recent-grid { display: grid; }
.home-recent-row { display: grid; grid-template-columns: 24px minmax(0, 1fr) 12px; align-items: start; gap: 10px; min-width: 0; padding: 10px 8px; margin-inline: -8px; border-radius: 10px; border-bottom: 1px solid var(--home-edge); text-decoration: none; color: var(--home-ink); transition: background-color 140ms ease; }
.home-recent-row:last-child { border-bottom: 0; }
.home-recent-row:hover { background: var(--color-surface); }
.home-recent-cover, .home-recent-icon { display: grid; place-items: center; width: 24px; height: 26px; border-radius: 5px; overflow: hidden; color: var(--home-muted); }
.home-recent-cover img { width: 100%; height: 100%; object-fit: cover; }
.home-recent-icon svg { width: 16px; height: 16px; }
.home-recent-copy { display: grid; gap: 2px; min-width: 0; }
.home-recent-copy strong { font-size: 13.5px; line-height: 1.55; font-weight: 500; overflow-wrap: anywhere; }
.home-recent-copy small { display: flex; flex-wrap: wrap; gap: 3px 8px; font-size: 12px; line-height: 1.5; color: var(--home-muted); }
.home-recent-date { font-variant-numeric: tabular-nums; }
.home-muted { color: var(--home-muted); font-size: 13px; }
.home-recent-row:hover strong { color: var(--home-link); }

.module-error { display: flex; align-items: center; flex-wrap: wrap; gap: 8px 12px; font-size: 13.5px; line-height: 1.7; color: var(--home-secondary); padding: 10px 0; }
.inline-action { padding: 0; border: 0; background: transparent; color: var(--home-link); font: inherit; cursor: pointer; }
.workspace-home__refresh-error { display: flex; flex-wrap: wrap; gap: 8px; color: var(--color-warning); font-size: 14px; margin: -12px 0 20px; }
.workspace-home__fatal-error { max-width: 560px; margin: 8vh auto; }
.home-section--skeleton { min-height: 140px; }
.home-slow-hint { grid-column: 1 / -1; margin: 0 0 4px; color: var(--home-muted); font-size: 13px; line-height: 1.6; }

.home-shortcuts { grid-column: 1 / -1; display: flex; align-items: center; flex-wrap: wrap; gap: 10px 24px; margin-top: 12px; padding: 18px 0 6px; border-top: 1px solid var(--home-edge); font-size: 12.5px; }
.home-shortcuts__label { color: var(--home-muted); font-weight: 500; }
.home-shortcuts a { color: var(--home-secondary); text-decoration: none; line-height: 1.8; }
.home-shortcuts small { color: var(--home-muted); font-size: 12px; }
.home-shortcuts a:hover { color: var(--home-ink); text-decoration: underline; text-underline-offset: 4px; }

.home-search { position: relative; display: flex; align-items: center; gap: 8px; width: 148px; height: 34px; padding: 0 12px; border: 1px solid var(--home-control-edge); border-radius: 999px; background: var(--home-control-fill); color: var(--home-muted); }
.home-search > svg { flex: none; width: 15px; height: 15px; }
.home-search input { min-width: 0; width: 100%; padding: 0; border: 0; outline: none; background: transparent; font: inherit; font-size: 13px; color: var(--home-ink); }
.home-search input::placeholder { color: var(--home-muted); }
.home-search:focus-within { outline: 2px solid var(--home-link); outline-offset: 2px; }
.home-search__results { position: absolute; top: 42px; right: 0; width: 360px; max-width: calc(100vw - 32px); max-height: 420px; overflow-y: auto; padding: 8px; background: var(--color-surface); border: 1px solid var(--color-border); border-radius: 16px; box-shadow: var(--shadow-popover); color: var(--home-ink); }
.home-search__results ul { list-style: none; padding: 0; margin: 0; }
.home-search__results button { display: flex; gap: 12px; justify-content: space-between; align-items: start; width: 100%; min-height: 44px; padding: 10px; border: 0; border-radius: 10px; background: transparent; text-align: left; color: var(--home-ink); font: inherit; font-size: 14px; cursor: pointer; }
.home-search__results button:hover, .home-search__results button:focus-visible { background: var(--home-tint); }
.home-search__results button > span { min-width: 0; overflow-wrap: anywhere; }
.home-search__results small { flex: none; font-size: 11px; color: var(--home-muted); }
.home-search__results p { margin: 8px; font-size: 13px; }
.home-capture-button.el-button { height: 34px; padding-inline: 14px; border: 1px solid var(--home-control-edge); border-radius: 999px; background: var(--home-control-fill); color: var(--home-ink); font-size: 13px; }
.home-capture-button :deep(svg) { width: 15px; height: 15px; margin-right: 6px; }

@media (max-width: 960px) {
  .workspace-home { max-width: 720px; }
  .workspace-home__grid { display: flex; flex-direction: column; align-items: stretch; gap: 22px; }
  .home-left-lane, .home-right-lane { display: contents; }
  .focus-cluster { order: 1; }
  .capture-section { order: 2; }
  .today-section { order: 3; }
  .projects-section { order: 4; }
  .learning-section { order: 5; }
  .recent-section { order: 6; }
  .home-shortcuts { order: 7; }
}
@media (max-width: 700px) {
  .workspace-home :deep(.page-header) { margin-bottom: 32px; }
  .workspace-home :deep(.page-header__row) { align-items: flex-start; }
  .workspace-home :deep(.page-header__actions) { justify-content: flex-end; margin-left: auto; }
  .workspace-context-bar { align-items: flex-end; }
  .workspace-home :deep(.page-header h1) { font-size: 26px; line-height: 1.3; }
  .workspace-home :deep(.page-header__description) { font-size: 12.5px; }
  .home-project-grid { grid-template-columns: minmax(0, 1fr); }
  .focus-card { padding: 20px; gap: 16px; }
  .learning-section { padding: 18px; }
  :is(.today-section, .projects-section) :deep(.empty-state) { padding: 18px 16px; }
  .capture-entry { min-height: 48px; }
  .continue-focus__link { display: inline-flex; align-items: center; min-height: 44px; }
  .home-shortcuts__label { width: 100%; }
  .home-search { display: none; }
  .home-capture-button.el-button { min-height: 40px; padding-inline: 12px; font-size: 12.5px; }
  .home-capture-button :deep(svg) { width: 14px; height: 14px; margin-right: 5px; }
}
@media (prefers-reduced-motion: reduce) { .focus-card, .learning-section, .project-row, .capture-entry, .capture-entry__submit { transition: none; } }
</style>
