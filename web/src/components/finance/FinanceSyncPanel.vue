<template>
  <section class="finance-sync" aria-label="快捷同步与规则">
    <div class="sync-heading">
      <div>
        <h2>快捷同步与规则</h2>
        <p class="finance-muted">接收 iOS 快捷指令推送的支付截图 OCR 文本，结合主账本已有分类与个人规则自动解析入账；不清楚的记录会留在这里等你核对。</p>
      </div>
      <div class="sync-heading-actions">
        <el-button @click="loadAll" :loading="loadingRecords || loadingConfig">刷新</el-button>
        <RouterLink class="sync-settings-link" to="/settings">管理同步令牌</RouterLink>
      </div>
    </div>

    <el-alert v-if="error" :title="error" type="error" :closable="false" class="sync-alert">
      <el-button text @click="loadAll">重试读取</el-button>
    </el-alert>

    <!-- 同步记录与待核对列表 -->
    <section class="sync-block" aria-labelledby="sync-records-title">
      <div class="sync-block-head">
        <h3 id="sync-records-title">同步记录</h3>
        <div class="sync-status-tabs" role="tablist" aria-label="记录状态筛选">
          <button
            v-for="opt in statusOptions"
            :key="opt.value"
            type="button"
            role="tab"
            :aria-selected="statusFilter === opt.value"
            class="sync-status-tab"
            @click="changeStatus(opt.value)"
          >
            <span>{{ opt.label }}</span>
            <span v-if="opt.value === 'needs_review' && needsReviewCount > 0" class="sync-count-badge">{{ needsReviewCount }}</span>
          </button>
        </div>
      </div>

      <div v-loading="loadingRecords" class="sync-records-wrap">
        <EmptyState
          v-if="!loadingRecords && !records.length"
          :title="statusFilter === 'needs_review' ? '当前没有待核对账单' : '暂无同步记录'"
          :description="statusFilter === 'needs_review' ? '所有推送过来的账单都已处理完毕，可切换其他状态查看历史记录。' : '在设置页生成 finance:sync 令牌并在 iOS 快捷指令中推送 OCR 文本后，记录会出现在这里。'"
        />

        <ul v-else class="sync-record-list">
          <li v-for="rec in records" :key="rec.id" class="sync-record-card">
            <div class="sync-record-top">
              <div class="sync-record-meta">
                <span class="sync-status-pill" :class="`is-${rec.status}`">{{ syncStatusLabel(rec.status) }}</span>
                <span v-if="rec.ledger_name" class="sync-meta-item">{{ rec.ledger_name }}</span>
                <span class="sync-meta-item sync-mono">{{ rec.captured_at || formatTime(rec.created_at) }}</span>
                <span v-if="rec.confidence" class="sync-meta-item">置信度：{{ confidenceLabel(rec.confidence) }}</span>
              </div>
              <div class="sync-record-actions">
                <el-button v-if="rec.status === 'needs_review'" type="primary" size="small" @click="openReview(rec)">核对并入账</el-button>
                <el-button v-if="rec.status === 'needs_review'" text size="small" :disabled="busyRecordId === rec.id" @click="ignoreOne(rec)">忽略</el-button>
                <el-button text size="small" @click="toggleExpand(rec.id)">{{ expandedIds.includes(rec.id) ? '收起原文' : '查看原文' }}</el-button>
              </div>
            </div>

            <div class="sync-record-summary">
              <template v-if="draftSummary(rec).hasDraft">
                <span class="sync-summary-kind">{{ draftSummary(rec).kind }}</span>
                <strong class="sync-summary-amount sync-mono">{{ draftSummary(rec).amount }} {{ draftSummary(rec).currency }}</strong>
                <span class="sync-summary-cat">{{ draftSummary(rec).category }}</span>
                <span v-if="draftSummary(rec).note" class="sync-summary-note">{{ draftSummary(rec).note }}</span>
              </template>
              <span v-else class="finance-muted">暂无完整解析草稿，请查看原始 OCR 文本并手动补录。</span>
            </div>

            <p v-if="rec.unclear_reason || rec.error_message" class="sync-reason">
              {{ rec.unclear_reason || rec.error_message }}
            </p>

            <div v-if="expandedIds.includes(rec.id)" class="sync-source-box">
              <div class="sync-source-label">原始 OCR 文本</div>
              <pre class="sync-source-pre">{{ rec.source_text }}</pre>
            </div>
          </li>
        </ul>

        <el-pagination
          v-if="total > pageSize"
          class="sync-pagination"
          layout="prev, pager, next, total"
          :total="total"
          :page-size="pageSize"
          :current-page="page"
          @current-change="changePage"
        />
      </div>
    </section>

    <!-- 个人记账规则与默认账本配置 -->
    <section ref="rulesSection" class="sync-block sync-config-card" aria-labelledby="sync-config-title">
      <div class="sync-block-head">
        <div>
          <h3 id="sync-config-title">个人记账规则与默认账本</h3>
          <p class="finance-muted">AI 解析时会自动读取目标账本已有的一级/二级分类，再叠加你在这里维护的个人习惯规则。</p>
        </div>
        <el-button type="primary" :loading="savingConfig" @click="saveConfig">保存规则</el-button>
      </div>

      <el-form label-position="top" v-loading="loadingConfig" @submit.prevent="saveConfig">
        <el-form-item label="默认写入账本">
          <el-select
            v-model="configForm.default_ledger_name"
            filterable
            allow-create
            default-first-option
            clearable
            placeholder="选择现有主账本或输入账本名称"
            class="sync-ledger-select"
          >
            <el-option v-for="l in ledgers" :key="l.id" :label="l.name" :value="l.name" />
          </el-select>
        </el-form-item>

        <el-form-item label="个人专属匹配规则（支持 Ctrl/Cmd + S 保存）">
          <el-input
            v-model="configForm.rules_text"
            type="textarea"
            :rows="6"
            maxlength="32768"
            show-word-limit
            placeholder="例如：&#10;- 瑞幸、星巴克、Manner 统一归为「餐饮 / 咖啡」&#10;- 美团外卖、饿了么归为「餐饮 / 外卖」&#10;- 出现多个金额或无法判断分类时请降低置信度并写明 unclear_reason，不要猜测"
            @keydown.ctrl.s.prevent="saveConfig"
            @keydown.meta.s.prevent="saveConfig"
          />
        </el-form-item>
      </el-form>

      <div v-if="knownCategories.length" class="sync-known-cats">
        <div class="sync-known-head">
          <span class="finance-muted">已自动提取主账本分类（共 {{ knownCategories.length }} 项）</span>
          <el-button v-if="knownCategories.length > 12" text size="small" @click="showAllCategories = !showAllCategories">
            {{ showAllCategories ? '收起' : '展开全部' }}
          </el-button>
        </div>
        <div class="sync-cat-chips">
          <span v-for="(item, idx) in visibleCategories" :key="`${item.category}-${item.subcategory}-${idx}`" class="sync-cat-chip">
            {{ item.category }}<template v-if="item.subcategory"> / {{ item.subcategory }}</template>
          </span>
        </div>
      </div>

      <details class="sync-guide">
        <summary>iOS 快捷指令接入示例</summary>
        <p class="finance-muted">在「设置 → 快捷记账同步令牌」创建 <code>finance:sync</code> 令牌后，使用「获取 URL 内容」动作发送 POST 请求：</p>
        <pre class="sync-source-pre">POST {{ syncEndpointURL }}
