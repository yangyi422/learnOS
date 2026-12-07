<template>
  <section class="life-calendar" v-loading="loading">
    <el-alert v-if="error" :title="error" type="error" :closable="false" show-icon class="life-calendar__alert">
      <el-button text @click="load">重试</el-button>
    </el-alert>

    <div class="life-calendar__topbar">
      <div class="life-calendar__nav">
        <button type="button" class="cal-icon-btn" aria-label="上个月" @click="shiftMonth(-1)">‹</button>
        <h2 class="life-calendar__month-title">{{ monthLabel }}</h2>
        <button type="button" class="cal-icon-btn" aria-label="下个月" @click="shiftMonth(1)">›</button>
        <el-button v-if="currentMonth !== todayMonth" size="small" text @click="jumpToday">回到今天</el-button>
      </div>

      <div class="life-calendar__tools">
        <button
          type="button"
          class="cal-pill-btn"
          :class="{ 'is-active': privacyMask }"
          :aria-pressed="privacyMask"
          @click="togglePrivacy"
        >
          <span>{{ privacyMask ? '防窥已开启 · 点击显示' : '防窥隐藏' }}</span>
        </button>
        <button type="button" class="cal-pill-btn" @click="icalDialogOpen = true">手机日历订阅</button>
        <button type="button" class="cal-pill-btn" @click="openSettings">周期设置</button>
      </div>
    </div>

    <div v-if="privacyMask" class="life-calendar__privacy-banner" role="status">
      已开启屏幕防窥：当前仅展示公农历日期、节日、生日与纪念日，生理周期与亲密记录已隐藏。
    </div>

    <div v-else-if="view" class="life-calendar__kpis" aria-label="周期与记录摘要">
      <div class="cal-kpi-card">
        <span class="cal-kpi-card__label">生理周期</span>
        <strong class="cal-kpi-card__value">{{ periodHeadline }}</strong>
        <small class="cal-kpi-card__meta">平均周期 {{ view.period.avg_cycle_days }} 天 · 平均行经 {{ view.period.avg_duration_days }} 天</small>
      </div>

      <div class="cal-kpi-card">
        <span class="cal-kpi-card__label">亲密记录</span>
        <strong class="cal-kpi-card__value">本月 {{ view.intimacy_stats.month_count }} 次</strong>
        <small class="cal-kpi-card__meta">
          本年 {{ view.intimacy_stats.year_count }} 次
          <template v-if="view.intimacy_stats.days_since_last !== undefined"> · 距上次 {{ view.intimacy_stats.days_since_last === 0 ? '今天' : `${view.intimacy_stats.days_since_last} 天` }}</template>
          <template v-else> · 尚未记录</template>
        </small>
      </div>

      <div class="cal-kpi-card">
        <span class="cal-kpi-card__label">近期提醒（7 天内）</span>
        <strong class="cal-kpi-card__value">{{ topReminderTitle }}</strong>
        <small class="cal-kpi-card__meta">{{ topReminderSubtitle }}</small>
      </div>
    </div>

    <div v-if="view" class="life-calendar__workspace">
      <div class="cal-board">
        <div class="cal-weekdays" aria-hidden="true">
          <span v-for="w in weekdays" :key="w">{{ w }}</span>
        </div>
        <div class="cal-grid" role="grid" :aria-label="monthLabel">
          <button
            v-for="cell in gridCells"
            :key="cell.date"
            type="button"
            class="cal-cell"
            :class="{
              'is-outside': !cell.inMonth,
              'is-today': cell.isToday,
              'is-selected': cell.date === selectedDate,
              'is-period-actual': !privacyMask && cell.actualPeriod,
              'is-period-predicted': !privacyMask && !cell.actualPeriod && cell.predictedPeriod,
            }"
            :aria-label="cellAriaLabel(cell)"
            :aria-pressed="cell.date === selectedDate"
            @click="selectDate(cell.date)"
          >
            <span class="cal-cell__head">
              <span class="cal-cell__day">{{ cell.dayNumber }}</span>
              <span v-if="!privacyMask && cell.intimacyCount > 0" class="cal-cell__intimacy" :title="`亲密记录 ${cell.intimacyCount} 次`">
                ♥<em v-if="cell.intimacyCount > 1">{{ cell.intimacyCount }}</em>
              </span>
            </span>

            <span
              v-if="cell.primaryBadge"
              class="cal-cell__badge"
              :class="`is-${cell.primaryBadge.kind}`"
            >{{ cell.primaryBadge.title }}</span>
            <span v-else class="cal-cell__lunar">{{ cell.lunarLabel }}</span>

            <span v-if="!privacyMask && cell.actualPeriod" class="cal-cell__bar is-actual" aria-hidden="true" />
            <span v-else-if="!privacyMask && cell.predictedPeriod" class="cal-cell__bar is-predicted" aria-hidden="true" />
          </button>
        </div>

        <div v-if="!privacyMask" class="cal-legend" aria-hidden="true">
          <span><i class="cal-legend__swatch is-actual" />实际经期</span>
          <span><i class="cal-legend__swatch is-predicted" />预计经期</span>
          <span><i class="cal-legend__heart">♥</i>亲密记录</span>
        </div>
      </div>

      <aside class="cal-sidebar">
        <section class="cal-inspector">
          <header class="cal-inspector__head">
            <div>
              <h3>{{ selectedDateHeading }}</h3>
              <p class="cal-muted">{{ selectedLunarText }}</p>
            </div>
            <el-button size="small" text @click="openCreateDate(selectedDate)">+ 纪念日</el-button>
          </header>

          <div v-if="selectedOccurrences.length" class="cal-day-events">
            <div v-for="occ in selectedOccurrences" :key="occ.key" class="cal-day-event" :class="`is-${occ.kind}`">
              <div>
                <strong>{{ occ.title }}</strong>
                <small v-if="occ.badge_label"> · {{ occ.badge_label }}</small>
                <p v-if="occ.note" class="cal-muted">{{ occ.note }}</p>
              </div>
              <el-button v-if="!occ.built_in && occ.source_id" size="small" text @click="openEditSpecialDateById(occ.source_id)">编辑</el-button>
            </div>
          </div>

          <template v-if="!privacyMask">
            <div class="cal-block">
              <div class="cal-block__head">
                <strong>经期快捷打标</strong>
                <span v-if="selectedActualPeriod" class="cal-status-chip is-actual">已记录经期</span>
                <span v-else-if="selectedIsPredicted" class="cal-status-chip is-predicted">预计经期窗口</span>
              </div>
              <div class="cal-quick-row">
                <el-button size="small" :type="selectedActualPeriod?.start_date === selectedDate ? 'primary' : 'default'" :loading="savingPeriod" @click="quickPeriod('start')">
                  {{ selectedDate === todayStr ? '今天来了' : '设为开始日' }}
                </el-button>
                <el-button size="small" :loading="savingPeriod" @click="quickPeriod('end')">
                  {{ selectedDate === todayStr ? '今天结束' : '设为结束日' }}
                </el-button>
              </div>

              <div v-if="selectedCycleModel" class="cal-period-detail">
                <p class="cal-muted">
                  当前记录段：{{ selectedCycleModel.start_date }} 至 {{ selectedCycleModel.end_date || '进行中' }}
                </p>
                <div class="cal-pill-group">
                  <span class="cal-pill-group__label">流量</span>
                  <button
                    v-for="opt in flowOptions"
                    :key="opt.value"
                    type="button"
                    :class="{ 'is-selected': selectedCycleModel.flow_level === opt.value }"
                    @click="saveCycleMeta({ flow_level: selectedCycleModel.flow_level === opt.value ? '' : opt.value })"
                  >{{ opt.label }}</button>
                </div>
                <div class="cal-pill-group">
                  <span class="cal-pill-group__label">痛感</span>
                  <button
                    v-for="opt in painOptions"
                    :key="opt.value"
                    type="button"
                    :class="{ 'is-selected': selectedCycleModel.pain_level === opt.value }"
                    @click="saveCycleMeta({ pain_level: selectedCycleModel.pain_level === opt.value ? '' : opt.value })"
                  >{{ opt.label }}</button>
                </div>
                <div class="cal-inline-note">
                  <el-input v-model="periodNoteDraft" size="small" maxlength="200" placeholder="经期症状或关怀备注（选填）" @change="saveCycleMeta({ note: periodNoteDraft })" />
                  <el-button size="small" text type="danger" @click="removeCycle(selectedCycleModel.id)">删除本段</el-button>
                </div>
              </div>
            </div>

            <div class="cal-block">
              <div class="cal-block__head">
                <strong>亲密次数记录</strong>
                <div class="cal-stepper">
                  <button type="button" class="cal-step-btn" :disabled="savingIntimacy || selectedIntimacyCount <= 0" aria-label="减少一次" @click="stepIntimacy(-1)">−</button>
                  <span class="cal-step-count">{{ selectedIntimacyCount }} 次</span>
                  <button type="button" class="cal-step-btn is-plus" :disabled="savingIntimacy" @click="stepIntimacy(1)">+ 记一次</button>
                </div>
              </div>

              <div v-if="selectedIntimacy" class="cal-intimacy-detail">
                <div class="cal-pill-group">
                  <span class="cal-pill-group__label">措施</span>
                  <button
                    v-for="opt in protectionOptions"
                    :key="opt.value"
                    type="button"
                    :class="{ 'is-selected': selectedIntimacy.protection === opt.value }"
                    @click="saveIntimacyMeta({ protection: selectedIntimacy.protection === opt.value ? '' : opt.value })"
                  >{{ opt.label }}</button>
                </div>
                <el-input
                  v-model="intimacyNoteDraft"
                  size="small"
                  maxlength="200"
                  placeholder="简短备注（选填，回车或失焦自动保存）"
                  @change="saveIntimacyMeta({ note: intimacyNoteDraft })"
                />
              </div>
            </div>
          </template>
        </section>

        <section class="cal-dates-card">
          <header class="cal-dates-card__head">
            <h3>生日与纪念日</h3>
            <el-button size="small" text @click="openCreateDate()">+ 添加</el-button>
          </header>
          <p v-if="!view.special_dates.length" class="cal-muted">支持公历与农历每年自动循环提醒，填写年份可自动计算周岁或周年。</p>
          <ul v-else class="cal-dates-list">
            <li v-for="item in view.special_dates" :key="item.id">
              <div class="cal-dates-list__copy">
                <strong>{{ item.title }}</strong>
                <small>
                  {{ kindLabel(item.kind) }} · {{ item.calendar_type === 'lunar' ? '农历' : '公历' }} {{ formatMonthDay(item) }}
                  <template v-if="item.start_year > 0"> · 起于 {{ item.start_year }} 年</template>
                  · 提前 {{ item.remind_advance_days }} 天提醒
                </small>
              </div>
              <div class="cal-dates-list__actions">
                <el-button size="small" text @click="openEditSpecialDate(item)">编辑</el-button>
                <el-button size="small" text type="danger" @click="removeSpecialDate(item)">删除</el-button>
              </div>
            </li>
          </ul>
        </section>
      </aside>
    </div>

    <!-- 新增 / 编辑生日与纪念日 -->
    <el-dialog append-to-body v-model="dateDialogOpen" :title="editingDateId ? '编辑重要日子' : '添加生日 / 纪念日'" width="min(460px, 94vw)" class="life-dialog">
      <el-form label-position="top" @submit.prevent="submitSpecialDate">
        <el-form-item label="名称" required>
          <el-input v-model="dateForm.title" maxlength="60" placeholder="例如：女朋友生日、在一起纪念日" />
        </el-form-item>
        <div class="life-form-row">
          <el-form-item label="类型">
            <el-select v-model="dateForm.kind">
              <el-option value="birthday" label="生日" />
              <el-option value="anniversary" label="纪念日" />
              <el-option value="holiday" label="专属节日" />
            </el-select>
          </el-form-item>
          <el-form-item label="历法">
            <el-radio-group v-model="dateForm.calendar_type">
              <el-radio-button value="solar" label="solar">公历</el-radio-button>
              <el-radio-button value="lunar" label="lunar">农历</el-radio-button>
            </el-radio-group>
          </el-form-item>
        </div>
        <div class="life-form-row">
          <el-form-item :label="dateForm.calendar_type === 'lunar' ? '农历月份（1–12）' : '公历月份（1–12）'">
            <el-input-number v-model="dateForm.month" :min="1" :max="12" style="width: 100%" />
          </el-form-item>
          <el-form-item :label="dateForm.calendar_type === 'lunar' ? '农历日期（1–30）' : '公历日期（1–31）'">
            <el-input-number v-model="dateForm.day" :min="1" :max="dateForm.calendar_type === 'lunar' ? 30 : 31" style="width: 100%" />
          </el-form-item>
        </div>
        <div class="life-form-row">
          <el-form-item label="起始年份（选填，填 0 不算周岁/周年）">
            <el-input-number v-model="dateForm.start_year" :min="0" :max="2100" style="width: 100%" />
          </el-form-item>
          <el-form-item label="提前提醒天数">
            <el-input-number v-model="dateForm.remind_advance_days" :min="0" :max="30" style="width: 100%" />
          </el-form-item>
        </div>
        <el-form-item label="备注（选填）">
          <el-input v-model="dateForm.note" type="textarea" :rows="2" maxlength="300" placeholder="礼物灵感或偏好记录" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dateDialogOpen = false">取消</el-button>
        <el-button type="primary" :loading="savingDate" :disabled="!dateForm.title.trim()" @click="submitSpecialDate">保存</el-button>
      </template>
    </el-dialog>

    <!-- 周期与节日设置 -->
    <el-dialog append-to-body v-model="settingDialogOpen" title="周期与日历设置" width="min(440px, 94vw)" class="life-dialog">
      <el-form label-position="top">
        <p class="cal-muted" style="margin: 0 0 14px">当历史记录满 2 次后，系统会优先按最近 3–6 次实际记录动态推算平均周期与天数。</p>
        <div class="life-form-row">
          <el-form-item label="初始默认周期（天）">
            <el-input-number v-model="settingForm.default_cycle_days" :min="20" :max="45" style="width: 100%" />
          </el-form-item>
          <el-form-item label="初始默认行经（天）">
            <el-input-number v-model="settingForm.default_duration_days" :min="2" :max="12" style="width: 100%" />
          </el-form-item>
        </div>
        <el-form-item label="预计周期提前提醒天数">
          <el-input-number v-model="settingForm.remind_advance_days" :min="0" :max="14" style="width: 100%" />
        </el-form-item>
        <el-form-item>
          <el-checkbox v-model="settingForm.show_built_in_holidays">在日历显示内置法定与情侣/传统节日（春节、情人节、520、七夕、中秋等）</el-checkbox>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="settingDialogOpen = false">取消</el-button>
        <el-button type="primary" :loading="savingSetting" @click="submitSetting">保存设置</el-button>
      </template>
    </el-dialog>

    <!-- 手机系统日历 iCal 订阅弹窗 -->
    <el-dialog append-to-body v-model="icalDialogOpen" title="手机日历自动提醒（iCal 订阅）" width="min(520px, 94vw)" class="life-dialog" @open="loadICalTokens">
      <p class="cal-muted" style="margin: 0 0 12px">
        生成专属订阅链接后，在 iPhone「日历 → 添加日历 → 添加订阅日历」或 Android/桌面日历中粘贴即可自动同步提醒。
        <strong>订阅流仅含克制的「贴心周期提醒」及生日/纪念日，绝不包含任何亲密生活数据或私密备注。</strong>
      </p>
      <form class="cal-ical-form" @submit.prevent="generateICalLink">
        <el-input v-model="icalName" maxlength="50" placeholder="设备名称（例如 iPhone 日历）" />
        <el-button type="primary" native-type="submit" :loading="creatingICal">生成订阅链接</el-button>
      </form>

      <el-alert v-if="createdICalURL" type="success" :closable="false" style="margin-top: 14px" title="订阅链接已生成（仅显示这一次）">
        <code class="cal-ical-url">{{ createdICalURL }}</code>
        <div style="margin-top: 8px; display: flex; gap: 10px">
          <el-button size="small" type="primary" plain @click="copyICal(createdICalURL)">复制订阅地址</el-button>
          <el-button size="small" text @click="createdICalURL = ''">隐藏</el-button>
        </div>
      </el-alert>

      <div v-if="icalTokens.length" class="cal-ical-list">
        <h4>已创建的日历订阅凭证</h4>
        <ul>
          <li v-for="tok in icalTokens" :key="tok.id">
            <span><strong>{{ tok.name }}</strong> · <code>{{ tok.prefix }}…</code></span>
            <span v-if="tok.revoked_at" class="cal-muted">已撤销</span>
            <el-button v-else size="small" text type="danger" @click="revokeICal(tok)">撤销</el-button>
          </li>
        </ul>
      </div>
    </el-dialog>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  createSpecialDate,
  deletePeriodCycle,
  deleteSpecialDate,
  getLifeCalendarMonth,
  recordIntimacyLog,
  recordPeriodCycle,
  updateLifeCalendarSetting,
  updatePeriodCycle,
  updateSpecialDate,
  type CalendarMonthView,
  type CalendarOccurrence,
  type PeriodSpan,
  type SpecialDate,
} from '@/api/lifeCalendar'
import { createAPIToken, listAPITokens, revokeAPIToken, type APITokenView } from '@/api/apiTokens'
import { localCalendarDate } from '@/utils/projectTasks'

