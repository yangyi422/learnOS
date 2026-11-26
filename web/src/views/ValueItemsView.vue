<template>
  <PageShell class="value-page" title="物品价值" description="用得越久，每一天的成本越轻。记录耐用品，看见长期使用的价值。">
    <template #breadcrumbs><nav class="life-breadcrumb" aria-label="当前位置"><RouterLink to="/life">生活</RouterLink><span>/</span><RouterLink to="/life/finance">财务档案</RouterLink><span>/</span><span aria-current="page">物品价值</span></nav></template>
    <template #actions><el-button type="primary" @click="create">新增物品</el-button></template>

    <el-alert v-if="error" :title="error" type="error" :closable="false" show-icon><el-button text @click="refresh">重试读取</el-button></el-alert>
    <el-card shadow="never" class="value-summary" aria-label="在用物品统计" :aria-busy="loading">
      <div class="value-summary-main"><span>总日均成本 <small>· CNY</small> <el-tooltip content="仅合计在用物品的购买价格 ÷ 有效使用天数。购买当天算第 1 天，暂停期间不累计；各项以精确分数合计后再四舍五入。" placement="bottom" trigger="click"><button class="value-rule" type="button" aria-label="总日均成本计算规则">?</button></el-tooltip></span><strong class="value-cost">{{ stats ? '¥ ' + financeMoney(stats.total_daily_cost_minor) : '—' }}<small> / 天</small></strong><p>截至 {{ today }}<span> · {{ stats?.active_count ?? '—' }} 件在用</span></p></div>
      <dl class="value-summary-secondary"><div><dt>在用物品</dt><dd>{{ stats?.active_count ?? '—' }}<small> 件</small></dd></div><div><dt>累计购买金额 <small>· 在用物品</small></dt><dd>{{ stats ? '¥ ' + financeMoney(stats.total_purchase_minor) : '—' }}</dd></div></dl>
    </el-card>

    <section aria-label="物品列表">
      <SectionHeader class="value-section-header" title="我的物品" :description="`${total} 件物品 · 购买当天计为第 1 天`" />
      <div class="value-toolbar">
        <nav class="value-categories" aria-label="物品分类">
          <button type="button" :aria-pressed="!category" @click="category = ''">全部</button>
          <button v-for="c in categories" :key="c" type="button" :aria-pressed="category === c" :title="c" @click="category = c">{{ c }}</button>
        </nav>
        <div class="value-tools">
          <el-input v-model="search" clearable aria-label="按名称搜索物品" placeholder="搜索物品" />
          <el-select v-model="sort" aria-label="物品排序"><el-option label="购买日期" value="purchase_date" /><el-option label="购买价格" value="purchase_price" /><el-option label="日均成本" value="daily_cost" /><el-option label="使用天数" value="used_days" /></el-select>
          <el-button class="value-order" :aria-label="order === 'desc' ? '当前降序，切换升序' : '当前升序，切换降序'" :title="order === 'desc' ? '降序排列' : '升序排列'" @click="order = order === 'desc' ? 'asc' : 'desc'">{{ order === 'desc' ? '↓' : '↑' }}</el-button>
          <div class="value-view-switch" role="group" aria-label="物品显示方式">
            <button type="button" aria-label="网格视图" title="网格视图" :aria-pressed="view === 'grid'" @click="view = 'grid'"><svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" aria-hidden="true"><rect x="2" y="2" width="4" height="4" rx="1" /><rect x="10" y="2" width="4" height="4" rx="1" /><rect x="2" y="10" width="4" height="4" rx="1" /><rect x="10" y="10" width="4" height="4" rx="1" /></svg></button>
            <button type="button" aria-label="列表视图" title="列表视图" :aria-pressed="view === 'list'" @click="view = 'list'"><svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-linecap="round" aria-hidden="true"><path d="M6 3h8M6 8h8M6 13h8M2 3h.5M2 8h.5M2 13h.5" /></svg></button>
          </div>
        </div>
      </div>
      <div v-loading="loading" class="value-results" :aria-busy="loading">
        <EmptyState v-if="!loading && !error && !items.length" :title="search || category ? '没有匹配的物品' : '让第一件物品开始积累价值'" :description="search || category ? '试试其他名称或分类。' : '记录购买价格和日期，即可查看每天的使用成本。'" :action-label="search || category ? '清除筛选' : '记录第一件物品'" @action="search || category ? clearFilters() : create()" />
        <div v-else class="value-grid" :class="{ 'value-grid--list': view === 'list' }">
          <el-card v-for="item in items" :key="item.id" shadow="never" class="value-card" :body-style="{ padding: '0' }">
            <button type="button" class="value-item" :aria-label="`查看 ${item.name}`" @click="open(item)">
              <div class="value-item-heading"><span class="value-icon" aria-hidden="true">{{ item.icon }}</span><div><h3 :title="item.name">{{ item.name }}</h3><p :title="item.category">{{ item.category }}<span v-if="item.status !== 'active'"> · {{ statusLabel(item.status) }}</span></p></div></div>
              <div class="value-item-cost"><div class="value-cost-label"><span>日均成本</span><span class="value-rank">{{ valueGrade(item.purchase_price_minor) }}</span></div><strong>¥ {{ financeMoney(item.daily_cost_minor) }}<small> / 天</small></strong></div>
              <div class="value-item-bottom"><span>已使用 <b>{{ item.used_days.toLocaleString('zh-CN') }}</b> 天</span><span>购入 ¥ {{ financeMoney(item.purchase_price_minor) }}</span></div>
            </button>
            <el-dropdown class="value-item-menu" trigger="click" @command="itemAction(item, $event)">
              <button type="button" class="value-more" :aria-label="`${item.name}的更多操作`" title="更多操作"><span aria-hidden="true">···</span></button>
              <template #dropdown><el-dropdown-menu><el-dropdown-item command="detail">查看详情</el-dropdown-item><el-dropdown-item command="edit">编辑物品</el-dropdown-item><el-dropdown-item command="delete" divided>删除物品</el-dropdown-item></el-dropdown-menu></template>
            </el-dropdown>
          </el-card>
        </div>
      </div>
      <el-pagination v-if="total > 30" v-model:current-page="page" :total="total" :page-size="30" layout="prev, pager, next" class="value-pagination" />
      <p class="value-caption">金额以人民币展示；新增物品不会生成账单，也不计入收支统计。</p>
    </section>

    <ValueItemEditor v-model="editorOpen" :item="editing" :categories="categories" @saved="refresh" />
    <el-dialog align-center v-model="deleteOpen" title="删除物品" width="440px" class="value-item-dialog" :close-on-click-modal="false" :close-on-press-escape="!deleting" :show-close="!deleting">
      <p class="value-delete-copy">确认删除「{{ detail?.name }}」？删除后无法恢复，已有账单不受影响。</p><el-alert v-if="deleteError" :title="deleteError" type="error" :closable="false" />
      <template #footer><el-button :disabled="deleting" @click="deleteOpen = false">取消</el-button><el-button type="danger" :loading="deleting" @click="remove">确认删除</el-button></template>
    </el-dialog>
  </PageShell>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import ValueItemEditor from '@/components/ValueItemEditor.vue'
