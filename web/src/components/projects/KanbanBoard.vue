<template>
  <div class="kanban-scroll">
    <div class="kanban-grid">
      <section v-for="column in columns" :key="column.status" class="kanban-column" :class="[`kanban-column--${column.status}`, { 'is-drop-target': dropTarget === column.status, 'is-dragging': isDragging }]" :aria-label="column.label">
        <header class="kanban-column__header">
          <div>
            <div class="kanban-column__title">
              <span class="kanban-column__dot" aria-hidden="true" />
              <h2>{{ column.label }}</h2>
              <span class="kanban-column__count" :class="{ 'is-active': column.status === 'doing' && counts.doing > 0 }" :title="column.status === 'done' ? `已加载 ${lists.done.length} 条，共 ${counts.done} 条` : undefined" :aria-label="column.status === 'done' ? `已加载 ${lists.done.length} 条，共 ${counts.done} 条` : undefined">{{ column.status === 'done' && counts.done > lists.done.length ? `${lists.done.length} / ${counts.done}` : counts[column.status] }}</span>
            </div>
            <small v-if="column.status === 'doing' && counts.doing > 3">建议减少同时进行的任务</small>
          </div>
          <button type="button" class="kanban-column__quick-add" :aria-label="`在${column.label}新建任务`" :title="`添加到${column.label}`" @click="$emit('add', column.status)">+</button>
        </header>
        <VueDraggable
          v-model="lists[column.status]"
          class="kanban-column__cards"
          :class="{ 'is-dragging': isDragging, 'is-dragging-empty': isDragging && !lists[column.status].length }"
          :data-status="column.status"
          :group="{ name: 'project-tasks' }"
          :disabled="busy"
          :delay="240"
          :touch-start-threshold="8"
          :fallback-tolerance="8"
          :bubble-scroll="false"
          :filter="selecting ? '.task-card' : undefined"
          :on-move="onDragMove"
          :delay-on-touch-only="true"
          :animation="280"
          easing="cubic-bezier(0.34, 1.56, 0.64, 1)"
          ghost-class="task-card--ghost"
          chosen-class="task-card--chosen"
          drag-class="task-card--dragging"
          @start="onDragStart"
          @end="onDragEnd"
        >
          <div
            v-for="task in lists[column.status]"
            :key="task.id"
            class="task-card"
            :class="{ 'task-card--selected': activeTaskId === task.id, 'task-card--done': column.status === 'done' }"
            :data-task-id="task.id"
            role="button"
            tabindex="0"
            :aria-label="`打开任务：${task.title}`"
            @click="openTaskFromCard(task, $event)"
            @keydown.enter.stop.prevent="openTaskFromCard(task)"
            @keydown.space.stop.prevent="openTaskFromCard(task)"
          >
            <div class="task-card__head">
              <input v-if="selecting && column.status === 'done'" class="archive-checkbox" type="checkbox" :checked="selectedSet.has(task.id)" :aria-label="`选择归档：${task.title}`" :disabled="busy" @click.stop @keydown.stop @change="$emit('toggleSelect', task.id)" />
              <div class="task-card__top">
                <div class="task-card__body" tabindex="-1">
                  <strong>{{ task.title }}</strong>
                  <span v-if="task.description" class="task-card__summary">{{ task.description }}</span>
                </div>
              </div>
              <button
                v-if="column.status === 'done' && !selecting"
                type="button"
                class="task-card__archive"
                :disabled="busy"
                :aria-label="`快速归档：${task.title}`"
                title="快速归档"
                @click.stop="$emit('quickArchive', task)"
                @keydown.stop
              >归档</button>
            </div>
            <div class="task-card__footer">
              <span v-if="selectedProjectId === null" class="task-card__project" :style="{ '--project-accent': projects[task.project_id]?.accent || 'var(--text-tertiary)' }">{{ projects[task.project_id]?.title || '项目' }}</span>
              <span class="task-card__priority" :class="`task-card__priority--${task.priority}`">{{ taskPriorityLabel(task.priority) }}</span>
              <span v-if="task.due_date" class="task-card__due" :class="{ 'task-card__due--overdue': task.due_date < today && task.status !== 'done' }">{{ dueLabel(task.due_date, task.status) }}</span>
            </div>
          </div>
        </VueDraggable>
        <button class="kanban-column__add" type="button" @click="$emit('add', column.status)">+ 添加任务</button>
        <button v-if="column.status === 'done' && counts.done > lists.done.length" class="kanban-column__more" type="button" @click="$emit('moreDone')">加载更早的已完成任务</button>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, reactive, ref, watch } from 'vue'
