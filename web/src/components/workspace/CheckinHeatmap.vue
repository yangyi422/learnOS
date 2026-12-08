<template>
  <section class="home-section checkin-heatmap" aria-labelledby="checkin-heatmap-title">
    <div class="checkin-heatmap__header">
      <div>
        <h2 id="checkin-heatmap-title">记录热力图</h2>
        <p class="checkin-heatmap__stats">
          <span>连续 <strong class="tabular">{{ streakDays }}</strong> 天</span>
          <span aria-hidden="true">·</span>
          <span>近 16 周 <strong class="tabular">{{ totalRecords }}</strong> 条</span>
        </p>
      </div>
      <time class="checkin-heatmap__today-badge tabular" :datetime="todayKey">{{ todayDisplay }}</time>
    </div>

    <div class="checkin-heatmap__grid" role="grid" aria-label="近 16 周收集箱记录热力图">
      <button
        v-for="cell in cells"
        :key="cell.date"
        type="button"
        class="heat-cell"
        :class="[
          `heat-cell--l${cell.level}`,
          {
            'is-today': cell.isToday,
            'is-selected': selectedDate === cell.date,
            'is-popping': poppingDate === cell.date,
          },
        ]"
        :title="cellLabel(cell)"
        :aria-label="cellLabel(cell)"
        :aria-pressed="selectedDate === cell.date"
        @click="selectCell(cell.date)"
      />
    </div>

    <div class="checkin-heatmap__footer">
      <span class="checkin-heatmap__hint">来自收集箱记录时间</span>
      <div class="checkin-heatmap__legend" aria-hidden="true">
        <span>少</span>
        <i class="heat-legend heat-cell--l0" />
        <i class="heat-legend heat-cell--l1" />
        <i class="heat-legend heat-cell--l2" />
        <i class="heat-legend heat-cell--l3" />
        <i class="heat-legend heat-cell--l4" />
        <span>多</span>
      </div>
    </div>

    <div v-if="selectedDate" class="checkin-heatmap__detail">
      <div class="checkin-heatmap__detail-head">
        <strong class="tabular">{{ selectedDate }}</strong>
        <span class="tabular">{{ selectedItems.length }} 条记录</span>
        <RouterLink v-if="selectedItems.length" to="/inbox" class="checkin-heatmap__link">去收集箱 →</RouterLink>
      </div>
      <ul v-if="selectedItems.length" class="checkin-heatmap__list">
        <li v-for="item in selectedItems.slice(0, 3)" :key="item.id">
          <time class="tabular">{{ formatTime(item.created_at) }}</time>
          <span>{{ item.content }}</span>
        </li>
      </ul>
      <p v-else class="checkin-heatmap__empty">这一天还没有收集箱记录。</p>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { listInbox, type InboxItem } from '@/api/inbox'
import { localCalendarDate } from '@/utils/projectTasks'

const WEEKS = 16
const TOTAL_DAYS = WEEKS * 7

const allItems = ref<InboxItem[]>([])
const selectedDate = ref('')
const poppingDate = ref('')
let popTimer: number | undefined

const todayDate = new Date()
const todayKey = localCalendarDate(todayDate)
const todayDisplay = `${todayDate.getMonth() + 1}月${todayDate.getDate()}日`

function toLocalDateKey(iso: string): string {
  const parsed = new Date(iso)
  if (Number.isNaN(parsed.getTime())) return iso.slice(0, 10)
  return localCalendarDate(parsed)
}

function formatTime(iso: string): string {
  const parsed = new Date(iso)
  if (Number.isNaN(parsed.getTime())) return ''
  return `${String(parsed.getHours()).padStart(2, '0')}:${String(parsed.getMinutes()).padStart(2, '0')}`
}

async function loadInboxHistory(popToday = false) {
  try {
    const [inboxRes, processedRes, archivedRes] = await Promise.all([
      listInbox('inbox'),
      listInbox('processed'),
      listInbox('archived'),
    ])
    const merged = new Map<number, InboxItem>()
    for (const item of [...inboxRes.items, ...processedRes.items, ...archivedRes.items]) {
      merged.set(item.id, item)
    }
    allItems.value = Array.from(merged.values()).sort(
      (a, b) => Date.parse(b.created_at) - Date.parse(a.created_at),
    )
    if (popToday) triggerPop(todayKey)
  } catch {
    // 静默降级，不打断工作台渲染
  }
}

const byDate = computed(() => {
  const map = new Map<string, InboxItem[]>()
  for (const item of allItems.value) {
    const key = toLocalDateKey(item.created_at)
    const list = map.get(key)
    if (list) list.push(item)
    else map.set(key, [item])
  }
  return map
})

function levelForCount(count: number): number {
  if (count <= 0) return 0
  if (count === 1) return 1
  if (count === 2) return 2
  if (count <= 4) return 3
  return 4
}

const cells = computed(() => {
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  const list: { date: string; count: number; level: number; isToday: boolean }[] = []
  for (let offset = TOTAL_DAYS - 1; offset >= 0; offset -= 1) {
    const d = new Date(today)
    d.setDate(today.getDate() - offset)
    const key = localCalendarDate(d)
    const count = byDate.value.get(key)?.length ?? 0
    list.push({
      date: key,
      count,
      level: levelForCount(count),
      isToday: key === todayKey,
    })
  }
  return list
})

const totalRecords = computed(() => cells.value.reduce((sum, cell) => sum + cell.count, 0))

const streakDays = computed(() => {
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  let streak = 0
  const startOffset = (byDate.value.get(todayKey)?.length ?? 0) > 0 ? 0 : 1
  for (let i = startOffset; i < 365; i += 1) {
    const d = new Date(today)
    d.setDate(today.getDate() - i)
    const key = localCalendarDate(d)
    if ((byDate.value.get(key)?.length ?? 0) > 0) streak += 1
    else break
  }
  return streak
})