Authorization: Bearer &lt;你的令牌&gt;
Content-Type: application/json

{
  "source_text": "&lt;从图像提取的文本&gt;"
}</pre>
      </details>
    </section>

    <!-- 核对并入账弹窗 -->
    <el-dialog
      v-model="reviewOpen"
      append-to-body
      title="核对账单并入账"
      width="640px"
      align-center
      :close-on-click-modal="false"
      :close-on-press-escape="!confirming"
      class="finance-dialog"
    >
      <template v-if="reviewRecord">
        <el-alert
          v-if="reviewRecord.unclear_reason || reviewRecord.error_message"
          :title="reviewRecord.unclear_reason || reviewRecord.error_message"
          type="warning"
          :closable="false"
          class="sync-alert"
        />

        <div class="sync-source-box sync-dialog-source">
          <div class="sync-source-label">原始 OCR 文本（只读）</div>
          <pre class="sync-source-pre">{{ reviewRecord.source_text }}</pre>
        </div>

        <el-form label-position="top" @submit.prevent="submitConfirm">
          <div class="sync-form-grid">
            <el-form-item label="目标账本">
              <el-select v-model="reviewForm.ledger_name" filterable allow-create default-first-option placeholder="选择或输入账本名">
                <el-option v-for="l in ledgers" :key="l.id" :label="l.name" :value="l.name" />
              </el-select>
            </el-form-item>
            <el-form-item label="类型">
              <el-select v-model="reviewForm.kind">
                <el-option label="支出" value="支出" />
                <el-option label="收入" value="收入" />
                <el-option label="转账" value="转账" />
              </el-select>
            </el-form-item>
            <el-form-item label="金额（十进制，最多两位小数）">
              <el-input v-model="reviewForm.amount" inputmode="decimal" placeholder="例如 28.50" />
            </el-form-item>
            <el-form-item label="币种">
              <el-input v-model="reviewForm.currency" maxlength="3" placeholder="CNY" />
            </el-form-item>
            <el-form-item label="发生时间（YYYY-MM-DD HH:mm:ss）">
              <el-input v-model="reviewForm.occurred_at" placeholder="2026-12-14 12:30:00" />
            </el-form-item>
            <el-form-item label="账户">
              <el-input v-model="reviewForm.account" placeholder="例如 招商银行信用卡 / 微信零钱" />
            </el-form-item>
            <el-form-item label="一级分类">
              <el-select v-model="reviewForm.category" filterable allow-create default-first-option clearable placeholder="选择或输入一级分类">
                <el-option v-for="cat in primaryCategories" :key="cat" :label="cat" :value="cat" />
              </el-select>
            </el-form-item>
            <el-form-item label="二级分类">
              <el-select v-model="reviewForm.subcategory" filterable allow-create default-first-option clearable placeholder="可选">
                <el-option v-for="sub in secondaryCategories" :key="sub" :label="sub" :value="sub" />
              </el-select>
            </el-form-item>
          </div>
          <el-form-item label="备注">
            <el-input v-model="reviewForm.note" maxlength="500" placeholder="商户名或消费说明" />
          </el-form-item>
          <el-form-item label="标签（多个标签用 # 或空格分隔）">
            <el-input v-model="reviewTagsInput" placeholder="例如 日常 报销" />
          </el-form-item>
        </el-form>
      </template>

      <template #footer>
        <div class="sync-dialog-footer">
          <el-button text @click="jumpToRules">顺手补充规则</el-button>
          <span class="sync-footer-spacer" />
          <el-button :disabled="confirming" @click="reviewOpen = false">取消</el-button>
          <el-button type="primary" :loading="confirming" @click="submitConfirm">确认入账</el-button>
        </div>
      </template>
    </el-dialog>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import EmptyState from '@/components/EmptyState.vue'
