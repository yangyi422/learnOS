<template>
  <el-drawer
    :model-value="modelValue"
    append-to-body
    :size="drawerSize"
    :title="mode === 'create' ? '记一笔' : '账目详情与编辑'"
    :close-on-click-modal="!busy"
    :close-on-press-escape="!busy"
    class="finance-tx-drawer"
    @update:model-value="emit('update:modelValue', $event)"
  >
    <div class="tx-drawer-body" @keydown.ctrl.s.prevent="save" @keydown.meta.s.prevent="save">
      <div v-if="mode === 'edit' && transaction" class="tx-meta-banner">
        <span class="tx-source-tag">{{ transaction.source || '钱迹' }}</span>
        <span class="tx-meta-text">{{ ledgerName }}</span>
        <span class="tx-meta-text tx-mono">更新于 {{ formatLocalTime(transaction.updated_at) }}</span>
      </div>

      <!-- 类型分段切换 -->
      <div class="tx-kind-switch" role="radiogroup" aria-label="收支类型">
        <button
          v-for="opt in kindOptions"
          :key="opt.value"
          type="button"
          role="radio"
          :aria-checked="form.kind === opt.value"
          class="tx-kind-btn"
          :class="{ active: form.kind === opt.value, [`is-${opt.cls}`]: form.kind === opt.value }"
          :disabled="busy"
          @click="form.kind = opt.value"
        >
          {{ opt.label }}
        </button>
      </div>

      <!-- 大字号等宽金额区 -->
      <div class="tx-amount-panel">
        <label class="tx-amount-label" for="tx-amount-input">金额</label>
        <div class="tx-amount-row">
          <input
            id="tx-amount-input"
            v-model="form.amount"
            type="text"
            inputmode="decimal"
            class="tx-amount-input tx-mono"
            placeholder="0.00"
            :disabled="busy"
          />
          <el-input v-model="form.currency" maxlength="3" class="tx-currency-input" aria-label="币种" :disabled="busy" />
        </div>
      </div>

      <el-form label-position="top" class="tx-form" @submit.prevent="save">
        <div class="tx-grid">
          <el-form-item label="一级分类">
            <el-select
              v-model="form.category"
              filterable
              allow-create
              default-first-option
              clearable
              :placeholder="form.kind === '转账' ? '转账可留空' : '选择或输入分类'"
              :disabled="busy"
            >
              <el-option v-for="c in primaryCategories" :key="c" :label="c" :value="c" />
            </el-select>
          </el-form-item>

          <el-form-item label="二级分类">
            <el-select
              v-model="form.subcategory"
              filterable
              allow-create
              default-first-option
              clearable
              placeholder="可选"
              :disabled="busy"
            >
              <el-option v-for="s in secondaryCategories" :key="s" :label="s" :value="s" />
            </el-select>
          </el-form-item>

          <el-form-item label="发生时间">
            <el-input v-model="form.occurred_at" placeholder="YYYY-MM-DD HH:mm:ss" class="tx-mono" :disabled="busy" />
          </el-form-item>

          <el-form-item label="账户">
            <el-input v-model="form.account" placeholder="如 微信零钱 / 招行信用卡" :disabled="busy" />
          </el-form-item>
        </div>

        <el-form-item label="备注">
          <el-input v-model="form.note" type="textarea" :rows="2" maxlength="500" placeholder="商户名称或消费说明" :disabled="busy" />
        </el-form-item>

        <el-form-item label="标签（多个标签用空格或 # 分隔）">
          <el-input v-model="tagsInput" placeholder="如 日常 咖啡 报销" :disabled="busy" />
        </el-form-item>
      </el-form>

      <details v-if="mode === 'edit' && transaction && rawEntries.length" class="tx-raw-details">
        <summary>查看原始档案字段</summary>
        <dl class="tx-raw-dl">
          <template v-for="[k, v] in rawEntries" :key="k">
            <dt>{{ k }}</dt>
            <dd>{{ v }}</dd>
          </template>
        </dl>
      </details>
    </div>

    <template #footer>
      <div class="tx-drawer-footer">
        <el-button v-if="mode === 'edit'" text type="danger" :disabled="busy" @click="remove">删除账目</el-button>
        <span class="tx-footer-spacer" />
        <el-button :disabled="busy" @click="emit('update:modelValue', false)">取消</el-button>
        <el-button type="primary" :loading="busy" @click="save">{{ mode === 'create' ? '保存记账' : '保存修改' }}</el-button>
      </div>
    </template>
  </el-drawer>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  createTransaction,
  deleteTransaction,
  financeHeaders,
  kindLabel,
  minorToDecimalInput,
  updateTransaction,
  type FinanceSyncCategoryOption,
  type Transaction,
} from '@/api/finance'

