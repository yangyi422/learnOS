<template>
  <PageShell class="finance-page" variant="standard">
    <PageHeader title="财务" description="记录日常收支、核对快捷同步账单并回看财务变化。">
      <template #breadcrumbs>
        <nav class="life-breadcrumb" aria-label="当前位置">
          <RouterLink :to="lifeReturn">生活</RouterLink>
          <span>/</span>
          <span>财务</span>
          <span>/</span>
          <span aria-current="page">{{ tabs.find(t => t[0] === tab)?.[1] }}</span>
        </nav>
      </template>
      <template #actions>
        <el-button @click="importDialogOpen = true">导入数据</el-button>
        <el-button type="primary" :disabled="!ledgerID" @click="openCreateDrawer">+ 记一笔</el-button>
      </template>
    </PageHeader>

    <nav class="life-tabs finance-tabs" aria-label="财务视图" role="tablist">
      <button
        v-for="item in tabs"
        :key="item[0]"
        role="tab"
        type="button"
        :aria-selected="tab === item[0]"
        @click="switchTab(item[0])"
      >
        {{ item[1] }}
        <span v-if="item[0] === 'sync' && syncNeedsReviewCount > 0" class="finance-tab-badge">{{ syncNeedsReviewCount }}</span>
      </button>
    </nav>

    <el-alert v-if="error && !isIndependentTab" :title="error" type="error" :closable="false" show-icon class="finance-error-alert">
      <el-button text @click="refresh">重试读取</el-button>
    </el-alert>

    <!-- 快捷待核对提醒条（在账单和分析视图出现） -->
    <button
      v-if="!isIndependentTab && syncNeedsReviewCount > 0"
      type="button"
      class="finance-review-banner"
      @click="switchTab('sync')"
    >
      <span class="finance-review-dot" aria-hidden="true" />
      <span>有 <strong>{{ syncNeedsReviewCount }}</strong> 笔快捷同步账单待核对，点击立即确认入账或补充规则</span>
      <span class="finance-review-arrow" aria-hidden="true">去处理 ›</span>
    </button>

    <!-- 高频期间与筛选控制条 -->
    <div v-if="ledgers.length && !isIndependentTab" class="finance-control-bar">
      <div class="finance-period-nav" role="group" aria-label="期间切换">
        <button
          v-if="isMonthMode"
          type="button"
          class="finance-step-btn"
          aria-label="上一个月"
          @click="stepMonth(-1)"
        >‹</button>
        <span class="finance-period-title">{{ periodLabel }}</span>
        <button
          v-if="isMonthMode"
          type="button"
          class="finance-step-btn"
          aria-label="下一个月"
          @click="stepMonth(1)"
        >›</button>

        <div class="finance-quick-scopes" role="group" aria-label="快捷时间范围">
          <button type="button" class="finance-scope-btn" :class="{ active: isCurrentMonth }" @click="selectCurrentMonth">本月</button>
          <button type="button" class="finance-scope-btn" :class="{ active: isCurrentYearOnly }" @click="selectCurrentYear">今年</button>
          <button type="button" class="finance-scope-btn" :class="{ active: isAllTime }" @click="selectAllTime">全部</button>
        </div>
      </div>

      <div class="finance-control-right">
        <el-input
          v-if="tab === 'ledger'"
          v-model="keywordInput"
          clearable
          placeholder="搜索备注或商户…"
          aria-label="搜索备注或商户"
          class="finance-search-input"
          @clear="search"
          @keyup.enter="search"
        />
        <el-button :aria-expanded="advancedOpen" @click="advancedOpen = !advancedOpen">
          {{ advancedOpen ? '收起筛选' : '筛选' }}
          <span v-if="activeFilters.length" class="finance-filter-dot">{{ activeFilters.length }}</span>
        </el-button>
      </div>
    </div>

    <!-- 折叠高级筛选 -->
    <div v-if="!isIndependentTab && ledgers.length && advancedOpen" class="finance-filters finance-advanced">
      <el-select v-model="ledgerID" aria-label="来源账本" placeholder="账本">
        <el-option v-for="l in ledgers" :key="l.id" :label="l.name" :value="l.id" />
      </el-select>
      <el-select v-model="year" clearable placeholder="全部年份" aria-label="统计年份">
        <el-option v-for="y in yearOptions" :key="y" :label="y + ' 年'" :value="y" />
      </el-select>
      <el-select v-model="month" clearable :disabled="!year" :placeholder="year ? '全年' : '先选年份'" aria-label="统计月份">
        <el-option v-for="m in 12" :key="m" :label="m + ' 月'" :value="String(m).padStart(2, '0')" />
      </el-select>
      <el-select v-model="currency" placeholder="币种" aria-label="统计币种">
        <el-option v-for="c in summary?.currencies ?? []" :key="c" :value="c" :label="c" />
      </el-select>
      <el-date-picker
        v-model="dateRange"
        type="daterange"
        value-format="YYYY-MM-DD"
        start-placeholder="开始日期"
        end-placeholder="结束日期"
        aria-label="自定义时间范围"
      />
      <template v-if="tab === 'ledger'">
        <el-select v-model="filters.kind" clearable placeholder="全部类型" aria-label="收支类型">
          <el-option label="支出" value="expense" />
          <el-option label="收入" value="income" />
          <el-option label="转账" value="transfer" />
        </el-select>
        <el-select v-model="filters.category" clearable filterable placeholder="全部一级分类" aria-label="一级分类">
          <el-option v-for="c in summary?.all_categories ?? []" :key="c" :label="c || '未分类'" :value="c || noCategory" />
        </el-select>
        <el-input
          v-model="subcategoryInput"
          clearable
          placeholder="二级分类"
          aria-label="二级分类"
          @input="queueSubcategory"
          @clear="submitSubcategory"
          @keyup.enter="submitSubcategory"
          @blur="submitSubcategory"
        />
        <el-select v-model="filters.tag" clearable filterable placeholder="全部标签" aria-label="标签">
          <el-option v-for="t in summary?.all_tags ?? []" :key="t" :label="'#' + t" :value="t" />
        </el-select>
        <el-checkbox v-model="emptySubcategory">仅无二级分类</el-checkbox>
      </template>
    </div>

    <!-- 已激活筛选状态条 -->
    <p v-if="!isIndependentTab && ledgers.length && (activeFilters.length || dateRange?.length)" class="finance-filter-status finance-query-status">
      <span>{{ selectedLedger }} · {{ currency || 'CNY' }}</span>
      <span v-if="dateRange?.length === 2" class="finance-filter-chip">{{ dateRange[0] }} 至 {{ dateRange[1] }}</span>
      <span v-for="label in activeFilters" :key="label" class="finance-filter-chip">{{ label }}</span>
      <el-button text @click="clearDetailFilters">清除筛选</el-button>
    </p>

    <!-- 主内容区 -->
    <div v-loading="loading && !isIndependentTab" class="finance-content">
      <FinanceAssetsPanel v-if="tab === 'assets'" :initial-sub="assetsInitialSub" />
      <FinanceSyncPanel
        v-else-if="tab === 'sync'"
        :ledgers="ledgers"
        @needs-review-change="syncNeedsReviewCount = $event"
        @transaction-recorded="onSyncRecorded"
      />
      <EmptyState
        v-else-if="!loading && !error && !ledgers.length"
        title="开始你的第一本账"
        description="可以先导入历史钱迹 CSV 账本，或在「同步与规则」接入 iOS 快捷指令自动记账。"
        action-label="导入历史账本"
        @action="importDialogOpen = true"
      />

      <!-- 视图 1：本月账单（默认首屏） -->
      <template v-else-if="tab === 'ledger' && !error">
        <!-- 焦点收支纸面 -->
        <div v-if="summary" class="finance-totals">
          <button
            type="button"
            class="finance-total-cell"
            :class="{ 'is-active': filters.kind === 'expense' }"
            @click="toggleKindFilter('expense')"
          >
            <span class="finance-total-label">支出 · {{ summary.currency }}</span>
            <strong class="finance-total-value">{{ financeMoney(summary.expense_minor) }}</strong>
          </button>
          <button
            type="button"
            class="finance-total-cell"
            :class="{ 'is-active': filters.kind === 'income' }"
            @click="toggleKindFilter('income')"
          >
            <span class="finance-total-label">收入 · {{ summary.currency }}</span>
            <strong class="finance-total-value is-income">{{ financeMoney(summary.income_minor) }}</strong>
          </button>
          <button
            type="button"
            class="finance-total-cell"
            :class="{ 'is-active': !filters.kind }"
            @click="toggleKindFilter('')"
          >
            <span class="finance-total-label">结余 · {{ pageData?.total ?? summary.count }} 笔</span>
            <strong class="finance-total-value">{{ financeMoney(summary.difference_minor) }}</strong>
          </button>
        </div>

        <el-button v-if="drillReturn" text class="finance-drill-back" @click="returnToAnalysis">← 返回收支分析</el-button>

        <!-- 按天分组的手账流水 -->
        <EmptyState
          v-if="!loading && !dayGroups.length"
          title="这个期间还没有账目"
          description="可以切换其他月份，或点击右上角「+ 记一笔」记录新开销。"
          action-label="记一笔"
          @action="openCreateDrawer"
        />

        <div v-else class="finance-journal">
          <section v-for="group in dayGroups" :key="group.date" class="journal-day">
            <header class="journal-day-head">
              <div class="journal-day-date">
                <strong>{{ group.label }}</strong>
                <span v-if="group.weekday" class="journal-day-weekday">{{ group.weekday }}</span>
              </div>
              <div class="journal-day-totals">
                <span v-if="BigInt(group.expense_minor) !== 0n">支出 <b>{{ financeMoney(group.expense_minor) }}</b></span>
                <span v-if="BigInt(group.income_minor) !== 0n" class="is-income">收入 <b>{{ financeMoney(group.income_minor) }}</b></span>
              </div>
            </header>

            <ul class="journal-list">
              <li v-for="row in group.items" :key="row.id">
                <button type="button" class="journal-row" @click="openEditDrawer(row)">
                  <div class="journal-row-main">
                    <div class="journal-row-title">
                      <span class="journal-cat">{{ row.category || (row.kind === 'transfer' ? '转账' : '未分类') }}</span>
                      <span v-if="row.subcategory" class="journal-subcat">/ {{ row.subcategory }}</span>
                      <span v-if="row.note" class="journal-note">{{ row.note }}</span>
                    </div>
                    <div class="journal-row-meta">
                      <span class="journal-time">{{ row.occurred_at.slice(11, 16) }}</span>
                      <span v-if="row.source" class="journal-source">{{ row.source }}</span>
                      <span v-for="tag in row.tags" :key="tag" class="journal-tag">#{{ tag }}</span>
                    </div>
                  </div>
                  <div class="journal-row-amount" :class="`is-${row.kind}`">
                    <span>{{ amountPrefix(row.kind) }}{{ financeMoney(row.amount_minor) }}</span>
                    <small v-if="row.currency && row.currency !== 'CNY'">{{ row.currency }}</small>
                  </div>
                </button>
              </li>
            </ul>
          </section>
        </div>

        <el-pagination
          v-if="pageData && pageData.total > pageSize"
          v-model:current-page="page"
          class="finance-pagination"
          layout="prev, pager, next, total"
          :page-size="pageSize"
          :total="pageData.total"
          aria-label="账目分页"
        />
      </template>

      <!-- 视图 2：收支分析（月度趋势 + 分类排行 + 标签统计） -->
      <template v-else-if="tab === 'analysis' && summary && !error">
        <div class="finance-totals">
          <div class="finance-total-cell is-static">
            <span class="finance-total-label">{{ periodLabel }} 支出 · {{ summary.currency }}</span>
            <strong class="finance-total-value">{{ financeMoney(summary.expense_minor) }}</strong>
          </div>
          <div class="finance-total-cell is-static">
            <span class="finance-total-label">{{ periodLabel }} 收入 · {{ summary.currency }}</span>
            <strong class="finance-total-value is-income">{{ financeMoney(summary.income_minor) }}</strong>
          </div>
          <div class="finance-total-cell is-static">
            <span class="finance-total-label">收支结余 · {{ summary.count }} 笔</span>
            <strong class="finance-total-value">{{ financeMoney(summary.difference_minor) }}</strong>
          </div>
        </div>

        <section class="finance-section">
          <div class="finance-section-head">
            <div>
              <h2>分类支出排行</h2>
              <p class="finance-muted">{{ periodLabel }} · {{ summary.currency }} · 点击一级分类展开二级分类，点击条目下钻查看流水。</p>
            </div>
          </div>
          <EmptyState v-if="!summary.categories.length" title="这个期间没有支出分类" description="可切换月份或范围查看其他期间。" />
          <div v-else class="finance-rank">
            <section v-for="a in summary.categories" :key="a.name">
              <button type="button" class="finance-rank-row" :aria-expanded="expanded.includes(a.name)" @click="toggleCategory(a.name)">
                <strong class="finance-rank-name">
                  <span aria-hidden="true">{{ expanded.includes(a.name) ? '⌄' : '›' }}</span>
                  {{ a.name || '未分类' }}
                  <i class="finance-ratio" :style="{ width: shareWidth(a.amount_minor) }" />
                </strong>
                <span>{{ a.count }} 笔</span>
                <b>{{ financeMoney(a.amount_minor) }}</b>
                <span>{{ financeShare(a.amount_minor, summary.expense_minor) }}</span>
              </button>
              <div v-if="expanded.includes(a.name)" class="finance-children">
                <el-button text @click="drill({ category: a.name, category_empty: a.name ? '' : 'true', kind: 'expense' })">查看该分类全部账目</el-button>
                <button
                  v-for="child in a.children"
                  :key="child.name"
                  class="finance-rank-row finance-child"
                  type="button"
                  @click="drill({ category: a.name, category_empty: a.name ? '' : 'true', subcategory: child.name, subcategory_empty: child.name ? '' : 'true', kind: 'expense' })"
                >
                  <span class="finance-rank-name">{{ child.name || '无二级分类' }}</span>
                  <span>{{ child.count }} 笔</span>
                  <b>{{ financeMoney(child.amount_minor) }}</b>
                  <span>{{ financeShare(child.amount_minor, summary.expense_minor) }}</span>
                </button>
              </div>
            </section>
          </div>
        </section>

        <section v-if="summary.months.length" class="finance-section">
          <div class="finance-section-head">
            <div>
              <h2>月度收支走势</h2>
              <p class="finance-muted">点击任意月份直接进入当月账单流水；若想看全年趋势可点上方「今年」。</p>
            </div>
          </div>
          <div class="finance-trend-legend">
            <span class="income-key">收入</span>
            <span class="expense-key">支出</span>
            <span>比例尺上限 {{ financeMoney(trendMax.toString()) }}</span>
          </div>
          <div class="finance-trend">
            <button
              v-for="m in summary.months"
              :key="m.month"
              class="finance-month"
              type="button"
              :aria-label="m.month + ' 月账目'"
              @click="openMonth(m.month)"
            >
              <span>{{ m.month }}<small v-if="monthIncomplete(m.month)"> 进行中</small></span>
              <div class="finance-bars" aria-hidden="true">
                <i :style="{ width: barWidth(m.income_minor) }" class="income" />
                <i :style="{ width: barWidth(m.expense_minor) }" class="expense" />
              </div>
              <span class="finance-month-values">
                <span>收入 <b>{{ financeMoney(m.income_minor) }}</b></span>
                <span>支出 <b>{{ financeMoney(m.expense_minor) }}</b></span>
              </span>
              <span class="finance-month-difference" :class="{ negative: BigInt(m.income_minor) < BigInt(m.expense_minor) }">
                <small>结余</small>
                <strong>{{ financeMoney(monthDifference(m)) }}</strong>
              </span>
            </button>
          </div>
        </section>

        <section class="finance-section">
          <h2>标签支出</h2>
          <p class="finance-muted">按标签统计命中的支出账单，同一笔交易可命中多个标签。</p>
          <div v-if="summary.tags.length" class="finance-rank">
            <button
              v-for="a in summary.tags"
              :key="a.name"
              type="button"
              class="finance-rank-row finance-tag-row"
              @click="drill({ tag: a.name, kind: 'expense' })"
            >
              <strong class="finance-rank-name">#{{ a.name }}</strong>
              <span>{{ a.count }} 笔</span>
              <b>{{ financeMoney(a.amount_minor) }}</b>
              <span>查看流水 ›</span>
            </button>
          </div>
          <p v-else class="finance-muted">这个期间没有带标签的支出。</p>
        </section>
      </template>
    </div>

    <!-- 右侧纸面抽屉：记一笔 / 编辑删除 -->
    <FinanceTransactionDrawer
      v-model="drawerOpen"
      :mode="drawerMode"
      :ledger-id="ledgerID ?? 0"
      :ledger-name="selectedLedger"
      :transaction="drawerTransaction"
      :categories="summary?.all_categories ?? []"
      :category-pairs="knownCategoryPairs"
      :default-currency="currency || 'CNY'"
      @saved="onTransactionMutated"
      @deleted="onTransactionMutated"
    />

    <!-- 右上角「导入数据」弹窗 -->
    <FinanceImportDialog
      v-model="importDialogOpen"
      :default-ledger-name="selectedLedger || '钱迹个人账本'"
      :batches="batches"
      @imported="onImported"
      @undone="onUndone"
    />
  </PageShell>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter, type LocationQueryRaw } from 'vue-router'