import {
  confirmFinanceSyncRecord,
  getFinanceSyncConfig,
  ignoreFinanceSyncRecord,
  listFinanceSyncRecords,
  parseFinanceSyncDraft,
  syncStatusLabel,
  updateFinanceSyncConfig,
  type FinanceSyncCategoryOption,
  type FinanceSyncRecord,
  type Ledger,
} from '@/api/finance'

const props = defineProps<{ ledgers: Ledger[] }>()
const emit = defineEmits<{
  'needs-review-change': [count: number]
  'transaction-recorded': []
}>()

const statusOptions = [
  { value: 'needs_review', label: '待核对' },
  { value: 'auto_recorded', label: '已自动入账' },
  { value: 'confirmed', label: '已确认入账' },
  { value: 'ignored', label: '已忽略' },
  { value: 'all', label: '全部' },
] as const

const statusFilter = ref<string>('needs_review')
const page = ref(1)
const pageSize = 20
const total = ref(0)
const needsReviewCount = ref(0)
const records = ref<FinanceSyncRecord[]>([])
const expandedIds = ref<number[]>([])
const loadingRecords = ref(false)
const loadingConfig = ref(false)
const savingConfig = ref(false)
const confirming = ref(false)
const busyRecordId = ref<number | null>(null)
const error = ref('')