const props = defineProps<{
  modelValue: boolean
  mode: 'create' | 'edit'
  ledgerId: number
  ledgerName: string
  transaction: Transaction | null
  categories: string[]
  categoryPairs: FinanceSyncCategoryOption[]
  defaultCurrency?: string
}>()

const emit = defineEmits<{
  'update:modelValue': [open: boolean]
  saved: [tx: Transaction]
  deleted: [id: number]
}>()

const kindOptions = [
  { value: '支出', label: '支出', cls: 'expense' },
  { value: '收入', label: '收入', cls: 'income' },
  { value: '转账', label: '转账', cls: 'transfer' },
] as const

const busy = ref(false)
const tagsInput = ref('')
const form = reactive({
  kind: '支出',
  amount: '',
  currency: 'CNY',
  occurred_at: '',
  category: '',
  subcategory: '',
  account: '',
  note: '',
})

const drawerSize = computed(() => (typeof window !== 'undefined' && window.innerWidth <= 640 ? '100%' : '500px'))

const primaryCategories = computed(() => {
  const set = new Set<string>(props.categories.filter(Boolean))
  for (const p of props.categoryPairs) if (p.category) set.add(p.category)
  return Array.from(set)
})

const secondaryCategories = computed(() => {
  const cat = form.category.trim()
  const set = new Set<string>()
  for (const p of props.categoryPairs) {
    if ((!cat || p.category === cat) && p.subcategory) set.add(p.subcategory)
  }
  return Array.from(set)
})

const rawEntries = computed(() => {
  const raw = props.transaction?.raw
  if (!raw) return [] as [string, string][]
  const entries: [string, string][] = []
  for (const key of financeHeaders) {
    if (raw[key]) entries.push([key, raw[key]])
  }
  return entries
})