const PRIVACY_KEY = 'learnos:calendar-privacy-mask'
const weekdays = ['一', '二', '三', '四', '五', '六', '日']
const flowOptions = [
  { value: 'light', label: '偏少' },
  { value: 'normal', label: '正常' },
  { value: 'heavy', label: '偏多' },
] as const
const painOptions = [
  { value: 'none', label: '无痛感' },
  { value: 'mild', label: '轻微' },
  { value: 'moderate', label: '明显' },
  { value: 'severe', label: '较重' },
] as const
const protectionOptions = [
  { value: 'condom', label: '安全套' },
  { value: 'pill', label: '短效避孕' },
  { value: 'none', label: '无措施' },
  { value: 'other', label: '其他' },
] as const

function formatLocalToday(): string { return localCalendarDate(new Date()) }

const todayStr = ref(formatLocalToday())
const todayMonth = computed(() => todayStr.value.slice(0, 7))
const currentMonth = ref(todayStr.value.slice(0, 7))
const selectedDate = ref(todayStr.value)
const privacyMask = ref(window.localStorage.getItem(PRIVACY_KEY) !== '0')
const loading = ref(false)
const error = ref('')
const view = ref<CalendarMonthView | null>(null)
let controller: AbortController | null = null

const savingPeriod = ref(false)
const savingIntimacy = ref(false)
const periodNoteDraft = ref('')
const intimacyNoteDraft = ref('')

