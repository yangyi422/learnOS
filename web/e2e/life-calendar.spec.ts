import { expect, test, type Page } from '@playwright/test'

function buildCalendarMock(empty = false) {
  let intimacyCount = 1
  let ongoingStarted = false
  return async (page: Page) => {
    await page.route('**/api/v1/**', async (route) => {
      const req = route.request()
      const url = new URL(req.url())
      const reply = (data: unknown, status = 200) => route.fulfill({ status, contentType: 'application/json', body: JSON.stringify({ data }) })

      if (url.pathname.endsWith('/auth/me')) {
        return reply({ id: 1, username: 'owner', display_name: '测试用户', role: 'admin', status: 'active' })
      }
      if (url.pathname.endsWith('/life/events') || url.pathname.endsWith('/life/goals')) {
        return reply([])
      }
      if (url.pathname.endsWith('/life/calendar/reminders')) {
        return reply([
          { key: 'period-1', kind: 'period', date: '2026-12-05', days_until: 3, title: '贴心周期提醒', subtitle: '预计 3 天后进入周期（12-05）' },
          { key: 'bday-1', kind: 'birthday', date: '2026-12-08', days_until: 6, title: '宝贝生日', subtitle: '6 天后 · 12-08 · 26 岁' },
        ])
      }
      if (url.pathname.endsWith('/life/calendar/intimacy') && req.method() === 'POST') {
        const body = req.postDataJSON() as { delta?: number; count?: number }
        if (typeof body.count === 'number') intimacyCount = body.count
        else intimacyCount += body.delta ?? 1
        return reply(intimacyCount > 0 ? { id: 1, occurred_on: '2026-12-02', count: intimacyCount, protection: 'condom', note: '' } : null)
      }
      if (url.pathname.endsWith('/life/calendar/periods') && req.method() === 'POST') {
        ongoingStarted = true
        return reply({ id: 9, start_date: '2026-12-02', end_date: '', flow_level: 'normal', pain_level: 'mild', note: '' })
      }
      if (url.pathname.endsWith('/life/calendar')) {
        const lunarMock = [
          '廿二', '廿三', '廿四', '廿五', '廿六', '廿七', '廿八',
          '廿九', '十一月', '初二', '初三', '初四', '初五', '初六',
          '初七', '初八', '初九', '初十', '十一', '十二', '十三',
          '十四', '十五', '十六', '十七', '十八', '十九', '二十',
          '廿一', '廿二', '廿三', '廿四', '廿五', '廿六', '廿七',
          '廿八', '廿九', '三十', '十二月', '初二', '初三', '初四',
        ]
        const days = Array.from({ length: 42 }, (_, idx) => {
          const d = new Date(2026, 10, 30 + idx)
          const date = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
          return { date, lunar_label: lunarMock[idx] || '初一' }
        })
        const setting = { id: 1, default_cycle_days: 28, default_duration_days: 5, remind_advance_days: 3, show_built_in_holidays: !empty }
        if (empty) {
          return reply({
            month: '2026-12', today: '2026-12-02', setting, days,
            period: { avg_cycle_days: 28, avg_duration_days: 5, based_on_cycles: 0, ongoing: false, predicted_windows: [], actual_windows: [] },
            cycles: [], intimacy: null, intimacy_stats: { month_count: 0, year_count: 0 },
            special_dates: [], occurrences: null, reminders: null,
          })
        }
        return reply({
          month: '2026-12',
          today: '2026-12-02',
          setting,
          days,
          period: {
            avg_cycle_days: 29,
            avg_duration_days: 5,
            based_on_cycles: 3,
            ongoing: ongoingStarted,
            ongoing_day_number: ongoingStarted ? 1 : undefined,
            predicted_start: '2026-12-05',
            predicted_end: '2026-12-09',
            days_until_next: 3,
            predicted_windows: [{ start_date: '2026-12-05', end_date: '2026-12-09' }],
            actual_windows: [
              { id: 1, start_date: '2026-11-06', end_date: '2026-11-10', ongoing: false },
              ...(ongoingStarted ? [{ id: 9, start_date: '2026-12-02', end_date: '2026-12-06', ongoing: true }] : []),
            ],
          },
          cycles: [
            ...(ongoingStarted ? [{ id: 9, start_date: '2026-12-02', end_date: '', flow_level: 'normal', pain_level: 'mild', note: '' }] : []),
            { id: 1, start_date: '2026-11-06', end_date: '2026-11-10', flow_level: 'normal', pain_level: 'mild', note: '' },
          ],
          intimacy: intimacyCount > 0 ? [{ id: 1, occurred_on: '2026-12-02', count: intimacyCount, protection: 'condom', note: '' }] : [],
          intimacy_stats: { month_count: intimacyCount, year_count: 18 + intimacyCount, days_since_last: 0, last_date: '2026-12-02' },
          special_dates: [
            { id: 1, title: '宝贝生日', kind: 'birthday', calendar_type: 'solar', month: 12, day: 8, start_year: 2000, remind_advance_days: 3, note: '提前订蛋糕' },
            { id: 2, title: '在一起纪念日', kind: 'anniversary', calendar_type: 'lunar', month: 7, day: 7, start_year: 2023, remind_advance_days: 5, note: '' },
          ],
          occurrences: [
            { key: 'special-1', source_id: 1, built_in: false, date: '2026-12-08', title: '宝贝生日', badge_label: '26 岁', kind: 'birthday', calendar_type: 'solar', note: '提前订蛋糕' },
            { key: 'builtin-xmas', built_in: true, date: '2026-12-25', title: '圣诞节', kind: 'holiday', calendar_type: 'solar' },
          ],
          reminders: [
            { key: 'period-1', kind: 'period', date: '2026-12-05', days_until: 3, title: '贴心周期提醒', subtitle: '预计 3 天后进入周期（12-05）' },
            { key: 'bday-1', kind: 'birthday', date: '2026-12-08', days_until: 6, title: '宝贝生日', subtitle: '6 天后 · 12-08 · 26 岁' },
          ],
        })
      }
      if (url.pathname.endsWith('/workspace/home')) {
        return reply({
          date: '2026-12-02', context: 'all', unclassified_count: 0,
          planning: { items: [], due_today: [], overdue: [], previous_plan: [], summary: { planned: 0, due_today: 0, overdue: 0, previous_plan: 0, total: 0 } },
          projects: [], inbox: { count: 1, items: [] }, learning: [], errors: {},
        })
      }
      if (url.pathname.endsWith('/workspace/recent')) {
        return reply({ library: [], events: [], goals: [], errors: {} })
      }
      return reply([])
    })
  }
}