const configForm = reactive({ default_ledger_name: '', rules_text: '' })
const knownCategories = ref<FinanceSyncCategoryOption[]>([])
const showAllCategories = ref(false)
const rulesSection = ref<HTMLElement>()

const reviewOpen = ref(false)
const reviewRecord = ref<FinanceSyncRecord | null>(null)
const reviewTagsInput = ref('')
const reviewForm = reactive({
  ledger_name: '',
  kind: '支出',
  amount: '',
  currency: 'CNY',
  occurred_at: '',
  category: '',
  subcategory: '',
  account: '',
  note: '',
})

const syncEndpointURL = new URL('/api/v1/finance/sync', window.location.origin).href
const visibleCategories = computed(() => showAllCategories.value ? knownCategories.value : knownCategories.value.slice(0, 12))
const primaryCategories = computed(() => Array.from(new Set(knownCategories.value.map(c => c.category).filter(Boolean))))
const secondaryCategories = computed(() => {
  const cat = reviewForm.category.trim()
  return Array.from(new Set(knownCategories.value.filter(c => (!cat || c.category === cat) && c.subcategory).map(c => c.subcategory)))
})

const message = (e: unknown) => e instanceof Error ? e.message : '操作失败，请重试。'
const formatTime = (s: string) => s ? new Date(s).toLocaleString('zh-CN') : ''
const confidenceLabel = (c: string) => ({ high: '高', medium: '中', low: '低' })[c as 'high'] ?? c

