// LearnOS 财务小组件（iOS Scriptable · 小号 2x2）
// 使用步骤：
// 1. 在 LearnOS「系统设置 → 财务小组件只读令牌」创建一个 finance:read 令牌。
// 2. 将下方 BASE_URL 改为你的 LearnOS 地址，将 API_TOKEN 替换为刚生成的令牌。
// 3. 在 iPhone 桌面长按添加「Scriptable」小号小组件，选择本脚本即可。
// 4. 点击小组件会直接打开 LearnOS 财务页面（/life/finance）。

const BASE_URL = 'https://your-learnos-domain.example.com'
const API_TOKEN = 'los_pat_replace_me'
// 可选：指定账本 ID 或币种，留空则自动使用默认账本与主币种
const LEDGER_ID = ''
const CURRENCY = ''

const cleanBase = BASE_URL.replace(/\/+$/, '')
const FINANCE_PAGE_URL = `${cleanBase}/life/finance`

const THEME = {
  bg: Color.dynamic(new Color('#F4F1EA'), new Color('#141513')),
  ink: Color.dynamic(new Color('#1F2622'), new Color('#F2EFE9')),
  muted: Color.dynamic(new Color('#68706A'), new Color('#9BA19C')),
  accent: Color.dynamic(new Color('#2E4A3B'), new Color('#8FB8A2')),
  divider: Color.dynamic(new Color('#E2DDD2'), new Color('#262926')),
  status: {
    on_track: Color.dynamic(new Color('#2E6F4E'), new Color('#6EC498')),
    caution: Color.dynamic(new Color('#B57614'), new Color('#E3A84B')),
    over_budget: Color.dynamic(new Color('#B84233'), new Color('#E47466')),
    idle: Color.dynamic(new Color('#9AA09B'), new Color('#666B67')),
  },
}

function currencySymbol(code) {
  switch ((code || 'CNY').toUpperCase()) {
    case 'CNY':
    case 'JPY':
      return '¥'
    case 'USD':
      return '$'
    case 'EUR':
      return '€'
    case 'GBP':
      return '£'
    case 'HKD':
      return 'HK$'
    default:
      return `${code} `
  }
}

function formatMinor(minorStr, currency) {
  const n = Number(minorStr || 0)
  if (!Number.isFinite(n)) return `${currencySymbol(currency)}0.00`
  const abs = Math.abs(n) / 100
  const formatted = abs.toLocaleString('zh-CN', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  })
  return `${n < 0 ? '-' : ''}${currencySymbol(currency)}${formatted}`
}

function monthLabel(monthStr) {
  const parts = String(monthStr || '').split('-')
  if (parts.length === 2) return `${Number(parts[1])}月支出`
  return '本月支出'
}

async function fetchSummary() {
  const params = []
  if (LEDGER_ID) params.push(`ledger_id=${encodeURIComponent(LEDGER_ID)}`)
  if (CURRENCY) params.push(`currency=${encodeURIComponent(CURRENCY)}`)
  const query = params.length ? `?${params.join('&')}` : ''
  const req = new Request(`${cleanBase}/api/v1/finance/widget-summary${query}`)
  req.method = 'GET'
  req.timeoutInterval = 12
  req.headers = {
    Authorization: `Bearer ${API_TOKEN}`,
    Accept: 'application/json',
  }
  const payload = await req.loadJSON()
  if (req.response && req.response.statusCode >= 400) {
    const msg = payload?.error?.message || `HTTP ${req.response.statusCode}`
    throw new Error(msg)
  }
  return payload.data
}

function buildErrorWidget(message) {
  const w = new ListWidget()
  w.backgroundColor = THEME.bg
  w.setPadding(14, 14, 14, 14)
  w.url = FINANCE_PAGE_URL

  const title = w.addText('LearnOS 财务')
  title.font = Font.semiboldSystemFont(12)
  title.textColor = THEME.accent

  w.addSpacer(8)
  const err = w.addText(message)
  err.font = Font.regularSystemFont(11)
  err.textColor = THEME.muted
  err.lineLimit = 4

  w.addSpacer()
  const hint = w.addText('点击打开财务页 →')
  hint.font = Font.mediumSystemFont(10)
  hint.textColor = THEME.accent
  return w
}

function buildWidget(data) {
  const w = new ListWidget()
  w.backgroundColor = THEME.bg
  w.setPadding(13, 14, 12, 14)
  w.url = FINANCE_PAGE_URL
  // 建议系统 30 分钟后再刷新，兼顾时效与省电
  w.refreshAfterDate = new Date(Date.now() + 30 * 60 * 1000)

  // 顶部：月份标签 + AI 状态点
  const header = w.addStack()
  header.layoutHorizontally()
  header.centerAlignContent()

  const label = header.addText(monthLabel(data.month))
  label.font = Font.semiboldSystemFont(11)
  label.textColor = THEME.muted

  header.addSpacer()

  const dot = header.addText('●')
  dot.font = Font.systemFont(8)
  dot.textColor = THEME.status[data.advice_status] || THEME.status.idle

  w.addSpacer(4)

  // 主数字：本月支出
  const monthAmt = w.addText(formatMinor(data.month_expense_minor, data.currency))
  monthAmt.font = Font.boldMonospacedSystemFont(21)
  monthAmt.textColor = THEME.ink
  monthAmt.minimumScaleFactor = 0.6
  monthAmt.lineLimit = 1

  w.addSpacer(4)

  // 次级一行：今日支出
  const todayRow = w.addStack()
  todayRow.layoutHorizontally()
  todayRow.centerAlignContent()

  const todayLabel = todayRow.addText('今日 ')
  todayLabel.font = Font.mediumSystemFont(11)
  todayLabel.textColor = THEME.muted

  const todayAmt = todayRow.addText(formatMinor(data.today_expense_minor, data.currency))
  todayAmt.font = Font.semiboldMonospacedSystemFont(12)
  todayAmt.textColor = THEME.accent
  todayAmt.minimumScaleFactor = 0.75
  todayAmt.lineLimit = 1

  w.addSpacer(8)

  // 细分隔线
  const line = w.addStack()
  line.backgroundColor = THEME.divider
  line.size = new Size(0, 1)

  w.addSpacer(7)

  // 底部：简短 AI 建议
  const adviceText = (data.advice_headline || '').trim() || '点击打开财务页生成本月 AI 建议'
  const advice = w.addText(adviceText)
  advice.font = Font.regularSystemFont(11)
  advice.textColor = data.advice_headline ? THEME.ink : THEME.muted
  advice.lineLimit = 2
  advice.minimumScaleFactor = 0.85

  return w
}

let widget
if (!API_TOKEN || API_TOKEN === 'los_pat_replace_me' || BASE_URL.includes('your-learnos-domain')) {
  widget = buildErrorWidget('请先在脚本顶部填写 LearnOS 地址和 finance:read 令牌。')
} else {
  try {
    const data = await fetchSummary()
    widget = buildWidget(data)
  } catch (error) {
    widget = buildErrorWidget(`暂时无法读取账单：${error.message || '网络异常'}`)
  }
}

if (config.runsInWidget) {
  Script.setWidget(widget)
} else {
  await widget.presentSmall()
}
Script.complete()
