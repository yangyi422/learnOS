<template>
  <PageShell class="finance-page" variant="standard">
    <PageHeader title="财务">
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
        <el-button text @click="importDialogOpen = true">导入数据</el-button>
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

    <!-- 期间：标题即入口，月历弹簧展开；筛选收进侧边纸面 -->
    <section v-if="ledgers.length && !isIndependentTab" ref="periodRef" class="finance-period">
      <div class="finance-period__title">
        <button
          v-if="isMonthMode"
          type="button"
          class="finance-period__step"
          aria-label="上一个月"
          @click="stepMonth(-1)"
        >‹</button>
        <button
          type="button"
          class="finance-period__label"
          :aria-expanded="pickerOpen"
          aria-haspopup="dialog"
          @click="togglePicker"
        >{{ periodLabel }}</button>
        <button
          v-if="isMonthMode"
          type="button"
          class="finance-period__step"
          aria-label="下一个月"
          @click="stepMonth(1)"
        >›</button>
        <button v-if="!isCurrentMonth" type="button" class="finance-period__now" @click="selectCurrentMonth">回到本月</button>
      </div>
      <div class="finance-period__actions">
        <el-button text :aria-expanded="filterOpen" @click="filterOpen = true">
          筛选<span v-if="activeFilterCount" class="finance-filter-count">{{ activeFilterCount }}</span>
        </el-button>
      </div>

      <div v-if="pickerOpen" class="finance-months" role="dialog" aria-label="选择期间">
        <div class="finance-months__head">
          <button type="button" class="finance-period__step" aria-label="上一年" @click="pickYear(-1)">‹</button>
          <strong>{{ pickerYear }} 年</strong>
          <button type="button" class="finance-period__step" aria-label="下一年" @click="pickYear(1)">›</button>
        </div>
        <div class="finance-months__grid">
          <button
            v-for="m in 12"
            :key="m"
            type="button"
            class="finance-months__cell"
            :aria-current="isPickedMonth(m)"
            @click="pickMonth(m)"
          >{{ m }} 月</button>
        </div>
        <div class="finance-months__foot">
          <button type="button" class="finance-months__link" @click="pickYearOnly">{{ pickerYear }} 全年</button>
          <button type="button" class="finance-months__link" @click="pickAllTime">全部时间</button>
        </div>
      </div>
    </section>

    <!-- 已激活筛选：只留一行摘要，不画药丸 -->
    <p v-if="!isIndependentTab && ledgers.length && activeFilterCount" class="finance-filter-status finance-query-status">
      <span>已筛 {{ activeFilterCount }} 项</span>
      <span v-if="dateRange?.length === 2">{{ dateRange[0] }} 至 {{ dateRange[1] }}</span>
      <span v-for="label in activeFilters" :key="label">{{ label }}</span>
      <el-button text @click="clearDetailFilters">清除</el-button>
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
        <!-- 主数字：整页唯一的大字号；三个数字仍可点，语义与原来一致（支出 / 收入 / 全部） -->
        <section v-if="summary" class="finance-hero">
          <div class="finance-hero__main">
            <p class="finance-hero__label">
              {{ selectedLedger }} · {{ periodLabel }} {{ heroLabelText }}<template v-if="summary.currency"> · {{ summary.currency }}</template>
            </p>
            <button
              type="button"
              class="finance-hero__value"
              :class="{ 'is-active': filters.kind === heroKind, 'is-income': heroKind === 'income' }"
              @click="toggleKindFilter(heroKind)"
            >
              <span class="finance-hero__currency">¥</span><span
                v-for="(ch, i) in heroDigits"
                :key="heroKey + '-' + i"
                class="finance-hero__digit"
                :style="{ animationDelay: i * 16 + 'ms' }"
              >{{ ch }}</span>
            </button>
            <p v-if="heroComparison" class="finance-hero__compare">{{ heroComparison }}</p>
            <div v-if="showHeroBreakdown" class="finance-hero__bar" aria-hidden="true">
              <i
                v-for="s in heroSlices"
                :key="s.key"
                :class="[`seg-${s.index}`, { 'is-selected': isSelectedCategorySlice(s.category), 'is-dimmed': hasCategoryFilter && !isSelectedCategorySlice(s.category) }]"
                :style="{ width: s.width }"
              />
            </div>
            <ul v-if="showHeroBreakdown" class="finance-hero__legend">
              <li v-for="s in heroSlices" :key="s.key">
                <button
                  v-if="s.category !== undefined"
                  type="button"
                  class="finance-hero__legend-item"
                  :class="{ 'is-selected': isSelectedCategorySlice(s.category), 'is-dimmed': hasCategoryFilter && !isSelectedCategorySlice(s.category) }"
                  :aria-pressed="isSelectedCategorySlice(s.category)"
                  @click="drillFromHero(s.category)"
                >
                  <i class="dot" :class="`seg-${s.index}`" />{{ s.name }} <b>{{ s.share }}</b>
                </button>
                <span
                  v-else
                  class="finance-hero__legend-item is-static"
                  :class="{ 'is-dimmed': hasCategoryFilter }"
                >
                  <i class="dot" :class="`seg-${s.index}`" />{{ s.name }} <b>{{ s.share }}</b>
                </span>
              </li>
            </ul>
          </div>
          <dl class="finance-hero__side">
            <div>
              <dt>收入</dt>
              <dd>
                <button
                  type="button"
                  class="finance-hero__stat is-income"
                  :class="{ 'is-active': filters.kind === 'income' }"
                  @click="toggleKindFilter('income')"
                >+{{ financeMoney(displayIncomeMinor) }}</button>
              </dd>
            </div>
            <div>
              <dt>结余</dt>
              <dd>
                <button
                  type="button"
                  class="finance-hero__stat"
                  @click="toggleKindFilter('')"
                >{{ financeMoney(displayDifferenceMinor) }}</button>
              </dd>
            </div>
            <div>
              <dt>笔数</dt>
              <dd>{{ pageData?.total ?? summary.count }} 笔</dd>
            </div>
            <div v-if="dailyExpense">
              <dt>日均支出</dt>
              <dd>{{ dailyExpense }}</dd>
            </div>
          </dl>
        </section>

        <FinanceMonthlyAdviceCard
          v-if="showMonthlyAdvice && ledgerID"
          :ledger-id="ledgerID"
          :month="`${year}-${month}`"
          :currency="adviceCurrency"
          :refresh-trigger="adviceRefreshTrigger"
        />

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
            <aside class="journal-day-rail">
              <div class="journal-day-date">
                <strong class="journal-day-num">{{ journalDayNumber(group.date) }}</strong>
                <div class="journal-day-meta">
                  <span class="journal-day-month">{{ journalDayMonth(group) }}</span>
                  <div class="journal-day-totals">
                    <span v-if="BigInt(group.expense_minor) !== 0n">支出 <b>{{ financeMoney(group.expense_minor) }}</b></span>
                    <span v-if="BigInt(group.income_minor) !== 0n" class="is-income">收入 <b>+{{ financeMoney(group.income_minor) }}</b></span>
                  </div>
                </div>
              </div>
              <span class="journal-day-line" aria-hidden="true" />
            </aside>

            <div class="journal-card">
              <ul class="journal-list">
                <li v-for="row in group.items" :key="row.id">
                  <button type="button" class="journal-row" @click="openEditDrawer(row)">
                    <span class="journal-row-main">
                      <span class="journal-row-head">
                        <span class="journal-cat-badge" :class="{ 'is-sole': !row.note }">
                          {{ row.category || (row.kind === 'transfer' ? '转账' : '未分类') }}<template v-if="row.subcategory"> / {{ row.subcategory }}</template>
                        </span>
                        <span v-if="row.note" class="journal-sep" aria-hidden="true">·</span>
                        <span v-if="row.note" class="journal-note">{{ row.note }}</span>
                      </span>
                      <span class="journal-row-meta">
                        <span class="journal-time">{{ row.occurred_at.slice(11, 16) }}</span>
                        <template v-if="row.source">
                          <span class="journal-meta-dot" aria-hidden="true">·</span>
                          <span class="journal-source">{{ row.source }}</span>
                        </template>
                        <template v-for="tag in row.tags" :key="tag">
                          <span class="journal-meta-dot" aria-hidden="true">·</span>
                          <span class="journal-tag">#{{ tag }}</span>
                        </template>
                      </span>
                    </span>
                    <span class="journal-row-amount" :class="`is-${row.kind}`">
                      <span>{{ amountPrefix(row.kind) }}{{ financeMoney(row.amount_minor) }}</span>
                      <small v-if="row.currency && row.currency !== 'CNY'">{{ row.currency }}</small>
                    </span>
                  </button>
                </li>
              </ul>
            </div>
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

    <!-- 筛选：侧边纸面，替代常驻的 9 个控件；期间由月历负责，这里只放账本 / 币种 / 范围 / 明细条件 -->
    <el-drawer
      v-model="filterOpen"
      append-to-body
      size="380px"
      title="筛选"
      class="finance-filter-drawer"
    >
      <div class="finance-filters finance-advanced">
        <el-input
          v-if="tab === 'ledger'"
          v-model="keywordInput"
          clearable
          placeholder="搜索备注或商户…"
          aria-label="搜索备注或商户"
          @clear="search"
          @keyup.enter="search"
        />
        <el-select v-model="ledgerID" aria-label="来源账本" placeholder="账本">
          <el-option v-for="l in ledgers" :key="l.id" :label="l.name" :value="l.id" />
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
      <template #footer>
        <div class="finance-filter-drawer__footer">
          <el-button text @click="clearDetailFilters">清除筛选</el-button>
          <span class="finance-filter-drawer__spacer" />
          <el-button type="primary" @click="filterOpen = false">完成</el-button>
        </div>
      </template>
    </el-drawer>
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
import FinanceMonthlyAdviceCard from '@/components/finance/FinanceMonthlyAdviceCard.vue'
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

