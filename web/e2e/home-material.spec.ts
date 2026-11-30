import { expect, test, type Page } from '@playwright/test'

const elevatedSelectors = ['.focus-card', '.learning-section', '.capture-entry']
const framelessSelectors = ['.today-section', '.projects-section', '.recent-section']
const topbarControls = ['.home-search', '.home-capture-button', '.home-account__avatar']
const stamp = '2026-10-28T08:00:00Z'

async function open(page: Page, theme: 'light' | 'dark', width = 1440) {
  await page.setViewportSize({ width, height: width === 390 ? 844 : 960 })
  await page.addInitScript(t => localStorage.setItem('learnos-theme', t), theme)
  await page.route('**/api/v1/**', route => {
    const url = new URL(route.request().url())
    const json = (data: unknown) => route.fulfill({ json: { data } })
    if (url.pathname.endsWith('/auth/me')) return json({ id: 1, username: 'material', display_name: '材质验收', role: 'admin', status: 'active', created_at: stamp })
    if (url.pathname.endsWith('/workspace/home')) return json({
      date: '2026-10-28', context: url.searchParams.get('context') || 'all', unclassified_count: 0,
      focus: null, daily_focus: { work: null, life: null },
      today: { date: '2026-10-28', doing: [], due: [], next: [] },
      planning: { items: [], due_today: [], overdue: [], previous_plan: [], summary: { planned: 0, due_today: 0, overdue: 0, previous_plan: 0, total: 0 } },
      projects: [], inbox: { count: 0, items: [] }, errors: {},
      learning: [{ course_id: 21, course_name: '认知科学', lesson_id: 22, lesson_title: '从直觉到证据', core_question: '如何检验判断？', current_level: 'understand', cognitive_status: 'stable', last_learning_at: stamp, has_current_lesson: true }],
    })
    if (url.pathname.endsWith('/workspace/recent')) return json({ library: [{ id: 1, collection_id: 1, title: '参考资料', collection_name: '资料库', display_mode: 'list', cover_url: '', updated_at: stamp }], events: [], goals: [], asset_date: '2026-10-28', errors: {} })
    return json([])
  })
  await page.goto('/?ambient=css', { waitUntil: 'networkidle' })
  await expect(page.locator('.glass-tier')).toHaveCount(6)
}

async function inspectAll(page: Page, selectors: string[]) {
  return page.evaluate(list => list.map(selector => {
    const el = document.querySelector(selector)!
    const s = getComputedStyle(el)
    return {
      selector,
      background: s.backgroundColor,
      image: s.backgroundImage,
      edge: s.borderTopColor,
      borderWidth: s.borderTopWidth,
      shadow: s.boxShadow,
      filter: s.backdropFilter,
      radius: s.borderRadius,
      opacity: s.opacity,
    }
  }), selectors)
}