const dateDialogOpen = ref(false)
const savingDate = ref(false)
const editingDateId = ref<number | null>(null)
const dateForm = reactive({
  title: '',
  kind: 'birthday' as 'birthday' | 'anniversary' | 'holiday',
  calendar_type: 'solar' as 'solar' | 'lunar',
  month: 1,
  day: 1,
  start_year: 0,
  remind_advance_days: 3,
  note: '',
})

const settingDialogOpen = ref(false)
const savingSetting = ref(false)
const settingForm = reactive({
  default_cycle_days: 28,
  default_duration_days: 5,
  remind_advance_days: 3,
  show_built_in_holidays: true,
})

const icalDialogOpen = ref(false)
const icalName = ref('手机日历订阅')
const creatingICal = ref(false)
const createdICalURL = ref('')
const icalTokens = ref<APITokenView[]>([])

function togglePrivacy() {
  privacyMask.value = !privacyMask.value
  window.localStorage.setItem(PRIVACY_KEY, privacyMask.value ? '1' : '0')
}

const monthLabel = computed(() => {
  const [y, m] = currentMonth.value.split('-')
  return `${y} 年 ${Number(m)} 月`
})

const periodHeadline = computed(() => {
  const p = view.value?.period
  if (!p) return '—'
  if (p.ongoing) return `经期第 ${p.ongoing_day_number ?? 1} 天 · 进行中`
  if (p.days_until_next !== undefined && p.predicted_start) {
    if (p.days_until_next > 0) return `预计 ${p.days_until_next} 天后（${p.predicted_start.slice(5)}）`
    if (p.days_until_next === 0) return '预计今日进入周期'
    return `预计已推迟 ${Math.abs(p.days_until_next)} 天`
  }
  return '尚未记录周期'
})