import PageShell from '@/components/PageShell.vue'
import PageHeader from '@/components/PageHeader.vue'
import EmptyState from '@/components/EmptyState.vue'
import FinanceAssetsPanel from '@/components/finance/FinanceAssetsPanel.vue'
import FinanceSyncPanel from '@/components/finance/FinanceSyncPanel.vue'
import FinanceTransactionDrawer from '@/components/finance/FinanceTransactionDrawer.vue'
import FinanceImportDialog from '@/components/finance/FinanceImportDialog.vue'
import { useArchiveScroll } from '@/composables/useArchiveScroll'
import {
  currentYearMonth,
  financeMoney,
  financeShare,
  getFinanceSyncConfig,
  getSummary,
  getTransaction,
  groupTransactionsByDay,
  kindLabel,
  listBatches,
  listFinanceSyncRecords,
  listLedgers,
  listTransactions,
  monthIncomplete,
  shiftYearMonth,
  type Batch,
  type FinanceSyncCategoryOption,
  type Ledger,
  type Summary,
  type Transaction,
  type TransactionPage,
} from '@/api/finance'
import '@/life.css'
import '@/finance.css'

const route = useRoute()
const router = useRouter()
const restoreScroll = useArchiveScroll()

const noCategory = '\u0000'
const pageSize = 50
const tabs = [
  ['ledger', '本月账单'],
  ['analysis', '收支分析'],
  ['assets', '资产与物品'],
  ['sync', '同步与规则'],
] as const
type TabKey = typeof tabs[number][0]