const selectedItems = computed(() => (selectedDate.value ? (byDate.value.get(selectedDate.value) ?? []) : []))

function cellLabel(cell: { date: string; count: number; isToday: boolean }) {
  const tag = cell.isToday ? '（今天）' : ''
  return cell.count > 0
    ? `${cell.date}${tag} · ${cell.count} 条收集箱记录`
    : `${cell.date}${tag} · 暂无记录`
}

function triggerPop(date: string) {
  poppingDate.value = ''
  if (popTimer) window.clearTimeout(popTimer)
  requestAnimationFrame(() => {
    poppingDate.value = date
    popTimer = window.setTimeout(() => {
      poppingDate.value = ''
      popTimer = undefined
    }, 440)
  })
}

function selectCell(date: string) {
  triggerPop(date)
  selectedDate.value = selectedDate.value === date ? '' : date
}

function onInboxChanged() {
  void loadInboxHistory(true)
}

onMounted(() => {
  void loadInboxHistory(false)
  window.addEventListener('learnos:inbox-changed', onInboxChanged)
})

onBeforeUnmount(() => {
  if (popTimer) window.clearTimeout(popTimer)
  window.removeEventListener('learnos:inbox-changed', onInboxChanged)
})
</script>

<style scoped>
.checkin-heatmap {
  padding: 18px 20px;
  border-radius: var(--radius-surface);
  background: var(--color-surface);
  box-shadow: var(--studio-card-shadow);
}

.checkin-heatmap__header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 14px;
}

.checkin-heatmap__header h2 {
  margin: 0;
  font-size: var(--font-section-title);
  font-weight: 600;
  color: var(--color-text);
}

.checkin-heatmap__stats {
  display: flex;
  align-items: center;
  gap: 6px;
  margin: 4px 0 0;
  color: var(--color-text-secondary);
  font-size: 12.5px;
}

.checkin-heatmap__stats strong {
  color: var(--color-accent);
  font-weight: 600;
}

.checkin-heatmap__today-badge {
  flex: none;
  padding: 4px 10px;
  border-radius: 999px;
  background: var(--color-surface-subtle);
  color: var(--color-text-secondary);
  font-family: var(--font-numeric);
  font-size: 12px;
  font-weight: 500;
  line-height: 1.4;
}

.checkin-heatmap__grid {
  display: grid;
  grid-template-rows: repeat(7, minmax(0, 1fr));
  grid-auto-flow: column;
  grid-auto-columns: minmax(0, 1fr);
  gap: 4px;
  width: 100%;
}

.heat-cell {
  width: 100%;
  aspect-ratio: 1;
  padding: 0;
  border: 0;
  border-radius: 4px;
  cursor: pointer;
  transition:
    transform var(--motion-spring) var(--ease-spring),
    background-color 180ms ease,
    box-shadow 180ms ease;
}

.heat-cell:hover {
  transform: scale(1.24);
  z-index: 2;
}

.heat-cell:active {
  transform: scale(.82);
}

.heat-cell.is-today {
  box-shadow: 0 0 0 1.5px var(--color-surface), 0 0 0 3px var(--color-accent);
}

.heat-cell.is-selected {
  box-shadow: 0 0 0 1.5px var(--color-surface), 0 0 0 3px var(--color-text);
}

.heat-cell.is-popping {
  animation: heat-cell-spring 420ms var(--ease-spring);
}

.heat-cell--l0 { background: var(--heat-0); }
.heat-cell--l1 { background: var(--heat-1); }
.heat-cell--l2 { background: var(--heat-2); }
.heat-cell--l3 { background: var(--heat-3); }
.heat-cell--l4 { background: var(--heat-4); }

.checkin-heatmap__footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-top: 12px;
  color: var(--color-text-muted);
  font-size: 11.5px;
}

.checkin-heatmap__legend {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.heat-legend {
  display: inline-block;
  width: 10px;
  height: 10px;
  border-radius: 3px;
}

.checkin-heatmap__detail {
  margin-top: 12px;
  padding: 12px 14px;
  border-radius: 12px;
  background: var(--color-surface-subtle);
}

.checkin-heatmap__detail-head {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
  font-size: 12px;
  color: var(--color-text-secondary);
}

.checkin-heatmap__detail-head strong {
  color: var(--color-text);
  font-weight: 600;
}

.checkin-heatmap__link {
  margin-left: auto;
  color: var(--color-link);
  text-decoration: none;
  font-size: 12px;
}

.checkin-heatmap__link:hover {
  text-decoration: underline;
}

.checkin-heatmap__list {
  display: grid;
  gap: 6px;
  list-style: none;
  margin: 0;
  padding: 0;
}

.checkin-heatmap__list li {
  display: flex;
  align-items: baseline;
  gap: 8px;
  font-size: 12.5px;
  line-height: 1.5;
  color: var(--color-text);
}

.checkin-heatmap__list time {
  flex: none;
  color: var(--color-text-muted);
  font-size: 11.5px;
}

.checkin-heatmap__list span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.checkin-heatmap__empty {
  margin: 0;
  color: var(--color-text-muted);
  font-size: 12px;
}

@keyframes heat-cell-spring {
  0% { transform: scale(.74); }
  52% { transform: scale(1.32); }
  100% { transform: scale(1); }
}

@media (prefers-reduced-motion: reduce) {
  .heat-cell {
    transition: none;
  }
  .heat-cell.is-popping {
    animation: none;
  }
  .heat-cell:hover,
  .heat-cell:active {
    transform: none;
  }
}
</style>
