// LearnOS 财务小组件（iOS Scriptable · 小号 2x2 · 极简均衡版）
// 使用步骤：
// 1. 将下方 BASE_URL 和 API_TOKEN 替换为你的 LearnOS 地址和 finance:read 只读令牌。
// 2. 在 Scriptable 中点右下角 ▶ 预览，确认无误后保存即可。

const BASE_URL = 'https://43.138.202.56'
const API_TOKEN = 'los_pat_0919e2cfc243208ac1fcab40d72a8aa76019cc37c3b77912'
// 可选：指定账本 ID 或币种，留空则自动使用默认账本与主币种
const LEDGER_ID = ''
const CURRENCY = ''

const cleanBase = BASE_URL.replace(/\/+$/, '')
const FINANCE_PAGE_URL = `${cleanBase}/life/finance`

const THEME = {
  bgTop: Color.dynamic(new Color('#F6F3EC'), new Color('#1B1D1B')),
  bgBottom: Color.dynamic(new Color('#ECE7DC'), new Color('#121311')),
  ink: Color.dynamic(new Color('#1E2420'), new Color('#F5F2EC')),
  muted: Color.dynamic(new Color('#646D67'), new Color('#A3ABA5')),
  accent: Color.dynamic(new Color('#2E4A3B'), new Color('#95C4AB')),
  pillBg: Color.dynamic(new Color('#2E4A3B', 0.08), new Color('#FFFFFF', 0.11)),
  cardBg: Color.dynamic(new Color('#1E2420', 0.05), new Color('#FFFFFF', 0.10)),
  barTrack: Color.dynamic(new Color('#1E2420', 0.10), new Color('#FFFFFF', 0.16)),
  status: {
    on_track: {
      label: '可控',
      symbol: 'checkmark.circle.fill',
      color: Color.dynamic(new Color('#2E6F4E'), new Color('#7AD1A5')),
    },
    caution: {
      label: '注意',
      symbol: 'exclamationmark.circle.fill',
      color: Color.dynamic(new Color('#B57614'), new Color('#EAB45A')),
    },
    over_budget: {
      label: '超支',
      symbol: 'flame.fill',
      color: Color.dynamic(new Color('#B84233'), new Color('#EE8173')),
    },
    idle: {
      label: '账单',
      symbol: 'circle.dashed',
      color: Color.dynamic(new Color('#646D67'), new Color('#A3ABA5')),
    },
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

function formatMinor(minorStr, currency, trimZeroCents = false) {
  const n = Number(minorStr || 0)
  if (!Number.isFinite(n)) return `${currencySymbol(currency)}${trimZeroCents ? '0' : '0.00'}`
  const abs = Math.abs(n) / 100
  const isWhole = Math.abs(n) % 100 === 0
  const formatted = abs.toLocaleString('zh-CN', {
    minimumFractionDigits: trimZeroCents && isWhole ? 0 : 2,
    maximumFractionDigits: trimZeroCents && isWhole ? 0 : 2,
  })
  return `${n < 0 ? '-' : ''}${currencySymbol(currency)}${formatted}`
}

function parseDate(dateStr) {
  if (typeof dateStr === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(dateStr)) {
    const [y, m, day] = dateStr.split('-').map(Number)
    return new Date(y, m - 1, day)
  }
  return new Date()
}

function dateBadgeLabel(dateStr) {
  const weekdays = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']
  const d = parseDate(dateStr)
  return `${weekdays[d.getDay()]} ${d.getDate()}日`
}

function computeProgress(data) {
  const spent = Number(data.month_expense_minor || 0)
  const budget = Number(data.budget_target_minor || 0)
  if (Number.isFinite(budget) && budget > 0 && Number.isFinite(spent)) {
    return Math.max(0.04, Math.min(1, spent / budget))
  }
  const d = parseDate(data.date)
  const totalDays = new Date(d.getFullYear(), d.getMonth() + 1, 0).getDate()
  return Math.max(0.05, Math.min(1, d.getDate() / totalDays))
}

function drawProgressBar(ratio, fillColor) {
  const width = 260
  const height = 10
  const radius = height / 2
  const ctx = new DrawContext()
  ctx.size = new Size(width, height)
  ctx.opaque = false
  ctx.respectScreenScale = true

  const trackPath = new Path()
  trackPath.addRoundedRect(new Rect(0, 0, width, height), radius, radius)
  ctx.addPath(trackPath)
  ctx.setFillColor(THEME.barTrack)
  ctx.fillPath()

  const fillW = Math.max(height, Math.round(width * ratio))
  const fillPath = new Path()
  fillPath.addRoundedRect(new Rect(0, 0, fillW, height), radius, radius)
  ctx.addPath(fillPath)
  ctx.setFillColor(fillColor)
  ctx.fillPath()

  return ctx.getImage()
}

function compactAdviceText(data) {
  const daily = Number(data.suggested_daily_minor || 0)
  if (Number.isFinite(daily) && daily > 0) {
    return `建议日均 ≤ ${formatMinor(data.suggested_daily_minor, data.currency, true)}`
  }
  const headline = (data.advice_headline || '').trim()
  if (headline) {
    const firstClause = headline.split(/[，。；、]/)[0].trim()
    return firstClause || headline
  }
  return '点此生成本月 AI 建议'
}

function addSymbol(stack, name, size, color, opacity = 1) {
  const sym = SFSymbol.named(name)
  if (!sym) return null
  sym.applyFont(Font.semiboldSystemFont(size))
  const img = stack.addImage(sym.image)
  img.imageSize = new Size(size, size)
  img.tintColor = color
  img.imageOpacity = opacity
  return img
}

function applyBackground(w) {
  const g = new LinearGradient()
  g.colors = [THEME.bgTop, THEME.bgBottom]
  g.locations = [0, 1]
  w.backgroundGradient = g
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
  applyBackground(w)
  w.setPadding(14, 14, 14, 14)
  w.url = FINANCE_PAGE_URL

  const title = w.addText('LearnOS 财务')
  title.font = Font.semiboldSystemFont(12)
  title.textColor = THEME.ink

  w.addSpacer(8)
  const err = w.addText(message)
  err.font = Font.regularSystemFont(11)
  err.textColor = THEME.muted
  err.lineLimit = 4

  w.addSpacer()
  const hint = w.addText('点此打开财务页 →')
  hint.font = Font.mediumSystemFont(10.5)
  hint.textColor = THEME.accent
  return w
}

function buildWidget(data) {
  const w = new ListWidget()
  applyBackground(w)
  w.setPadding(13, 14, 13, 14)
  w.url = FINANCE_PAGE_URL
  w.refreshAfterDate = new Date(Date.now() + 30 * 60 * 1000)

  const statusMeta = THEME.status[data.advice_status] || THEME.status.idle

  // 1. 顶部栏：周几 + 几号 / 状态徽章
  const header = w.addStack()
  header.layoutHorizontally()
  header.centerAlignContent()

  const dateLabel = header.addText(dateBadgeLabel(data.date))
  dateLabel.font = Font.semiboldSystemFont(12)
  dateLabel.textColor = THEME.muted
  dateLabel.textOpacity = 0.92

  header.addSpacer()

  const badge = header.addStack()
  badge.layoutHorizontally()
  badge.centerAlignContent()
  badge.backgroundColor = THEME.pillBg
  badge.cornerRadius = 7
  badge.setPadding(2, 5, 2, 5)
  addSymbol(badge, statusMeta.symbol, 9, statusMeta.color, 0.95)
  badge.addSpacer(3)
  const badgeText = badge.addText(statusMeta.label)
  badgeText.font = Font.semiboldSystemFont(9.5)
  badgeText.textColor = statusMeta.color

  w.addSpacer()

  // 2. 主视觉区：大号单行本月支出 + 细进度条
  const monthAmt = w.addText(formatMinor(data.month_expense_minor, data.currency))
  monthAmt.font = typeof Font.boldRoundedSystemFont === 'function' ? Font.boldRoundedSystemFont(25) : Font.boldSystemFont(25)
  monthAmt.textColor = THEME.ink
  monthAmt.minimumScaleFactor = 0.55
  monthAmt.lineLimit = 1

  w.addSpacer(7)

  const barImg = w.addImage(drawProgressBar(computeProgress(data), statusMeta.color))
  barImg.imageSize = new Size(130, 5)
  barImg.imageOpacity = 0.92

  w.addSpacer()

  // 3. 今日支出（左右撑开，视觉更均衡）
  const todayRow = w.addStack()
  todayRow.layoutHorizontally()
  todayRow.centerAlignContent()

  const todayLabel = todayRow.addText('今日支出')
  todayLabel.font = Font.mediumSystemFont(11)
  todayLabel.textColor = THEME.muted
  todayLabel.textOpacity = 0.85

  todayRow.addSpacer()

  const todayAmt = todayRow.addText(formatMinor(data.today_expense_minor, data.currency))
  todayAmt.font = Font.semiboldSystemFont(12)
  todayAmt.textColor = THEME.ink
  todayAmt.textOpacity = 0.94
  todayAmt.minimumScaleFactor = 0.75
  todayAmt.lineLimit = 1

  w.addSpacer(8)

  // 4. 底部极简单行 AI 提示（横向撑满）
  const adviceBox = w.addStack()
  adviceBox.layoutHorizontally()
  adviceBox.centerAlignContent()
  adviceBox.backgroundColor = THEME.cardBg
  adviceBox.cornerRadius = 8
  adviceBox.setPadding(5, 7, 5, 7)

  addSymbol(adviceBox, 'sparkles', 10, THEME.accent, 0.9)
  adviceBox.addSpacer(4)

  const hasAdvice = Boolean((data.suggested_daily_minor && Number(data.suggested_daily_minor) > 0) || data.advice_headline)
  const advice = adviceBox.addText(compactAdviceText(data))
  advice.font = Font.mediumSystemFont(10.5)
  advice.textColor = hasAdvice ? THEME.ink : THEME.muted
  advice.textOpacity = hasAdvice ? 0.94 : 0.75
  advice.lineLimit = 1
  advice.minimumScaleFactor = 0.75

  adviceBox.addSpacer()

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