for (const theme of ['light', 'dark'] as const) {
  for (const width of [1440, 390]) {
    test(`空记录仍显示公农历和记录入口 ${theme} ${width}px`, async ({ page }, info) => {
      await page.setViewportSize({ width, height: width === 390 ? 844 : 960 })
      await page.addInitScript((t) => localStorage.setItem('learnos-theme', t), theme)
      await page.clock.setFixedTime(new Date('2026-12-02T10:00:00+08:00'))
      await buildCalendarMock(true)(page)
      const pageErrors: string[] = []
      page.on('pageerror', (error) => pageErrors.push(error.message))

      await page.goto('/life?view=calendar', { waitUntil: 'networkidle' })
      await page.screenshot({ path: info.outputPath(`life-calendar-empty-${theme}-${width}.png`), fullPage: true })

      const grid = page.getByRole('grid', { name: '2026 年 12 月' })
      await expect(grid.getByRole('button')).toHaveCount(42)
      await expect(grid.getByRole('button', { name: '2026-12-02' })).toContainText('廿四')
      await page.getByRole('button', { name: '防窥已开启 · 点击显示' }).click()
      await expect(page.getByText('尚未记录周期')).toBeVisible()
      await expect(page.getByRole('button', { name: '减少一次' })).toBeDisabled()
      await expect(page.getByRole('button', { name: '+ 记一次' })).toBeEnabled()
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth + 1)).toBe(true)
      expect(pageErrors).toEqual([])
    })

    test(`生活日历双主题多视口渲染、一键打标与屏幕防窥 ${theme} ${width}px`, async ({ page }, info) => {
      await page.setViewportSize({ width, height: width === 390 ? 844 : 960 })
      await page.addInitScript((t) => localStorage.setItem('learnos-theme', t), theme)
      await page.clock.setFixedTime(new Date('2026-12-02T10:00:00+08:00'))
      const install = buildCalendarMock()
      await install(page)

      await page.goto('/life?view=calendar', { waitUntil: 'networkidle' })
      await expect(page.getByRole('tab', { name: '生活日历' })).toHaveAttribute('aria-selected', 'true')
      const showPrivate = page.getByRole('button', { name: '防窥已开启 · 点击显示' })
      const hidePrivate = page.getByRole('button', { name: '防窥隐藏' })
      await expect(showPrivate).toHaveAttribute('aria-pressed', 'true')
      await expect(page.locator('.life-calendar__privacy-banner')).toBeVisible()
      await expect(page.locator('.life-calendar__kpis, .cal-cell__intimacy, .cal-cell__bar')).toHaveCount(0)
      await expect(page.getByText('宝贝生日').first()).toBeVisible()
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth + 1)).toBe(true)
      await page.screenshot({ path: info.outputPath(`life-calendar-privacy-${theme}-${width}.png`), fullPage: true })

      await showPrivate.click()
      await page.reload({ waitUntil: 'networkidle' })
      await expect(hidePrivate).toHaveAttribute('aria-pressed', 'false')
      await expect(page.locator('.life-calendar__kpis')).toBeVisible()
      await expect(page.getByText('预计 3 天后（12-05）')).toBeVisible()
      await expect(page.getByText('宝贝生日').first()).toBeVisible()
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth + 1)).toBe(true)

      await page.screenshot({ path: info.outputPath(`life-calendar-${theme}-${width}.png`), fullPage: true })

      // Verify 1-click intimacy increment
      await page.getByRole('button', { name: '+ 记一次' }).click()
      await expect(page.locator('.cal-step-count')).toHaveText('2 次')

      await hidePrivate.click()
      await page.reload({ waitUntil: 'networkidle' })
      await expect(showPrivate).toHaveAttribute('aria-pressed', 'true')
      await expect(page.locator('.life-calendar__privacy-banner')).toBeVisible()
      await expect(page.locator('.life-calendar__kpis, .cal-cell__intimacy, .cal-cell__bar')).toHaveCount(0)
      await expect(page.getByText('宝贝生日').first()).toBeVisible()
    })
  }
}

test('工作台首页展示克制的近期日历提醒并可进入生活日历', async ({ page }, info) => {
  await page.setViewportSize({ width: 1440, height: 900 })
  await page.clock.setFixedTime(new Date('2026-12-02T10:00:00+08:00'))
  const install = buildCalendarMock()
  await install(page)

  await page.goto('/', { waitUntil: 'networkidle' })
  await expect(page.locator('.calendar-reminder-section')).toBeVisible()
  await expect(page.getByText('贴心周期提醒')).toBeVisible()
  await expect(page.getByText('宝贝生日')).toBeVisible()
  await page.screenshot({ path: info.outputPath('home-calendar-reminder-light-1440.png'), fullPage: true })
  await page.locator('.calendar-reminder-item').first().click()
  await expect(page).toHaveURL(/\/life\?view=calendar/)
})