const lifeReturn = computed(() => ({
  path: '/life',
  query: {
    goal: typeof route.query.return_goal === 'string' ? route.query.return_goal : undefined,
    view: route.query.life_view === 'goals' ? 'goals' : undefined,
    domain: typeof route.query.life_domain === 'string' ? route.query.life_domain : undefined,
    milestones: route.query.life_milestones === 'true' ? 'true' : undefined,
  },
}))

const tab = ref<TabKey>('ledger')
const assetsInitialSub = ref<'assets' | 'value-items'>('assets')
const ledgers = ref<Ledger[]>([])
const ledgerID = ref<number>()
const summary = ref<Summary>()
const pageData = ref<TransactionPage>()
const batches = ref<Batch[]>([])
const error = ref('')
const loading = ref(false)
const syncNeedsReviewCount = ref(0)
const knownCategoryPairs = ref<FinanceSyncCategoryOption[]>([])

const isIndependentTab = computed(() => tab.value === 'assets' || tab.value === 'sync')

const nowYM = currentYearMonth()
const year = ref(nowYM.year)
const month = ref(nowYM.month)
const currency = ref('')
const dateRange = ref<string[] | null>(null)
const page = ref(1)
const keywordInput = ref('')
const subcategoryInput = ref('')
const filters = reactive({
  kind: '',
  category: '',
  subcategory: '',
  tag: '',
  keyword: '',
  category_empty: '',
  subcategory_empty: '',
})

