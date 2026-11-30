<template>
  <PageShell class="value-detail-page" title="物品详情" description="记录一件物品，从购入到告别。">
    <template #breadcrumbs><nav class="life-breadcrumb" aria-label="当前位置"><RouterLink to="/life">生活</RouterLink><span>/</span><RouterLink to="/life/finance">财务档案</RouterLink><span>/</span><RouterLink to="/life/finance?tab=value-items">物品价值</RouterLink><span>/</span><span aria-current="page">物品详情</span></nav></template>
    <template #actions><RouterLink to="/life/finance?tab=value-items" class="detail-return">返回物品价值</RouterLink><el-button v-if="item" :disabled="loading || busy" @click="editorOpen = true">编辑物品</el-button></template>
    <el-alert v-if="error" :title="error" type="error" :closable="false" show-icon><el-button text @click="load">重新读取</el-button></el-alert>
    <div v-loading="loading" class="detail-content" :aria-busy="loading">
      <template v-if="item">
        <div class="detail-overview">
          <el-card shadow="never" class="detail-panel">
            <div class="detail-identity"><span class="detail-icon" aria-hidden="true">{{ item.icon }}</span><div><h2>{{ item.name }}</h2><p>{{ item.category }} <span class="value-rank">{{ valueGrade(item.purchase_price_minor) }}</span></p></div></div>
            <dl class="detail-facts"><dt>当前状态</dt><dd>{{ statusLabel(item.status) }}</dd><dt>购买价格</dt><dd>¥ {{ financeMoney(item.purchase_price_minor) }} <small>· CNY</small></dd><dt>购买日期</dt><dd>{{ item.purchase_date }}</dd><dt>已使用天数</dt><dd>{{ item.used_days.toLocaleString('zh-CN') }} 天 <small>· 有效使用</small></dd><dt>分类</dt><dd>{{ item.category }}</dd><dt>备注</dt><dd class="detail-note">{{ item.note || '暂无备注' }}</dd></dl>
          </el-card>
          <el-card shadow="never" class="detail-panel detail-cost-panel">
            <SectionHeader title="成本分析" :description="`截至 ${today} · 购买价 ÷ 有效使用天数`" />
            <div class="detail-current"><span>当前日均成本</span><strong>¥ {{ financeMoney(item.daily_cost_minor) }}<small> / 天</small></strong><p v-if="item.status !== 'active'">{{ item.status === 'paused' ? '已暂停，使用天数与日均成本冻结。' : '追踪已结束，保留最终使用天数与日均成本。' }}不参与当前总日均成本。</p></div>
            <div class="detail-lifetime"><div><span>预计使用年限</span><b>{{ item.expected_lifetime ? `${item.expected_lifetime} 年` : '尚未设置' }}</b></div><template v-if="item.expected_days && item.target_daily_cost_minor != null"><div><span>预计总使用天数</span><b>{{ item.expected_days.toLocaleString('zh-CN') }} 天</b></div><div><span>达到目标时日均成本</span><b>¥ {{ financeMoney(item.target_daily_cost_minor) }} / 天</b></div><div><span>当前使用进度</span><b>{{ item.progress_percent }}%</b></div><el-progress :percentage="Math.min(100, item.progress_percent ?? 0)" :show-text="false" :stroke-width="4" /></template><p>从购买日起的自然年目标，仅供个人参考，不代表真实折旧。</p></div>
            <dl class="detail-projections"><div v-for="p in item.projections" :key="p.years"><dt>{{ p.years }} 年后<small>{{ p.date }}</small></dt><dd>¥ {{ financeMoney(p.daily_cost_minor) }}<small> / 天</small></dd></div></dl>
            <p class="detail-caption">假设从现在起持续使用，已扣除过去的暂停时间；不含维修、配件费用或残值。</p>
          </el-card>
        </div>
        <el-card shadow="never" class="detail-panel detail-trend">
          <SectionHeader title="日均成本趋势" description="公式推算 · 从当前有效使用天数起，假设持续使用，不是历史实测数据。" />
          <svg ref="chartElement" :viewBox="`0 0 ${chartWidth} 230`" role="img" aria-label="日均成本公式趋势图：购买价格除以有效使用天数" preserveAspectRatio="xMidYMid meet">
            <g class="trend-grid"><path :d="`M20 32H${chartWidth-20}M20 108H${chartWidth-20}M20 184H${chartWidth-20}`" /></g>
            <g class="trend-label"><text x="20" y="20">¥ {{ financeMoney(chartMax) }}</text><text x="20" y="201">¥ 0.00</text><text x="20" y="223">{{ item.used_days.toLocaleString('zh-CN') }} 天</text><text :x="chartWidth-20" y="223" text-anchor="end">{{ trend.at(-1)?.days.toLocaleString('zh-CN') }} 天</text></g>
            <polyline :points="chartPoints" fill="none" class="trend-line" />
          </svg>
          <details><summary>查看推算数值</summary><div class="trend-table"><table><caption>日均成本 = 购买价格 ÷ 有效使用天数</caption><thead><tr><th scope="col">有效使用天数</th><th scope="col">日均成本 · CNY</th></tr></thead><tbody><tr v-for="p in trend" :key="p.days"><td>{{ p.days.toLocaleString('zh-CN') }} 天</td><td>¥ {{ financeMoney(p.daily_cost_minor) }}</td></tr></tbody></table></div></details>
        </el-card>
        <el-card shadow="never" class="detail-panel detail-history">
          <SectionHeader title="生命周期" description="暂停当天与恢复当天计入使用；同一天只计一次，中间完整的暂停日期不累计。" />
          <div class="detail-lifecycle-actions" aria-label="生命周期操作"><el-button v-if="item.status === 'active'" :disabled="busy || loading" @click="ask('pause')">暂停追踪</el-button><el-button v-if="item.status === 'paused'" :disabled="busy || loading" @click="ask('resume')">恢复追踪</el-button><template v-if="item.status === 'active' || item.status === 'paused'"><el-button :disabled="busy || loading" @click="ask('sold')">标记出售</el-button><el-button :disabled="busy || loading" @click="ask('retired')">标记报废</el-button></template><el-button type="danger" text :disabled="busy || loading" @click="ask('delete')">删除物品</el-button></div>
          <p v-if="item.legacy_status_baseline" class="detail-caption">此物品来自旧版本，缺少实际暂停日期，暂以最后更新日期作为冻结基准。</p>
          <ol v-if="item.events?.length" class="detail-events"><li v-for="e in [...item.events].reverse()" :key="e.id"><time :datetime="e.occurred_on">{{ e.occurred_on }}</time><div><b>{{ eventLabel(e.type) }}</b><span v-if="e.amount_minor != null"> · ¥ {{ financeMoney(e.amount_minor) }}</span><p v-if="e.note">{{ e.note }}</p><small v-if="e.type === 'purchase'">初始购入记录；当前基本信息以本页上方为准。</small></div></li></ol><p v-else class="detail-caption">暂无生命周期记录。</p>
        </el-card>
      </template>
    </div>
    <ValueItemEditor v-model="editorOpen" :item="item" @saved="saved" />
    <el-dialog v-model="confirmOpen" align-center :title="operationLabel" width="460px" class="value-lifecycle-dialog" :close-on-click-modal="false" :close-on-press-escape="!busy" :show-close="!busy">
      <p class="operation-copy">{{ operationCopy }}</p><el-alert v-if="operationError" :title="operationError" type="error" :closable="false" />
      <el-form v-if="operation !== 'delete'" label-position="top"><el-form-item label="操作备注 · 可选" for="lifecycle-note"><el-input id="lifecycle-note" v-model="operationNote" type="textarea" :rows="3" maxlength="4000" :disabled="busy" /></el-form-item></el-form>
      <template #footer><el-button :disabled="busy" @click="confirmOpen = false">取消</el-button><el-button :type="operation === 'delete' ? 'danger' : 'primary'" :loading="busy" @click="commit">{{ operation === 'delete' ? '确认删除' : '确认操作' }}</el-button></template>
    </el-dialog>
  </PageShell>