function formatNowLocal(): string {
  const d = new Date()
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

function draftSummary(rec: FinanceSyncRecord) {
  const d = parseFinanceSyncDraft(rec.parsed_json)
  const hasDraft = Boolean(d.amount || d.category || d.kind || d.note)
  const cat = d.category ? (d.subcategory ? `${d.category} / ${d.subcategory}` : d.category) : '未分类'
  return {
    hasDraft,
    kind: d.kind || '未识别类型',
    amount: d.amount || '--',
    currency: d.currency || 'CNY',
    category: cat,
    note: d.note || '',
  }
}

function toggleExpand(id: number) {
  expandedIds.value = expandedIds.value.includes(id)
    ? expandedIds.value.filter(item => item !== id)
    : [...expandedIds.value, id]
}

async function loadConfig() {
  loadingConfig.value = true
  try {
    const cfg = await getFinanceSyncConfig()
    configForm.default_ledger_name = cfg.default_ledger_name || ''
    configForm.rules_text = cfg.rules_text || ''
    knownCategories.value = cfg.known_categories ?? []
  } catch (e) {
    error.value = message(e)
  } finally {
    loadingConfig.value = false
  }
}

async function loadRecords() {
  loadingRecords.value = true
  try {
    const res = await listFinanceSyncRecords({ status: statusFilter.value, page: page.value, page_size: pageSize })
    records.value = res.items ?? []
    total.value = res.total ?? 0
    needsReviewCount.value = res.needs_review_count ?? 0
    emit('needs-review-change', needsReviewCount.value)
  } catch (e) {
    error.value = message(e)
  } finally {
    loadingRecords.value = false
  }
}

async function loadAll() {
  error.value = ''
  await Promise.all([loadConfig(), loadRecords()])
}

function changeStatus(status: string) {
  if (statusFilter.value === status) return
  statusFilter.value = status
  page.value = 1
  void loadRecords()
}

function changePage(next: number) {
  page.value = next
  void loadRecords()
}

async function saveConfig() {
  if (savingConfig.value) return
  savingConfig.value = true
  try {
    const updated = await updateFinanceSyncConfig({
      default_ledger_name: configForm.default_ledger_name.trim(),
      rules_text: configForm.rules_text,
    })
    configForm.default_ledger_name = updated.default_ledger_name || ''
    configForm.rules_text = updated.rules_text || ''
    knownCategories.value = updated.known_categories ?? []
    ElMessage.success('个人记账规则已保存')
  } catch (e) {
    ElMessage.error(message(e))
  } finally {
    savingConfig.value = false
  }
}

function openReview(rec: FinanceSyncRecord) {
  const draft = parseFinanceSyncDraft(rec.parsed_json)
  reviewRecord.value = rec
  reviewForm.ledger_name = rec.ledger_name || configForm.default_ledger_name || props.ledgers[0]?.name || '默认账本'
  reviewForm.kind = draft.kind && ['支出', '收入', '转账'].includes(draft.kind) ? draft.kind : '支出'
  reviewForm.amount = draft.amount || ''
  reviewForm.currency = (draft.currency || 'CNY').toUpperCase()
  reviewForm.occurred_at = draft.occurred_at || rec.captured_at || formatNowLocal()
  reviewForm.category = draft.category || ''
  reviewForm.subcategory = draft.subcategory || ''
  reviewForm.account = draft.account || ''
  reviewForm.note = draft.note || ''
  reviewTagsInput.value = (draft.tags ?? []).join(' ')
  reviewOpen.value = true
}

function parseTagsInput(raw: string): string[] {
  return Array.from(new Set(raw.split(/[#,\s]+/).map(s => s.trim()).filter(Boolean)))
}

async function submitConfirm() {
  if (!reviewRecord.value || confirming.value) return
  if (!reviewForm.amount.trim()) {
    ElMessage.warning('请填写合法金额')
    return
  }
  if (reviewForm.kind !== '转账' && !reviewForm.category.trim()) {
    ElMessage.warning('非转账账单请填写一级分类')
    return
  }
  confirming.value = true
  try {
    await confirmFinanceSyncRecord(reviewRecord.value.id, {
      ledger_name: reviewForm.ledger_name.trim(),
      kind: reviewForm.kind,
      amount: reviewForm.amount.trim(),
      currency: (reviewForm.currency.trim() || 'CNY').toUpperCase(),
      occurred_at: reviewForm.occurred_at.trim(),
      category: reviewForm.category.trim(),
      subcategory: reviewForm.subcategory.trim(),
      account: reviewForm.account.trim(),
      note: reviewForm.note.trim(),
      tags: parseTagsInput(reviewTagsInput.value),
    })
    reviewOpen.value = false
    reviewRecord.value = null
    ElMessage.success('已确认并写入主账本')
    emit('transaction-recorded')
    await Promise.all([loadRecords(), loadConfig()])
  } catch (e) {
    ElMessage.error(message(e))
  } finally {
    confirming.value = false
  }
}

async function ignoreOne(rec: FinanceSyncRecord) {
  try {
    await ElMessageBox.confirm('忽略后该记录不会写入账本，可在「已忽略」筛选中查看。确认忽略？', '忽略待核对记录', {
      confirmButtonText: '确认忽略',
      cancelButtonText: '取消',
      type: 'warning',
    })
  } catch {
    return
  }
  busyRecordId.value = rec.id
  try {
    await ignoreFinanceSyncRecord(rec.id)
    ElMessage.success('已忽略该记录')
    await loadRecords()
  } catch (e) {
    ElMessage.error(message(e))
  } finally {
    busyRecordId.value = null
  }
}

function jumpToRules() {
  reviewOpen.value = false
  rulesSection.value?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

onMounted(() => {
  void loadAll()
})
</script>

<style scoped>
.finance-sync { display: flex; flex-direction: column; gap: var(--space-6); }
.sync-heading, .sync-block-head { display: flex; justify-content: space-between; align-items: flex-start; gap: var(--space-4); flex-wrap: wrap; }
.sync-heading h2 { margin: 0 0 var(--space-2); font-size: var(--font-section-title); font-weight: 600; }
.sync-heading-actions { display: flex; align-items: center; gap: var(--space-3); flex-wrap: wrap; }
.sync-settings-link { color: var(--color-primary); font-size: var(--font-meta); text-decoration: none; }
.sync-settings-link:hover { text-decoration: underline; }
.sync-alert { margin-bottom: var(--space-3); }

.sync-block { display: flex; flex-direction: column; gap: var(--space-4); }
.sync-block h3 { margin: 0; font-size: 16px; font-weight: 600; }
.sync-config-card {
  padding: var(--space-5);
  border-radius: var(--radius-surface);
  background: var(--color-surface);
}
.sync-ledger-select { width: 100%; max-width: 320px; }

.sync-status-tabs { display: flex; gap: var(--space-2); flex-wrap: wrap; }
.sync-status-tab {
  display: inline-flex; align-items: center; gap: 6px;
  padding: 6px 12px; border: 1px solid var(--color-border); border-radius: var(--radius-pill);
  background: transparent; color: var(--color-text-secondary); font-size: var(--font-meta); cursor: pointer;
}
.sync-status-tab[aria-selected="true"] {
  border-color: var(--color-primary); background: var(--color-accent-soft); color: var(--color-primary); font-weight: 600;
}
.sync-count-badge {
  display: inline-flex; align-items: center; justify-content: center; min-width: 18px; height: 18px;
  padding: 0 5px; border-radius: var(--radius-pill); background: var(--color-primary); color: #fff; font-size: 11px; line-height: 1;
}

.sync-records-wrap { min-height: 120px; }
.sync-record-list { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--space-3); }
.sync-record-card {
  padding: var(--space-4); border-radius: var(--radius-surface); background: var(--color-surface);
  display: flex; flex-direction: column; gap: var(--space-2);
}
.sync-record-top { display: flex; justify-content: space-between; align-items: center; gap: var(--space-3); flex-wrap: wrap; }
.sync-record-meta, .sync-record-actions, .sync-record-summary { display: flex; align-items: center; gap: var(--space-2); flex-wrap: wrap; }
.sync-meta-item { font-size: var(--font-caption); color: var(--color-text-secondary); }
.sync-mono { font-variant-numeric: tabular-nums; }

.sync-status-pill {
  padding: 2px 8px; border-radius: var(--radius-pill); font-size: var(--font-caption); font-weight: 600;
  background: var(--color-accent-soft); color: var(--color-primary);
}
.sync-status-pill.is-needs_review {
  background: color-mix(in srgb, var(--el-color-warning) 16%, transparent); color: var(--el-color-warning);
}
.sync-status-pill.is-ignored {
  background: color-mix(in srgb, var(--color-text-secondary) 14%, transparent); color: var(--color-text-secondary);
}

.sync-summary-kind { font-size: var(--font-meta); color: var(--color-text-secondary); }
.sync-summary-amount { font-size: 16px; color: var(--color-text-primary); }
.sync-summary-cat { font-size: var(--font-meta); color: var(--color-text-primary); }
.sync-summary-note { font-size: var(--font-meta); color: var(--color-text-secondary); overflow-wrap: anywhere; }
.sync-reason { margin: 0; font-size: var(--font-meta); color: var(--el-color-warning); overflow-wrap: anywhere; }

.sync-source-box {
  margin-top: var(--space-2); padding: var(--space-3); border-radius: var(--radius-field);
  background: color-mix(in srgb, var(--color-text) 4%, transparent);
}
.sync-dialog-source { margin: 0 0 var(--space-4); }
.sync-source-label { font-size: var(--font-caption); color: var(--color-text-secondary); margin-bottom: 6px; }
.sync-source-pre {
  margin: 0; font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 12px; line-height: 1.6; white-space: pre-wrap; overflow-wrap: anywhere; color: var(--color-text-primary);
}

.sync-known-cats { display: flex; flex-direction: column; gap: var(--space-2); }
.sync-known-head { display: flex; align-items: center; justify-content: space-between; gap: var(--space-2); }
.sync-cat-chips { display: flex; flex-wrap: wrap; gap: 6px; }
.sync-cat-chip {
  padding: 2px 8px; border-radius: var(--radius-pill); font-size: var(--font-caption);
  background: color-mix(in srgb, var(--color-text) 6%, transparent); color: var(--color-text-secondary);
}

.sync-guide { margin-top: var(--space-2); font-size: var(--font-meta); color: var(--color-text-secondary); }
.sync-guide summary { cursor: pointer; color: var(--color-text-primary); font-weight: 500; margin-bottom: var(--space-2); }
.sync-pagination { margin-top: var(--space-4); justify-content: flex-end; }

.sync-form-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 0 var(--space-4); }
.sync-dialog-footer { display: flex; align-items: center; gap: var(--space-2); width: 100%; }
.sync-footer-spacer { flex: 1; }

@media (max-width: 640px) {
  .sync-form-grid { grid-template-columns: 1fr; }
  .sync-config-card { padding: var(--space-4); }
}
</style>