const topReminderTitle = computed(() => {
  const first = view.value?.reminders?.[0]
  return first ? first.title : '近期暂无待办提醒'
})
const topReminderSubtitle = computed(() => {
  const first = view.value?.reminders?.[0]
  return first ? first.subtitle : '重要日子与预计周期前会自动提示'
})

interface GridCell {
  date: string
  dayNumber: number
  inMonth: boolean
  isToday: boolean
  lunarLabel: string
  actualPeriod: PeriodSpan | null
  predictedPeriod: boolean
  intimacyCount: number
  primaryBadge: CalendarOccurrence | null
}

const gridCells = computed<GridCell[]>(() => {
  const data = view.value
  if (!data) return []
  const [yStr, mStr] = currentMonth.value.split('-')
  const year = Number(yStr)
  const monthIndex = Number(mStr) - 1
  const firstOfMonth = new Date(year, monthIndex, 1)
  const mondayOffset = (firstOfMonth.getDay() + 6) % 7
  const start = new Date(year, monthIndex, 1 - mondayOffset)

  const lunarMap = new Map(data.days.map((d) => [d.date, d.lunar_label]))
  const intimacyMap = new Map(data.intimacy.map((i) => [i.occurred_on, i.count]))
  const occByDate = new Map<string, CalendarOccurrence[]>()
  for (const occ of data.occurrences) {
    occByDate.set(occ.date, [...(occByDate.get(occ.date) ?? []), occ])
  }

  const cells: GridCell[] = []
  for (let i = 0; i < 42; i++) {
    const d = new Date(start.getFullYear(), start.getMonth(), start.getDate() + i)
    const dateStr = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
    const actual = data.period.actual_windows.find((w) => dateStr >= w.start_date && dateStr <= w.end_date) ?? null
    const predicted = data.period.predicted_windows.some((w) => dateStr >= w.start_date && dateStr <= w.end_date)
    const occs = occByDate.get(dateStr) ?? []
    cells.push({
      date: dateStr,
      dayNumber: d.getDate(),
      inMonth: d.getMonth() === monthIndex,
      isToday: dateStr === todayStr.value,
      lunarLabel: lunarMap.get(dateStr) ?? '',
      actualPeriod: actual,
      predictedPeriod: predicted,
      intimacyCount: intimacyMap.get(dateStr) ?? 0,
      primaryBadge: occs[0] ?? null,
    })
  }
  return cells
})