</template>
<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import PageShell from '@/components/PageShell.vue'
import SectionHeader from '@/components/SectionHeader.vue'
import ValueItemEditor from '@/components/ValueItemEditor.vue'
import { localAssetDate } from '@/api/assets'
import { financeMoney } from '@/api/finance'
import { deleteValueItem, getValueItem, transitionValueItem, type ValueItem, type ValueLifecycleType } from '@/api/valueItems'
import { valueGrade } from '@/utils/valueItemsPresentation'
import { valueTrend } from '@/utils/valueItemsTrend'
const route = useRoute(), router = useRouter(), item = ref<ValueItem>(), today = ref(localAssetDate())
const loading = ref(false), error = ref(''), editorOpen = ref(false), busy = ref(false), confirmOpen = ref(false)
type Operation = 'pause' | 'resume' | 'sold' | 'retired' | 'delete'
const operation = ref<Operation>('pause'), operationNote = ref(''), operationError = ref('')
const labels = { purchase: '购入物品', maintenance: '维修保养', accessory: '添置配件', pause: '暂停追踪', resume: '恢复追踪', sold: '标记出售', retired: '标记报废', delete: '删除物品' }
const eventLabel = (type: ValueLifecycleType) => labels[type] ?? type
const statusLabel = (status: ValueItem['status']) => ({ active: '在用', paused: '暂停', sold: '已售出', retired: '已报废' })[status]
const operationLabel = computed(() => labels[operation.value])
const operationCopy = computed(() => operation.value === 'delete' ? `确认删除「${item.value?.name}」及其生命周期记录？删除后无法恢复，已有账单不受影响。` : operation.value === 'pause' ? '从今天暂停追踪，使用天数将冻结，并从当前总日均成本中排除。' : operation.value === 'resume' ? '从今天恢复追踪，过去的暂停时间不会补计，并重新参与当前统计。' : '追踪将结束，保留物品及生命周期历史，不再参与当前统计。此状态不能恢复为在用。')
const trend = computed(() => item.value ? valueTrend(item.value.purchase_price_minor, item.value.used_days, Math.max(item.value.expected_days ?? 0, item.value.projections.at(-1)?.used_days ?? item.value.used_days+1095)) : [])
const chartElement = ref<SVGSVGElement>(), chartWidth = ref(800)
const chartMax = computed(() => trend.value[0]?.daily_cost_minor ?? '0')
const chartPoints = computed(() => trend.value.map((p,i) => `${20+i*(chartWidth.value-40)/24},${184-(Number(chartMax.value) ? Number(p.daily_cost_minor)/Number(chartMax.value)*152 : 0)}`).join(' '))
watch(chartElement, (el, _, cleanup) => {
  if (!el) return
  const resize = () => { chartWidth.value = Math.max(280, Math.min(800, el.clientWidth)) }
  resize(); const observer = new ResizeObserver(resize); observer.observe(el); cleanup(() => observer.disconnect())
})
let sequence = 0, timer: ReturnType<typeof setInterval> | undefined
const message = (e: unknown) => e instanceof Error ? e.message : '操作失败，请重试。'
async function load() {
  const request = ++sequence; loading.value = true; error.value = ''
  try {
    const id = Number(route.params.id)
    if (!Number.isSafeInteger(id) || id < 1) throw new Error('物品不存在。')
    const next = await getValueItem(id)
    if (request === sequence) { item.value = next; today.value = localAssetDate() }
  } catch (e) { if (request === sequence) { error.value = message(e); item.value = undefined } } finally { if (request === sequence) loading.value = false }
}
function saved(next: ValueItem) { item.value = next; today.value = localAssetDate() }
function ask(next: Operation) { operation.value = next; operationNote.value = ''; operationError.value = ''; confirmOpen.value = true }
async function commit() {
  if (!item.value || busy.value) return
  busy.value = true; operationError.value = ''
  try {
    if (operation.value === 'delete') { await deleteValueItem(item.value); confirmOpen.value = false; await router.push('/life/finance?tab=value-items') }
    else { item.value = await transitionValueItem(item.value, operation.value, operationNote.value); confirmOpen.value = false; today.value = localAssetDate() }
    ElMessage.success(operation.value === 'delete' ? '物品已删除' : '生命周期已更新')
  } catch (e) { operationError.value = message(e) } finally { busy.value = false }
}
function checkDate() { if (today.value !== localAssetDate() && !busy.value && !editorOpen.value && !confirmOpen.value) void load() }
watch(() => route.params.id, () => { item.value = undefined; confirmOpen.value = false; editorOpen.value = false; void load() })
onMounted(() => { void load(); timer = setInterval(checkDate, 30000); window.addEventListener('focus', checkDate) })
onBeforeUnmount(() => { ++sequence; clearInterval(timer); window.removeEventListener('focus', checkDate) })
</script>
<style scoped>
.value-detail-page { font-variant-numeric: tabular-nums; }
.detail-return { color: var(--text-secondary); font-size: var(--font-meta); }
.detail-content { min-height: 160px; display: grid; gap: 20px; }
.detail-overview { display: grid; grid-template-columns: minmax(0,1fr) minmax(0,1.2fr); gap: 20px; align-items: start; }
.detail-panel { min-width: 0; }
.detail-panel :deep(.el-card__body) { padding: 26px; }
.detail-panel :deep(.section-header) { align-items: flex-start; text-align: left; margin-bottom: 20px; }
.detail-identity { display: flex; gap: 14px; align-items: flex-start; }
.detail-icon { display: grid; place-items: center; width: 52px; height: 52px; flex-shrink: 0; font-size: 28px; border-radius: 14px; background: color-mix(in srgb,var(--color-surface-subtle) 60%,transparent); overflow: hidden; }
.detail-identity > div { min-width: 0; }
.detail-identity h2 { font-size: 21px; line-height: 1.5; margin: 0; font-weight: 600; overflow-wrap: anywhere; }
.detail-identity p { margin: 6px 0 0; font-size: var(--font-meta); color: var(--text-secondary); overflow-wrap: anywhere; }
.value-rank { display: inline-block; margin-left: 6px; padding: 0 6px; border-radius: 4px; font-size: 11px; line-height: 18px; background: color-mix(in srgb,var(--color-surface-subtle) 64%,transparent); color: var(--text-secondary); }
.detail-facts { display: grid; grid-template-columns: 90px minmax(0,1fr); gap: 18px 14px; padding-top: 24px; margin: 24px 0 0; border-top: 1px solid var(--border-subtle); font-size: 14px; }
.detail-facts dt, small, .detail-current > span, .detail-lifetime span, .detail-caption, .detail-lifetime p { color: var(--text-secondary); font-size: var(--font-meta); }
.detail-facts dd { margin: 0; overflow-wrap: anywhere; }
.detail-note { white-space: pre-wrap; line-height: 1.8; }
.detail-current { display: flex; flex-direction: column; gap: 8px; }
.detail-current strong { color: var(--color-success); font-size: 38px; line-height: 1.3; font-weight: 500; letter-spacing: -.03em; overflow-wrap: anywhere; }
.detail-current p { font-size: var(--font-meta); color: var(--text-secondary); margin: 0; line-height: 1.7; }
.detail-lifetime { display: grid; gap: 12px; margin-top: 24px; padding: 18px 0; border-block: 1px solid var(--border-subtle); }
.detail-lifetime > div:not(.el-progress) { display: flex; justify-content: space-between; align-items: baseline; gap: 16px; }
.detail-lifetime b { font-size: 14px; font-weight: 500; text-align: right; }
.detail-lifetime p { margin: 0; line-height: 1.6; }
.detail-projections { display: grid; grid-template-columns: repeat(3,minmax(0,1fr)); gap: 14px; margin: 20px 0 12px; }
.detail-projections dt { font-size: 13px; color: var(--text-secondary); }
.detail-projections small { display: block; margin-top: 4px; }
.detail-projections dd { margin: 12px 0 0; font-size: 18px; overflow-wrap: anywhere; }
.detail-projections dd small { display: inline; font-size: 11px; }
.detail-caption { line-height: 1.8; margin: 0; }
.detail-trend svg { display: block; width: 100%; max-height: 285px; overflow: visible; }
.trend-grid { stroke: var(--border-subtle); stroke-width: 1; }
.trend-label { fill: var(--text-secondary); font-size: 12px; }
.trend-line { stroke: var(--color-success); stroke-width: 2; stroke-linejoin: round; vector-effect: non-scaling-stroke; }
summary { width: fit-content; font-size: var(--font-meta); color: var(--color-link); cursor: pointer; margin-top: 12px; }
.trend-table { max-height: 300px; overflow: auto; margin-top: 12px; }
table { width: 100%; border-collapse: collapse; font-size: var(--font-meta); text-align: left; }
caption { color: var(--text-secondary); text-align: left; padding-bottom: 12px; }
td, th { padding: 10px 12px; border-bottom: 1px solid var(--border-subtle); }
.detail-lifecycle-actions { display: flex; flex-wrap: wrap; gap: 10px; margin: 0 0 24px; }
.detail-lifecycle-actions .el-button + .el-button { margin-left: 0; }
.detail-events { list-style: none; margin: 0; padding: 0; }
.detail-events li { display: grid; grid-template-columns: 100px minmax(0,1fr); gap: 20px; padding: 18px 0; border-top: 1px solid var(--border-subtle); font-size: 14px; }
.detail-events time, .detail-events span { font-size: var(--font-meta); color: var(--text-secondary); }
.detail-events b { font-weight: 500; }
.detail-events p { margin: 8px 0 0; line-height: 1.7; white-space: pre-wrap; overflow-wrap: anywhere; }
.detail-events small { display: block; margin-top: 6px; line-height: 1.6; }
.operation-copy { line-height: 1.8; overflow-wrap: anywhere; }
:global(.value-lifecycle-dialog.el-dialog) { max-width: calc(100vw - 24px); max-height: calc(100dvh - 32px); overflow-y: auto; }
@media (max-width: 800px) { .detail-overview { grid-template-columns: minmax(0,1fr); } }
@media (max-width: 500px) { .detail-panel :deep(.el-card__body) { padding: 20px 16px; } .detail-content { gap: 16px; } .detail-current strong { font-size: 34px; } .detail-projections { gap: 8px; } .detail-projections dd { font-size: 16px; } .detail-projections dd small { display: block; } .detail-events li { grid-template-columns: 82px minmax(0,1fr); gap: 12px; } .detail-trend svg { min-height: 160px; } }
</style>
