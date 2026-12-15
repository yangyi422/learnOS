<template>
  <section class="finance-advice" :class="statusClass" aria-label="AI 本月后续开销建议">
    <div class="finance-advice__head">
      <div class="finance-advice__lead">
        <span class="finance-advice__badge" aria-hidden="true">✦</span>
        <div class="finance-advice__summary">
          <template v-if="loading && !data">
            <span class="finance-advice__headline is-muted">正在读取本月开销建议…</span>
          </template>
          <template v-else-if="refreshing && !advice">
            <span class="finance-advice__headline is-muted">正在结合实时账单与历史消费生成建议…</span>
          </template>
          <template v-else-if="advice">
            <span class="finance-advice__headline">{{ advice.headline }}</span>
            <span v-if="dailySuggestionText" class="finance-advice__metric">
              {{ dailySuggestionText }}
            </span>
          </template>
          <template v-else-if="errorText">
            <span class="finance-advice__headline is-muted">{{ errorText }}</span>
          </template>
          <template v-else>
            <span class="finance-advice__headline is-muted">
              {{ emptyHintText }}
            </span>
          </template>
        </div>
      </div>

      <div class="finance-advice__actions">
        <span v-if="budgetBadgeText" class="finance-advice__meta">{{ budgetBadgeText }}</span>
        <span v-if="updatedLabel" class="finance-advice__meta">{{ updatedLabel }}</span>
        <button type="button" class="finance-advice__action" @click="openBudgetDialog">
          {{ hasBudget ? '改目标' : '设目标' }}
        </button>
        <button
          v-if="canRefresh"
          type="button"
          class="finance-advice__action"
          :class="{ 'is-highlight': Boolean(data?.stale) }"
          :disabled="refreshing"
          @click="handleManualRefresh"
        >
          {{ refreshing ? '生成中…' : (advice ? '刷新' : '生成建议') }}
        </button>
        <button
          v-if="advice && advice.items.length"
          type="button"
          class="finance-advice__action"
          :aria-expanded="!collapsed"
          @click="toggleCollapsed"
        >
          {{ collapsed ? '展开' : '收起' }}
        </button>
      </div>
    </div>

    <div v-if="staleNoticeText && !refreshing" class="finance-advice__notice">
      <span>{{ staleNoticeText }}</span>
      <button type="button" class="finance-advice__notice-btn" @click="handleManualRefresh">
        立即刷新
      </button>
    </div>

    <div v-if="errorText && advice" class="finance-advice__notice is-error">
      <span>{{ errorText }}</span>
      <router-link v-if="aiNotConfigured" to="/settings" class="finance-advice__notice-btn">去设置 AI</router-link>
      <button v-else type="button" class="finance-advice__notice-btn" @click="handleManualRefresh">重试</button>
    </div>

    <div v-else-if="aiNotConfigured && !advice" class="finance-advice__notice">
      <span>配置 AI 模型后可自动生成本月后续开销建议。</span>
      <router-link to="/settings" class="finance-advice__notice-btn">去设置</router-link>
    </div>

    <div v-if="advice && advice.items.length && !collapsed" class="finance-advice__grid">
      <article v-for="(item, idx) in advice.items" :key="item.kind + '-' + idx" class="finance-advice__item">
        <h3 class="finance-advice__item-title">{{ item.title }}</h3>
        <p class="finance-advice__item-detail">{{ item.detail }}</p>
      </article>
    </div>
  </section>

  <el-dialog
    v-model="budgetDialogOpen"
    title="月度支出目标"
    width="420px"
    class="finance-dialog"
    append-to-body
  >
    <div class="finance-budget-form">
      <p class="finance-muted">
        设置后，AI 会优先按你的目标倒推本月剩余日均建议额度；不设置时将自动参考历史月份消费基准。
      </p>

      <div class="finance-budget-scope" role="radiogroup" aria-label="目标生效范围">
        <button
          type="button"
          class="finance-budget-scope__btn"
          :class="{ 'is-active': budgetScope === 'ledger_default' }"
          :aria-pressed="budgetScope === 'ledger_default'"
          @click="switchBudgetScope('ledger_default')"
        >
          <strong>账本默认月目标</strong>
          <span>每月自动沿用</span>
        </button>
        <button
          type="button"
          class="finance-budget-scope__btn"
          :class="{ 'is-active': budgetScope === 'month_override' }"
          :aria-pressed="budgetScope === 'month_override'"
          @click="switchBudgetScope('month_override')"
        >
          <strong>仅 {{ monthLabel }} 目标</strong>
          <span>覆盖当月默认</span>
        </button>
      </div>

      <label class="finance-budget-field">
        <span class="finance-budget-field__label">
          目标金额（{{ resolvedCurrency }}）
        </span>
        <el-input
          v-model="budgetAmount"
          placeholder="例如 6000 或 6000.00，留空表示清除"
          inputmode="decimal"
          clearable
          @keyup.enter="submitBudget"
        />
      </label>

      <p v-if="budgetHint" class="finance-budget-hint">{{ budgetHint }}</p>
      <p v-if="budgetError" class="finance-budget-error">{{ budgetError }}</p>
    </div>

    <template #footer>
      <div class="finance-budget-footer">
        <el-button
          v-if="canClearCurrentScope"
          text
          :disabled="budgetSaving"
          @click="clearCurrentScopeBudget"
        >
          {{ budgetScope === 'month_override' ? '清除本月覆盖' : '清除默认目标' }}
        </el-button>
        <div class="finance-budget-footer__right">
          <el-button :disabled="budgetSaving" @click="budgetDialogOpen = false">取消</el-button>
          <el-button type="primary" :loading="budgetSaving" @click="submitBudget">保存目标</el-button>
        </div>
      </div>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import {
  financeMoney,
  getFinanceMonthlyAdvice,
  minorToDecimalInput,
  refreshFinanceMonthlyAdvice,
  saveFinanceMonthlyBudget,
  type FinanceBudgetScope,
  type FinanceMonthlyAdvice,
} from '../../api/finance'
import { APIRequestError } from '../../api/http'

