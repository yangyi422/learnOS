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
              <span v-if="selectedProjectId === null" class="task-card__project" :style="{ '--project-accent': projects[task.project_id]?.accent || '#94a3b8' }">{{ projects[task.project_id]?.title || '项目' }}</span>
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
.archive-checkbox { width: 16px; height: 16px; margin: 3px 0 0; flex: none; accent-color: var(--color-primary); cursor: pointer; }
.kanban-scroll { width: 100%; min-width: 0; max-width: 100%; overflow-x: auto; overscroll-behavior-x: contain; padding: 4px 6px 18px; margin: 0 -6px; scrollbar-color: var(--border-default) transparent; }
.kanban-grid { display: grid; grid-template-columns: repeat(4, minmax(256px, 1fr)); gap: 16px; min-width: 1090px; align-items: stretch; }
.kanban-column { display: flex; flex-direction: column; min-width: 0; min-height: 360px; padding: 10px 10px 12px; border: 0; border-radius: 18px; background: transparent; transition: background-color var(--motion-fast) var(--motion-ease-standard), outline-color var(--motion-fast) var(--motion-ease-standard); }
.kanban-column.is-drop-target { background: color-mix(in srgb, var(--color-accent-soft) 52%, transparent); outline: 1.5px dashed color-mix(in srgb, var(--color-accent) 55%, transparent); outline-offset: -1.5px; }
.kanban-column__header { display: flex; justify-content: space-between; align-items: flex-start; gap: 8px; min-height: 36px; margin-bottom: 0; padding: 2px 2px 11px; }
.kanban-column__title { display: flex; align-items: center; gap: 8px; min-width: 0; }
.kanban-column__dot { width: 8px; height: 8px; flex: none; border-radius: 50%; background: var(--text-tertiary); }
.kanban-column--next .kanban-column__dot { background: var(--steep-sienna); }
.kanban-column--doing .kanban-column__dot { background: var(--color-warning); }
.kanban-column--done .kanban-column__dot { background: var(--color-success); }
.kanban-column__header h2 { margin: 0; color: var(--text-primary); font-size: 13.5px; font-weight: 650; letter-spacing: -.01em; }
.kanban-column__header small { display: block; margin: 6px 0 0 16px; color: var(--color-warning); font-size: 11px; line-height: 1.4; }
.kanban-column__count { display: inline-grid; min-width: 21px; height: 20px; place-items: center; padding: 0 6px; border-radius: 999px; background: var(--color-surface-subtle); color: var(--text-tertiary); font-size: 11px; font-weight: 600; font-variant-numeric: tabular-nums; }
.kanban-column__count.is-active { background: var(--steep-peach); color: var(--steep-sienna); }
.kanban-column__quick-add { display: grid; place-items: center; width: 26px; height: 26px; flex: none; padding: 0; border: 1px solid transparent; border-radius: 999px; background: transparent; color: var(--text-tertiary); font-size: 16px; line-height: 1; cursor: pointer; transition: background-color var(--motion-fast) var(--motion-ease-standard), border-color var(--motion-fast) var(--motion-ease-standard), color var(--motion-fast) var(--motion-ease-standard), box-shadow var(--motion-fast) var(--motion-ease-standard); }
.kanban-column__quick-add:hover, .kanban-column__quick-add:focus-visible { border-color: var(--color-border); background: var(--color-surface); color: var(--text-primary); box-shadow: var(--studio-card-shadow); }
.kanban-column__cards { display: flex; flex-direction: column; flex: 1 1 auto; gap: 10px; padding: 12px 0 48px; min-height: 220px; }
.kanban-column.is-dragging .kanban-column__add,
.kanban-column.is-dragging .kanban-column__more { pointer-events: none; opacity: .35; }
.task-card { position: relative; display: grid; min-width: 0; gap: 10px; padding: 15px 16px; border: 1px solid transparent; border-radius: 16px; background: var(--color-surface); box-shadow: var(--studio-card-shadow); cursor: grab; transition: transform var(--motion-spring) var(--ease-spring), border-color var(--motion-fast) var(--motion-ease-standard), box-shadow var(--motion-fast) var(--motion-ease-standard), background-color var(--motion-fast) var(--motion-ease-standard), opacity var(--motion-fast) var(--motion-ease-standard); }
.task-card:active { cursor: grabbing; transform: scale(.98); }
.task-card:hover { background: var(--color-surface-hover); box-shadow: var(--studio-card-shadow-hover); transform: translateY(-2px); }
.task-card:focus-within { border-color: var(--color-primary); box-shadow: 0 0 0 2px var(--focus-ring), var(--shadow-card-hover); }
.task-card--selected { border-color: var(--color-primary); box-shadow: 0 0 0 1px var(--focus-ring), var(--shadow-card); }
.task-card--done { opacity: .88; }
.task-card--done:hover { opacity: 1; }
.task-card--ghost { opacity: .48; border-color: var(--color-cyan); background: var(--color-primary-soft); transform: scale(.97); }
.task-card--chosen { border-color: var(--color-cyan); box-shadow: 0 0 0 2px var(--focus-ring), var(--shadow-card-hover); transform: scale(1.02); }
.task-card--dragging { border-color: var(--color-primary); background: var(--card-surface-hover); box-shadow: 0 0 0 2px var(--focus-ring), var(--shadow-card-hover); transform: scale(1.03) rotate(.8deg); }
.task-card__head { display: flex; align-items: flex-start; gap: 10px; min-width: 0; }
.task-card__top { display: block; flex: 1; min-width: 0; }
.task-card__archive {
  flex: none;
  padding: 2px 8px;
  border: 0;
  border-radius: 999px;
  background: var(--color-surface-subtle);
  color: var(--text-secondary);
  font: inherit;
  font-size: 11.5px;
  line-height: 1.6;
  cursor: pointer;
  opacity: 0;
  transition: opacity 150ms ease, background-color 150ms ease, color 150ms ease, transform var(--motion-fast) var(--ease-spring);
}
.task-card:hover .task-card__archive,
.task-card:focus-within .task-card__archive,
.task-card__archive:focus-visible { opacity: 1; }
.task-card__archive:hover { background: var(--color-accent-soft); color: var(--color-accent); }
.task-card__archive:active { transform: scale(.94); }
.task-card__archive:disabled { opacity: .45; cursor: wait; }
@media (hover: none) { .task-card__archive { opacity: 1; } }
.task-card__body { display: block; min-width: 0; padding: 0; border: 0; background: transparent; color: var(--text-primary); text-align: left; cursor: inherit; }
.task-card__body strong { display: -webkit-box; overflow: hidden; -webkit-box-orient: vertical; -webkit-line-clamp: 2; overflow-wrap: anywhere; font-size: 14.5px; font-weight: 630; line-height: 1.45; }
.task-card--done .task-card__body strong { color: var(--text-secondary); }
.task-card__summary { display: -webkit-box; overflow: hidden; margin-top: 6px; color: var(--text-secondary); font-size: 12px; line-height: 1.55; overflow-wrap: anywhere; -webkit-box-orient: vertical; -webkit-line-clamp: 2; }
.task-card__footer { display: flex; min-width: 0; align-items: center; gap: 7px; color: var(--text-tertiary); font-size: 12px; line-height: 1.35; min-height: 16px; }
.task-card__project { display: inline-flex; flex: 1; min-width: 0; align-items: center; gap: 6px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.task-card__project::before { width: 6px; height: 6px; flex: none; border-radius: 50%; background: var(--project-accent); content: ''; }
.task-card__priority { flex: none; }
.task-card__due { flex: none; margin-left: auto; white-space: nowrap; }
.task-card__priority--high { padding: 1px 6px; border-radius: 5px; background: var(--color-danger-soft); color: var(--color-danger); font-size: 11px; font-weight: 600; }
.task-card__due--overdue { padding: 1px 6px; border-radius: 5px; background: var(--color-danger-soft); color: var(--color-danger); font-size: 11px; font-weight: 500; }
.task-card__priority--normal { color: var(--text-secondary); }
.task-card__priority--low { color: var(--text-tertiary); }
.kanban-column__add, .kanban-column__more { display: block; width: 100%; margin-top: 4px; padding: 8px 10px; border: 1px solid transparent; border-radius: 12px; background: transparent; color: var(--text-tertiary); font-size: 12.5px; font-weight: 500; text-align: left; cursor: pointer; transition: border-color var(--motion-fast) var(--motion-ease-standard), background-color var(--motion-fast) var(--motion-ease-standard), color var(--motion-fast) var(--motion-ease-standard), box-shadow var(--motion-fast) var(--motion-ease-standard); }
.kanban-column__add:hover, .kanban-column__add:focus-visible, .kanban-column__more:hover, .kanban-column__more:focus-visible { border-color: var(--color-border); background: var(--color-surface); color: var(--text-primary); box-shadow: var(--studio-card-shadow); }
@media (max-width: 820px) { .kanban-grid { gap: 16px; min-width: 1020px; } }
@media (prefers-reduced-motion: reduce) {
  .task-card { transition: none; }
  .task-card:hover { transform: none; }
}
</style>
