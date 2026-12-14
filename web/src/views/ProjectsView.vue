<template>
  <PageShell class="projects-page" variant="standard" data-width="board">
    <PageHeader title="项目" description="梳理推进中的项目与下一步行动">
      <template #actions>
        <el-button type="primary" @click="openNewTask('inbox')">+ 新建任务</el-button>
      </template>
    </PageHeader>

    <el-alert v-if="error" :title="error" type="error" show-icon :closable="false" />
    <div class="projects-toolbar">
      <div class="projects-toolbar__left">
        <nav class="projects-tabs" aria-label="项目视图">
          <button v-for="tab in tabs" :key="tab.key" type="button" :class="{ 'is-active': view === tab.key }" :aria-current="view === tab.key ? 'page' : undefined" @click="setView(tab.key)">{{ tab.label }}</button>
        </nav>
        <span v-if="view === 'today'" class="projects-muted">全部活动项目</span>
        <el-select v-else :disabled="busy" :model-value="projectKey" class="projects-switcher" aria-label="切换项目" @change="selectProject(String($event))">
          <el-option label="全部项目" value="all" />
          <el-option v-for="project in projects.filter(item => archivedView || item.status !== 'archived')" :key="project.id" :label="`${project.title} · ${openCount(project)} 项未完成`" :value="String(project.id)" />
          <el-option label="+ 新建项目" value="new" />
        </el-select>
      </div>
      <div v-if="view === 'board'" class="projects-toolbar__right">
        <span class="projects-toolbar__meta">{{ boardSummary }}</span>
        <template v-if="doneTasksOnBoard > 0">
          <button v-if="!archiveSelecting" type="button" class="projects-toolbar__action" :disabled="busy || loading" @click="toggleArchiveSelecting">批量归档</button>
          <template v-else>
            <button type="button" class="projects-toolbar__action projects-toolbar__action--primary" :disabled="busy || !archiveSelectedIDs.length" @click="confirmArchive(archiveSelectedIDs)">归档所选（{{ archiveSelectedIDs.length }}）</button>
            <button type="button" class="projects-toolbar__action" :disabled="busy" @click="toggleArchiveSelecting">取消选择</button>
          </template>
        </template>
      </div>
    </div>

    <div v-loading="loading" class="projects-content">
      <template v-if="view === 'board'">
        <div v-if="selectedProject" class="projects-context" :style="{ '--project-accent': selectedProject.accent || 'var(--steep-sienna)' }">
          <span class="projects-context__badge" aria-hidden="true">{{ projectIcon(selectedProject) }}</span>
          <div class="projects-context__body">
            <strong>{{ selectedProject.title }}</strong>
            <p v-if="selectedProject.description">{{ selectedProject.description }}</p>
          </div>
          <div class="projects-context__actions">
            <el-tag size="small" effect="plain">{{ projectStatusLabel(selectedProject.status) }}</el-tag>
            <LifeCaptureButton v-if="selectedProject.status === 'completed'" source-type="project" :source-id="selectedProject.id" />
          </div>
        </div>
        <KanbanBoard :tasks="tasks" :projects="projectMap" :selected-project-id="selectedProjectID" :active-task-id="taskDrawerOpen ? editingTask?.id ?? null : null" :done-count="doneCount" :busy="busy || loading" :today="today" :selecting="archiveSelecting" :selected-ids="archiveSelectedIDs" @open="openTask" @add="openNewTask" @move="handleMove" @more-done="loadMoreDone" @toggle-select="toggleArchiveSelect" @quick-archive="quickArchiveTask" />
        <details v-if="selectedProjectID" class="project-records" @toggle="recordsExpanded = ($event.target as HTMLDetailsElement).open"><summary>项目笔记</summary><RecordsPanel v-if="recordsExpanded" :key="selectedProjectID" :project-id="selectedProjectID" /></details>
      </template>

      <div v-else-if="view === 'today'" class="today-view">
        <h2>今天</h2>
        <p class="projects-muted">跨项目查看逾期、今天到期和正在进行的事项；下一步由你选择。</p>
        <p v-if="todayView && !todaySections.some(section => section.tasks.length)" class="projects-muted">今天没有待处理事项，可以从看板选择一个下一步。</p>
        <section v-for="section in todaySections" :key="section.title" class="today-section">
          <div class="today-section__heading"><h3>{{ section.title }}</h3><span>{{ section.tasks.length }}</span></div>
          <p v-if="!section.tasks.length" class="projects-muted">暂无任务</p>
          <article v-for="task in shownTodayTasks(section)" :key="task.id" class="today-task">
            <button type="button" class="today-task__complete" :disabled="busy" :aria-label="`完成任务：${task.title}`" @click="changeTaskStatus(task, 'done')"><span aria-hidden="true">✓</span></button>
            <button type="button" class="today-task__open" @click="openTask(task)"><span class="today-task__title">{{ task.title }}</span><small v-if="task.due_date" :class="{ 'is-overdue': section.key === 'overdue' }">{{ task.due_date }}</small></button>
            <button type="button" class="today-task__project" :aria-label="`查看项目：${projectMap[task.project_id]?.title}`" @click="openProject(projectMap[task.project_id]!)">{{ projectMap[task.project_id]?.title }}</button>
          </article>
          <el-button v-if="section.key === 'next' && section.tasks.length > nextVisibleLimit" text @click="nextExpanded = !nextExpanded">{{ nextExpanded ? '收起下一步' : `查看全部下一步（${section.tasks.length}）` }}</el-button>
        </section>
      </div>

      <div v-else class="project-list-view">
        <div class="project-list-view__heading"><h2>项目列表</h2><el-button @click="openProjectForm()">+ 新建项目</el-button></div>
        <p v-if="route.query.classify === 'unclassified'" class="projects-muted">正在整理未分类项目，可通过编辑选择工作或生活。<RouterLink to="/projects?view=list">查看全部项目</RouterLink></p>
        <div class="archive-controls">
          <el-button :type="!archivedView ? 'primary' : 'default'" text @click="setQuery({ tasks: '' })">项目</el-button>
          <el-button :type="archivedView ? 'primary' : 'default'" text @click="setQuery({ tasks: 'archived' })">已归档任务</el-button>
        </div>
        <template v-if="archivedView">
          <p class="projects-muted">仅显示手动归档的已完成任务，完成时间与历史统计保持不变。</p>
          <p v-if="!loading && !error && !tasks.length" class="projects-muted">当前项目范围内暂无归档任务。</p>
          <article v-for="task in tasks" :key="task.id" class="today-task">
            <button class="today-task__open" @click="openTask(task)"><span class="today-task__title">{{ task.title }}</span><small>{{ projectMap[task.project_id]?.title }} · 完成 {{ task.completed_at ? new Date(task.completed_at).toLocaleString() : '时间未记录' }} · 归档 {{ task.archived_at ? new Date(task.archived_at).toLocaleString() : '' }}</small></button>
            <el-button text :disabled="busy" @click="archiveTask(task)">取消归档</el-button>
          </article>
          <el-button v-if="archivedHasMore" :loading="busy" @click="loadMoreArchived">加载更多归档任务</el-button>
        </template>
        <template v-else>
          <div v-if="!loading && !error && !filteredProjects.length" class="project-list-empty">
            <p class="projects-muted">{{ route.query.classify === 'unclassified' ? '没有未分类项目。' : '还没有项目。创建一个项目后，就可以记录任务。' }}</p>
            <el-button v-if="!projects.length" @click="openProjectForm()">+ 新建项目</el-button>
          </div>
          <div v-else class="project-list-grid">
            <article v-for="project in filteredProjects" :key="project.id" class="project-list-card" :style="{ '--project-accent': project.accent || 'var(--steep-sienna)' }">
              <div class="project-list-card__main">
                <div class="project-list-card__head">
                  <span class="project-list-card__badge" aria-hidden="true">{{ projectIcon(project) }}</span>
                  <div class="project-list-card__title">
                    <h3>{{ project.title }}</h3>
                    <div class="project-list-card__tags">
                      <el-tag size="small" effect="plain">{{ projectStatusLabel(project.status) }}</el-tag>
                      <el-tag size="small" effect="plain">{{ project.context === 'work' ? '工作' : project.context === 'life' ? '生活' : '未分类' }}</el-tag>
                    </div>
                  </div>
                </div>
                <p v-if="project.description" class="project-list-card__desc">{{ project.description }}</p>
                <div class="project-list-card__progress">
                  <div class="project-list-card__progress-track"><span :style="{ width: `${projectProgress(project)}%` }" /></div>
                  <small>{{ openCount(project) }} 项未完成 · {{ project.doing_task_count }} 项进行中 · {{ project.done_task_count }} 项历史已完成<span v-if="project.archived_task_count"> · {{ project.archived_task_count }} 项已归档</span></small>
                </div>
              </div>
              <div class="project-list-card__actions">
                <el-button text @click="openProject(project)">打开看板</el-button>
                <el-button text @click="openProjectForm(project)">编辑</el-button>
                <el-button v-if="project.status === 'active' || project.status === 'paused'" text @click="setProjectStatus(project, 'completed')">标记项目完成</el-button>
                <LifeCaptureButton v-if="project.status === 'completed'" source-type="project" :source-id="project.id" />
                <el-button v-if="project.status === 'active'" text @click="setProjectStatus(project, 'paused')">暂停</el-button>
                <el-button v-else text @click="setProjectStatus(project, 'active')">恢复</el-button>
                <el-button v-if="project.status !== 'archived'" text @click="setProjectStatus(project, 'archived')">归档</el-button>
              </div>
            </article>
          </div>
        </template>
      </div>
    </div>

    <TaskDrawer ref="taskDrawer" v-model="taskDrawerOpen" :task="editingTask" :projects="projects" :default-project-id="selectedProjectID" :default-status="newTaskStatus" :busy="busy" :save-error="drawerError" @save="saveTask" @status="changeTaskStatus" @delete="removeTask" @archive="archiveTask" @replace="replaceTask" />

    <el-dialog append-to-body v-model="projectDialogOpen" :title="editingProject ? '编辑项目' : '新建项目'" width="min(460px, 92vw)">
      <el-form label-position="top" @submit.prevent="saveProject">
        <el-form-item label="项目名称"><el-input v-model="projectForm.title" maxlength="160" show-word-limit /></el-form-item>
        <el-form-item label="场景"><el-select v-model="projectForm.context" aria-label="项目场景"><el-option label="工作" value="work" /><el-option label="生活" value="life" /><el-option label="未分类" value="unclassified" /></el-select></el-form-item>
        <el-form-item label="项目目标 / 说明"><el-input v-model="projectForm.description" type="textarea" :rows="3" maxlength="4000" show-word-limit /></el-form-item>
        <div class="project-form-row">
          <el-form-item label="图标"><el-input v-model="projectForm.icon" maxlength="8" placeholder="可选" /></el-form-item>
          <el-form-item label="强调色">
            <el-select v-model="projectForm.accent" placeholder="默认">
              <el-option label="默认灰" value="" />
              <el-option label="静蓝" value="#6b9dcc" />
              <el-option label="灰绿" value="#7ca98e" />
              <el-option label="暖橙" value="#c79967" />
              <el-option label="柔紫" value="#9a8cba" />
            </el-select>
          </el-form-item>
        </div>
      </el-form>
      <template #footer><el-button @click="projectDialogOpen = false">取消</el-button><el-button type="primary" :loading="busy" :disabled="!projectForm.title.trim()" @click="saveProject">保存</el-button></template>
    </el-dialog>
  </PageShell>
