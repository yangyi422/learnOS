<template>
  <Teleport to="body">
    <Transition name="cmd-palette">
      <div
        v-if="open"
        class="cmd-overlay"
        role="dialog"
        aria-modal="true"
        aria-label="全局快捷命令面板"
        @mousedown.self="close"
      >
        <div class="cmd-panel" @keydown="onPanelKeydown">
          <div class="cmd-input-row">
            <WorkspaceIcon name="search" class="cmd-input-icon" />
            <input
              ref="inputRef"
              v-model="query"
              type="text"
              class="cmd-input"
              placeholder="输入想法直接录入收集箱，或搜索页面与主题…"
              aria-label="快捷录入或搜索命令"
              autocomplete="off"
              :disabled="saving"
            >
            <kbd class="cmd-kbd">ESC</kbd>
          </div>

          <div ref="listRef" class="cmd-list" role="listbox" aria-label="快捷命令列表">
            <p v-if="!items.length" class="cmd-empty">没有匹配的命令，直接按 Enter 可录入到收集箱。</p>

            <template v-for="group in groupedItems" :key="group.label">
              <div class="cmd-group-label">{{ group.label }}</div>
              <button
                v-for="item in group.entries"
                :key="item.id"
                type="button"
                role="option"
                class="cmd-item"
                :class="{ 'is-active': item.flatIndex === activeIndex }"
                :aria-selected="item.flatIndex === activeIndex"
                :disabled="saving"
                @mouseenter="activeIndex = item.flatIndex"
                @click="execute(item)"
              >
                <span v-if="item.swatch" class="cmd-item__swatch" :style="{ '--swatch': item.swatch }" aria-hidden="true" />
                <span v-else class="cmd-item__badge" aria-hidden="true">{{ item.badge }}</span>
                <span class="cmd-item__copy">
                  <strong>{{ item.title }}</strong>
                  <small v-if="item.subtitle">{{ item.subtitle }}</small>
                </span>
                <span v-if="item.hint" class="cmd-item__hint">{{ item.hint }}</span>
              </button>
            </template>
          </div>

          <footer class="cmd-footer">
            <span><kbd>↑</kbd><kbd>↓</kbd> 选择</span>
            <span><kbd>↵</kbd> 执行 / 快速录入</span>
            <span><kbd>{{ shortcutLabel }}</kbd> 随时唤起</span>
          </footer>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { createInboxItem } from '@/api/inbox'
import { THEMES, setTheme, useTheme } from '@/theme'
import WorkspaceIcon from '@/components/WorkspaceIcon.vue'

interface PaletteItem {
  id: string
  group: string
  title: string
  subtitle?: string
  keywords: string
  badge: string
  swatch?: string
  hint?: string
  run: () => void | Promise<void>
}

const props = defineProps<{
  modelValue: boolean
  isAdmin?: boolean
}>()

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  'open-appearance': []
}>()

const router = useRouter()
const { theme } = useTheme()
const inputRef = ref<HTMLInputElement | null>(null)
const listRef = ref<HTMLElement | null>(null)
const query = ref('')
const activeIndex = ref(0)
const saving = ref(false)

const isMac = typeof navigator !== 'undefined' && /mac|iphone|ipad/i.test(navigator.platform || navigator.userAgent)
const shortcutLabel = isMac ? '⌘K' : 'Ctrl K'

const open = computed({
  get: () => props.modelValue,
  set: value => emit('update:modelValue', value),
})

function close() {
  if (saving.value) return
  open.value = false
}

async function captureQuickText(text: string) {
  const trimmed = text.trim()
  if (!trimmed || saving.value) return
  saving.value = true
  try {
    await createInboxItem(trimmed)
    window.dispatchEvent(new CustomEvent('learnos:inbox-changed'))
    ElMessage.success('已快速录入到收集箱')
    query.value = ''
    open.value = false
  } catch (reason) {
    ElMessage.error(reason instanceof Error ? reason.message : '录入失败，请重试')
  } finally {
    saving.value = false
  }
}