const advancedOpen = ref(false)
const expanded = ref<string[]>([])
const drillReturn = ref<{ tab: TabKey; query: LocationQueryRaw; scroll: number }>()

const drawerOpen = ref(false)
const drawerMode = ref<'create' | 'edit'>('create')
const drawerTransaction = ref<Transaction | null>(null)
const importDialogOpen = ref(false)

let sequence = 0
let detailSequence = 0
let restoring = false
let routeWriting = false
let ready = false
let syncToken = 0
let subcategoryTimer: ReturnType<typeof setTimeout> | undefined

const message = (e: unknown) => (e instanceof Error ? e.message : '操作失败，请重试。')
const selectedLedger = computed(() => ledgers.value.find(l => l.id === ledgerID.value)?.name ?? '')
const dayGroups = computed(() => groupTransactionsByDay(pageData.value?.items ?? []))

const isMonthMode = computed(() => Boolean(year.value && month.value && !dateRange.value?.length))
const isCurrentMonth = computed(() => isMonthMode.value && year.value === nowYM.year && month.value === nowYM.month)
const isCurrentYearOnly = computed(() => !dateRange.value?.length && year.value === nowYM.year && !month.value)
const isAllTime = computed(() => !dateRange.value?.length && !year.value && !month.value)

const yearOptions = computed(() => {
  const set = new Set<string>(summary.value?.years ?? [])
  set.add(nowYM.year)
  if (year.value) set.add(year.value)
  return Array.from(set).sort((a, b) => b.localeCompare(a))
})