const props = defineProps<{
  ledgerId: number
  month: string
  currency?: string
  refreshTrigger?: string
}>()

const COLLAPSE_KEY = 'learnos.finance.advice.collapsed'

const data = ref<FinanceMonthlyAdvice | null>(null)
const loading = ref(false)
const refreshing = ref(false)
const errorText = ref('')
const aiNotConfigured = ref(false)
const collapsed = ref(readCollapsed())

const budgetDialogOpen = ref(false)
const budgetScope = ref<FinanceBudgetScope>('ledger_default')
const budgetAmount = ref('')
const budgetSaving = ref(false)
const budgetError = ref('')

let loadSeq = 0
let refreshSeq = 0
const autoAttempted = new Set<string>()

function readCollapsed(): boolean {
  try {
    return window.localStorage.getItem(COLLAPSE_KEY) === '1'
  } catch {
    return false
  }
}

function toggleCollapsed() {
  collapsed.value = !collapsed.value
  try {
    window.localStorage.setItem(COLLAPSE_KEY, collapsed.value ? '1' : '0')
  } catch {
    // 忽略受限存储环境
  }
}

const advice = computed(() => data.value?.advice ?? null)
const resolvedCurrency = computed(() => data.value?.currency || props.currency || 'CNY')
const currencySymbol = computed(() => (resolvedCurrency.value === 'CNY' ? '¥' : `${resolvedCurrency.value} `))
const hasBudget = computed(() => Boolean(data.value?.budget.effective_target_minor))
const canRefresh = computed(() => Boolean(data.value?.is_current_month))

const monthLabel = computed(() => {
  const [y, m] = props.month.split('-')
  return y && m ? `${Number(m)} 月` : props.month
})

const statusClass = computed(() => {
  const s = advice.value?.status
  if (s === 'over_budget') return 'is-over'
  if (s === 'caution') return 'is-caution'
  return ''
})

const dailySuggestionText = computed(() => {
  const d = data.value
  const a = advice.value
  if (!d || !a) return ''
  if (d.remaining_days <= 0) return '本月最后一天'
  return `剩余 ${d.remaining_days} 天建议日均 ≤ ${currencySymbol.value}${financeMoney(a.suggested_daily_minor)}`
})

const budgetBadgeText = computed(() => {
  const b = data.value?.budget
  if (!b || !b.effective_target_minor) return ''
  const tag = b.source === 'month_override' ? '本月目标' : '月目标'
  return `${tag} ${currencySymbol.value}${financeMoney(b.effective_target_minor)}`
})