import { VueDraggable } from 'vue-draggable-plus'
import { localCalendarDate, taskDueDate, taskPriorityLabel } from '@/utils/projectTasks'
import type { Project, ProjectTask, TaskStatus } from '@/api/projects'

const props = defineProps<{ tasks: ProjectTask[]; projects: Record<number, Project>; selectedProjectId: number | null; activeTaskId?: number | null; doneCount: number; busy: boolean; today?: string; selecting?: boolean; selectedIds?: number[] }>()
const emit = defineEmits<{
  (e: 'open', task: ProjectTask): void
  (e: 'add', status: TaskStatus): void
  (e: 'move', payload: { task: ProjectTask; status: TaskStatus; before_id?: number; after_id?: number }): void
  (e: 'moreDone'): void
  (e: 'toggleSelect', id: number): void
  (e: 'quickArchive', task: ProjectTask): void
}>()
const columns: { status: TaskStatus; label: string }[] = [
  { status: 'inbox', label: '待整理' },
  { status: 'next', label: '下一步' },
  { status: 'doing', label: '进行中' },
  { status: 'done', label: '已完成' },
]
const lists = reactive<Record<TaskStatus, ProjectTask[]>>({ inbox: [], next: [], doing: [], done: [] })
const selectedSet = computed(() => new Set(props.selectedIds ?? []))
const suppressCardClick = ref(false)
const isDragging = ref(false)
const dropTarget = ref<TaskStatus | null>(null)
let dragScope: number | null = null
let clickSuppressionTimer: number | undefined
const today = computed(() => props.today ?? localCalendarDate(new Date()))
const counts = computed<Record<TaskStatus, number>>(() => ({
  inbox: props.tasks.filter(task => task.status === 'inbox').length,
  next: props.tasks.filter(task => task.status === 'next').length,
  doing: props.tasks.filter(task => task.status === 'doing').length,
  done: props.doneCount,
}))

function restoreLists() {
  for (const column of columns) {
    lists[column.status] = props.tasks.filter(task => task.status === column.status).sort((a, b) => a.sort_order - b.sort_order || a.id - b.id)
  }
}
watch(() => props.tasks, restoreLists, { immediate: true })
onBeforeUnmount(() => window.clearTimeout(clickSuppressionTimer))