const periodLabel = computed(() => {
  if (dateRange.value?.length === 2) return `${dateRange.value[0]} 至 ${dateRange.value[1]}`
  if (year.value && month.value) return `${year.value} 年 ${Number(month.value)} 月`
  if (year.value) return `${year.value} 全年`
  return '全部时间'
})

const activeFilters = computed(() => [
  filters.kind && kindLabel(filters.kind),
  filters.category_empty && '仅未分类',
  filters.category && filters.category !== noCategory && `分类：${filters.category}`,
  filters.subcategory_empty && '无二级分类',
  filters.subcategory && `二级：${filters.subcategory}`,
  filters.tag && `#${filters.tag}`,
  filters.keyword && `搜索：${filters.keyword}`,
].filter(Boolean) as string[])

const emptySubcategory = computed({
  get: () => filters.subcategory_empty === 'true',
  set: value => {
    filters.subcategory_empty = value ? 'true' : ''
    if (value) {
      filters.subcategory = ''
      subcategoryInput.value = ''
    }
  },
})

const shareWidth = (value: string) => {
  const t = BigInt(summary.value?.expense_minor ?? '0')
  const v = BigInt(value)
  return `${t > 0n && v > 0n ? Number((v > t ? t : v) * 10000n / t) / 100 : 0}%`
}
const monthDifference = (m: Summary['months'][number]) => (BigInt(m.income_minor) - BigInt(m.expense_minor)).toString()
const trendMax = computed(() => (summary.value?.months ?? []).reduce((max, m) => [BigInt(m.income_minor), BigInt(m.expense_minor), max].reduce((a, b) => (a > b ? a : b)), 1n))
const barWidth = (s: string) => `${Number((BigInt(s) > 0n ? BigInt(s) : 0n) * 10000n / trendMax.value) / 100}%`
const amountPrefix = (kind: string) => (kind === 'expense' ? '-' : kind === 'income' ? '+' : '')

function toggleCategory(name: string) {
  expanded.value = expanded.value.includes(name)
    ? expanded.value.filter(n => n !== name)
    : [...expanded.value, name]
}

function toggleKindFilter(kind: string) {
  filters.kind = filters.kind === kind ? '' : kind
  page.value = 1
}

function stepMonth(delta: number) {
  if (!year.value || !month.value) return
  const next = shiftYearMonth(year.value, month.value, delta)
  dateRange.value = null
  year.value = next.year
  month.value = next.month
  page.value = 1
}

function selectCurrentMonth() {
  dateRange.value = null
  year.value = nowYM.year
  month.value = nowYM.month
  page.value = 1
}

function selectCurrentYear() {
  dateRange.value = null
  year.value = nowYM.year
  month.value = ''
  page.value = 1
}

function selectAllTime() {
  dateRange.value = null
  year.value = ''
  month.value = ''
  page.value = 1
}

function clearDetailFilters() {
  dateRange.value = null
  Object.assign(filters, { kind: '', category: '', subcategory: '', tag: '', keyword: '', category_empty: '', subcategory_empty: '' })
  keywordInput.value = ''
  subcategoryInput.value = ''
  page.value = 1
}

function search() {
  filters.keyword = keywordInput.value.trim()
  page.value = 1
}

function queueSubcategory() {
  if (subcategoryTimer) clearTimeout(subcategoryTimer)
  subcategoryTimer = setTimeout(() => {
    subcategoryTimer = undefined
    submitSubcategory()
  }, 300)
}

function submitSubcategory() {
  if (subcategoryTimer) {
    clearTimeout(subcategoryTimer)
    subcategoryTimer = undefined
  }
  const next = subcategoryInput.value.trim()
  if (next === filters.subcategory) return
  filters.subcategory = next
}

function params(details = false) {
  const p = new URLSearchParams()
  if (currency.value) p.set('currency', currency.value)
  if (dateRange.value?.length === 2) {
    p.set('from', dateRange.value[0]!)
    p.set('to', dateRange.value[1]!)
  } else if (year.value) {
    p.set('from', `${year.value}-${month.value || '01'}-01`)
    const m = Number(month.value || 12)
    const days = new Date(Number(year.value), m, 0).getDate()
    p.set('to', `${year.value}-${month.value || '12'}-${days}`)
  }
  if (details) {
    for (const [k, v] of Object.entries(filters)) {
      if (v && !(k === 'category' && v === noCategory)) p.set(k, v)
    }
    p.set('page', String(page.value))
    p.set('page_size', String(pageSize))
  }
  return p
}

async function loadLedgers() {
  const ls = await listLedgers()
  ledgers.value = ls
  if (!ls.some(l => l.id === ledgerID.value)) ledgerID.value = ls[0]?.id
}

async function loadSyncMeta() {
  try {
    const [recPage, cfg] = await Promise.all([
      listFinanceSyncRecords({ status: 'needs_review', page: 1, page_size: 1 }),
      getFinanceSyncConfig(),
    ])
    syncNeedsReviewCount.value = recPage.needs_review_count ?? 0
    knownCategoryPairs.value = cfg.known_categories ?? []
  } catch {
    // 静默忽略，不影响主财务视图
  }
}