</template>

<script setup lang="ts">
import PageShell from '@/components/PageShell.vue'
import { computed, h, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { onBeforeRouteLeave, useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import LifeCaptureButton from '@/components/life/LifeCaptureButton.vue'
import PageHeader from '@/components/PageHeader.vue'
import KanbanBoard from '@/components/projects/KanbanBoard.vue'
import TaskDrawer from '@/components/projects/TaskDrawer.vue'
import RecordsPanel from '@/components/RecordsPanel.vue'
import { subscribeTaskChanges } from '@/task-changes'
import { APIRequestError } from '@/api/http'
import { rememberProject } from '@/utils/recentProject'
import { archiveTasks, createProject, createTask, deleteTask, getTask, getTodayView, listProjects, listTasks, moveTask, updateProject, updateTask, type ProjectContext, type Project, type ProjectStatus, type ProjectTask, type TaskInput, type TaskStatus, type TodayView } from '@/api/projects'

import { groupTodayTasks, localCalendarDate } from '@/utils/projectTasks'

type View = 'board' | 'today' | 'list'
const tabs: { key: View; label: string }[] = [{ key: 'board', label: '看板' }, { key: 'today', label: '今天' }, { key: 'list', label: '项目列表' }]
const route = useRoute()
const router = useRouter()
const projects = ref<Project[]>([])
const tasks = ref<ProjectTask[]>([])
const recordsExpanded = ref(false)
const loading = ref(false)
const busy = ref(false)
const error = ref('')
const taskDrawerOpen = ref(false)
const taskDrawer = ref<{ canReplace: () => Promise<boolean> } | null>(null)
const drawerError = ref('')
const optimisticDoneDelta = ref(0)
const editingTask = ref<ProjectTask | null>(null)
const newTaskStatus = ref<TaskStatus>('inbox')
const projectDialogOpen = ref(false)
const editingProject = ref<Project | null>(null)
const projectForm = reactive({ title: '', description: '', icon: '', accent: '', context: 'unclassified' as ProjectContext })
let loadSequence = 0
let loadController: AbortController | undefined
let loadScope = ''
let taskOpenSequence = 0
const donePageSize = 20
const projectFilterStorageKey = 'learnos:project-filter'

function readProjectFilter() {
  try { return localStorage.getItem(projectFilterStorageKey) ?? 'all' } catch { return 'all' }
}
const savedProjectKey = ref(readProjectFilter())
const view = computed<View>(() => tabs.some(tab => tab.key === route.query.view) ? route.query.view as View : 'board')
const archivedView = computed(() => view.value === 'list' && route.query.tasks === 'archived')
const archivedHasMore = ref(false)
const explicitProjectKey = computed(() => typeof route.query.project === 'string' ? route.query.project : null)
const requestedProjectKey = computed(() => explicitProjectKey.value ?? (view.value === 'board' ? savedProjectKey.value : 'all'))
const selectedProjectID = computed(() => {
  const id = Number(requestedProjectKey.value)
  return Number.isSafeInteger(id) && id > 0 && projects.value.some(project => project.id === id && (explicitProjectKey.value !== null || project.status !== 'archived')) ? id : null
})
const projectKey = computed(() => selectedProjectID.value === null ? 'all' : String(selectedProjectID.value))
const selectedProject = computed(() => projects.value.find(project => project.id === selectedProjectID.value) ?? null)
const projectMap = computed<Record<number, Project>>(() => Object.fromEntries(projects.value.map(project => [project.id, project])))
const doneCount = computed(() => (selectedProject.value ? selectedProject.value.done_task_count - (selectedProject.value.archived_task_count ?? 0) : projects.value.filter(project => project.status !== 'archived').reduce((sum, project) => sum + project.done_task_count - (project.archived_task_count ?? 0), 0)) + optimisticDoneDelta.value)
const today = ref(localCalendarDate(new Date()))
const todayView = ref<TodayView | null>(null)
const todaySections = computed(() => groupTodayTasks(todayView.value, today.value))
const nextVisibleLimit = 6
const nextExpanded = ref(false)
const filteredProjects = computed(() => projects.value.filter(item => route.query.classify !== 'unclassified' || !item.context || item.context === 'unclassified'))
const archiveSelecting = ref(false)
const archiveSelectedIDs = ref<number[]>([])
const doneTasksOnBoard = computed(() => tasks.value.filter(task => task.status === 'done' && !task.archived_at).length)
function toggleArchiveSelecting() {
  archiveSelecting.value = !archiveSelecting.value
  archiveSelectedIDs.value = []
}
function toggleArchiveSelect(id: number) {
  archiveSelectedIDs.value = archiveSelectedIDs.value.includes(id)
    ? archiveSelectedIDs.value.filter(value => value !== id)
    : [...archiveSelectedIDs.value, id]
}
watch(tasks, () => {
  archiveSelectedIDs.value = []
  archiveSelecting.value = false
})
watch(view, () => {
  archiveSelectedIDs.value = []
  archiveSelecting.value = false
})
const boardSummary = computed(() => {
  const openTodo = tasks.value.filter(task => (task.status === 'inbox' || task.status === 'next') && !task.archived_at).length
  const doing = tasks.value.filter(task => task.status === 'doing' && !task.archived_at).length
  const done = Math.max(0, doneCount.value)
  if (!openTodo && !doing && !done) return '暂无任务'
  return `进行中 ${doing} · 待处理 ${openTodo} · 已完成 ${done}`
})
function shownTodayTasks(section: ReturnType<typeof groupTodayTasks>[number]) { return section.key === 'next' && !nextExpanded.value ? section.tasks.slice(0, nextVisibleLimit) : section.tasks }
function projectStatusLabel(status: ProjectStatus) { return { active: '进行中', paused: '已暂停', completed: '已完成', archived: '已归档' }[status] }
function openCount(project: Project) { return project.open_task_count }
function projectIcon(project: Project) { return project.icon?.trim() || project.title.trim().slice(0, 1) || '项' }
function projectProgress(project: Project) {
  const total = project.open_task_count + project.done_task_count
  if (total <= 0) return 0
  return Math.min(100, Math.round((project.done_task_count / total) * 100))
}
function message(reason: unknown) { return reason instanceof Error ? reason.message : '操作失败，请重试' }
// 拖拽失败时保留接口给出的冲突说明，并给出重新载入的动作。
function reportMoveFailure(reason: unknown) {
  const detail = reason instanceof APIRequestError ? reason.message : ''
  const text = `任务状态更新失败，已恢复原位置。${detail ? ` ${detail}` : ''}`
  if (!(reason instanceof APIRequestError) || reason.status !== 409) { ElMessage.error(text); return }
  ElMessage({
    type: 'error', duration: 0, showClose: true,
    message: h('span', { style: 'display:inline-flex;align-items:center;gap:10px;flex-wrap:wrap' }, [
      h('span', text),
      h('button', { type: 'button', style: 'border:1px solid currentColor;border-radius:6px;background:transparent;color:inherit;font:inherit;font-size:12px;line-height:1.6;padding:2px 10px;cursor:pointer', onClick: () => { void load() } }, '重新载入'),
    ]),
  })
}

async function load(options?: { silent?: boolean }) {
  const sequence = ++loadSequence
  loadController?.abort()
  const controller = loadController = new AbortController()
  const scope = view.value === 'today' ? `today:${today.value}` : `${requestedProjectKey.value}:${view.value}:${archivedView.value}`
  if (scope !== loadScope) { tasks.value = []; todayView.value = null; loadScope = scope }
  if (!options?.silent) loading.value = true
  error.value = ''
  try {
    const projectList = await listProjects(controller.signal)
    if (sequence !== loadSequence) return
    projects.value = projectList
    const id = selectedProjectID.value
    if (view.value === 'today') {
      const result = await getTodayView(today.value, undefined, controller.signal)
      if (sequence !== loadSequence) return
      todayView.value = result
      tasks.value = todaySections.value.flatMap(section => section.tasks)
      return
    }
    if (archivedView.value) {
      const result = await listTasks({ projectId: id ?? undefined, archived: true, limit: 51, signal: controller.signal })
      if (sequence !== loadSequence) return
      archivedHasMore.value = result.length > 50; tasks.value = result.slice(0, 50); return
    }
    const filter = { projectId: id ?? undefined }
    const columns = await Promise.all([
      listTasks({ ...filter, status: 'inbox', signal: controller.signal }),
      listTasks({ ...filter, status: 'next', signal: controller.signal }),
      listTasks({ ...filter, status: 'doing', signal: controller.signal }),
      listTasks({ ...filter, status: 'done', limit: donePageSize, signal: controller.signal }),
    ])
    if (sequence !== loadSequence) return
    tasks.value = columns.flat()
  } catch (reason) {
    if (sequence === loadSequence && !controller.signal.aborted) error.value = message(reason)
  } finally {
    if (sequence === loadSequence) loading.value = false
  }
}
async function run(action: () => Promise<void>) {
  if (busy.value) return
  busy.value = true
  try { await action(); await load() } catch (reason) { ElMessage.error(message(reason)); await load() } finally { busy.value = false }
}
function setQuery(patch: Record<string, string>) {
  return router.replace({ path: '/projects', query: { project: projectKey.value, view: view.value, ...(archivedView.value ? { tasks: 'archived' } : {}), ...patch } })
}
async function selectProject(key: string) {
  if (key === 'new') { openProjectForm(); return }
  const project = projects.value.find(item => String(item.id) === key && item.status !== 'archived')
  if (project) rememberProject(project.id)
  await setQuery({ project: key })
  if (route.query.project !== key || (key !== 'all' && !project)) return
  savedProjectKey.value = key
  try { localStorage.setItem(projectFilterStorageKey, key) } catch { /* storage unavailable */ }
}
function setView(next: View) { setQuery({ view: next }) }
function openProject(project: Project) { rememberProject(project.id); setQuery({ project: String(project.id), view: 'board' }) }
async function maySwitchTask() { return !taskDrawerOpen.value || !taskDrawer.value || await taskDrawer.value.canReplace() }
async function openNewTask(status: TaskStatus) {
  if (busy.value || !await maySwitchTask()) return
  taskDrawerOpen.value = false
  await nextTick()
  editingTask.value = null
  newTaskStatus.value = status
  drawerError.value = ''
  taskDrawerOpen.value = true
}
async function openTask(task: ProjectTask) {
  if (busy.value || !await maySwitchTask()) return
  editingTask.value = task
  drawerError.value = ''
  taskDrawerOpen.value = true
}
async function persistTask(action: () => Promise<ProjectTask>, creating = false) {
  if (busy.value) return
  busy.value = true
  drawerError.value = ''
  const openID = editingTask.value?.id
  try {
    const saved = await action()
    rememberProject(saved.project_id)
    if (creating) taskDrawerOpen.value = false
    else if (taskDrawerOpen.value && editingTask.value?.id === openID && saved.id === openID) editingTask.value = saved
    await load()
    ElMessage.success(creating ? '任务已创建' : '任务已保存')
  } catch (reason) { drawerError.value = message(reason); ElMessage.error(message(reason)) }
  finally { busy.value = false }
}
async function saveTask(input: TaskInput) {
  const task = editingTask.value
  await persistTask(() => task ? updateTask(task.id, { ...input, expected_updated_at: task.updated_at }) : createTask(input), !task)
}
function replaceTask(task: ProjectTask) { if (editingTask.value?.id === task.id) editingTask.value = task }
async function changeTaskStatus(task: ProjectTask, status: TaskStatus) {
  if (task.status === status) return
  await persistTask(() => updateTask(task.id, { status, expected_updated_at: task.updated_at }))
}
async function quickArchiveTask(task: ProjectTask) {
  if (busy.value || loading.value || task.archived_at) return
  busy.value = true
  const originalTasks = tasks.value
  tasks.value = originalTasks.filter(item => item.id !== task.id)
  if (editingTask.value?.id === task.id) taskDrawerOpen.value = false
  try {
    await archiveTasks([task.id])
    await load({ silent: true })
    const handle = ElMessage({
      type: 'success',
      duration: 4500,
      message: h('span', { style: 'display:inline-flex;align-items:center;gap:10px;flex-wrap:wrap' }, [
        h('span', `已归档「${task.title}」`),
        h('button', {
          type: 'button',
          style: 'border:0;border-radius:999px;background:var(--color-accent-soft);color:var(--color-accent);font:inherit;font-size:12px;padding:2px 10px;cursor:pointer',
          onClick: async () => {
            handle.close()
            try {
              await archiveTasks([task.id], false)
              await load({ silent: true })
              ElMessage.success('已撤销归档')
            } catch (reason) {
              ElMessage.error(message(reason))
            }
          },
        }, '撤销'),
      ]),
    })
  } catch (reason) {
    tasks.value = originalTasks
    ElMessage.error(message(reason))
  } finally {
    busy.value = false
  }
}
async function archiveTask(task: ProjectTask) {
  if (task.archived_at) {
    await run(async () => { await archiveTasks([task.id], false); taskDrawerOpen.value = false; ElMessage.success('已取消归档，任务恢复至已完成列') })
  } else await confirmArchive([task.id])
}
async function confirmArchive(ids: number[]) {
  if (busy.value || !ids.length) return
  try { await ElMessageBox.confirm(`归档 ${ids.length} 个已完成任务？任务将从日常看板隐藏，历史记录仍然保留。`, '确认归档', { confirmButtonText: '归档', cancelButtonText: '取消' }) } catch { return }
  await run(async () => { await archiveTasks(ids); if (editingTask.value && ids.includes(editingTask.value.id)) taskDrawerOpen.value = false; ElMessage.success(`已归档 ${ids.length} 个任务`) })
}
async function loadMoreArchived() {
  if (busy.value || loading.value) return
  busy.value = true
  const sequence = loadSequence
  try {
    const result = await listTasks({ projectId: selectedProjectID.value ?? undefined, archived: true, limit: 51, offset: tasks.value.length })
    if (sequence === loadSequence) { archivedHasMore.value = result.length > 50; tasks.value.push(...result.slice(0, 50)) }
  } catch (reason) { ElMessage.error(message(reason)) } finally { busy.value = false }
}
async function removeTask(task: ProjectTask) {
  try {
    await ElMessageBox.confirm(`删除任务“${task.title}”？删除后无法恢复。`, '确认删除', { type: 'warning' })
    await run(async () => { await deleteTask(task.id); taskDrawerOpen.value = false; ElMessage.success('任务已删除') })
  } catch { /* cancelled */ }
}
async function handleMove(payload: { task: ProjectTask; status: TaskStatus; before_id?: number; after_id?: number }) {
  if (busy.value || loading.value) return
  busy.value = true
  const originalTasks = tasks.value
  const scope = `${projectKey.value}:${view.value}`
  const before = originalTasks.find(task => task.id === payload.before_id)
  const after = originalTasks.find(task => task.id === payload.after_id)
  const order = before && after ? (before.sort_order + after.sort_order) / 2 : before ? before.sort_order + 1024 : after ? after.sort_order - 1024 : 1024
  optimisticDoneDelta.value = Number(payload.status === 'done') - Number(payload.task.status === 'done')
  tasks.value = originalTasks.map(task => task.id === payload.task.id ? { ...task, status: payload.status, sort_order: order } : task)
  try {
    const saved = await moveTask(payload.task.id, { status: payload.status, before_id: payload.before_id, after_id: payload.after_id, expected_updated_at: payload.task.updated_at })
    if (`${projectKey.value}:${view.value}` === scope) tasks.value = tasks.value.map(task => task.id === saved.id ? saved : task)
    optimisticDoneDelta.value = 0
    await load({ silent: true })
  } catch (reason) {
    if (`${projectKey.value}:${view.value}` === scope) tasks.value = originalTasks
    optimisticDoneDelta.value = 0
    await load({ silent: true })
    reportMoveFailure(reason)
  } finally { busy.value = false }
}
async function loadMoreDone() {
  if (busy.value || loading.value) return
  busy.value = true
  try {
    const sequence = loadSequence
    const older = await listTasks({ projectId: selectedProjectID.value ?? undefined, status: 'done', limit: donePageSize, offset: tasks.value.filter(task => task.status === 'done').length })
    if (sequence === loadSequence) tasks.value = [...tasks.value, ...older]
  } catch (reason) { ElMessage.error(message(reason)) } finally { busy.value = false }
}
function openProjectForm(project?: Project) {
  editingProject.value = project ?? null
  projectForm.context = project?.context ?? 'unclassified'
  projectForm.title = project?.title ?? ''
  projectForm.description = project?.description ?? ''
  projectForm.icon = project?.icon ?? ''
  projectForm.accent = project?.accent ?? ''
  projectDialogOpen.value = true
}
async function saveProject() {
  if (!projectForm.title.trim()) return
  await run(async () => {
    const input = { context: projectForm.context, title: projectForm.title.trim(), description: projectForm.description.trim(), icon: projectForm.icon.trim(), accent: projectForm.accent }
    if (editingProject.value) await updateProject(editingProject.value.id, input)
    else await createProject(input)
    projectDialogOpen.value = false
    ElMessage.success('项目已保存')
  })
}
async function setProjectStatus(project: Project, status: ProjectStatus) {
  await run(async () => {
    await updateProject(project.id, { status })
    if (status === 'archived' && selectedProjectID.value === project.id) setQuery({ project: 'all', view: 'list' })
  })
}
let dateTimer: number | undefined
function refreshDate() {
  const date = localCalendarDate(new Date())
  if (today.value === date) return
  today.value = date
  if (view.value === 'today') void load()
}
let stopTaskChanges: (() => void) | undefined
onMounted(() => { stopTaskChanges = subscribeTaskChanges(() => { if (!busy.value && !loading.value) void load() }); void load(); dateTimer = window.setInterval(refreshDate, 60_000); document.addEventListener('visibilitychange', refreshDate) })
onBeforeUnmount(() => { stopTaskChanges?.(); ++loadSequence; loadController?.abort(); window.clearInterval(dateTimer); document.removeEventListener('visibilitychange', refreshDate) })
onBeforeRouteLeave(async () => !taskDrawerOpen.value || !taskDrawer.value || await taskDrawer.value.canReplace())
watch(() => [selectedProjectID.value, view.value], () => { if (view.value === 'board' && selectedProject.value?.status === 'active') rememberProject(selectedProject.value.id) })
watch([requestedProjectKey, explicitProjectKey, view, archivedView], () => { void load() })
watch(() => route.query.task, async value => {
  const sequence = ++taskOpenSequence
  const id = Number(value)
  if (!value || !Number.isSafeInteger(id) || id <= 0) return
  try {
    const task = await getTask(id)
    if (sequence !== taskOpenSequence || route.query.task !== value) return
    await openTask(task)
    const query = { ...route.query }
    delete query.task
    await router.replace({ path: '/projects', query })
  } catch (reason) {
    ElMessage.error(message(reason))
    const query = { ...route.query }
    delete query.task
    await router.replace({ path: '/projects', query })
  }
}, { immediate: true })
</script>

<style scoped>
/* 归档筛选：药丸表示筛选条件，去掉描边。 */
.archive-controls { display: inline-flex; align-items: center; gap: var(--space-1); padding: var(--space-1); margin-bottom: var(--space-4); border: 0; border-radius: var(--radius-pill); background: var(--color-surface-subtle); }
.archive-controls :deep(.el-button) { margin: 0; min-height: var(--space-7); padding: 0 var(--space-3); border-radius: var(--radius-pill); }

.project-records { margin-top: var(--space-4); border-top: 0; padding-top: var(--space-4); }
.project-records summary { color: var(--text-secondary); font-size: var(--font-meta); cursor: pointer; }
.projects-switcher { width: clamp(176px, 18vw, 240px); }
.projects-toolbar { display: flex; align-items: center; justify-content: space-between; gap: var(--space-3) var(--space-4); flex-wrap: wrap; min-height: var(--space-10); margin-bottom: var(--space-4); }
.projects-toolbar__left { display: flex; align-items: center; gap: var(--space-3); flex-wrap: wrap; min-width: 0; }
.projects-toolbar__right { display: flex; align-items: center; gap: var(--space-2); flex-wrap: wrap; margin-left: auto; }
/* 视图页签：文字页签 + 强调下划线，不再是描边药丸。 */
.projects-tabs { display: inline-flex; align-items: center; gap: var(--space-4); }
.projects-tabs button { min-height: var(--space-8); padding: var(--space-2) 0; border: 0; border-bottom: 2px solid transparent; border-radius: 0; background: transparent; color: var(--text-secondary); font-size: var(--font-meta); font-weight: 500; white-space: nowrap; cursor: pointer; transition: color var(--motion-fast) var(--motion-ease-standard), border-color var(--motion-fast) var(--motion-ease-standard); }
.projects-tabs button:hover { color: var(--text-primary); }
.projects-tabs button.is-active { color: var(--text-primary); border-bottom-color: var(--color-accent); font-weight: 600; }
.projects-toolbar__meta { color: var(--text-tertiary); font-size: var(--font-caption); font-variant-numeric: tabular-nums; }
.projects-toolbar__action { height: var(--space-8); padding: 0 var(--space-3); border: 1px solid var(--control-border); border-radius: var(--radius-pill); background: var(--color-surface); color: var(--text-secondary); font-size: var(--font-caption); font-weight: 500; white-space: nowrap; cursor: pointer; transition: border-color var(--motion-fast) var(--motion-ease-standard), background-color var(--motion-fast) var(--motion-ease-standard), color var(--motion-fast) var(--motion-ease-standard), filter var(--motion-fast) var(--motion-ease-standard); }
.projects-toolbar__action:hover:not(:disabled) { border-color: var(--control-border-hover); background: var(--color-surface-hover); color: var(--text-primary); }
.projects-toolbar__action:disabled { opacity: .45; cursor: not-allowed; }
.projects-toolbar__action--primary { border-color: transparent; background: var(--color-accent-soft); color: var(--color-accent); font-weight: 600; }
.projects-toolbar__action--primary:hover:not(:disabled) { border-color: transparent; background: var(--color-accent-soft); color: var(--color-accent); filter: brightness(0.97); }
.projects-content { min-height: 360px; }
/* 项目上下文条：全页唯一的焦点块。 */
.projects-context { display: flex; align-items: center; gap: var(--space-3); margin-bottom: var(--space-4); padding: var(--space-3) var(--space-4); border: 0; border-radius: var(--radius-surface); background: color-mix(in srgb, var(--color-surface) 50%, transparent); box-shadow: var(--studio-card-shadow); }
/* 图标底块统一为 28px 圆点。 */
.projects-context__badge { display: grid; place-items: center; width: var(--space-7); height: var(--space-7); flex: none; border-radius: var(--radius-pill); background: var(--color-accent-soft); color: var(--color-accent); font-size: var(--font-meta); font-weight: 600; }
.projects-context__body { min-width: 0; flex: 1; }
.projects-context__body strong { display: block; font-size: var(--font-card-title); font-weight: 600; color: var(--text-primary); }
.projects-context__body p { margin: var(--space-1) 0 0; color: var(--text-secondary); font-size: var(--font-caption); line-height: 1.5; }
.projects-context__actions { display: flex; align-items: center; gap: var(--space-2); flex: none; }
.projects-muted { color: var(--text-tertiary); font-size: var(--font-meta); }
.today-view { max-width: 820px; }
.today-view h2, .project-list-view h2 { margin: 0 0 var(--space-2); font-size: var(--font-section-title); font-weight: 600; }
.today-section { margin-top: var(--space-6); }
/* 分区之间靠留白分组，不再用分割线。 */
.today-section__heading { display: flex; justify-content: space-between; align-items: baseline; gap: var(--space-2); margin-bottom: var(--space-2); }
.today-section__heading h3 { margin: 0; font-size: var(--font-card-title); font-weight: 600; }
/* 计数裸排：等宽数字。 */
.today-section__heading span { color: var(--text-tertiary); font-family: var(--font-numeric); font-size: var(--font-meta); font-weight: 500; font-variant-numeric: tabular-nums; }
/* 任务行：留白分组，行 hover 只变底色不位移。 */
.today-task { display: flex; align-items: center; gap: var(--space-3); width: 100%; margin-bottom: var(--space-2); padding: var(--space-2) var(--space-3); border: 0; border-radius: var(--radius-field); background: transparent; color: var(--text-primary); text-align: left; transition: background-color var(--motion-fast) var(--motion-ease-standard); }
.today-task:hover { background: var(--color-surface-hover); }
.today-task__open { display: flex; min-width: 0; flex: 1; flex-direction: column; gap: var(--space-1); border: 0; padding: 0; background: transparent; color: var(--text-primary); text-align: left; cursor: pointer; }
.today-task__title { flex: 1; font-size: var(--font-card-title); font-weight: 600; overflow-wrap: anywhere; }
.today-task__complete { display: grid; flex: none; width: var(--space-6); height: var(--space-6); place-items: center; border: 1px solid var(--control-border); border-radius: var(--radius-pill); background: var(--color-surface); color: transparent; font-size: var(--font-caption); cursor: pointer; transition: border-color var(--motion-fast) var(--motion-ease-standard), color var(--motion-fast) var(--motion-ease-standard), background-color var(--motion-fast) var(--motion-ease-standard); }
.today-task__complete:hover { color: var(--color-accent); border-color: var(--color-accent); background: var(--color-accent-soft); }
/* 项目名只是文字，不做药丸（药丸只表示状态）。 */
.today-task__project { max-width: 35%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; padding: 0; border: 0; background: transparent; color: var(--text-secondary); font-size: var(--font-caption); text-align: left; cursor: pointer; transition: color var(--motion-fast) var(--motion-ease-standard); }
.today-task__project:hover { color: var(--text-primary); }
.today-task small { color: var(--text-tertiary); font-size: var(--font-caption); }
.today-task small.is-overdue { color: var(--color-danger); }
.project-list-view { max-width: 1120px; }
.project-list-view__heading { display: flex; justify-content: space-between; align-items: center; margin-bottom: var(--space-4); }
/* 空态：无边框，直接落在画布上。 */
.project-list-empty { display: flex; flex-direction: column; align-items: center; justify-content: center; gap: var(--space-3); padding: var(--space-12) var(--space-6); border: 0; border-radius: var(--radius-surface); background: transparent; text-align: center; }
.project-list-empty p { margin: 0; }
.project-list-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--space-4); }
/* 项目卡 = 纸面：静态无描边、无阴影；底色 / 阴影 / hover 抬升由共享层 recipe 提供。
   选择器多带一层，是为了压过共享层的 .app-shell .page-shell .project-list-card 配方。 */