import { ElMessage } from 'element-plus'
import PageShell from '@/components/PageShell.vue'
import SectionHeader from '@/components/SectionHeader.vue'
import EmptyState from '@/components/EmptyState.vue'
import { valueGrade } from '@/utils/valueItemsPresentation'
import { financeMoney } from '@/api/finance'
import { localAssetDate } from '@/api/assets'
import { deleteValueItem, getValueItem, listValueItems, valueStatistics, type ValueItem, type ValueStatistics } from '@/api/valueItems'

const defaults = ['未分类', '电子产品', '交通工具', '家用电器', '生活用品', '其他']
const router = useRouter()
const today = ref(localAssetDate()), items = ref<ValueItem[]>([]), stats = ref<ValueStatistics>(), total = ref(0)
const search = ref(''), category = ref(''), sort = ref('purchase_date'), order = ref('desc'), page = ref(1)
function savedView(): 'grid' | 'list' { try { return localStorage.getItem('lifeos:value-items:view') === 'list' ? 'list' : 'grid' } catch { return 'grid' } }
const view = ref(savedView())
const loading = ref(false), error = ref(''), editorOpen = ref(false)
const editing = ref<ValueItem>(), detail = ref<ValueItem | null>(null)
const deleteOpen = ref(false), deleting = ref(false), deleteError = ref('')