async function refresh() {
  if (isIndependentTab.value) {
    ++sequence
    loading.value = false
    return
  }
  const id = ledgerID.value
  if (!id) {
    try {
      await loadLedgers()
      if (ledgerID.value) await refresh()
    } catch (e) {
      error.value = message(e)
    }
    return
  }
  const token = ++sequence
  loading.value = true
  error.value = ''
  const summaryParams = params()
  const listParams = params(true)
  try {
    const [s, rows, bs] = await Promise.all([
      getSummary(id, summaryParams),
      listTransactions(id, listParams),
      listBatches(id),
    ])
    if (token !== sequence) return
    summary.value = s
    pageData.value = rows
    batches.value = bs
    void restoreScroll()
    if (!currency.value && s.currencies.length) {
      currency.value = s.currencies.includes('CNY') ? 'CNY' : s.currencies[0]!
    }
  } catch (e) {
    if (token === sequence) error.value = message(e)
  } finally {
    if (token === sequence) loading.value = false
  }
}

function openCreateDrawer() {
  drawerMode.value = 'create'
  drawerTransaction.value = null
  drawerOpen.value = true
}

async function openEditDrawer(row: Transaction) {
  drawerMode.value = 'edit'
  drawerTransaction.value = row
  drawerOpen.value = true
  if (!ledgerID.value) return
  const token = ++detailSequence
  try {
    const full = await getTransaction(ledgerID.value, row.id)
    if (token === detailSequence && drawerOpen.value && drawerTransaction.value?.id === row.id) {
      drawerTransaction.value = full
    }
  } catch {
    // 保留列表基础数据，仍可正常编辑
  }
}

async function onTransactionMutated() {
  await Promise.all([refresh(), loadSyncMeta()])
}

async function onSyncRecorded() {
  await loadLedgers()
  await loadSyncMeta()
}

async function onImported(name: string) {
  await loadLedgers()
  const target = ledgers.value.find(l => l.name === name)
  if (target) ledgerID.value = target.id
  await refresh()
}

async function onUndone() {
  await refresh()
}

function drill(f: Partial<typeof filters>) {
  restoring = true
  drillReturn.value = { tab: tab.value, query: currentQuery(), scroll: window.scrollY }
  Object.assign(filters, { kind: '', category: '', subcategory: '', tag: '', keyword: '', category_empty: '', subcategory_empty: '' }, f)
  keywordInput.value = filters.keyword
  subcategoryInput.value = filters.subcategory
  page.value = 1
  tab.value = 'ledger'
  void navigate(currentQuery())
}

function openMonth(m: string) {
  restoring = true
  drillReturn.value = { tab: tab.value, query: currentQuery(), scroll: window.scrollY }
  dateRange.value = null
  year.value = m.slice(0, 4)
  month.value = m.slice(5)
  Object.assign(filters, { kind: '', category: '', subcategory: '', tag: '', keyword: '', category_empty: '', subcategory_empty: '' })
  keywordInput.value = ''
  subcategoryInput.value = ''
  page.value = 1
  tab.value = 'ledger'
  void navigate(currentQuery())
}

async function returnToAnalysis() {
  const target = drillReturn.value
  if (!target) return
  drillReturn.value = undefined
  await navigate(target.query)
  await nextTick()
  window.scrollTo({ top: target.scroll, behavior: 'instant' })
}

function currentQuery(): LocationQueryRaw {
  const q: LocationQueryRaw = {}
  if (tab.value !== 'ledger') q.tab = tab.value
  if (ledgerID.value) q.ledger = String(ledgerID.value)
  if (currency.value) q.currency = currency.value
  if (dateRange.value?.length === 2) {
    q.from = dateRange.value[0]
    q.to = dateRange.value[1]
  } else if (year.value) {
    q.year = year.value
    if (month.value) q.month = month.value
  } else {
    q.scope = 'all'
  }
  if (filters.kind) q.kind = filters.kind
  if (filters.category && filters.category !== noCategory) q.category = filters.category
  if (filters.category_empty) q.category_empty = filters.category_empty
  if (filters.subcategory) q.subcategory = filters.subcategory
  if (filters.subcategory_empty) q.subcategory_empty = filters.subcategory_empty
  if (filters.tag) q.tag = filters.tag
  if (filters.keyword) q.keyword = filters.keyword
  if (page.value > 1) q.page = String(page.value)
  for (const k of ['return_goal', 'life_view', 'life_domain', 'life_milestones'] as const) {
    if (typeof route.query[k] === 'string') q[k] = route.query[k]
  }
  return q
}

function readQuery() {
  const q = route.query
  const rawTab = typeof q.tab === 'string' ? q.tab : ''
  if (rawTab === 'analysis') tab.value = 'analysis'
  else if (rawTab === 'assets') { tab.value = 'assets'; assetsInitialSub.value = 'assets' }
  else if (rawTab === 'value-items') { tab.value = 'assets'; assetsInitialSub.value = 'value-items' }
  else if (rawTab === 'sync') tab.value = 'sync'
  else {
    tab.value = 'ledger'
    if (rawTab === 'imports') importDialogOpen.value = true
  }

  const lid = Number(q.ledger)
  if (lid > 0) ledgerID.value = lid
  currency.value = typeof q.currency === 'string' ? q.currency : ''

  if (typeof q.from === 'string' && typeof q.to === 'string') {
    dateRange.value = [q.from, q.to]
    year.value = ''
    month.value = ''
  } else if (q.scope === 'all') {
    dateRange.value = null
    year.value = ''
    month.value = ''
  } else if (typeof q.year === 'string') {
    dateRange.value = null
    year.value = q.year
    month.value = typeof q.month === 'string' ? q.month : ''
  } else {
    dateRange.value = null
    year.value = nowYM.year
    month.value = nowYM.month
  }

  filters.kind = typeof q.kind === 'string' ? q.kind : ''
  filters.category_empty = q.category_empty === 'true' ? 'true' : ''
  filters.category = filters.category_empty ? noCategory : (typeof q.category === 'string' ? q.category : '')
  filters.subcategory_empty = q.subcategory_empty === 'true' ? 'true' : ''
  filters.subcategory = typeof q.subcategory === 'string' ? q.subcategory : ''
  filters.tag = typeof q.tag === 'string' ? q.tag : ''
  filters.keyword = typeof q.keyword === 'string' ? q.keyword : ''
  keywordInput.value = filters.keyword
  subcategoryInput.value = filters.subcategory
  page.value = Math.max(1, Number(q.page) || 1)
}