function cellAriaLabel(cell: GridCell): string {
  const parts = [cell.date]
  if (cell.primaryBadge) parts.push(cell.primaryBadge.title)
  if (!privacyMask.value && cell.actualPeriod) parts.push('经期记录')
  if (!privacyMask.value && cell.intimacyCount > 0) parts.push(`亲密 ${cell.intimacyCount} 次`)
  return parts.join('，')
}

const selectedDateHeading = computed(() => {
  const [y, m, d] = selectedDate.value.split('-').map(Number)
  const dt = new Date(y!, (m ?? 1) - 1, d ?? 1)
  const wk = ['星期日', '星期一', '星期二', '星期三', '星期四', '星期五', '星期六'][dt.getDay()]
  return `${m} 月 ${d} 日 · ${wk}`
})

const selectedLunarText = computed(() => {
  const found = view.value?.days.find((d) => d.date === selectedDate.value)
  return found?.lunar_label ? `农历 ${found.lunar_label}` : selectedDate.value
})

const selectedOccurrences = computed(() => view.value?.occurrences.filter((o) => o.date === selectedDate.value) ?? [])
const selectedActualPeriod = computed(() => view.value?.period.actual_windows.find((w) => selectedDate.value >= w.start_date && selectedDate.value <= w.end_date) ?? null)
const selectedIsPredicted = computed(() => view.value?.period.predicted_windows.some((w) => selectedDate.value >= w.start_date && selectedDate.value <= w.end_date) ?? false)
const selectedCycleModel = computed(() => {
  const span = selectedActualPeriod.value
  if (!span) return null
  return view.value?.cycles.find((c) => c.id === span.id) ?? null
})
const selectedIntimacy = computed(() => view.value?.intimacy.find((i) => i.occurred_on === selectedDate.value) ?? null)
const selectedIntimacyCount = computed(() => selectedIntimacy.value?.count ?? 0)

watch([selectedCycleModel, selectedIntimacy], () => {
  periodNoteDraft.value = selectedCycleModel.value?.note ?? ''
  intimacyNoteDraft.value = selectedIntimacy.value?.note ?? ''
}, { immediate: true })

async function load() {
  controller?.abort()
  const nextCtrl = new AbortController()
  controller = nextCtrl
  loading.value = true
  error.value = ''
  try {
    todayStr.value = formatLocalToday()
    view.value = await getLifeCalendarMonth(currentMonth.value, todayStr.value, nextCtrl.signal)
  } catch (reason) {
    if (nextCtrl.signal.aborted) return
    error.value = reason instanceof Error ? reason.message : '生活日历读取失败'
  } finally {
    if (controller === nextCtrl) loading.value = false
  }
}

function selectDate(date: string) {
  selectedDate.value = date
  const monthPart = date.slice(0, 7)
  if (monthPart !== currentMonth.value) {
    currentMonth.value = monthPart
    void load()
  }
}