.projects-page .project-list-grid .project-list-card { display: flex; flex-direction: column; justify-content: space-between; gap: var(--space-4); padding: var(--card-padding); border: 0; border-radius: var(--radius-surface); }
.project-list-card__main { min-width: 0; }
.project-list-card__head { display: flex; align-items: flex-start; gap: var(--space-3); }
.project-list-card__badge { display: grid; place-items: center; width: var(--space-7); height: var(--space-7); flex: none; border-radius: var(--radius-pill); background: var(--color-accent-soft); color: var(--color-accent); font-size: var(--font-meta); font-weight: 600; }
.project-list-card__title { display: flex; min-width: 0; flex: 1; flex-direction: column; gap: var(--space-2); }
.project-list-card__title h3 { margin: 0; font-size: var(--font-card-title); font-weight: 600; line-height: 1.35; overflow-wrap: anywhere; }
.project-list-card__tags { display: flex; flex-wrap: wrap; align-items: center; gap: var(--space-2); }
.project-list-card__desc { margin: var(--space-3) 0 0; color: var(--text-secondary); font-size: var(--font-meta); line-height: 1.55; display: -webkit-box; overflow: hidden; -webkit-box-orient: vertical; -webkit-line-clamp: 2; }
.project-list-card__progress { margin-top: var(--space-3); }
.project-list-card__progress-track { height: var(--space-1); overflow: hidden; border-radius: var(--radius-pill); background: var(--color-surface-subtle); margin-bottom: var(--space-2); }
.project-list-card__progress-track span { display: block; height: 100%; border-radius: var(--radius-pill); background: var(--project-accent, var(--color-accent)); transition: width var(--motion-base) var(--motion-ease-standard); }
.project-list-card__progress small { display: block; color: var(--text-tertiary); font-size: var(--font-caption); font-variant-numeric: tabular-nums; }
/* 操作区靠留白分组，不再用分割线。 */
.project-list-card__actions { display: flex; align-items: center; justify-content: flex-start; flex-wrap: wrap; gap: var(--space-1); padding-top: var(--space-3); border-top: 0; }
.project-list-card__actions :deep(.el-button) { margin: 0; padding: var(--space-2) var(--space-3); }
.project-form-row { display: grid; grid-template-columns: 1fr 1fr; gap: var(--space-3); }
.project-form-row :deep(.el-select) { width: 100%; }
@media (max-width: 820px) { .project-list-grid { grid-template-columns: 1fr; } }
@media (max-width: 820px) { .projects-page :deep(.page-header) { align-items: flex-start; } .projects-page :deep(.page-header__actions) { width: 100%; margin-left: 0; } .projects-toolbar__left { width: 100%; } .projects-toolbar__right { width: 100%; margin-left: 0; justify-content: space-between; } .projects-switcher { width: 100%; } .projects-tabs { width: 100%; gap: var(--space-4); } .projects-context { flex-wrap: wrap; } .today-task { flex-wrap: wrap; } .today-task__project { margin-left: calc(var(--space-6) + var(--space-3)); max-width: calc(100% - var(--space-6) - var(--space-3)); } }
</style>