async function navigate(query: LocationQueryRaw) {
  restoring = true
  routeWriting = true
  try {
    await router.push({ query })
    readQuery()
    await refresh()
  } finally {
    await nextTick()
    restoring = false
    routeWriting = false
  }
}

async function syncRoute() {
  const token = ++syncToken
  const query = currentQuery()
  routeWriting = true
  try {
    await router.replace({ query })
    if (token === syncToken) await refresh()
  } finally {
    if (token === syncToken) {
      await nextTick()
      routeWriting = false
    }
  }
}

function switchTab(value: TabKey) {
  restoring = true
  tab.value = value
  if (value !== 'ledger') drillReturn.value = undefined
  void navigate(currentQuery())
}

readQuery()

watch(ledgerID, () => {
  ++detailSequence
  drawerOpen.value = false
  summary.value = undefined
  pageData.value = undefined
  batches.value = []
  if (!restoring && ready) {
    currency.value = ''
    clearDetailFilters()
  }
}, { flush: 'sync' })

watch(() => filters.category, value => {
  filters.category_empty = value === noCategory ? 'true' : ''
  if (!restoring) {
    filters.subcategory = ''
    filters.subcategory_empty = ''
    subcategoryInput.value = ''
  }
}, { flush: 'sync' })

watch(() => filters.subcategory, value => {
  if (value) filters.subcategory_empty = ''
}, { flush: 'sync' })

watch(year, () => { if (!year.value) month.value = '' })
watch([ledgerID, year, month, currency, dateRange, filters], () => {
  if (restoring || !ready) return
  page.value = 1
  void syncRoute()
}, { deep: true, flush: 'post' })
watch(page, () => { if (restoring || !ready) return; void syncRoute() }, { flush: 'post' })
watch(() => route.fullPath, () => { if (routeWriting) return; readQuery(); if (ready) void refresh() })

onMounted(async () => {
  void loadSyncMeta()
  try {
    await loadLedgers()
    if (!isIndependentTab.value) {
      await refresh()
      ready = true
      if (ledgerID.value) {
        restoring = true
        routeWriting = true
        try {
          await router.replace({ query: currentQuery() })
          readQuery()
        } finally {
          await nextTick()
          restoring = false
          routeWriting = false
        }
      }
    } else {
      ready = true
    }
  } catch (e) {
    ready = true
    error.value = message(e)
  }
})

onBeforeUnmount(() => {
  ++sequence
  ++detailSequence
  if (subcategoryTimer) clearTimeout(subcategoryTimer)
})
</script>

<style scoped>
.finance-page .finance-tabs { margin-bottom: 0; align-items: center; }
.finance-tab-badge {
  display: inline-flex; align-items: center; justify-content: center;
  min-width: 18px; height: 18px; margin-left: 6px; padding: 0 5px;
  border-radius: var(--radius-pill); background: var(--color-primary); color: #fff;
  font-size: 11px; line-height: 1;
}
.finance-error-alert { margin-bottom: var(--space-3); }

/* 待核对提醒横条 */
.finance-review-banner {
  width: 100%; margin: var(--space-3) 0 0; padding: 10px var(--space-4);
  border: 0; border-radius: var(--radius-field);
  background: color-mix(in srgb, var(--el-color-warning) 12%, var(--color-surface));
  color: var(--color-text-primary); font-size: var(--font-meta);
  display: flex; align-items: center; gap: var(--space-2); text-align: left; cursor: pointer;
  transition: transform var(--motion-base) var(--motion-ease-standard), background-color var(--motion-base);
}
.finance-review-banner:hover { transform: translateY(-1px); background: color-mix(in srgb, var(--el-color-warning) 18%, var(--color-surface)); }
.finance-review-dot { width: 8px; height: 8px; border-radius: 50%; background: var(--el-color-warning); flex-shrink: 0; }
.finance-review-arrow { margin-left: auto; color: var(--color-primary); font-weight: 600; white-space: nowrap; }

/* 顶部快捷期间与搜索控制条 */
.finance-control-bar {
  display: flex; justify-content: space-between; align-items: center; gap: var(--space-3);
  flex-wrap: wrap; padding: var(--space-4) 0 var(--space-2);
}
.finance-period-nav { display: flex; align-items: center; gap: var(--space-2); flex-wrap: wrap; }
.finance-step-btn {
  width: 30px; height: 30px; border: 0; border-radius: var(--radius-field);
  background: color-mix(in srgb, var(--color-text) 6%, transparent);
  color: var(--color-text-primary); font-size: 16px; line-height: 1; cursor: pointer;
  display: inline-flex; align-items: center; justify-content: center;
  transition: background-color var(--motion-base);
}
.finance-step-btn:hover { background: color-mix(in srgb, var(--color-text) 12%, transparent); }
.finance-period-title {
  font-size: 18px; font-weight: 600; color: var(--color-text-primary);
  font-variant-numeric: tabular-nums; min-width: 112px; text-align: center;
}
.finance-quick-scopes {
  display: inline-flex; gap: 2px; padding: 3px; margin-left: var(--space-2);
  border-radius: var(--radius-pill); background: color-mix(in srgb, var(--color-text) 5%, transparent);
}
.finance-scope-btn {
  padding: 4px 10px; border: 0; border-radius: var(--radius-pill);
  background: transparent; color: var(--color-text-secondary); font-size: var(--font-caption);
  cursor: pointer; transition: background-color var(--motion-base), color var(--motion-base);
}
.finance-scope-btn.active { background: var(--color-surface); color: var(--color-text-primary); font-weight: 600; }