const filterOpen = ref(false)
const pickerOpen = ref(false)
const pickerYear = ref(nowYM.year)
const periodRef = ref<HTMLElement>()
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
/* 期间天数：月 / 年 / 自定义范围 / 全部时间（按数据覆盖范围）。当月按已过天数算，日均才不会被未发生的日期稀释。 */
const periodDays = computed(() => {
  if (dateRange.value?.length === 2) {
    const from = new Date(dateRange.value[0] + 'T00:00:00').getTime()
    const to = new Date(dateRange.value[1] + 'T00:00:00').getTime()
    return Math.max(0, Math.round((to - from) / 86400000) + 1)
  }
  if (year.value && month.value) {
    if (year.value === nowYM.year && month.value === nowYM.month) return Math.max(1, new Date().getDate())
    return new Date(Number(year.value), Number(month.value), 0).getDate()
  }
  if (year.value) {
    const y = Number(year.value)
    return y % 4 === 0 && (y % 100 !== 0 || y % 400 === 0) ? 366 : 365
  }
  const from = summary.value?.coverage_from
  const to = summary.value?.coverage_to
  if (from && to) {
    const a = new Date(from + 'T00:00:00').getTime()
    const b = new Date(to + 'T00:00:00').getTime()
    return Math.max(0, Math.round((b - a) / 86400000) + 1)
  }
  return 0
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

const hasDetailFilters = computed(() => activeFilters.value.length > 0)
const showMonthlyAdvice = computed(() => Boolean(ledgerID.value && summary.value && isCurrentMonth.value && !hasDetailFilters.value && !dateRange.value?.length))
const adviceCurrency = computed(() => {
  if (currency.value) return currency.value
  const c = summary.value?.currency ?? ''
  return /^[A-Z]{3}$/.test(c) ? c : ''
})
const adviceRefreshTrigger = computed(() => (summary.value ? `${summary.value.expense_minor}:${summary.value.count}` : ''))
const hasCategoryFilter = computed(() => Boolean(filters.category_empty || (filters.category && filters.category !== noCategory)))
const activeFilterCount = computed(() => activeFilters.value.length + (dateRange.value?.length === 2 ? 1 : 0))

const heroKind = computed<'expense' | 'income' | 'transfer'>(() => {
  if (filters.kind === 'income') return 'income'
  if (filters.kind === 'transfer') return 'transfer'
  return 'expense'
})

const displayExpenseMinor = computed(() => (hasDetailFilters.value && pageData.value ? pageData.value.expense_minor : (summary.value?.expense_minor ?? '0')))
const displayIncomeMinor = computed(() => (hasDetailFilters.value && pageData.value ? pageData.value.income_minor : (summary.value?.income_minor ?? '0')))
const displayDifferenceMinor = computed(() => (hasDetailFilters.value && pageData.value ? pageData.value.difference_minor : (summary.value?.difference_minor ?? '0')))

const heroAmountMinor = computed(() => {
  if (hasDetailFilters.value && pageData.value) {
    if (heroKind.value === 'income') return pageData.value.income_minor
    if (heroKind.value === 'transfer') return pageData.value.transfer_minor
    return pageData.value.expense_minor
  }
  return summary.value?.expense_minor ?? '0'
})

const heroLabelText = computed(() => (hasDetailFilters.value ? `筛选${kindLabel(heroKind.value)}` : '支出'))

const periodScopeWord = computed(() => {
  if (dateRange.value?.length === 2) return '本期'
  if (year.value && month.value) return '本月'
  if (year.value) return '全年'
  return '本期'
})

const heroCurrencyPrefix = computed(() => (!summary.value?.currency || summary.value.currency === 'CNY' ? '¥' : `${summary.value.currency} `))

const heroComparison = computed(() => {
  if (!hasDetailFilters.value || !summary.value || !pageData.value) return ''
  const scope = periodScopeWord.value
  const prefix = heroCurrencyPrefix.value
  if (heroKind.value === 'income') {
    const base = summary.value.income_minor
    const totalText = `${scope}共 ${prefix}${financeMoney(base)}`
    return BigInt(base) > 0n ? `占${scope}总收入 ${financeShare(heroAmountMinor.value, base)} · ${totalText}` : totalText
  }
  if (heroKind.value === 'transfer') {
    return `当前筛选共 ${pageData.value.total} 笔转账 · ${scope}总支出 ${prefix}${financeMoney(summary.value.expense_minor)}`
  }
  const base = summary.value.expense_minor
  const totalText = `${scope}共 ${prefix}${financeMoney(base)}`
  return BigInt(base) > 0n ? `占${scope}总支出 ${financeShare(heroAmountMinor.value, base)} · ${totalText}` : totalText
})

const dailyExpense = computed(() => {
  if (!summary.value || !periodDays.value) return ''
  return financeMoney((BigInt(displayExpenseMinor.value) / BigInt(periodDays.value)).toString())
})

const periodLabel = computed(() => {
  if (dateRange.value?.length === 2) return `${dateRange.value[0]} 至 ${dateRange.value[1]}`
  if (year.value && month.value) return `${year.value} 年 ${Number(month.value)} 月`
  if (year.value) return `${year.value} 全年`
  return '全部时间'
})

/* 主数字按位拆开，切换期间或筛选时逐位滚动；key 随数值变化，动画才会重放。 */
const heroDigits = computed(() => financeMoney(heroAmountMinor.value).split(''))
const heroKey = computed(() => `${periodLabel.value}-${heroKind.value}-${heroAmountMinor.value}`)

const showHeroBreakdown = computed(() => heroSlices.value.length > 0 && filters.kind !== 'income' && filters.kind !== 'transfer')

function isSelectedCategorySlice(category: string | undefined) {
  if (category === undefined) return false
  if (category === '') return filters.category_empty === 'true'
  return filters.category === category
}

type HeroSlice = { key: string; name: string; category: string | undefined; index: number; width: string; share: string }
const heroSlices = computed<HeroSlice[]>(() => {
  const cats = summary.value?.categories ?? []
  const total = BigInt(summary.value?.expense_minor ?? '0')
  if (!cats.length || total <= 0n) return []
  const top = cats.slice(0, 6)
  const rest = cats.slice(6).reduce((sum, a) => sum + BigInt(a.amount_minor), 0n)
  const rows: { key: string; name: string; category: string | undefined; index: number; amount: bigint }[] =
    top.map((a, i) => ({ key: a.name || '未分类', name: a.name || '未分类', category: a.name, index: i + 1, amount: BigInt(a.amount_minor) }))
  if (rest > 0n) rows.push({ key: '__rest', name: '其他', category: undefined, index: top.length + 1, amount: rest })
  return rows.map(r => ({
    key: r.key,
    name: r.name,
    category: r.category,
    index: r.index,
    width: `${Number((r.amount > total ? total : r.amount) * 10000n / total) / 100}%`,
    share: financeShare(r.amount.toString(), total.toString()),
  }))
})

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

function journalDayNumber(date: string) {
  const m = /^\d{4}-\d{2}-(\d{2})$/.exec(date)
  return m ? String(Number(m[1])) : date
}

function journalDayMonth(group: { date: string; label: string; weekday: string }) {
  const m = /^(\d{4})-(\d{2})-\d{2}$/.exec(group.date)
  if (!m) return group.weekday ? `${group.label} · ${group.weekday}` : group.label
  const y = m[1]!
  const monthText = y === nowYM.year ? `${Number(m[2])}月` : `${y}年${Number(m[2])}月`
  return group.weekday ? `${monthText} · ${group.weekday}` : monthText
}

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

function pickYear(delta: number) {
  pickerYear.value = String(Number(pickerYear.value) + delta)
}

function isPickedMonth(m: number) {
  return year.value === pickerYear.value && month.value === String(m).padStart(2, '0')
}

function pickMonth(m: number) {
  dateRange.value = null
  year.value = pickerYear.value
  month.value = String(m).padStart(2, '0')
  page.value = 1
  pickerOpen.value = false
}

function pickYearOnly() {
  dateRange.value = null
  year.value = pickerYear.value
  month.value = ''
  page.value = 1
  pickerOpen.value = false
}

function pickAllTime() {
  selectAllTime()
  pickerOpen.value = false
}

function togglePicker() {
  pickerOpen.value = !pickerOpen.value
  if (pickerOpen.value) pickerYear.value = year.value || nowYM.year
}

function onDocumentPointer(event: MouseEvent) {
  if (!pickerOpen.value) return
  const el = periodRef.value
  if (el && !el.contains(event.target as Node)) pickerOpen.value = false
}

function onDocumentKey(event: KeyboardEvent) {
  if (event.key === 'Escape') pickerOpen.value = false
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

const heroLegendKindAuto = ref(false)

function drillFromHero(category: string | undefined) {
  if (isSelectedCategorySlice(category)) {
    filters.category = ''
    filters.category_empty = ''
    filters.subcategory = ''
    filters.subcategory_empty = ''
    subcategoryInput.value = ''
    if (heroLegendKindAuto.value && filters.kind === 'expense' && !filters.tag && !filters.keyword) {
      filters.kind = ''
    }
    heroLegendKindAuto.value = false
    page.value = 1
    return
  }
  heroLegendKindAuto.value = filters.kind !== 'expense'
  drill({ category: category || noCategory, category_empty: category ? '' : 'true', kind: 'expense' })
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
  document.addEventListener('click', onDocumentPointer)
  document.addEventListener('keydown', onDocumentKey)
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
  document.removeEventListener('click', onDocumentPointer)
  document.removeEventListener('keydown', onDocumentKey)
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

/* ---------- 期间：标题即入口，月历弹簧展开 ---------- */
.finance-period {
  position: relative; display: flex; justify-content: space-between; align-items: flex-end;
  gap: var(--space-6); padding-top: var(--space-4);
}
.finance-period__title { display: flex; align-items: center; gap: var(--space-1); flex-wrap: wrap; }
.finance-period__label {
  border: 0; background: transparent; padding: 0; cursor: pointer; white-space: nowrap;
  font-family: var(--font-display); font-size: var(--font-section-title); font-weight: 600;
  letter-spacing: -.02em; color: var(--color-text-primary);
}
.finance-period__label:hover { text-decoration: underline; text-decoration-thickness: 1px; text-underline-offset: 6px; }
.finance-period__step {
  width: 28px; height: 28px; border: 0; border-radius: var(--radius-pill); background: transparent;
  color: var(--color-text-secondary); font-size: 18px; line-height: 1; cursor: pointer;
  display: inline-flex; align-items: center; justify-content: center;
  transition: background-color var(--motion-fast) var(--motion-ease-standard), color var(--motion-fast) var(--motion-ease-standard);
}
.finance-period__step:hover { background: var(--color-surface-hover); color: var(--color-text-primary); }
.finance-period__now {
  border: 0; background: transparent; padding: 0 var(--space-2); cursor: pointer; white-space: nowrap;
  color: var(--color-link); font-size: var(--font-meta);
}
.finance-period__actions { display: flex; align-items: center; gap: var(--space-1); }
.finance-filter-count { margin-left: 4px; font-family: var(--font-numeric); color: var(--color-link); }

.finance-months {
  position: absolute; top: 100%; left: 0; z-index: 20; margin-top: var(--space-2); padding: var(--space-3);
  display: grid; gap: var(--space-3); background: var(--color-surface-elevated);
  border-radius: var(--radius-surface); box-shadow: var(--shadow-popover);
  transform-origin: top left; animation: finance-months-in var(--motion-spring) var(--ease-spring);
}
@keyframes finance-months-in { from { opacity: 0; transform: scale(.92); } to { opacity: 1; transform: scale(1); } }
.finance-months__head { display: flex; align-items: center; justify-content: space-between; gap: var(--space-2); font-size: var(--font-meta); }
.finance-months__grid { display: grid; grid-template-columns: repeat(4, 64px); gap: var(--space-1); }
.finance-months__cell {
  height: 36px; border: 0; border-radius: var(--radius-field); background: transparent;
  font-size: var(--font-meta); color: var(--color-text-primary); cursor: pointer;
  transition: background-color var(--motion-fast) var(--motion-ease-standard);
}
.finance-months__cell:hover { background: var(--color-surface-hover); }
.finance-months__cell[aria-current='true'] { background: var(--color-accent); color: var(--button-primary-text); font-weight: 600; }
.finance-months__foot { display: flex; gap: var(--space-4); }
.finance-months__link { border: 0; background: transparent; padding: 0; color: var(--color-link); font-size: var(--font-meta); cursor: pointer; }

/* ---------- 主数字：整页唯一的大字号 ----------
   字号走页面作用域变量，不动根级 5 档字号；三个数字仍可点，语义与旧三栏一致。 */
.finance-hero {
  --finance-hero-size: 64px;
  display: grid; grid-template-columns: minmax(0, 1fr) 232px; gap: var(--space-12);
  align-items: end; margin: var(--space-8) 0 var(--space-10);
}
.finance-hero__label { margin: 0 0 var(--space-3); font-size: var(--font-meta); color: var(--color-text-secondary); }
.finance-hero__value {
  display: block; border: 0; background: transparent; padding: 0; text-align: left; cursor: pointer;
  font-family: var(--font-numeric); font-variant-numeric: tabular-nums;
  font-size: var(--finance-hero-size); font-weight: 500; line-height: 1; letter-spacing: -.04em;
  color: var(--color-text-primary);
}
.finance-hero__value.is-active { color: var(--color-accent); }
.finance-hero__value.is-income { color: var(--color-success); }
.finance-hero__compare {
  margin: var(--space-3) 0 0; font-size: var(--font-caption); color: var(--color-text-secondary);
  font-family: var(--font-numeric); font-variant-numeric: tabular-nums;
}
.finance-hero__currency { font-size: var(--font-section-title); letter-spacing: 0; color: var(--color-text-secondary); margin-right: var(--space-2); }
.finance-hero__digit { display: inline-block; animation: finance-digit-roll var(--motion-spring) var(--ease-spring) both; }
@keyframes finance-digit-roll { from { opacity: 0; transform: translateY(38%); } to { opacity: 1; transform: none; } }
.finance-hero__bar {
  display: flex; height: 8px; margin: var(--space-6) 0 var(--space-3);
  border-radius: var(--radius-pill); overflow: hidden; background: var(--color-surface-subtle);
}
.finance-hero__bar i { display: block; height: 100%; transition: width var(--motion-spring) var(--ease-spring), opacity var(--motion-base) var(--ease-out); }
.finance-hero__bar i.is-dimmed { opacity: .24; }
.finance-hero__legend {
  display: flex; flex-wrap: wrap; gap: var(--space-2) var(--space-5); margin: 0; padding: 0;
  list-style: none; font-size: var(--font-caption); color: var(--color-text-secondary);
}
.finance-hero__legend-item {
  display: inline-flex; align-items: center; gap: 6px; border: 0; background: transparent;
  padding: 0; font: inherit; color: inherit; cursor: pointer; transition: opacity var(--motion-base) var(--ease-out), color var(--motion-base) var(--ease-out);
}
.finance-hero__legend-item.is-static { cursor: default; }
.finance-hero__legend-item.is-dimmed { opacity: .42; }
.finance-hero__legend-item.is-selected { color: var(--color-text-primary); }
.finance-hero__legend-item.is-selected b { color: var(--color-accent); text-decoration: underline; text-underline-offset: 3px; }
.finance-hero__legend-item:not(.is-static):hover b { text-decoration: underline; text-underline-offset: 3px; }
.finance-hero__legend .dot { width: 6px; height: 6px; border-radius: 50%; }
.finance-hero__legend b { font-family: var(--font-numeric); font-weight: 500; color: var(--color-text-primary); }
.seg-1 { background: var(--color-accent); }
.seg-2 { background: color-mix(in srgb, var(--color-accent) 72%, var(--color-surface)); }
.seg-3 { background: color-mix(in srgb, var(--color-accent) 54%, var(--color-surface)); }
.seg-4 { background: color-mix(in srgb, var(--color-accent) 38%, var(--color-surface)); }
.seg-5 { background: color-mix(in srgb, var(--color-accent) 26%, var(--color-surface)); }
.seg-6 { background: color-mix(in srgb, var(--color-accent) 16%, var(--color-surface)); }
.finance-hero__side { margin: 0; display: grid; gap: var(--space-3); }
.finance-hero__side div { display: flex; justify-content: space-between; align-items: baseline; gap: var(--space-4); }
.finance-hero__side dt { font-size: var(--font-caption); color: var(--color-text-secondary); }
.finance-hero__side dd {
  margin: 0; font-family: var(--font-numeric); font-variant-numeric: tabular-nums;
  font-size: var(--font-body); font-weight: 500; color: var(--color-text-primary);
}
.finance-hero__stat { border: 0; background: transparent; padding: 0; font: inherit; color: inherit; cursor: pointer; }
.finance-hero__stat.is-income { color: var(--color-success); }
/* 只有显式选中才强调；默认（未筛选）态不画线，避免侧栏数字像链接一样抢主数字。 */
.finance-hero__stat.is-income.is-active { text-decoration: underline; text-decoration-thickness: 1px; text-underline-offset: 4px; }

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

/* ---------- 账目流水：方案 B 杂志左日期轴 + 右侧纸面账单卡 ---------- */
.finance-journal { display: flex; flex-direction: column; gap: var(--space-8); }
.journal-day {
  display: grid;
  grid-template-columns: 168px minmax(0, 1fr);
  gap: var(--space-6);
  align-items: stretch;
}
.journal-day-rail {
  display: flex;
  flex-direction: column;
  padding-top: var(--space-1);
}
.journal-day-date {
  display: flex;
  align-items: flex-start;
  gap: var(--space-3);
}
.journal-day-num {
  font-family: var(--font-display);
  font-size: 32px;
  font-weight: 600;
  line-height: 1;
  letter-spacing: -.03em;
  color: var(--color-accent);
  font-variant-numeric: tabular-nums;
  min-width: 34px;
}
.journal-day-meta {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
  padding-top: 2px;
}
.journal-day-month {
  font-size: var(--font-meta);
  font-weight: 600;
  color: var(--color-text-primary);
  white-space: nowrap;
}
.journal-day-totals {
  display: flex;
  flex-direction: column;
  gap: 2px;
  font-size: var(--font-caption);
  color: var(--color-text-secondary);
  font-family: var(--font-numeric);
  font-variant-numeric: tabular-nums;
}
.journal-day-totals b { font-weight: 500; color: var(--color-text-primary); }
.journal-day-totals .is-income b { color: var(--color-success); }
.journal-day-line {
  flex: 1;
  width: 1px;
  min-height: 16px;
  margin: var(--space-3) 0 var(--space-1) 16px;
  background: color-mix(in srgb, var(--color-border) 65%, transparent);
}

.journal-card {
  position: relative;
  background: var(--color-surface);
  border: 1px solid color-mix(in srgb, var(--color-border) 55%, transparent);
  border-radius: var(--radius-card);
  overflow: hidden;
}
.journal-card::before {
  content: '';
  position: absolute;
  left: 0;
  top: 0;
  bottom: 0;
  width: 3px;
  background: var(--color-accent);
  pointer-events: none;
  z-index: 1;
}
.journal-list { list-style: none; margin: 0; padding: 0; }
.journal-list li + li {
  border-top: 1px solid color-mix(in srgb, var(--color-border) 42%, transparent);
}
.journal-row {
  width: 100%;
  min-height: 60px;
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: center;
  gap: var(--space-4);
  padding: 13px var(--space-5) 13px 22px;
  border: 0;
  background: transparent;
  text-align: left;
  cursor: pointer;
  /* 表单控件默认不继承字体（Chrome 给 Arial），这里显式继承页面无衬线栈。 */
  font-family: inherit;
  transition: background-color var(--motion-fast) var(--motion-ease-standard);
}
.journal-row:hover { background: var(--color-surface-hover); }
.journal-row:focus-visible { outline: 2px solid var(--color-focus); outline-offset: -2px; }
.journal-row-main {
  display: flex;
  flex-direction: column;
  gap: 5px;
  min-width: 0;
}
.journal-row-head {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  min-width: 0;
}
.journal-cat-badge {
  display: inline-flex;
  align-items: center;
  padding: 2px 8px;
  border-radius: 6px;
  background: var(--color-surface-subtle);
  font-size: var(--font-caption);
  font-weight: 500;
  color: var(--color-text-secondary);
  white-space: nowrap;
  flex-shrink: 0;
}
.journal-cat-badge.is-sole {
  color: var(--color-text-primary);
}
.journal-sep {
  color: var(--color-text-muted);
  flex-shrink: 0;
}
.journal-note {
  font-size: var(--font-body);
  font-weight: 500;
  color: var(--color-text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.journal-row-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 6px;
  min-width: 0;
  font-size: var(--font-caption);
  color: var(--color-text-secondary);
}
.journal-meta-dot { color: var(--color-text-muted); }
.journal-time { font-family: var(--font-numeric); font-variant-numeric: tabular-nums; white-space: nowrap; }
.journal-source, .journal-tag { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; max-width: 180px; }

.journal-row-amount {
  display: flex; align-items: baseline; justify-content: flex-end; gap: 4px;
  font-family: var(--font-numeric); font-variant-numeric: tabular-nums;
  font-size: 16px; font-weight: 600; letter-spacing: -.01em; color: var(--color-text-primary);
  white-space: nowrap;
  transition: transform var(--motion-fast) var(--motion-ease-standard);
}
.journal-row:hover .journal-row-amount { transform: translateX(-3px); }
.journal-row-amount.is-income { color: var(--color-success); }
.journal-row-amount.is-transfer { color: var(--color-text-secondary); }
.journal-row-amount small { font-size: var(--font-caption); font-weight: 500; color: var(--color-text-secondary); }

.finance-pagination { margin-top: var(--space-5); justify-content: flex-end; }
.finance-section-head { display: flex; justify-content: space-between; align-items: baseline; gap: var(--space-3); }

@media (max-width: 860px) {
  .finance-hero { grid-template-columns: minmax(0, 1fr); gap: var(--space-6); --finance-hero-size: 44px; }
}
@media (max-width: 760px) {
  .finance-period { flex-direction: column; align-items: flex-start; gap: var(--space-3); }
  .journal-day { grid-template-columns: minmax(0, 1fr); gap: var(--space-3); }
  .journal-day-rail { padding-top: 0; }
  .journal-day-date { align-items: baseline; justify-content: space-between; width: 100%; }
  .journal-day-num { font-size: 24px; min-width: auto; }
  .journal-day-meta { flex-direction: row; align-items: baseline; justify-content: space-between; flex: 1; gap: var(--space-3); }
  .journal-day-totals { flex-direction: row; gap: var(--space-3); }
  .journal-day-line { display: none; }
  .journal-row { padding: 12px var(--space-4) 12px 16px; gap: var(--space-3); }
  .journal-row-head { flex-wrap: wrap; row-gap: 4px; }
  .journal-sep { display: none; }
  .journal-note { white-space: normal; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; }
  .finance-total-value { font-size: 22px; }
}
@media (prefers-reduced-motion: reduce) {
  .finance-hero__digit, .finance-months { animation: none; }
}
</style>