for (const theme of ['light', 'dark'] as const) {
  for (const width of [1440, 390]) {
    test(`工作室暖白纸面层级、无框流与顶栏一致性 ${theme} ${width}px`, async ({ page }) => {
      await open(page, theme, width)
      const expectedCardBg = theme === 'light' ? 'rgb(255, 255, 255)' : 'rgb(22, 23, 28)'
      const elevated = await inspectAll(page, elevatedSelectors)
      for (const item of elevated) {
        expect(item.background, item.selector).toBe(expectedCardBg)
        expect(item.image, item.selector).toBe('none')
        expect(item.borderWidth, item.selector).toBe('1px')
        expect(item.shadow, item.selector).not.toBe('none')
        expect(item.filter, item.selector).toBe('none')
        expect(item.opacity, item.selector).toBe('1')
      }
      expect(elevated[0]!.radius).toBe('20px')
      expect(elevated[1]!.radius).toBe('18px')
      expect(elevated[2]!.radius).toBe('18px')

      const frameless = await inspectAll(page, framelessSelectors)
      for (const item of frameless) {
        expect(item.background, item.selector).toBe('rgba(0, 0, 0, 0)')
        expect(item.borderWidth, item.selector).toBe('0px')
        expect(item.shadow, item.selector).toBe('none')
        expect(item.filter, item.selector).toBe('none')
        expect(item.opacity, item.selector).toBe('1')
      }

      const compact = await page.evaluate(selectors => selectors.map(selector => {
        const s = getComputedStyle(document.querySelector(selector)!)
        return JSON.stringify([s.backgroundColor, s.borderTopColor, s.boxShadow, s.backdropFilter])
      }), topbarControls)
      expect(new Set(compact).size).toBe(1)

      expect(await page.locator('.workspace-home').evaluate(el => getComputedStyle(el).maskImage)).toBe('none')
      expect(await page.locator('.daily-focus-empty p').evaluate(el => getComputedStyle(el).opacity)).toBe('1')
      expect(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth)).toBe(false)
      await page.emulateMedia({ reducedMotion: 'reduce' })
      expect(await page.locator('.focus-card').evaluate(el => parseFloat(getComputedStyle(el).transitionDuration))).toBeLessThanOrEqual(0.0001)
      await expect(page.locator('.home-ambient-canvas')).toHaveCount(0)

      await expect(page.locator('#home-inbox-count')).toHaveCount(0)
      const navBefore = width >= 1180 ? await page.locator('.home-topnav').boundingBox() : null
      const bar = await page.locator('.home-topbar').evaluate(el => {
        const s = getComputedStyle(el)
        return { bg: s.backgroundColor, edge: s.borderBottomColor }
      })
      const homeAmbient = await page.locator('.home-ambient').evaluate(el => getComputedStyle(el).backgroundImage)
      expect(bar.bg).toBe(theme === 'light' ? 'rgba(248, 248, 249, 0.86)' : 'rgba(13, 14, 17, 0.86)')
      expect(bar.edge).toBe(theme === 'light' ? 'rgba(23, 25, 28, 0.08)' : 'rgba(255, 255, 255, 0.08)')
      await page.locator('.home-topnav a[href="/projects"]').evaluate(el => (el as HTMLAnchorElement).click())
      await expect(page).toHaveURL(/\/projects$/)
      if (navBefore) {
        const navAfter = (await page.locator('.home-topnav').boundingBox())!
        expect(Math.abs(navAfter.x - navBefore.x)).toBeLessThan(1)
        expect(Math.abs(navAfter.width - navBefore.width)).toBeLessThan(1)
      }
      await expect(page.locator('.home-topbar')).toHaveCSS('background-color', bar.bg)
      await expect(page.locator('.home-topbar')).toHaveCSS('border-bottom-color', bar.edge)
      expect(await page.locator('.home-ambient').evaluate(el => getComputedStyle(el).backgroundImage)).toBe(homeAmbient)
      expect(await page.locator('.app-shell').evaluate(el => getComputedStyle(el).getPropertyValue('--home-surface-film').trim())).toBe('')
    })
  }

  test(`紧凑控件保持 Hover / Focus / Selected / Disabled 与快速记录 ${theme}`, async ({ page }) => {
    await open(page, theme)
    const search = page.locator('.home-search')
    await search.locator('input').focus()
    await expect(search).toHaveCSS('outline-width', '2px')
    await search.locator('input').press('Tab')
    const capture = page.locator('.home-capture-button')
    await expect(capture).toBeFocused()
    await expect(capture).toHaveCSS('outline-width', '2px')
    const normal = await capture.evaluate(el => getComputedStyle(el).backgroundColor)
    await capture.hover()
    await expect.poll(() => capture.evaluate(el => getComputedStyle(el).backgroundColor)).not.toBe(normal)
    await capture.click()
    await expect(page.getByRole('dialog')).toBeVisible()
    await page.keyboard.press('Escape')
    await expect(page.getByRole('dialog')).not.toBeVisible()
    await capture.evaluate(el => { (el as HTMLButtonElement).disabled = true })
    await expect(capture).toHaveCSS('opacity', '0.6')
    await expect(capture).toHaveCSS('cursor', 'not-allowed')
    await capture.evaluate(el => { (el as HTMLButtonElement).disabled = false })
    await expect(page.locator('.home-topnav a[aria-current="page"]')).toHaveAttribute('href', '/')
    const selected = page.locator('.workspace-context-switch .el-radio-button.is-active .el-radio-button__inner')
    expect(await selected.evaluate(el => getComputedStyle(el).backgroundColor)).not.toBe('rgba(0, 0, 0, 0)')
    // A saved/custom interaction palette must keep studio card surfaces unified.
    await page.evaluate(() => {
      document.documentElement.dataset.homeAccent = 'custom'
      document.documentElement.style.setProperty('--home-user-hue', '220')
      document.documentElement.style.setProperty('--home-user-saturation', '70%')
    })
    const afterCustom = await inspectAll(page, elevatedSelectors)
    expect(new Set(afterCustom.map(item => item.background)).size).toBe(1)
  })

  test(`焦点卡片与浮起阴影几何保持稳定无遮罩 ${theme}`, async ({ page }) => {
    await open(page, theme)
    const box = await page.locator('.focus-card').boundingBox()
    expect(box).not.toBeNull()
    await expect(page.locator('.focus-card')).toHaveCSS('backdrop-filter', 'none')
    expect(await page.locator('.focus-card').evaluate(el => getComputedStyle(el).boxShadow)).not.toBe('none')
    expect(await page.locator('.focus-card').evaluate(el => getComputedStyle(el, '::before').content)).toBe('none')
    await expect(page.getByRole('button', { name: '设置工作焦点', exact: true })).toBeVisible()
    expect(await page.locator('.focus-card').boundingBox()).toEqual(box)
  })
}
