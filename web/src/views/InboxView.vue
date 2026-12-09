<template>
  <PageShell class="inbox-page" variant="standard">
    <PageHeader title="收集箱" description="先记下来，稍后再整理。">
      <template #actions><el-button type="primary" @click="captureOpen = true">快速记录</el-button></template>
    </PageHeader>
    <InboxCaptureForm @created="captured" />
    <el-alert v-if="error" :title="error" type="error" show-icon :closable="false" />
    <nav class="inbox-tabs" aria-label="收集箱筛选">
      <button v-for="tab in tabs" :key="tab.key" type="button" :class="{ active: status === tab.key }" :aria-current="status === tab.key ? 'page' : undefined" @click="select(tab.key)">{{ tab.label }}<span>{{ tab.key === 'records' ? '' : counts[tab.key] ?? 0 }}</span></button>
    </nav>
    <RecordsPanel v-if="status === 'records'" ref="recordsPanel" />
    <div v-else v-loading="loading" class="inbox-list">
      <section v-for="group in visibleGroups" :key="group.key" class="inbox-day-group">
      <h2>{{ group.label }}</h2>
      <article v-for="item in group.items" :key="item.id" class="inbox-item">
        <div class="inbox-item__main">
          <button type="button" class="inbox-item__content" @click="viewItem(item)">{{ item.content }}</button>
          <div class="inbox-item__meta"><time>{{ formatDate(item.created_at) }}</time><span v-if="item.source_type === 'url'">链接</span><ExternalLink v-if="item.source_url" :url="item.source_url" /><span v-if="item.status === 'processed' && item.processed_to_type === 'task'">已转为任务</span><span v-if="item.processed_to_type === 'record'">已保存为记录</span><span v-if="item.processed_to_type === 'life_event'">已保存为生活事件</span></div>
        </div>
        <div class="inbox-item__actions">
          <el-button v-if="item.status === 'inbox'" text @click="openConvert(item)">转为任务</el-button>
          <el-button v-if="item.status === 'inbox'" text @click="openSaveRecord(item)">保存为记录</el-button>
          <el-button v-if="item.status === 'inbox'" text @click="selectedItem = item; lifeOpen = true">保存为生活事件</el-button>

          <el-button v-if="item.status === 'processed' && item.processed_to_type === 'task' && item.processed_to_id" text @click="openTask(item)">查看任务</el-button>
          <el-button v-if="item.processed_to_type === 'life_event' && item.processed_to_id" text @click="router.push({ path: '/life', query: { event: item.processed_to_id } })">查看生活事件</el-button>
          <el-button v-if="item.processed_to_type === 'record' && item.processed_to_id" text @click="openRecord(item)">查看记录</el-button>
        </div>
      </article>
      </section>
      <el-button v-if="items.length > itemLimit" text @click="itemLimit += 60">加载更多收集内容</el-button>
      <el-empty v-if="!loading && items.length === 0" :description="emptyLabel" />
    </div>
    <QuickCaptureDialog v-model="captureOpen" @created="captureCompleted" />
    <LifeEventDialog v-model="lifeOpen" :inbox-item="selectedItem" @saved="recordSaved" />
    <RecordDialog v-model="recordOpen" :inbox-item="selectedItem" @saved="recordSaved" />
    <el-dialog append-to-body v-model="detailOpen" title="收集内容" width="min(620px, calc(100vw - 28px))">
      <div class="inbox-detail"><LinkedText v-if="selectedItem" :content="selectedItem.content" /></div>
      <template #footer><div class="inbox-detail-actions"><el-button v-if="selectedItem?.status === 'inbox'" @click="detailOpen = false; openConvert(selectedItem)">转为任务</el-button><el-button v-if="selectedItem?.status === 'inbox'" @click="detailOpen = false; openSaveRecord(selectedItem)">保存为记录</el-button><el-button v-if="selectedItem?.status === 'inbox'" @click="detailOpen = false; lifeOpen = true">保存为生活事件</el-button><el-button v-if="selectedItem?.status === 'inbox'" @click="detailOpen = false; openEdit(selectedItem)">编辑</el-button><el-button v-if="selectedItem && selectedItem.status !== 'archived'" @click="archive(selectedItem)">归档</el-button><el-button v-if="selectedItem" text type="danger" @click="remove(selectedItem)">删除</el-button></div></template>
    </el-dialog>
    <ConvertInboxDialog v-model="convertOpen" :item="selectedItem" @converted="handleConverted" />
    <el-dialog append-to-body v-model="editOpen" title="编辑收集内容" width="min(520px, calc(100vw - 28px))">
      <el-input v-model="editContent" type="textarea" :rows="5" maxlength="10000" show-word-limit />
      <template #footer><el-button @click="editOpen = false">取消</el-button><el-button type="primary" :loading="saving" :disabled="!editContent.trim()" @click="saveEdit">保存</el-button></template>
    </el-dialog>
  </PageShell>
</template>