function openTaskFromCard(task: ProjectTask, event?: MouseEvent) {
  if (suppressCardClick.value) return
  if (props.selecting && task.status === 'done') { emit('toggleSelect', task.id); return }
  const clickedBody = event?.target instanceof HTMLElement ? event.target.closest<HTMLElement>('.task-card__body') : null
  const focusTarget = clickedBody || (event?.currentTarget instanceof HTMLElement ? event.currentTarget : null)
  focusTarget?.focus({ preventScroll: true })
  emit('open', task)
}
function onDragStart() {
  if (clickSuppressionTimer) window.clearTimeout(clickSuppressionTimer)
  suppressCardClick.value = true
  isDragging.value = true
  dragScope = props.selectedProjectId
}
function onDragMove(event: { to: HTMLElement }) {
  const status = event.to.dataset.status as TaskStatus
  const valid = !props.busy && props.selectedProjectId === dragScope && columns.some(column => column.status === status)
  dropTarget.value = valid ? status : null
  return valid
}
function onDragEnd(event: { item: HTMLElement; to: HTMLElement; from?: HTMLElement; newIndex?: number; oldIndex?: number }) {
  try {
    const id = Number(event.item.dataset.taskId)
    const status = event.to.dataset.status as TaskStatus
    const task = props.tasks.find(item => item.id === id)
    if (!task || props.busy || props.selectedProjectId !== dragScope || !columns.some(column => column.status === status)) { restoreLists(); return }
    // Preserve existing reorder operations, but unchanged placement is a no-op.
    if (event.from === event.to && event.oldIndex === event.newIndex) { restoreLists(); return }
    // VueDraggable reconciles the DOM during the end event. The dropped card
    // may already have been removed from the target DOM before Vue renders it.
    const otherIDs = Array.from(event.to.querySelectorAll<HTMLElement>(':scope > .task-card'))
      .map(card => Number(card.dataset.taskId)).filter(cardID => cardID !== id)
    const index = Math.min(event.newIndex ?? otherIDs.length, otherIDs.length)
    emit('move', { task, status, before_id: otherIDs[index - 1], after_id: otherIDs[index] })
  } finally {
    isDragging.value = false
    dropTarget.value = null
    // Sortable dispatches click after dragend. Keep the card from opening the
    // drawer when a long press was used to move it.
    if (clickSuppressionTimer) window.clearTimeout(clickSuppressionTimer)
    clickSuppressionTimer = window.setTimeout(() => {
      suppressCardClick.value = false
      clickSuppressionTimer = undefined
    }, 250)
  }
}

function dueLabel(value: string, status: TaskStatus) {
  value = taskDueDate(value) ?? value
  if (value === today.value) return '今天'
  const tomorrow = new Date()
  tomorrow.setDate(tomorrow.getDate() + 1)
  if (value === localCalendarDate(tomorrow)) return '明天'
  if (value < today.value && status !== 'done') {
    const days = Math.max(1, Math.round((Date.parse(today.value) - Date.parse(value)) / 86400000))
    return `逾期 ${days} 天`
  }
  return `${Number(value.slice(5, 7))}月${Number(value.slice(8, 10))}日`
}
</script>