const staticItems = computed<PaletteItem[]>(() => {
  const navItems: PaletteItem[] = [
    { id: 'nav-home', group: '页面跳转', title: '工作台', subtitle: '今日节奏、待办与打卡热力图', keywords: 'home workspace 首页 工作台', badge: '⌂', run: () => { void router.push('/') } },
    { id: 'nav-learn', group: '页面跳转', title: '学习', subtitle: '课程领域与知识路径', keywords: 'learn course study 学习 课程', badge: '学', run: () => { void router.push('/learn') } },
    { id: 'nav-projects', group: '页面跳转', title: '项目看板', subtitle: '任务看板、今天与项目列表', keywords: 'project kanban task 项目 看板', badge: '项', run: () => { void router.push('/projects') } },
    { id: 'nav-life', group: '页面跳转', title: '生活', subtitle: '时间线、目标与生活日历', keywords: 'life timeline goal 生活 目标', badge: '生', run: () => { void router.push('/life') } },
    { id: 'nav-finance', group: '页面跳转', title: '财务', subtitle: '账本收支与资产档案', keywords: 'finance money asset 财务 资产', badge: '财', run: () => { void router.push('/life/finance') } },
    { id: 'nav-inbox', group: '页面跳转', title: '收集箱', subtitle: '查看并整理快速记录', keywords: 'inbox capture 收集箱 录入', badge: '收', run: () => { void router.push('/inbox') } },
    { id: 'nav-library', group: '页面跳转', title: '资料库', subtitle: '文档、知识与媒体中心', keywords: 'library docs 资料库', badge: '库', run: () => { void router.push('/explore/library') } },
    { id: 'nav-media', group: '页面跳转', title: '媒体中心', subtitle: '电子书、电影、剧集与 Steam 游戏', keywords: 'media movie book steam 媒体 影视 书架 游戏', badge: '影', run: () => { void router.push('/explore/library/media') } },
    { id: 'nav-review', group: '页面跳转', title: '月度复盘', subtitle: '按月汇总生活与财务记录', keywords: 'review month 复盘 月报', badge: '复', run: () => { void router.push('/life/reviews') } },
  ]
  if (props.isAdmin) {
    navItems.push({ id: 'nav-settings', group: '页面跳转', title: '系统设置', subtitle: '偏好、备份与集成配置', keywords: 'settings config 系统 设置', badge: '设', run: () => { void router.push('/settings') } })
  }

  const themeItems: PaletteItem[] = THEMES.map(item => ({
    id: `theme-${item.id}`,
    group: '胶片色系主题',
    title: `切换主题：${item.label}`,
    subtitle: item.description,
    keywords: `theme color 主题 配色 ${item.id} ${item.label} ${item.description}`,
    badge: '●',
    swatch: item.swatches[1],
    hint: theme.value === item.id ? '当前' : undefined,
    run: () => {
      setTheme(item.id)
      ElMessage.success(`已切换为「${item.label}」`)
    },
  }))

  const actionItems: PaletteItem[] = [
    {
      id: 'action-appearance',
      group: '快捷动作',
      title: '打开外观设置抽屉',
      subtitle: '调整胶片色系与自定义强调色',
      keywords: 'appearance custom accent 外观 颜色 设置',
      badge: '✦',
      run: () => { emit('open-appearance') },
    },
  ]

  return [...navItems, ...themeItems, ...actionItems]
})

const items = computed<PaletteItem[]>(() => {
  const q = query.value.trim()
  const lower = q.toLowerCase()
  const matched = !lower
    ? staticItems.value
    : staticItems.value.filter(item =>
      item.title.toLowerCase().includes(lower) ||
      (item.subtitle && item.subtitle.toLowerCase().includes(lower)) ||
      item.keywords.toLowerCase().includes(lower),
    )

  if (!q) return matched

  const quickCapture: PaletteItem = {
    id: 'quick-capture',
    group: '零摩擦快速录入',
    title: `录入到收集箱：「${q.length > 42 ? `${q.slice(0, 42)}…` : q}」`,
    subtitle: '直接保存到收集箱，稍后再整理为任务或笔记',
    keywords: q,
    badge: '+',
    hint: 'Enter',
    run: () => captureQuickText(q),
  }
  return [quickCapture, ...matched]
})

const groupedItems = computed(() => {
  const groups: { label: string; entries: (PaletteItem & { flatIndex: number })[] }[] = []
  const map = new Map<string, (PaletteItem & { flatIndex: number })[]>()
  items.value.forEach((item, index) => {
    let bucket = map.get(item.group)
    if (!bucket) {
      bucket = []
      map.set(item.group, bucket)
      groups.push({ label: item.group, entries: bucket })
    }
    bucket.push({ ...item, flatIndex: index })
  })
  return groups
})

watch(items, list => {
  if (activeIndex.value >= list.length) activeIndex.value = 0
})

watch(activeIndex, () => {
  void nextTick(() => {
    const activeEl = listRef.value?.querySelector<HTMLElement>('.cmd-item.is-active')
    activeEl?.scrollIntoView({ block: 'nearest' })
  })
})

watch(open, isOpen => {
  if (isOpen) {
    query.value = ''
    activeIndex.value = 0
    void nextTick(() => inputRef.value?.focus())
  }
})

async function execute(item: PaletteItem) {
  if (saving.value) return
  if (item.id === 'quick-capture') {
    await item.run()
    return
  }
  open.value = false
  await item.run()
}

function onPanelKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') {
    event.preventDefault()
    close()
    return
  }
  if (event.key === 'ArrowDown') {
    event.preventDefault()
    if (items.value.length) activeIndex.value = (activeIndex.value + 1) % items.value.length
    return
  }
  if (event.key === 'ArrowUp') {
    event.preventDefault()
    if (items.value.length) activeIndex.value = (activeIndex.value - 1 + items.value.length) % items.value.length
    return
  }
  if (event.key === 'Enter' && !event.isComposing) {
    event.preventDefault()
    const target = items.value[activeIndex.value]
    if (target) {
      void execute(target)
    } else if (query.value.trim()) {
      void captureQuickText(query.value)
    }
  }
}

function onGlobalKeydown(event: KeyboardEvent) {
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'k') {
    event.preventDefault()
    open.value = !open.value
  }
}