<script setup lang="ts">
import PageShell from '@/components/PageShell.vue'
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import LifeEventDialog from '@/components/life/LifeEventDialog.vue'
import '@/life.css'
import PageHeader from '@/components/PageHeader.vue'
import QuickCaptureDialog from '@/components/QuickCaptureDialog.vue'
import InboxCaptureForm from '@/components/InboxCaptureForm.vue'
import RecordsPanel from '@/components/RecordsPanel.vue'
import RecordDialog from '@/components/RecordDialog.vue'
import ExternalLink from '@/components/ExternalLink.vue'
import LinkedText from '@/components/LinkedText.vue'
import ConvertInboxDialog from '@/components/ConvertInboxDialog.vue'
import { archiveInboxItem, deleteInboxItem, listInbox, updateInboxItem, type InboxItem, type InboxStatus } from '@/api/inbox'
import { localCalendarDate } from '@/utils/projectTasks'

type Tab = InboxStatus | 'records'
const tabs: { key: Tab; label: string }[] = [{ key: 'inbox', label: '待整理' }, { key: 'processed', label: '已处理' }, { key: 'archived', label: '已归档' }, { key: 'records', label: '记录' }]
const router = useRouter()
const status = ref<Tab>('inbox')
const lifeOpen = ref(false);
const recordOpen = ref(false); const detailOpen = ref(false)
const recordsPanel = ref<InstanceType<typeof RecordsPanel> | null>(null)
let loadSequence = 0
const pending = new Set<number>()
const items = ref<InboxItem[]>([])
const counts = ref<Record<InboxStatus, number>>({ inbox: 0, processed: 0, archived: 0 })
const loading = ref(false); const saving = ref(false); const error = ref('')
const captureOpen = ref(false); const convertOpen = ref(false); const editOpen = ref(false)
const selectedItem = ref<InboxItem | null>(null); const editContent = ref('')
const emptyLabel = computed(() => status.value === 'inbox' ? '收集箱是空的。想到什么，可以先记在这里。' : '这里还没有内容。')
const groupedItems = computed(() => {
  const now = new Date()
  const today = localCalendarDate(now)
  const yesterdayDate = new Date(now.getFullYear(), now.getMonth(), now.getDate() - 1)
  const yesterday = localCalendarDate(yesterdayDate)
  const groups = new Map<string, InboxItem[]>()
  for (const item of items.value) {
    const key = localCalendarDate(new Date(item.created_at))
    const group = key === today ? 'today' : key === yesterday ? 'yesterday' : 'older'
    const bucket = groups.get(group)
    if (bucket) bucket.push(item); else groups.set(group, [item])
  }
  return (['today', 'yesterday', 'older'] as const).filter(key => groups.has(key)).map(key => ({ key, label: ({ today: '今天', yesterday: '昨天', older: '更早' })[key], items: groups.get(key) ?? [] }))
})
// C5：只渲染前若干条，全量数据仍保留在内存中。
const itemLimit = ref(60)
const visibleGroups = computed(() => {
  let budget = itemLimit.value
  const groups: { key: string; label: string; items: InboxItem[] }[] = []
  for (const group of groupedItems.value) {
    if (budget <= 0) break
    const items = group.items.slice(0, budget)
    budget -= items.length
    groups.push({ ...group, items })
  }
  return groups
})
function formatDate(value: string) { return new Intl.DateTimeFormat('zh-CN', { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(value)) }
async function load() {
  const sequence = ++loadSequence
  if (status.value === 'records') { loading.value = false; return }
  loading.value = true; error.value = ''
  try { const view = await listInbox(status.value); if (sequence === loadSequence) { items.value = view.items; counts.value = view.counts } }
  catch (reason) { if (sequence === loadSequence) error.value = reason instanceof Error ? reason.message : '收集箱读取失败' }
  finally { if (sequence === loadSequence) loading.value = false }
}
function captureCompleted() { status.value = 'inbox'; void load() }
function captured(item: InboxItem) {
  if (status.value !== 'inbox') status.value = 'inbox'
  if (item.status === 'inbox') items.value = [item, ...items.value.filter(existing => existing.id !== item.id)]
  void load()
}
function viewItem(item: InboxItem) { selectedItem.value = item; detailOpen.value = true }
function openSaveRecord(item: InboxItem) { selectedItem.value = item; recordOpen.value = true }
function recordSaved() { if (selectedItem.value) items.value = items.value.filter(item => item.id !== selectedItem.value!.id); void load() }
async function openRecord(item: InboxItem) { if (!item.processed_to_id) return; status.value = 'records'; await nextTick(); await recordsPanel.value?.openById(item.processed_to_id) }

function select(next: Tab) { if (status.value !== next) { status.value = next; itemLimit.value = 60 } }
function openConvert(item: InboxItem) { selectedItem.value = item; convertOpen.value = true }
function openEdit(item: InboxItem) { selectedItem.value = item; editContent.value = item.content; editOpen.value = true }
async function saveEdit() {
  if (!selectedItem.value || saving.value || !editContent.value.trim()) return
  saving.value = true
  try { await updateInboxItem(selectedItem.value.id, editContent.value); editOpen.value = false; await load(); ElMessage.success('已保存') }
  catch (reason) { ElMessage.error(reason instanceof Error ? reason.message : '保存失败') }
  finally { saving.value = false }
}
async function archive(item: InboxItem) {
  if (pending.has(item.id)) return; pending.add(item.id)
  try { await archiveInboxItem(item.id); detailOpen.value = false; items.value = items.value.filter(existing => existing.id !== item.id); await load(); ElMessage.success('已归档') }
  catch (reason) { ElMessage.error(reason instanceof Error ? reason.message : '归档失败') } finally { pending.delete(item.id) }
}
async function remove(item: InboxItem) {
  try { await ElMessageBox.confirm('删除这条收集内容？删除后无法恢复。', '确认删除', { type: 'warning' }); await deleteInboxItem(item.id); detailOpen.value = false; items.value = items.value.filter(existing => existing.id !== item.id); await load(); ElMessage.success('已删除') }
  catch (reason) { if (reason !== 'cancel' && reason !== 'close') ElMessage.error(reason instanceof Error ? reason.message : '删除失败') }
}
function handleConverted(taskId: number, projectId: number) { void load(); router.push({ path: '/projects', query: { project: String(projectId), view: 'board', task: String(taskId) } }) }
function openTask(item: InboxItem) { if (!item.processed_to_id) return; router.push({ path: '/projects', query: { view: 'board', task: String(item.processed_to_id) } }) }
watch(status, () => { void load() })
onMounted(load)
onBeforeUnmount(() => { ++loadSequence })
</script>

<style scoped>
/* 收集箱：列表是唯一焦点块（纸面由共享层给出），条目之间靠留白分组，不再画分割线。 */
.inbox-page :deep(.page-header) { margin-bottom: var(--space-5); }
.inbox-tabs { display: flex; gap: var(--space-6); border-bottom: 1px solid var(--color-border); }
.inbox-tabs button {
  display: flex; align-items: center; gap: var(--space-2); position: relative;
  min-height: var(--control-height); margin-bottom: -1px; padding: 0 3px;
  border: 0; border-bottom: 2px solid transparent; background: transparent;
  color: var(--color-text-secondary); font-size: var(--font-body); cursor: pointer;
}
/* 选中态：底部 2px 强调线 + 文字色变化。 */
.app-shell .main-content .inbox-page .inbox-tabs button { color: var(--color-text-secondary) !important; }
.app-shell .main-content .inbox-page .inbox-tabs button.active {
  border-bottom-color: var(--color-primary); color: var(--color-primary) !important; font-weight: 600;
}
.inbox-tabs button:focus-visible, .inbox-item__content:focus-visible { outline: 2px solid var(--color-focus); outline-offset: 2px; }
.inbox-tabs span { color: var(--color-text-muted); font-family: var(--font-numeric); font-size: var(--font-caption); font-variant-numeric: tabular-nums; }
.app-shell .main-content .inbox-page .inbox-tabs button span { color: var(--color-text-muted) !important; }
.inbox-list { min-height: 180px; }
.inbox-detail { max-height: 60dvh; overflow-y: auto; }
.inbox-detail-actions { display: flex; justify-content: flex-end; gap: var(--space-2); flex-wrap: wrap; }
.inbox-detail-actions :deep(.el-button) { margin-left: 0; }
.inbox-day-group { margin-top: var(--space-6); }
.inbox-day-group h2 { margin: 0 0 var(--space-2); color: var(--color-text-primary); font-size: var(--font-section-title); font-weight: 600; }
.inbox-item {
  display: flex; align-items: flex-start; justify-content: space-between; gap: var(--space-5);
  padding: var(--space-3); margin-inline: calc(-1 * var(--space-3));
  border: 0; border-radius: var(--radius-field); background: transparent;
  transition: background-color var(--motion-base) var(--motion-ease-standard);
}
.inbox-item:hover { background: var(--color-surface-hover); }
.inbox-item__main { min-width: 0; flex: 1; }
.inbox-item__content { width: 100%; padding: 0; border: 0; background: none; text-align: left; cursor: pointer; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; margin: 0; color: var(--color-text-primary); font-size: var(--font-body); line-height: 1.65; white-space: pre-wrap; overflow-wrap: anywhere; }
.inbox-item__meta { display: flex; align-items: center; flex-wrap: wrap; gap: var(--space-2); margin-top: var(--space-2); color: var(--color-text-muted); font-size: var(--font-caption); }
/* 状态标签用药丸表示；时间与计数保持裸排（外链控件本身不是状态标签）。 */
.inbox-item__meta span:not(.external-link) { padding: 1px var(--space-2); border-radius: var(--radius-pill); background: var(--color-accent-soft); color: var(--color-primary); }
.inbox-item__meta a { color: var(--color-text-secondary); }
.inbox-item__actions { display: flex; flex: none; align-items: center; flex-wrap: wrap; justify-content: flex-end; }
.inbox-item__actions :deep(.el-button) { color: var(--color-text-secondary); }
.inbox-item__actions :deep(.delete-action) { color: var(--color-danger); }
@media(max-width:760px){ .inbox-item { flex-direction: column; gap: var(--space-2); } .inbox-item__actions { justify-content: flex-start; margin-left: -10px; } }
</style>