<style scoped>
.archive-checkbox { width: var(--space-4); height: var(--space-4); margin: var(--space-1) 0 0; flex: none; accent-color: var(--color-primary); cursor: pointer; }
.kanban-scroll { width: 100%; min-width: 0; max-width: 100%; overflow-x: auto; overscroll-behavior-x: contain; padding: var(--space-1) var(--space-2) var(--space-4); margin: 0 calc(var(--space-2) * -1); scrollbar-color: var(--border-default) transparent; }
.kanban-grid { display: grid; grid-template-columns: repeat(4, minmax(256px, 1fr)); gap: var(--space-4); min-width: 1090px; align-items: stretch; }
/* 列本身不画卡片：透明、无描边、无阴影，层级只由任务卡的纸面与留白表达。 */
.kanban-column { display: flex; flex-direction: column; min-width: 0; min-height: 360px; padding: var(--space-2) var(--space-2) var(--space-3); border: 0; background: transparent; transition: background-color var(--motion-fast) var(--motion-ease-standard), outline-color var(--motion-fast) var(--motion-ease-standard); }
.kanban-column.is-drop-target { background: color-mix(in srgb, var(--color-accent-soft) 52%, transparent); outline: 1.5px dashed color-mix(in srgb, var(--color-accent) 55%, transparent); outline-offset: -1.5px; }
.kanban-column__header { display: flex; justify-content: space-between; align-items: flex-start; gap: var(--space-2); min-height: var(--control-height); margin-bottom: 0; padding: 0 0 var(--space-2); }
.kanban-column__title { display: flex; align-items: center; gap: var(--space-2); min-width: 0; }
.kanban-column__dot { width: 8px; height: 8px; flex: none; border-radius: var(--radius-pill); background: var(--text-tertiary); }
.kanban-column--next .kanban-column__dot { background: var(--color-accent); }
.kanban-column--doing .kanban-column__dot { background: var(--color-warning); }
.kanban-column--done .kanban-column__dot { background: var(--color-success); }
.kanban-column__header h2 { margin: 0; color: var(--text-primary); font-size: var(--font-meta); font-weight: 600; letter-spacing: -.01em; }
.kanban-column__header small { display: block; margin: var(--space-1) 0 0 var(--space-4); color: var(--color-warning); font-size: var(--font-caption); line-height: 1.4; }
/* 列头计数：等宽数字裸排，不做药丸。 */
.kanban-column__count { flex: none; color: var(--text-tertiary); font-family: var(--font-numeric); font-size: var(--font-meta); font-weight: 500; font-variant-numeric: tabular-nums; }
.kanban-column__count.is-active { color: var(--color-accent); }
.kanban-column__quick-add { display: grid; place-items: center; width: var(--space-7); height: var(--space-7); flex: none; padding: 0; border: 0; border-radius: var(--radius-pill); background: transparent; color: var(--text-tertiary); font-size: var(--font-card-title); line-height: 1; cursor: pointer; transition: background-color var(--motion-fast) var(--motion-ease-standard), color var(--motion-fast) var(--motion-ease-standard); }
.kanban-column__quick-add:hover { background: var(--color-surface-subtle); color: var(--text-primary); }
.kanban-column__quick-add:focus-visible { outline: 2px solid var(--color-focus); outline-offset: 2px; }
.kanban-column__cards { display: flex; flex-direction: column; flex: 1 1 auto; gap: var(--space-3); padding: 0 0 var(--space-12); min-height: 220px; }
.kanban-column.is-dragging .kanban-column__add,
.kanban-column.is-dragging .kanban-column__more { pointer-events: none; opacity: .35; }
/* 任务卡 = 纸面上的一块淡色：静态半透（50% 纸面叠在画布上，底纹能透出来）、无描边无阴影，
   圆角用行级档 --radius-field，避免在画布上切出一排白色大圆角块。
   hover 才浮成实心纸面并抬升（位移 + 阴影由共享层 recipe 提供）。
   选择器多带一层，是为了压过共享层的 .app-shell .page-shell .task-card 配方。 */