function nowLocalString(): string {
  const d = new Date()
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

function formatLocalTime(s: string) {
  return s ? new Date(s).toLocaleString('zh-CN') : ''
}

function parseTags(raw: string): string[] {
  return Array.from(new Set(raw.split(/[#,\s]+/).map(s => s.trim()).filter(Boolean)))
}

function hydrate() {
  if (props.mode === 'edit' && props.transaction) {
    const t = props.transaction
    form.kind = kindLabel(t.kind)
    form.amount = minorToDecimalInput(t.amount_minor)
    form.currency = (t.currency || 'CNY').toUpperCase()
    form.occurred_at = t.occurred_at || nowLocalString()
    form.category = t.category || ''
    form.subcategory = t.subcategory || ''
    form.account = t.raw?.['账户1'] || ''
    form.note = t.note || ''
    tagsInput.value = (t.tags ?? []).join(' ')
  } else {
    form.kind = '支出'
    form.amount = ''
    form.currency = (props.defaultCurrency || 'CNY').toUpperCase()
    form.occurred_at = nowLocalString()
    form.category = ''
    form.subcategory = ''
    form.account = ''
    form.note = ''
    tagsInput.value = ''
  }
}

watch(() => [props.modelValue, props.mode, props.transaction?.id], ([open]) => {
  if (open) hydrate()
}, { immediate: true })

async function save() {
  if (busy.value || !props.ledgerId) return
  if (!form.amount.trim()) {
    ElMessage.warning('请填写金额')
    return
  }
  if (form.kind !== '转账' && !form.category.trim()) {
    ElMessage.warning('请选择或输入一级分类')
    return
  }
  busy.value = true
  try {
    const payload = {
      occurred_at: form.occurred_at.trim() || nowLocalString(),
      kind: form.kind,
      amount: form.amount.trim(),
      currency: (form.currency.trim() || 'CNY').toUpperCase(),
      category: form.category.trim(),
      subcategory: form.subcategory.trim(),
      account: form.account.trim(),
      note: form.note.trim(),
      tags: parseTags(tagsInput.value),
    }
    const saved = props.mode === 'create'
      ? await createTransaction(props.ledgerId, payload)
      : await updateTransaction(props.ledgerId, props.transaction!.id, payload)
    ElMessage.success(props.mode === 'create' ? '已记入账本' : '账目已更新')
    emit('saved', saved)
    emit('update:modelValue', false)
  } catch (e) {
    ElMessage.error(e instanceof Error ? e.message : '保存失败，请检查输入')
  } finally {
    busy.value = false
  }
}

async function remove() {
  if (busy.value || !props.transaction || !props.ledgerId) return
  try {
    await ElMessageBox.confirm('删除后无法恢复，并会同步更新本月收支统计。确认删除这笔账目？', '删除账目', {
      confirmButtonText: '确认删除',
      cancelButtonText: '取消',
      type: 'warning',
    })
  } catch {
    return
  }
  busy.value = true
  try {
    await deleteTransaction(props.ledgerId, props.transaction.id)
    ElMessage.success('账目已删除')
    emit('deleted', props.transaction.id)
    emit('update:modelValue', false)
  } catch (e) {
    ElMessage.error(e instanceof Error ? e.message : '删除失败')
  } finally {
    busy.value = false
  }
}
</script>

<style scoped>
.tx-drawer-body { display: flex; flex-direction: column; gap: var(--space-5); }
.tx-meta-banner { display: flex; align-items: center; gap: var(--space-2); flex-wrap: wrap; }
.tx-source-tag {
  padding: 2px 8px; border-radius: var(--radius-pill);
  background: var(--color-accent-soft); color: var(--color-primary);
  font-size: var(--font-caption); font-weight: 600;
}
.tx-meta-text { font-size: var(--font-caption); color: var(--color-text-secondary); }
.tx-mono { font-variant-numeric: tabular-nums; font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; }

.tx-kind-switch {
  display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: var(--space-2);
  padding: 4px; border-radius: var(--radius-field);
  background: color-mix(in srgb, var(--color-text) 5%, transparent);
}
.tx-kind-btn {
  padding: 8px 12px; border: 0; border-radius: calc(var(--radius-field) - 2px);
  background: transparent; color: var(--color-text-secondary); font-size: var(--font-meta);
  font-weight: 500; cursor: pointer;
  transition: background-color var(--motion-base) var(--motion-ease-standard), color var(--motion-base);
}
.tx-kind-btn.active { background: var(--color-surface); color: var(--color-text-primary); font-weight: 600; }
.tx-kind-btn.is-expense { color: var(--color-primary); }
.tx-kind-btn.is-income { color: var(--el-color-success); }

.tx-amount-panel {
  padding: var(--space-4) var(--space-5); border-radius: var(--radius-surface);
  background: color-mix(in srgb, var(--color-text) 4%, transparent);
  display: flex; flex-direction: column; gap: var(--space-2);
}
.tx-amount-label { font-size: var(--font-caption); color: var(--color-text-secondary); }
.tx-amount-row { display: flex; align-items: center; gap: var(--space-3); }
.tx-amount-input {
  flex: 1; min-width: 0; border: 0; background: transparent; outline: none;
  font-size: 30px; font-weight: 600; color: var(--color-text-primary); line-height: 1.2;
}
.tx-currency-input { width: 76px; }

.tx-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 0 var(--space-4); }
.tx-raw-details { font-size: var(--font-meta); color: var(--color-text-secondary); }
.tx-raw-details summary { cursor: pointer; color: var(--color-text-secondary); margin-bottom: var(--space-2); }
.tx-raw-dl {
  margin: 0; display: grid; grid-template-columns: 90px minmax(0, 1fr); gap: 6px 12px;
  padding: var(--space-3); border-radius: var(--radius-field);
  background: color-mix(in srgb, var(--color-text) 4%, transparent);
}
.tx-raw-dl dt { color: var(--color-text-secondary); font-size: var(--font-caption); }
.tx-raw-dl dd { margin: 0; color: var(--color-text-primary); font-size: var(--font-caption); overflow-wrap: anywhere; }

.tx-drawer-footer { display: flex; align-items: center; gap: var(--space-2); width: 100%; }
.tx-footer-spacer { flex: 1; }

@media (max-width: 560px) {
  .tx-grid { grid-template-columns: 1fr; }
}
</style>