onMounted(() => window.addEventListener('keydown', onGlobalKeydown))
onBeforeUnmount(() => window.removeEventListener('keydown', onGlobalKeydown))
</script>

<style scoped>
.cmd-overlay {
  position: fixed;
  inset: 0;
  z-index: 2600;
  display: grid;
  place-items: start center;
  padding: min(14vh, 110px) 16px 24px;
  background: var(--task-overlay);
}

.cmd-panel {
  width: min(580px, 100%);
  max-height: min(72vh, 540px);
  display: flex;
  flex-direction: column;
  overflow: hidden;
  border-radius: var(--radius-surface);
  background: var(--color-surface);
  box-shadow: var(--shadow-modal);
  color: var(--color-text);
}

.cmd-input-row {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 16px 18px;
  background: var(--color-surface);
}

.cmd-input-icon {
  width: 18px;
  height: 18px;
  flex: none;
  color: var(--color-text-muted);
}

.cmd-input {
  flex: 1;
  min-width: 0;
  border: 0;
  outline: none;
  background: transparent;
  color: var(--color-text);
  font: inherit;
  font-size: 15px;
}

.cmd-input::placeholder {
  color: var(--color-text-muted);
}

.cmd-kbd {
  display: inline-grid;
  place-items: center;
  min-width: 24px;
  height: 22px;
  padding: 0 6px;
  border-radius: 6px;
  background: var(--color-surface-subtle);
  color: var(--color-text-muted);
  font-family: var(--font-numeric);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}

.cmd-list {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding: 4px 10px 12px;
}

.cmd-group-label {
  padding: 10px 10px 6px;
  color: var(--color-text-muted);
  font-size: 11.5px;
  font-weight: 600;
  letter-spacing: .04em;
}

.cmd-item {
  display: flex;
  align-items: center;
  gap: 12px;
  width: 100%;
  padding: 10px 12px;
  border: 0;
  border-radius: 12px;
  background: transparent;
  color: var(--color-text);
  font: inherit;
  text-align: left;
  cursor: pointer;
  transition: background-color 140ms ease, transform var(--motion-fast) var(--ease-spring);
}

.cmd-item.is-active {
  background: var(--color-accent-soft);
}

.cmd-item:active {
  transform: scale(.985);
}

.cmd-item__badge {
  display: grid;
  place-items: center;
  width: 26px;
  height: 26px;
  flex: none;
  border-radius: 8px;
  background: var(--color-surface-subtle);
  color: var(--color-accent);
  font-size: 13px;
  font-weight: 600;
}

.cmd-item__swatch {
  width: 16px;
  height: 16px;
  margin: 0 5px;
  flex: none;
  border-radius: 50%;
  background: var(--swatch);
  box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--color-text) 20%, transparent);
}

.cmd-item__copy {
  flex: 1;
  min-width: 0;
  display: grid;
  gap: 2px;
}

.cmd-item__copy strong {
  font-size: 14px;
  font-weight: 500;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.cmd-item__copy small {
  color: var(--color-text-secondary);
  font-size: 12px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.cmd-item__hint {
  flex: none;
  padding: 2px 8px;
  border-radius: 999px;
  background: var(--color-surface-subtle);
  color: var(--color-accent);
  font-family: var(--font-numeric);
  font-size: 11px;
}

.cmd-empty {
  margin: 0;
  padding: 24px 12px;
  color: var(--color-text-secondary);
  font-size: 13px;
  text-align: center;
}

.cmd-footer {
  display: flex;
  flex-wrap: wrap;
  gap: 14px;
  padding: 10px 18px;
  background: var(--color-surface-subtle);
  color: var(--color-text-muted);
  font-size: 12px;
}

.cmd-footer span {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.cmd-footer kbd {
  padding: 1px 5px;
  border-radius: 5px;
  background: var(--color-surface);
  color: var(--color-text-secondary);
  font-family: var(--font-numeric);
  font-size: 11px;
}

.cmd-palette-enter-active {
  transition: opacity 180ms ease;
}
.cmd-palette-leave-active {
  transition: opacity 140ms ease;
}
.cmd-palette-enter-from,
.cmd-palette-leave-to {
  opacity: 0;
}
.cmd-palette-enter-active .cmd-panel {
  animation: cmd-spring-in var(--motion-spring) var(--ease-spring);
}
.cmd-palette-leave-active .cmd-panel {
  animation: cmd-spring-out 140ms var(--motion-ease-exit);
}

@keyframes cmd-spring-in {
  0% { opacity: 0; transform: scale(.94) translateY(-10px); }
  100% { opacity: 1; transform: scale(1) translateY(0); }
}
@keyframes cmd-spring-out {
  0% { opacity: 1; transform: scale(1) translateY(0); }
  100% { opacity: 0; transform: scale(.96) translateY(-6px); }
}

@media (prefers-reduced-motion: reduce) {
  .cmd-palette-enter-active .cmd-panel,
  .cmd-palette-leave-active .cmd-panel {
    animation: none;
  }
  .cmd-item:active {
    transform: none;
  }
}
</style>