function shiftMonth(delta: number) {
  const [y, m] = currentMonth.value.split('-').map(Number)
  const d = new Date(y!, (m ?? 1) - 1 + delta, 1)
  currentMonth.value = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`
  selectedDate.value = currentMonth.value === todayMonth.value ? todayStr.value : `${currentMonth.value}-01`
  void load()
}

function jumpToday() {
  todayStr.value = formatLocalToday()
  currentMonth.value = todayStr.value.slice(0, 7)
  selectedDate.value = todayStr.value
  void load()
}

async function quickPeriod(action: 'start' | 'end') {
  if (savingPeriod.value) return
  savingPeriod.value = true
  try {
    await recordPeriodCycle({ action, start_date: selectedDate.value, end_date: action === 'end' ? selectedDate.value : undefined })
    ElMessage.success(action === 'start' ? '已记录经期开始' : '已记录经期结束')
    await load()
  } catch (reason) {
    ElMessage.error(reason instanceof Error ? reason.message : '保存经期失败')
  } finally {
    savingPeriod.value = false
  }
}

async function saveCycleMeta(patch: { flow_level?: string; pain_level?: string; note?: string }) {
  const cycle = selectedCycleModel.value
  if (!cycle || savingPeriod.value) return
  savingPeriod.value = true
  try {
    await updatePeriodCycle(cycle.id, {
      start_date: cycle.start_date,
      end_date: cycle.end_date,
      flow_level: patch.flow_level !== undefined ? patch.flow_level : cycle.flow_level,
      pain_level: patch.pain_level !== undefined ? patch.pain_level : cycle.pain_level,
      note: patch.note !== undefined ? patch.note : cycle.note,
    })
    await load()
  } catch (reason) {
    ElMessage.error(reason instanceof Error ? reason.message : '更新经期详情失败')
  } finally {
    savingPeriod.value = false
  }
}

async function removeCycle(id: number) {
  try {
    await ElMessageBox.confirm('确定删除这段经期记录吗？删除后周期预测会自动重新计算。', '删除经期记录', { type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消' })
    await deletePeriodCycle(id)
    ElMessage.success('已删除经期记录')
    await load()
  } catch (reason) {
    if (reason !== 'cancel' && reason !== 'close') ElMessage.error(reason instanceof Error ? reason.message : '删除失败')
  }
}

async function stepIntimacy(delta: number) {
  if (savingIntimacy.value) return
  savingIntimacy.value = true
  try {
    await recordIntimacyLog({ date: selectedDate.value, delta })
    await load()
  } catch (reason) {
    ElMessage.error(reason instanceof Error ? reason.message : '保存失败')
  } finally {
    savingIntimacy.value = false
  }
}

async function saveIntimacyMeta(patch: { protection?: string; note?: string }) {
  if (!selectedIntimacy.value || savingIntimacy.value) return
  savingIntimacy.value = true
  try {
    await recordIntimacyLog({
      date: selectedDate.value,
      count: selectedIntimacy.value.count,
      protection: patch.protection,
      note: patch.note,
    })
    await load()
  } catch (reason) {
    ElMessage.error(reason instanceof Error ? reason.message : '保存失败')
  } finally {
    savingIntimacy.value = false
  }
}

function openCreateDate(prefillDate?: string) {
  editingDateId.value = null
  const refDate = prefillDate || selectedDate.value
  const [, m, d] = refDate.split('-').map(Number)
  dateForm.title = ''
  dateForm.kind = 'birthday'
  dateForm.calendar_type = 'solar'
  dateForm.month = m || 1
  dateForm.day = d || 1
  dateForm.start_year = 0
  dateForm.remind_advance_days = 3
  dateForm.note = ''
  dateDialogOpen.value = true
}

function openEditSpecialDate(item: SpecialDate) {
  editingDateId.value = item.id
  dateForm.title = item.title
  dateForm.kind = item.kind
  dateForm.calendar_type = item.calendar_type
  dateForm.month = item.month
  dateForm.day = item.day
  dateForm.start_year = item.start_year
  dateForm.remind_advance_days = item.remind_advance_days
  dateForm.note = item.note
  dateDialogOpen.value = true
}

function openEditSpecialDateById(id: number) {
  const match = view.value?.special_dates.find((s) => s.id === id)
  if (match) openEditSpecialDate(match)
}

async function submitSpecialDate() {
  if (!dateForm.title.trim() || savingDate.value) return
  savingDate.value = true
  try {
    if (editingDateId.value) {
      await updateSpecialDate(editingDateId.value, { ...dateForm })
      ElMessage.success('已更新重要日子')
    } else {
      await createSpecialDate({ ...dateForm })
      ElMessage.success('已添加重要日子')
    }
    dateDialogOpen.value = false
    await load()
  } catch (reason) {
    ElMessage.error(reason instanceof Error ? reason.message : '保存失败')
  } finally {
    savingDate.value = false
  }
}

async function removeSpecialDate(item: SpecialDate) {
  try {
    await ElMessageBox.confirm(`确定删除“${item.title}”吗？`, '删除纪念日', { type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消' })
    await deleteSpecialDate(item.id)
    ElMessage.success('已删除')
    await load()
  } catch (reason) {
    if (reason !== 'cancel' && reason !== 'close') ElMessage.error(reason instanceof Error ? reason.message : '删除失败')
  }
}

function openSettings() {
  if (view.value) {
    settingForm.default_cycle_days = view.value.setting.default_cycle_days
    settingForm.default_duration_days = view.value.setting.default_duration_days
    settingForm.remind_advance_days = view.value.setting.remind_advance_days
    settingForm.show_built_in_holidays = view.value.setting.show_built_in_holidays
  }
  settingDialogOpen.value = true
}

async function submitSetting() {
  if (savingSetting.value) return
  savingSetting.value = true
  try {
    await updateLifeCalendarSetting({ ...settingForm })
    settingDialogOpen.value = false
    ElMessage.success('日历设置已保存')
    await load()
  } catch (reason) {
    ElMessage.error(reason instanceof Error ? reason.message : '保存设置失败')
  } finally {
    savingSetting.value = false
  }
}

async function loadICalTokens() {
  try {
    const all = await listAPITokens()
    icalTokens.value = all.filter((t) => t.scopes?.includes('calendar:ical'))
  } catch {
    icalTokens.value = []
  }
}

async function generateICalLink() {
  if (creatingICal.value) return
  creatingICal.value = true
  try {
    const created = await createAPIToken({
      name: icalName.value.trim() || '手机日历订阅',
      expires_in_days: 365,
      scope: 'calendar:ical',
    })
    createdICalURL.value = new URL(`/api/v1/life/calendar/ical/${created.token}/calendar.ics`, window.location.origin).href
    await loadICalTokens()
  } catch {
    ElMessage.error('生成日历订阅链接失败')
  } finally {
    creatingICal.value = false
  }
}

async function copyICal(url: string) {
  try {
    await navigator.clipboard.writeText(url)
    ElMessage.success('已复制订阅链接')
  } catch {
    ElMessage.error('复制失败，请手动复制上方链接')
  }
}

async function revokeICal(tok: APITokenView) {
  try {
    await ElMessageBox.confirm('撤销后，使用该链接的手机日历将不再更新提醒。确认撤销？', '撤销日历订阅', { type: 'warning', confirmButtonText: '撤销', cancelButtonText: '取消' })
    await revokeAPIToken(tok.id)
    await loadICalTokens()
    ElMessage.success('已撤销')
  } catch {
    // cancelled
  }
}

function kindLabel(kind: SpecialDate['kind']): string {
  return { birthday: '生日', anniversary: '纪念日', holiday: '节日' }[kind] ?? kind
}

function formatMonthDay(item: SpecialDate): string {
  return `${item.month} 月 ${item.day} 日`
}

defineExpose({ openCreateDate })

onMounted(() => {
  void load()
})
onBeforeUnmount(() => {
  controller?.abort()
})
</script>

<style scoped>
.life-calendar {
  padding-top: 20px;
  display: grid;
  gap: 20px;
}
.life-calendar__topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
}
.life-calendar__nav {
  display: flex;
  align-items: center;
  gap: 10px;
}
.life-calendar__month-title {
  margin: 0;
  font-size: 19px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  min-width: 118px;
  text-align: center;
}
.cal-icon-btn {
  width: 32px;
  height: 32px;
  border: 1px solid var(--control-border);
  border-radius: 999px;
  background: var(--color-surface);
  color: var(--text-primary);
  font-size: 18px;
  line-height: 1;
  cursor: pointer;
}
.cal-icon-btn:hover { border-color: var(--control-border-hover); background: var(--bg-subtle); }

.life-calendar__tools {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.cal-pill-btn {
  min-height: 34px;
  padding: 0 14px;
  border: 1px solid var(--control-border);
  border-radius: 999px;
  background: var(--color-surface);
  color: var(--text-secondary);
  font: inherit;
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;
  transition: border-color var(--motion-fast) var(--motion-ease-standard), color var(--motion-fast) var(--motion-ease-standard), background-color var(--motion-fast) var(--motion-ease-standard);
}
.cal-pill-btn:hover {
  border-color: var(--control-border-hover);
  color: var(--text-primary);
}
.cal-pill-btn.is-active {
  background: var(--steep-peach);
  border-color: transparent;
  color: var(--steep-sienna);
  font-weight: 600;
}

.life-calendar__privacy-banner {
  padding: 12px 16px;
  border: 1px dashed var(--control-border);
  border-radius: 14px;
  background: var(--bg-subtle);
  color: var(--text-secondary);
  font-size: 13px;
}

.life-calendar__kpis {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
}
.cal-kpi-card {
  display: grid;
  gap: 4px;
  padding: 16px 18px;
  border: 1px solid var(--color-border);
  border-radius: 16px;
  background: var(--color-surface);
  box-shadow: var(--studio-card-shadow);
}
.cal-kpi-card__label {
  font-size: 12px;
  font-weight: 500;
  color: var(--text-tertiary);
}
.cal-kpi-card__value {
  font-size: 16.5px;
  font-weight: 600;
  color: var(--text-primary);
  font-variant-numeric: tabular-nums;
}
.cal-kpi-card__meta {
  font-size: 12.5px;
  color: var(--text-secondary);
}

.life-calendar__workspace {
  display: grid;
  grid-template-columns: minmax(0, 1.5fr) minmax(300px, 0.95fr);
  align-items: start;
  gap: 22px;
}

.cal-board {
  padding: 18px;
  border: 1px solid var(--color-border);
  border-radius: 20px;
  background: var(--color-surface);
  box-shadow: var(--studio-card-shadow);
}
.cal-weekdays {
  display: grid;
  grid-template-columns: repeat(7, minmax(0, 1fr));
  text-align: center;
  padding-bottom: 10px;
  font-size: 12px;
  font-weight: 600;
  color: var(--text-tertiary);
}
.cal-grid {
  display: grid;
  grid-template-columns: repeat(7, minmax(0, 1fr));
  gap: 6px;
}
.cal-cell {
  position: relative;
  min-height: 74px;
  padding: 8px 8px 14px;
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  justify-content: space-between;
  border: 1px solid transparent;
  border-radius: 12px;
  background: transparent;
  color: var(--text-primary);
  font: inherit;
  text-align: left;
  cursor: pointer;
  transition: background-color var(--motion-fast) var(--motion-ease-standard), border-color var(--motion-fast) var(--motion-ease-standard);
}
.cal-cell:focus-visible { outline: 2px solid var(--color-focus); outline-offset: 2px; }
.cal-cell:hover {
  background: var(--bg-subtle);
}
.cal-cell.is-outside {
  opacity: 0.42;
}
.cal-cell.is-selected {
  border-color: var(--color-primary);
  background: var(--bg-subtle);
}
.cal-cell.is-period-actual {
  background: rgba(226, 98, 116, 0.09);
}
.cal-cell.is-period-predicted {
  background: rgba(226, 98, 116, 0.04);
}
.cal-cell__head {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 2px;
}
.cal-cell__day {
  display: inline-grid;
  place-items: center;
  min-width: 24px;
  height: 24px;
  padding-inline: 4px;
  border-radius: 999px;
  font-size: 13.5px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}
.cal-cell.is-today .cal-cell__day {
  background: var(--text-primary);
  color: var(--color-surface);
}
.cal-cell__intimacy {
  font-size: 11px;
  color: #d95d74;
  font-weight: 600;
  line-height: 1;
}
.cal-cell__intimacy em {
  font-style: normal;
  font-size: 10px;
  margin-left: 1px;
}
.cal-cell__lunar,
.cal-cell__badge {
  max-width: 100%;
  font-size: 11px;
  line-height: 1.3;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.cal-cell__lunar {
  color: var(--text-tertiary);
}
.cal-cell__badge {
  font-weight: 600;
  color: var(--steep-sienna, var(--color-primary));
}
.cal-cell__badge.is-holiday {
  color: var(--text-secondary);
  font-weight: 500;
}
.cal-cell__bar {
  position: absolute;
  left: 8px;
  right: 8px;
  bottom: 5px;
  height: 3px;
  border-radius: 99px;
}
.cal-cell__bar.is-actual {
  background: #d95d74;
}
.cal-cell__bar.is-predicted {
  border-bottom: 2px dashed #d95d74;
  opacity: 0.7;
}

.cal-legend {
  display: flex;
  flex-wrap: wrap;
  gap: 16px;
  margin-top: 14px;
  padding-top: 12px;
  border-top: 1px solid var(--border-subtle);
  font-size: 12px;
  color: var(--text-tertiary);
}
.cal-legend span { display: inline-flex; align-items: center; gap: 6px; }
.cal-legend__swatch { display: inline-block; width: 14px; height: 4px; border-radius: 99px; }
.cal-legend__swatch.is-actual { background: #d95d74; }
.cal-legend__swatch.is-predicted { border-bottom: 2px dashed #d95d74; }
.cal-legend__heart { font-style: normal; color: #d95d74; }

.cal-sidebar {
  display: grid;
  gap: 16px;
}
.cal-inspector,
.cal-dates-card {
  padding: 18px 20px;
  border: 1px solid var(--color-border);
  border-radius: 18px;
  background: var(--color-surface);
  box-shadow: var(--studio-card-shadow);
  display: grid;
  gap: 16px;
}
.cal-inspector__head,
.cal-dates-card__head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
}
.cal-inspector__head h3,
.cal-dates-card__head h3 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
}
.cal-muted {
  margin: 2px 0 0;
  font-size: 12.5px;
  color: var(--text-secondary);
  line-height: 1.55;
}

.cal-day-events { display: grid; gap: 8px; }
.cal-day-event {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 10px 12px;
  border-radius: 12px;
  background: var(--steep-peach);
  color: var(--steep-sienna);
  font-size: 13px;
}

.cal-block {
  padding-top: 14px;
  border-top: 1px solid var(--border-subtle);
  display: grid;
  gap: 10px;
}
.cal-block__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.cal-block__head strong {
  font-size: 13.5px;
  font-weight: 600;
}
.cal-status-chip {
  padding: 2px 8px;
  border-radius: 999px;
  font-size: 11.5px;
  font-weight: 500;
}
.cal-status-chip.is-actual { background: rgba(217, 93, 116, 0.14); color: #c4455d; }
.cal-status-chip.is-predicted { background: var(--bg-subtle); color: var(--text-secondary); }

.cal-quick-row { display: flex; flex-wrap: wrap; gap: 8px; }
.cal-period-detail,
.cal-intimacy-detail {
  display: grid;
  gap: 8px;
  padding: 10px 12px;
  border-radius: 12px;
  background: var(--bg-subtle);
}
.cal-pill-group {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
}
.cal-pill-group__label {
  font-size: 12px;
  color: var(--text-tertiary);
  margin-right: 2px;
}
.cal-pill-group button {
  padding: 3px 9px;
  border: 1px solid var(--control-border);
  border-radius: 999px;
  background: var(--color-surface);
  color: var(--text-secondary);
  font: inherit;
  font-size: 12px;
  cursor: pointer;
}
.cal-pill-group button.is-selected {
  border-color: #d95d74;
  background: rgba(217, 93, 116, 0.12);
  color: #c4455d;
  font-weight: 600;
}
.cal-inline-note {
  display: flex;
  align-items: center;
  gap: 8px;
}

.cal-stepper {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}
.cal-step-btn {
  min-height: 28px;
  padding: 0 10px;
  border: 1px solid var(--control-border);
  border-radius: 999px;
  background: var(--color-surface);
  color: var(--text-primary);
  font: inherit;
  font-size: 12.5px;
  font-weight: 500;
  cursor: pointer;
}
.cal-step-btn.is-plus {
  background: var(--text-primary);
  border-color: var(--text-primary);
  color: var(--color-surface);
}
.cal-step-btn:disabled { opacity: 0.45; cursor: default; }
.cal-step-count {
  min-width: 38px;
  text-align: center;
  font-size: 13.5px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

.cal-dates-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: grid;
  gap: 10px;
}
.cal-dates-list li {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding-bottom: 10px;
  border-bottom: 1px solid var(--border-subtle);
}
.cal-dates-list li:last-child { padding-bottom: 0; border-bottom: 0; }
.cal-dates-list__copy { display: grid; gap: 2px; min-width: 0; }
.cal-dates-list__copy strong { font-size: 13.5px; font-weight: 600; overflow-wrap: anywhere; }
.cal-dates-list__copy small { font-size: 12px; color: var(--text-secondary); }
.cal-dates-list__actions { display: flex; flex: none; gap: 2px; }

.cal-ical-form { display: flex; gap: 10px; flex-wrap: wrap; }
.cal-ical-form .el-input { flex: 1 1 220px; }
.cal-ical-url { display: block; margin-top: 6px; padding: 8px 10px; border-radius: 8px; background: var(--bg-subtle); font-size: 12px; overflow-wrap: anywhere; }
.cal-ical-list { margin-top: 16px; padding-top: 14px; border-top: 1px solid var(--border-subtle); }
.cal-ical-list h4 { margin: 0 0 8px; font-size: 13px; color: var(--text-secondary); }
.cal-ical-list ul { list-style: none; margin: 0; padding: 0; display: grid; gap: 6px; }
.cal-ical-list li { display: flex; align-items: center; justify-content: space-between; gap: 8px; font-size: 13px; }

@media (max-width: 960px) {
  .life-calendar__kpis { grid-template-columns: minmax(0, 1fr); }
  .life-calendar__workspace { grid-template-columns: minmax(0, 1fr); }
}
@media (prefers-reduced-motion: reduce) {
  .cal-cell, .cal-pill-btn { transition: none; }
}
@media (max-width: 640px) {
  .cal-board { padding: 12px 10px; }
  .cal-grid { gap: 3px; }
  .cal-cell { min-height: 56px; padding: 6px 4px 11px; border-radius: 9px; }
  .cal-cell__day { min-width: 21px; height: 21px; font-size: 12.5px; }
  .cal-cell__lunar, .cal-cell__badge { font-size: 10px; }
}
</style>