const updatedLabel = computed(() => {
  const raw = advice.value?.generated_at
  if (!raw) return ''
  const dt = new Date(raw)
  if (Number.isNaN(dt.getTime())) return ''
  const today = new Date()
  const hh = String(dt.getHours()).padStart(2, '0')
  const mm = String(dt.getMinutes()).padStart(2, '0')
  if (
    dt.getFullYear() === today.getFullYear() &&
    dt.getMonth() === today.getMonth() &&
    dt.getDate() === today.getDate()
  ) {
    return `今日 ${hh}:${mm}`
  }
  return `${dt.getMonth() + 1}/${dt.getDate()} ${hh}:${mm}`
})

const staleNoticeText = computed(() => {
  const d = data.value
  if (!d?.advice || !d.stale) return ''
  const parts: string[] = []
  if (d.delta_tx_count !== 0) {
    parts.push(`${d.delta_tx_count > 0 ? '+' : ''}${d.delta_tx_count} 笔`)
  }
  const deltaAmt = BigInt(d.delta_expense_minor || '0')
  if (deltaAmt !== 0n) {
    const sign = deltaAmt > 0n ? '+' : '-'
    const abs = deltaAmt < 0n ? -deltaAmt : deltaAmt
    parts.push(`${sign}${currencySymbol.value}${financeMoney(abs.toString())}`)
  }
  if (d.budget_changed) {
    parts.push('月度目标已调整')
  }
  if (!parts.length) return '账单数据已更新，可刷新建议。'
  return `自上次生成后有变动（${parts.join('，')}），可点击刷新。`
})

const emptyHintText = computed(() => {
  if (!data.value) return ''
  if (data.value.current_tx_count === 0 && !hasBudget.value) {
    return '本月暂无支出记录，可先设一个「月度目标」，记账后将为你生成后续开销建议。'
  }
  return '暂未生成本月开销建议，点击「生成建议」即可结合实时支出分析。'
})

const canClearCurrentScope = computed(() => {
  const b = data.value?.budget
  if (!b) return false
  return budgetScope.value === 'month_override'
    ? Boolean(b.month_override_target_minor)
    : Boolean(b.default_target_minor)
})

const budgetHint = computed(() => {
  const b = data.value?.budget
  if (!b) return ''
  if (budgetScope.value === 'month_override') {
    return b.default_target_minor
      ? `当前账本默认目标为 ${currencySymbol.value}${financeMoney(b.default_target_minor)}，留空或清除后将自动恢复默认。`
      : '仅对当前月份生效，不影响其他月份。'
  }
  return b.month_override_target_minor
    ? `提示：${monthLabel.value}当前设有单月覆盖目标 ${currencySymbol.value}${financeMoney(b.month_override_target_minor)}，会优先于默认目标。`
    : '设置后将作为每个月的默认目标沿用。'
})

function handleError(e: unknown) {
  if (e instanceof APIRequestError && e.code === 'AI_NOT_CONFIGURED') {
    aiNotConfigured.value = true
    errorText.value = '尚未配置 AI 模型，暂无法生成开销建议。'
    return
  }
  aiNotConfigured.value = false
  errorText.value = e instanceof Error ? e.message : '暂时无法获取开销建议，请稍后重试。'
}

async function runRefresh(isAuto: boolean) {
  if (!props.ledgerId || !props.month || refreshing.value) return
  const key = `${props.ledgerId}:${props.month}:${props.currency || ''}`
  if (isAuto) autoAttempted.add(key)
  const myRefreshSeq = ++refreshSeq
  const myLoadSeq = loadSeq
  refreshing.value = true
  errorText.value = ''
  aiNotConfigured.value = false
  try {
    const res = await refreshFinanceMonthlyAdvice(props.ledgerId, props.month, props.currency || '')
    if (myRefreshSeq !== refreshSeq) return
    data.value = res
  } catch (e) {
    if (myRefreshSeq !== refreshSeq) return
    handleError(e)
  } finally {
    if (myRefreshSeq === refreshSeq && myLoadSeq === loadSeq) {
      refreshing.value = false
    } else if (myRefreshSeq === refreshSeq) {
      refreshing.value = false
    }
  }
}