const categories = computed(() => [...new Set([...defaults, ...(stats.value?.categories.map(c => c.name) ?? [])])])
const message = (e: unknown) => e instanceof Error ? e.message : '操作失败，请重试。'
const statusLabel = (status: string) => ({ active: '在用', paused: '暂停', sold: '已售出', retired: '已报废' })[status as 'active'] ?? status
let sequence = 0, timer: ReturnType<typeof setInterval> | undefined, debounce: ReturnType<typeof setTimeout> | undefined

async function refresh() {
  const request = ++sequence; loading.value = true; error.value = ''
  try {
    const [list, summary] = await Promise.all([listValueItems(new URLSearchParams({ search: search.value, category: category.value, sort: sort.value, order: order.value, page: String(page.value) })), valueStatistics()])
    if (request !== sequence) return
    if (!list.items.length && list.total > 0 && page.value > 1) { page.value = Math.ceil(list.total / 30); return }
    items.value = list.items; total.value = list.total; stats.value = summary
  } catch (e) { if (request === sequence) error.value = message(e) } finally { if (request === sequence) loading.value = false }
}
function clearFilters() { search.value = ''; category.value = '' }
function create() { editing.value = undefined; editorOpen.value = true }
function open(item: ValueItem) { return router.push(`/life/finance/value-items/${item.id}`) }
async function itemAction(item: ValueItem, command: unknown) {
  if (command === 'detail') { await open(item); return }
  try {
    const current = await getValueItem(item.id)
    if (command === 'edit') { editing.value = current; editorOpen.value = true }
    if (command === 'delete') { detail.value = current; deleteError.value = ''; deleteOpen.value = true }
  } catch (e) { error.value = message(e) }
}
async function remove() {
  if (!detail.value || deleting.value) return
  deleting.value = true; deleteError.value = ''
  try { await deleteValueItem(detail.value); deleteOpen.value = false; ElMessage.success('物品已删除'); await refresh() } catch (e) { deleteError.value = message(e) } finally { deleting.value = false }
}
function checkDate() { const next = localAssetDate(); if (today.value !== next) { today.value = next; void refresh() } }
watch([category, sort, order], () => { if (page.value !== 1) page.value = 1; else void refresh() })
watch(search, () => { clearTimeout(debounce); ++sequence; debounce = setTimeout(() => { if (page.value !== 1) page.value = 1; else void refresh() }, 250) })
watch(page, () => void refresh())
watch(view, next => { try { localStorage.setItem('lifeos:value-items:view', next) } catch { /* Keep the current view when browser storage is unavailable. */ } })
onMounted(() => { void refresh(); timer = setInterval(checkDate, 30000); window.addEventListener('focus', checkDate) })
onBeforeUnmount(() => { ++sequence; clearTimeout(debounce); clearInterval(timer); window.removeEventListener('focus', checkDate) })
</script>