.kanban-scroll .kanban-column__cards .task-card { position: relative; display: grid; min-width: 0; gap: var(--space-2); padding: var(--space-4); border: 0; border-radius: var(--radius-field); background: color-mix(in srgb, var(--color-surface) 25%, transparent); cursor: grab; transition: transform var(--motion-spring) var(--ease-spring), background-color var(--motion-base) var(--motion-ease-standard), box-shadow var(--motion-base) var(--motion-ease-standard), opacity var(--motion-fast) var(--motion-ease-standard); }
.kanban-scroll .kanban-column__cards .task-card:active { cursor: grabbing; }
@media (hover: hover) {
  .kanban-scroll .kanban-column__cards .task-card:hover { background-color: var(--color-surface); }
}
.kanban-scroll .kanban-column__cards .task-card:focus-within { outline: 2px solid var(--color-focus); outline-offset: 2px; }
.kanban-scroll .kanban-column__cards .task-card--selected { outline: 1px solid var(--color-accent); outline-offset: -1px; }
/* 位移只有一条规则：hover 抬升来自共享层，拖拽态整体覆盖，不再叠加多重 transform。 */
.kanban-scroll .kanban-column__cards .task-card--ghost { opacity: .5; transform: scale(.98); }
.kanban-scroll .kanban-column__cards .task-card--chosen { outline: 1px solid var(--color-accent); outline-offset: -1px; transform: scale(1.01); }
.kanban-scroll .kanban-column__cards .task-card--dragging { outline: 1px solid var(--color-accent); outline-offset: -1px; transform: scale(1.02) rotate(.6deg); }
.task-card--done { opacity: .88; }
.task-card--done:hover { opacity: 1; }
.task-card__head { display: flex; align-items: flex-start; gap: var(--space-2); min-width: 0; }
.task-card__top { display: block; flex: 1; min-width: 0; }
.task-card__archive {
  flex: none;
  padding: 0 var(--space-2);
  border: 0;
  border-radius: var(--radius-pill);
  background: var(--color-surface-subtle);
  color: var(--text-secondary);
  font: inherit;
  font-size: var(--font-caption);
  line-height: 1.6;
  cursor: pointer;
  opacity: 0;
  transition: opacity var(--motion-fast) var(--motion-ease-standard), background-color var(--motion-fast) var(--motion-ease-standard), color var(--motion-fast) var(--motion-ease-standard), transform var(--motion-fast) var(--ease-spring);
}
.task-card:hover .task-card__archive,
.task-card:focus-within .task-card__archive,
.task-card__archive:focus-visible { opacity: 1; }
.task-card__archive:hover { background: var(--color-accent-soft); color: var(--color-accent); }
.task-card__archive:active { transform: scale(.94); }
.task-card__archive:disabled { opacity: .45; cursor: wait; }
@media (hover: none) { .task-card__archive { opacity: 1; } }
.task-card__body { display: block; min-width: 0; padding: 0; border: 0; background: transparent; color: var(--text-primary); text-align: left; cursor: inherit; }
.task-card__body strong { display: -webkit-box; overflow: hidden; -webkit-box-orient: vertical; -webkit-line-clamp: 2; overflow-wrap: anywhere; font-size: var(--font-card-title); font-weight: 600; line-height: 1.45; }
.task-card--done .task-card__body strong { color: var(--text-secondary); }
.task-card__summary { display: -webkit-box; overflow: hidden; margin-top: var(--space-1); color: var(--text-secondary); font-size: var(--font-caption); line-height: 1.55; overflow-wrap: anywhere; -webkit-box-orient: vertical; -webkit-line-clamp: 2; }
.task-card__footer { display: flex; min-width: 0; align-items: center; gap: var(--space-2); color: var(--text-tertiary); font-size: var(--font-caption); line-height: 1.35; min-height: var(--space-4); }
.task-card__project { display: inline-flex; flex: 1; min-width: 0; align-items: center; gap: var(--space-1); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.task-card__project::before { width: 6px; height: 6px; flex: none; border-radius: var(--radius-pill); background: var(--project-accent); content: ''; }
.task-card__priority { flex: none; }
.task-card__due { flex: none; margin-left: auto; white-space: nowrap; }
/* 药丸只表示状态：优先级与逾期。 */
.task-card__priority--high { padding: 0 var(--space-2); border-radius: var(--radius-pill); background: var(--color-danger-soft); color: var(--color-danger); font-size: var(--font-caption); font-weight: 600; }
.task-card__due--overdue { padding: 0 var(--space-2); border-radius: var(--radius-pill); background: var(--color-danger-soft); color: var(--color-danger); font-size: var(--font-caption); font-weight: 500; }
.task-card__priority--normal { color: var(--text-secondary); }
.task-card__priority--low { color: var(--text-tertiary); }
.kanban-column__add, .kanban-column__more { display: inline-flex; align-self: flex-start; align-items: center; margin-top: var(--space-1); padding: var(--space-2) var(--space-3); border: 0; border-radius: var(--radius-pill); background: transparent; color: var(--text-tertiary); font-size: var(--font-caption); font-weight: 500; text-align: left; cursor: pointer; transition: background-color var(--motion-fast) var(--motion-ease-standard), color var(--motion-fast) var(--motion-ease-standard); }
.kanban-column__add:hover, .kanban-column__add:focus-visible, .kanban-column__more:hover, .kanban-column__more:focus-visible { background: var(--color-surface-subtle); color: var(--text-primary); }
@media (max-width: 820px) { .kanban-grid { gap: var(--space-4); min-width: 1020px; } }
@media (prefers-reduced-motion: reduce) {
  .kanban-scroll .kanban-column__cards .task-card { transition: none; }
  .kanban-scroll .kanban-column__cards .task-card:hover { transform: none; }
}
</style>