.finance-control-right { display: flex; align-items: center; gap: var(--space-2); }
.finance-search-input { width: 200px; }
.finance-filter-dot {
  display: inline-flex; align-items: center; justify-content: center; min-width: 16px; height: 16px;
  margin-left: 4px; padding: 0 4px; border-radius: var(--radius-pill);
  background: var(--color-primary); color: #fff; font-size: 11px;
}

/* 焦点收支纸面三列 */
.finance-total-cell {
  display: flex; flex-direction: column; gap: 6px; padding: var(--space-2);
  border-radius: var(--radius-field); text-align: left;
}
.finance-total-cell.is-active { background: color-mix(in srgb, var(--color-primary) 8%, transparent); }
.finance-total-label { font-size: var(--font-meta); color: var(--color-text-secondary); }
.finance-total-value {
  font-size: 28px; font-weight: 600; line-height: 1.15; color: var(--color-text-primary);
  font-variant-numeric: tabular-nums; font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
}
.finance-total-value.is-income { color: var(--el-color-success); }
.finance-drill-back { margin-bottom: var(--space-2); }

/* 按天分组的手账流水 */
.finance-journal { display: flex; flex-direction: column; gap: var(--space-6); margin-top: var(--space-4); }
.journal-day { display: flex; flex-direction: column; gap: var(--space-2); }
.journal-day-head {
  display: flex; justify-content: space-between; align-items: baseline; gap: var(--space-3);
  padding: 0 var(--space-3) var(--space-1);
}
.journal-day-date { display: flex; align-items: baseline; gap: var(--space-2); }
.journal-day-date strong { font-size: 15px; font-weight: 600; color: var(--color-text-primary); }
.journal-day-weekday { font-size: var(--font-caption); color: var(--color-text-secondary); }
.journal-day-totals {
  display: flex; align-items: baseline; gap: var(--space-3);
  font-size: var(--font-caption); color: var(--color-text-secondary);
  font-variant-numeric: tabular-nums; font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
}
.journal-day-totals b { font-weight: 600; color: var(--color-text-primary); }
.journal-day-totals .is-income b { color: var(--el-color-success); }

.journal-list { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: 4px; }
.journal-row {
  width: 100%; border: 0; border-radius: var(--radius-field);
  padding: 12px var(--space-3); background: transparent; text-align: left; cursor: pointer;
  display: flex; justify-content: space-between; align-items: center; gap: var(--space-4);
  transition: background-color var(--motion-base) var(--motion-ease-standard), transform var(--motion-base) var(--motion-ease-standard), box-shadow var(--motion-base);
}
.journal-row:hover {
  background: var(--color-surface);
  transform: translateY(-1px);
  box-shadow: 0 4px 14px color-mix(in srgb, var(--color-text) 6%, transparent);
}
.journal-row:focus-visible { outline: 2px solid var(--color-focus); outline-offset: 1px; }
.journal-row-main { min-width: 0; flex: 1; display: flex; flex-direction: column; gap: 4px; }
.journal-row-title { display: flex; align-items: baseline; gap: 6px; flex-wrap: wrap; min-width: 0; }
.journal-cat { font-size: 15px; font-weight: 600; color: var(--color-text-primary); white-space: nowrap; }
.journal-subcat { font-size: var(--font-meta); color: var(--color-text-secondary); white-space: nowrap; }
.journal-note {
  font-size: var(--font-meta); color: var(--color-text-secondary);
  overflow: hidden; text-overflow: ellipsis; white-space: nowrap; max-width: 420px;
}
.journal-row-meta { display: flex; align-items: center; gap: var(--space-2); flex-wrap: wrap; }
.journal-time {
  font-size: var(--font-caption); color: var(--color-text-secondary);
  font-variant-numeric: tabular-nums; font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
}
.journal-source { font-size: var(--font-caption); color: var(--color-text-secondary); opacity: 0.85; }
.journal-tag { font-size: var(--font-caption); color: var(--color-primary); opacity: 0.9; }

.journal-row-amount {
  flex-shrink: 0; text-align: right; display: flex; align-items: baseline; gap: 4px;
  font-size: 16px; font-weight: 600; color: var(--color-text-primary);
  font-variant-numeric: tabular-nums; font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
}
.journal-row-amount.is-income { color: var(--el-color-success); }
.journal-row-amount.is-transfer { color: var(--color-text-secondary); }
.journal-row-amount small { font-size: 11px; font-weight: 500; color: var(--color-text-secondary); }

.finance-pagination { margin-top: var(--space-5); justify-content: flex-end; }
.finance-section-head { display: flex; justify-content: space-between; align-items: baseline; gap: var(--space-3); }

@media (max-width: 700px) {
  .finance-control-bar { flex-direction: column; align-items: stretch; }
  .finance-control-right { width: 100%; }
  .finance-search-input { flex: 1; width: auto; }
  .finance-total-value { font-size: 22px; }
  .journal-note { max-width: 220px; }
  .journal-row { padding: 12px var(--space-2); }
}
</style>