<style scoped>
.value-rule { width: 18px; height: 18px; border: 1px solid var(--border-subtle); background: transparent; color: var(--text-secondary); border-radius: 50%; font: inherit; font-size: 11px; cursor: help; }
.value-page { font-variant-numeric: tabular-nums; }
.value-section-header.section-header { align-items: flex-start; text-align: left; }
small { font-size: var(--font-meta); font-weight: 400; color: var(--text-secondary); }
.value-page .value-summary.el-card, .value-page .value-card.el-card { box-shadow: 0 5px 16px -12px color-mix(in srgb, var(--text-primary) 16%, transparent); }
.value-page .value-summary.el-card { margin-bottom: 28px; }
.value-summary :deep(.el-card__body) { display: grid; grid-template-columns: minmax(0,1fr) minmax(0,1.1fr); align-items: center; gap: 40px; padding: 22px 28px; }
.value-summary-main { min-width: 0; display: flex; flex-direction: column; gap: 5px; }
.value-summary-main > span, .value-summary p, .value-summary dt, .value-caption, .value-item p, .value-cost-label, .value-item-bottom { color: var(--text-secondary); font-size: var(--font-meta); }
.value-summary-main strong { font-size: clamp(34px,3vw,42px); font-weight: 500; line-height: 1.2; letter-spacing: -.03em; overflow-wrap: anywhere; }
.value-summary-main p { margin: 5px 0 0; line-height: 1.5; }
.value-summary-secondary { display: grid; grid-template-columns: .7fr 1.3fr; gap: 24px; margin: 0; min-width: 0; }
.value-summary-secondary > div { padding-left: 28px; border-left: 1px solid var(--border-subtle); min-width: 0; }
.value-summary-secondary dd { margin: 12px 0 0; font-size: clamp(21px,2vw,26px); line-height: 1.3; font-weight: 500; overflow-wrap: anywhere; }
.value-summary-secondary dt small { white-space: nowrap; }
.value-cost, .value-item-cost strong { color: var(--color-success); }
.value-toolbar { display: flex; align-items: center; gap: 20px; margin: 12px 0 20px; padding-bottom: 14px; border-bottom: 1px solid var(--border-subtle); min-width: 0; }
.value-categories { display: flex; flex: 1; gap: 4px; overflow-x: auto; min-width: 0; padding: 4px 2px; scrollbar-width: thin; }
.value-categories button { flex-shrink: 0; min-height: 36px; padding: 7px 11px; border: 1px solid transparent; border-radius: var(--radius-pill); background: transparent; color: var(--text-secondary); cursor: pointer; font: inherit; font-size: 13px; max-width: 220px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.value-categories button[aria-pressed=true] { background: color-mix(in srgb, var(--color-accent) 7%, transparent); color: var(--color-link); font-weight: 500; }
.value-categories button:hover { background: var(--glass-control); color: var(--text-primary); }
.value-tools { display: flex; flex-shrink: 0; align-items: center; gap: 8px; }
.value-tools > .el-input { width: 190px; }
.value-tools > .el-select { width: 128px; }
.value-tools :deep(.el-input__wrapper), .value-tools :deep(.el-select__wrapper), .value-tools .value-order.el-button { min-height: 38px; border: 1px solid var(--material-surface-edge); border-radius: var(--radius-field); box-shadow: none; background: var(--glass-control); }
.value-tools :deep(.el-input__wrapper.is-focus), .value-tools :deep(.el-select__wrapper.is-focused) { outline: 2px solid var(--color-focus); outline-offset: 1px; }
.value-tools .value-order { width: 38px; padding: 0; font-size: 18px; }
.value-view-switch { display: flex; align-items: center; gap: 2px; padding: 2px; min-height: 38px; border: 1px solid var(--material-surface-edge); border-radius: var(--radius-field); background: var(--glass-control); }
.value-view-switch button { display: grid; place-items: center; width: 32px; height: 32px; border: 0; border-radius: calc(var(--radius-field) - 3px); background: transparent; color: var(--text-secondary); cursor: pointer; }
.value-view-switch button[aria-pressed=true] { background: var(--color-surface); color: var(--color-link); }
.value-results { min-height: 200px; }
.value-grid { display: grid; grid-template-columns: repeat(3,minmax(0,1fr)); gap: 16px; }
.value-card { min-width: 0; height: 244px; position: relative; transition: transform var(--motion-base) var(--motion-ease-standard), box-shadow var(--motion-base) var(--motion-ease-standard); }
.value-card :deep(.el-card__body) { height: 100%; }
.value-item { display: flex; flex-direction: column; width: 100%; height: 100%; padding: 20px 22px 18px; border: 0; border-radius: inherit; background: transparent; color: var(--text-primary); cursor: pointer; text-align: left; font: inherit; }
.value-item > * { width: 100%; }
.value-item-heading { display: flex; align-items: center; gap: 12px; min-width: 0; }
.value-item-heading > div { min-width: 0; flex: 1; }
.value-item .value-item-heading { height: 64px; flex-shrink: 0; padding-right: 24px; align-items: flex-start; }
.value-icon { display: grid; place-items: center; flex-shrink: 0; width: 44px; height: 44px; border-radius: 12px; font-size: 24px; background: color-mix(in srgb, var(--color-surface-subtle) 60%, transparent); overflow: hidden; }
.value-item-heading h3 { font-size: 15px; font-weight: 600; line-height: 22px; margin: 0; overflow-wrap: anywhere; }
.value-item h3 { display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }
.value-item-heading p { margin: 3px 0 0; line-height: 18px; }
.value-item .value-item-heading p { white-space: nowrap; text-overflow: ellipsis; overflow: hidden; }
.value-item-cost { display: flex; flex-direction: column; gap: 7px; margin: 13px 0 16px; }
.value-cost-label { display: flex; align-items: center; gap: 10px; min-height: 20px; }
.value-rank { font-size: 11px; line-height: 18px; padding: 0 6px; border-radius: 4px; background: color-mix(in srgb, var(--color-surface-subtle) 64%, transparent); color: var(--text-secondary); font-weight: 400; }
.value-item-cost strong { font-size: 28px; line-height: 1.2; font-weight: 500; letter-spacing: -.025em; overflow-wrap: anywhere; }
.value-item-bottom { display: flex; justify-content: space-between; gap: 8px; margin-top: auto; padding-top: 12px; border-top: 1px solid var(--border-subtle); font-size: 12px; overflow-wrap: anywhere; }
.value-item-bottom b { color: var(--text-primary); font-weight: 500; }
.value-card .value-item-menu { position: absolute; right: 10px; top: 12px; }
.value-more { display: grid; place-items: center; width: 36px; height: 36px; padding: 0; border: 0; border-radius: var(--radius-field); background: transparent; color: var(--text-secondary); cursor: pointer; font-size: 22px; font-weight: 600; letter-spacing: 1px; }
.value-more:hover, .value-more[aria-expanded=true] { background: var(--glass-control); color: var(--text-primary); }
button:focus-visible { outline: 2px solid var(--color-focus); outline-offset: -2px; }
.value-caption { margin-top: 20px; line-height: 1.7; }
.value-pagination { margin-top: 24px; }
.value-delete-copy { overflow-wrap: anywhere; line-height: 1.7; }
.value-grid--list { grid-template-columns: minmax(0,1fr); gap: 8px; }
.value-grid--list .value-card { height: 112px; }
.value-grid--list .value-item { display: grid; grid-template-columns: minmax(0,1fr) minmax(160px,.45fr) minmax(190px,.5fr); gap: 28px; align-items: center; padding: 18px 64px 18px 22px; }
.value-grid--list .value-item-heading { height: auto; padding: 0; align-items: center; }
.value-grid--list .value-item-cost { margin: 0; }
.value-grid--list .value-item-cost strong { font-size: 24px; }
.value-grid--list .value-item-bottom { flex-direction: column; align-items: flex-end; border: 0; padding: 0; margin: 0; }
.value-grid--list .value-item-menu { top: 50%; transform: translateY(-50%); }
:global(.value-item-dialog.el-dialog) { max-width: calc(100vw - 24px); max-height: calc(100dvh - 32px); display: flex; flex-direction: column; }
:global(.value-item-dialog .el-dialog__body) { min-height: 0; overflow-y: auto; }
:global(.value-item-dialog .el-dialog__header), :global(.value-item-dialog .el-dialog__footer) { flex-shrink: 0; }
@media (hover: hover) { .value-page .value-card.el-card:hover { transform: translateY(-2px); border-color: var(--material-surface-edge); box-shadow: var(--material-surface-shadow); } }
@media (max-width: 1100px) {
  .value-grid { grid-template-columns: repeat(2,minmax(0,1fr)); }
  .value-grid--list { grid-template-columns: minmax(0,1fr); }
  .value-toolbar { flex-wrap: wrap; gap: 8px; }
  .value-categories { flex-basis: 100%; }
  .value-tools { flex: 1; }
  .value-tools > .el-input { flex: 1; width: auto; }
  .value-summary :deep(.el-card__body) { gap: 24px; padding: 20px 22px; }
  .value-summary-secondary > div { padding-left: 20px; }
}
@media (max-width: 700px) {
  .value-summary :deep(.el-card__body) { grid-template-columns: minmax(0,1fr); gap: 18px; padding: 20px; }
  .value-summary-secondary { grid-template-columns: .7fr 1.3fr; gap: 16px; padding-top: 16px; border-top: 1px solid var(--border-subtle); }
  .value-summary-secondary > div { padding: 0; border: 0; }
  .value-summary-secondary dd { font-size: 21px; margin-top: 8px; }
  .value-summary-secondary dt small { display: none; }
  .value-summary-main strong { font-size: 38px; }
  .value-summary-main p { font-size: 12px; }
  .value-toolbar { gap: 6px; margin-bottom: 16px; }
  .value-categories button { min-height: 44px; padding-inline: 12px; }
  .value-tools { display: grid; grid-template-columns: minmax(0,1fr) 44px 94px; width: 100%; }
  .value-tools > .el-input { width: 100%; grid-column: 1 / -1; }
  .value-tools > .el-select { width: 100%; }
  .value-tools .value-order { width: 44px; }
  .value-tools :deep(.el-input__wrapper), .value-tools :deep(.el-select__wrapper), .value-tools .value-order.el-button { min-height: 44px; }
  .value-view-switch { padding: 0; min-height: 44px; gap: 0; }
  .value-view-switch button { width: 46px; height: 44px; }
  .value-grid { grid-template-columns: minmax(0,1fr); gap: 12px; }
  .value-item { padding: 18px 18px 16px; }
  .value-item .value-item-heading { padding-right: 30px; }
  .value-more { width: 44px; height: 44px; }
  .value-card .value-item-menu { right: 6px; top: 8px; }
  .value-item-bottom { gap: 6px; }
  .value-grid--list .value-card { height: 170px; }
  .value-grid--list .value-item { grid-template-columns: minmax(0,1fr) minmax(0,1fr); gap: 10px 14px; padding: 16px 18px; }
  .value-grid--list .value-item-heading { grid-column: 1 / -1; padding-right: 32px; height: 64px; align-items: flex-start; }
  .value-grid--list .value-item-cost strong { font-size: 24px; }
  .value-grid--list .value-cost-label { gap: 6px; font-size: 11px; }
  .value-grid--list .value-rank { font-size: 10px; padding-inline: 4px; }
  .value-grid--list .value-item-menu { top: 8px; transform: none; }
}
@media (prefers-reduced-motion: reduce) { .value-card { transition: none; } .value-page .value-card.el-card:hover { transform: none; } }
</style>