async function loadAdvice(allowAutoRefresh: boolean) {
  if (!props.ledgerId || !props.month) return
  const seq = ++loadSeq
  loading.value = true
  errorText.value = ''
  aiNotConfigured.value = false
  try {
    const res = await getFinanceMonthlyAdvice(props.ledgerId, props.month, props.currency || '')
    if (seq !== loadSeq) return
    data.value = res
    loading.value = false
    const key = `${props.ledgerId}:${props.month}:${props.currency || ''}`
    if (allowAutoRefresh && res.should_auto_refresh && !autoAttempted.has(key)) {
      await runRefresh(true)
    }
  } catch (e) {
    if (seq !== loadSeq) return
    loading.value = false
    handleError(e)
  }
}

function handleManualRefresh() {
  void runRefresh(false)
}

function openBudgetDialog() {
  const b = data.value?.budget
  budgetError.value = ''
  if (b?.source === 'month_override') {
    budgetScope.value = 'month_override'
    budgetAmount.value = b.month_override_target_minor ? minorToDecimalInput(b.month_override_target_minor) : ''
  } else {
    budgetScope.value = 'ledger_default'
    budgetAmount.value = b?.default_target_minor ? minorToDecimalInput(b.default_target_minor) : ''
  }
  budgetDialogOpen.value = true
}

function switchBudgetScope(scope: FinanceBudgetScope) {
  budgetScope.value = scope
  budgetError.value = ''
  const b = data.value?.budget
  if (scope === 'month_override') {
    budgetAmount.value = b?.month_override_target_minor ? minorToDecimalInput(b.month_override_target_minor) : ''
  } else {
    budgetAmount.value = b?.default_target_minor ? minorToDecimalInput(b.default_target_minor) : ''
  }
}

async function saveBudgetValue(target: string) {
  if (!props.ledgerId || !props.month || budgetSaving.value) return
  budgetSaving.value = true
  budgetError.value = ''
  try {
    const updated = await saveFinanceMonthlyBudget(props.ledgerId, {
      scope: budgetScope.value,
      month: props.month,
      currency: resolvedCurrency.value,
      target: target.trim(),
    })
    if (data.value) {
      data.value = { ...data.value, budget: updated }
    }
    budgetDialogOpen.value = false
    ElMessage.success(target.trim() ? '月度目标已保存' : '已清除该项目标')
    await loadAdvice(false)
  } catch (e) {
    budgetError.value = e instanceof Error ? e.message : '保存失败，请检查金额格式。'
  } finally {
    budgetSaving.value = false
  }
}

function submitBudget() {
  void saveBudgetValue(budgetAmount.value)
}

function clearCurrentScopeBudget() {
  void saveBudgetValue('')
}

watch(
  () => [props.ledgerId, props.month, props.currency || ''] as const,
  () => {
    refreshSeq++
    refreshing.value = false
    data.value = null
    void loadAdvice(true)
  },
  { immediate: true },
)

watch(
  () => props.refreshTrigger,
  (next, prev) => {
    if (prev !== undefined && next !== prev && data.value) {
      void loadAdvice(false)
    }
  },
)
</script>

<style scoped>
.finance-advice {
  margin: var(--space-4) 0 var(--space-6);
  padding: var(--space-3) var(--space-4);
  border-radius: var(--radius-surface);
  border: 1px solid color-mix(in srgb, var(--color-border) 82%, transparent);
  background: color-mix(in srgb, var(--color-surface) 88%, transparent);
  transition: border-color var(--motion-base) var(--motion-ease-standard);
}

.finance-advice.is-caution {
  border-color: color-mix(in srgb, var(--color-warning, #c97a2b) 36%, var(--color-border));
}

.finance-advice.is-over {
  border-color: color-mix(in srgb, var(--color-danger, #c24136) 42%, var(--color-border));
}

.finance-advice__head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-2) var(--space-4);
}

.finance-advice__lead {
  display: flex;
  align-items: baseline;
  gap: var(--space-2);
  min-width: 0;
  flex: 1 1 320px;
}

.finance-advice__badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  border-radius: var(--radius-pill);
  background: color-mix(in srgb, var(--color-primary) 14%, transparent);
  color: var(--color-primary);
  font-size: var(--font-caption);
  font-weight: 600;
  flex-shrink: 0;
}

.finance-advice__summary {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: var(--space-1) var(--space-3);
  min-width: 0;
  font-size: var(--font-meta);
  line-height: 1.5;
}

.finance-advice__headline {
  color: var(--color-text-primary);
  font-weight: 600;
}

.finance-advice__headline.is-muted {
  color: var(--color-text-secondary);
  font-weight: 400;
}

.finance-advice__metric {
  color: var(--color-primary);
  font-family: var(--font-numeric);
  font-variant-numeric: tabular-nums;
  font-weight: 600;
  white-space: nowrap;
}

.finance-advice__actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-3);
  font-size: var(--font-caption);
  flex-shrink: 0;
}

.finance-advice__meta {
  color: var(--color-text-muted);
  font-variant-numeric: tabular-nums;
}

.finance-advice__action {
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--color-text-secondary);
  font: inherit;
  cursor: pointer;
  transition: color var(--motion-base) var(--motion-ease-standard);
}

.finance-advice__action:hover:not(:disabled) {
  color: var(--color-text-primary);
}

.finance-advice__action.is-highlight {
  color: var(--color-primary);
  font-weight: 600;
}

.finance-advice__action:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.finance-advice__notice {
  margin-top: var(--space-2);
  padding-top: var(--space-2);
  border-top: 1px dashed color-mix(in srgb, var(--color-border) 75%, transparent);
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-2);
  font-size: var(--font-caption);
  color: var(--color-text-secondary);
}

.finance-advice__notice.is-error {
  color: var(--color-danger, #c24136);
}

.finance-advice__notice-btn {
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--color-primary);
  font: inherit;
  font-weight: 600;
  text-decoration: none;
  cursor: pointer;
}

.finance-advice__notice-btn:hover {
  text-decoration: underline;
}

.finance-advice__grid {
  margin-top: var(--space-3);
  padding-top: var(--space-3);
  border-top: 1px solid color-mix(in srgb, var(--color-border) 72%, transparent);
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: var(--space-3);
}

.finance-advice__item {
  padding: var(--space-2) var(--space-3);
  border-radius: var(--radius-field);
  background: color-mix(in srgb, var(--color-text-primary) 3.5%, transparent);
  min-width: 0;
}

.finance-advice__item-title {
  margin: 0 0 var(--space-1);
  font-size: var(--font-caption);
  font-weight: 600;
  color: var(--color-text-primary);
  line-height: 1.45;
}

.finance-advice__item-detail {
  margin: 0;
  font-size: var(--font-caption);
  color: var(--color-text-secondary);
  line-height: 1.6;
  overflow-wrap: anywhere;
}

.finance-budget-form {
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
}

.finance-budget-scope {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--space-2);
}

.finance-budget-scope__btn {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 2px;
  padding: var(--space-3);
  border-radius: var(--radius-field);
  border: 1px solid var(--color-border);
  background: transparent;
  color: var(--color-text-primary);
  text-align: left;
  cursor: pointer;
  transition: border-color var(--motion-base) var(--motion-ease-standard),
    background-color var(--motion-base) var(--motion-ease-standard);
}

.finance-budget-scope__btn strong {
  font-size: var(--font-meta);
  font-weight: 600;
}

.finance-budget-scope__btn span {
  font-size: var(--font-caption);
  color: var(--color-text-secondary);
}

.finance-budget-scope__btn.is-active {
  border-color: var(--color-primary);
  background: color-mix(in srgb, var(--color-primary) 8%, transparent);
}

.finance-budget-field {
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}

.finance-budget-field__label {
  font-size: var(--font-meta);
  font-weight: 500;
  color: var(--color-text-primary);
}

.finance-budget-hint {
  margin: 0;
  font-size: var(--font-caption);
  color: var(--color-text-secondary);
  line-height: 1.6;
}

.finance-budget-error {
  margin: 0;
  font-size: var(--font-caption);
  color: var(--color-danger, #c24136);
}

.finance-budget-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-2);
  width: 100%;
}

.finance-budget-footer__right {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  margin-left: auto;
}

@media (max-width: 760px) {
  .finance-advice__grid {
    grid-template-columns: 1fr;
  }

  .finance-advice__head {
    align-items: flex-start;
  }
}
</style>
