import { expect, test, type Page } from '@playwright/test'

const elevatedSelectors = ['.today-section--primary', '.learning-section', '.capture-entry']
const framelessSelectors = ['.projects-section', '.recent-section']
const topbarControls = ['.home-search', '.home-account__avatar']
const stamp = '2026-10-28T08:00:00Z'
const skins = ['holo', 'neon', 'aurora'] as const

async function open(page: Page, skin: (typeof skins)[number], width = 1440) {
  await page.setViewportSize({ width, height: width === 390 ? 844 : 960 })
  await page.clock.setFixedTime(new Date(stamp))
  await page.addInitScript(value => localStorage.setItem('learnos-skin', value), skin)
  await page.route('**/api/v1/**', route => {
    const url = new URL(route.request().url())
    const json = (data: unknown) => route.fulfill({ json: { data } })
    if (url.pathname.endsWith('/auth/me')) return json({ id: 1, username: 'material', display_name: '材质验收', role: 'admin', status: 'active', created_at: stamp })
    if (url.pathname.endsWith('/workspace/home')) return json({
      date: '2026-10-28', context: 'all', unclassified_count: 0,
      focus: null,
      today: { date: '2026-10-28', doing: [], due: [], next: [] },
      planning: { items: [], due_today: [], overdue: [], previous_plan: [], summary: { planned: 0, due_today: 0, overdue: 0, previous_plan: 0, total: 0 } },
      projects: [], inbox: { count: 3, items: [] }, errors: {},
      learning: [{ course_id: 21, course_name: '认知科学', lesson_id: 22, lesson_title: '从直觉到证据', core_question: '如何检验判断？', current_level: 'understand', cognitive_status: 'stable', last_learning_at: stamp, has_current_lesson: true }],
    })
    if (url.pathname.endsWith('/workspace/recent')) return json({
      library: [{ id: 1, collection_id: 1, title: '隐藏专题页面', collection_name: '资料库', display_mode: 'list', cover_url: '', updated_at: stamp }],
      events: [{ id: 1, title: '秋日徒步记录', primary_domain: 'health', occurred_on: '2026-10-28' }],
      goals: [],
      asset_date: '2026-10-28',
      errors: {},
    })
    return json([])
  })
  await page.goto('/?ambient=css', { waitUntil: 'networkidle' })
  await expect(page.locator('.glass-tier')).toHaveCount(5)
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

for (const skin of skins) {
  for (const width of [1440, 390]) {
    test(`皮肤材质层级、无框流与顶栏一致性 ${skin} ${width}px`, async ({ page }, info) => {
      await open(page, skin, width)
      const elevated = await inspectAll(page, elevatedSelectors)
      // 皮肤表面是半透明的：不再钉死旧纸面色，只要求抬起的卡片共用同一层表面且不是透明的。
      expect(new Set(elevated.map(item => item.background)).size).toBe(1)
      for (const item of elevated) {
        expect(item.background, item.selector).not.toBe('rgba(0, 0, 0, 0)')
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

      if (width >= 900) {
        const compact = await page.evaluate(selectors => selectors.map(selector => {
          const s = getComputedStyle(document.querySelector(selector)!)
          return JSON.stringify([s.backgroundColor, s.borderTopColor, s.boxShadow, s.backdropFilter])
        }), topbarControls)
        expect(new Set(compact).size).toBe(1)
      }

      await expect(page.locator('.workspace-context-switch')).toHaveCount(0)
      await expect(page.locator('.focus-card')).toHaveCount(0)
      await expect(page.locator('.home-capture-button')).toHaveCount(0)
      await expect(page.locator('.home-shortcuts')).toHaveCount(0)
      if (width === 1440) await expect(page.getByRole('button', { name: '快速记录', exact: true })).toBeHidden()
      await expect(page.locator('.capture-inbox-link')).toContainText('收集箱 · 3 条')
      await expect(page.getByText('隐藏专题页面')).toHaveCount(0)
      await expect(page.getByText('秋日徒步记录')).toBeVisible()

      expect(await page.locator('.workspace-home').evaluate(el => getComputedStyle(el).maskImage)).toBe('none')
      expect(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth)).toBe(false)
      await page.emulateMedia({ reducedMotion: 'reduce' })
      expect(await page.locator('.today-section--primary').evaluate(el => parseFloat(getComputedStyle(el).transitionDuration))).toBeLessThanOrEqual(0.0001)
      await expect(page.locator('.home-ambient-canvas')).toHaveCount(0)

      if (process.env.CAPTURE_VISUALS) {
        await page.screenshot({ path: info.outputPath(`home-${skin}-${width}.png`), fullPage: true })
        await page.screenshot({ path: info.outputPath(`home-viewport-${skin}-${width}.png`) })
        const context = await page.evaluate(() => ({
          url: location.href,
          skin: document.documentElement.dataset.skin,
          theme: document.documentElement.dataset.theme,
          viewport: { width: innerWidth, height: innerHeight, dpr: devicePixelRatio },
          browser: navigator.userAgent,
          time: new Date().toISOString(),
          data: 'home-material fixture',
          resources: Array.from(document.querySelectorAll<HTMLScriptElement | HTMLLinkElement>('script[src], link[rel=stylesheet]'), node => node instanceof HTMLScriptElement ? node.src : node.href),
        }))
        await info.attach('截图环境', { body: JSON.stringify(context, null, 2), contentType: 'application/json' })
      }

      const navBefore = width >= 1180 ? await page.locator('.home-topnav').boundingBox() : null
      const bar = await page.locator('.home-topbar').evaluate(el => {
        const s = getComputedStyle(el)
        return { bg: s.backgroundColor, edge: s.borderBottomColor }
      })
      const homeAmbient = await page.locator('.home-ambient').evaluate(el => getComputedStyle(el).backgroundImage)
      // 顶栏底色跟随皮肤，不再钉死旧纸面色：只要求它有底色并保留一条发丝分隔线。
      expect(bar.bg).not.toBe('rgba(0, 0, 0, 0)')
      expect(bar.edge).not.toBe('rgba(0, 0, 0, 0)')
      await page.locator('.home-topnav a[href="/projects"]').evaluate(el => (el as HTMLAnchorElement).click())
      await expect(page).toHaveURL(/\/projects$/)
      await expect(page.locator('.home-mobile-capture')).toHaveCount(0)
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

  test(`紧凑控件保持 Hover / Focus / Disabled 与内联快速记录 ${skin}`, async ({ page }) => {
    await open(page, skin)
    const search = page.locator('.home-search')
    await search.locator('input').focus()
    await expect(search).toHaveCSS('outline-width', '2px')
    const captureEntry = page.locator('.capture-entry')
    const captureInput = captureEntry.locator('textarea')
    await captureInput.focus()
    await expect(captureEntry).toHaveCSS('outline-width', '2px')
    const submitBtn = captureEntry.locator('.capture-entry__submit')
    await expect(submitBtn).toBeDisabled()
    await captureInput.fill('快速测试记录')
    await expect(submitBtn).toBeEnabled()
    await expect(page.locator('.home-topnav a[aria-current="page"]')).toHaveAttribute('href', '/')
    await page.evaluate(() => {
      document.documentElement.dataset.homeAccent = 'custom'
      document.documentElement.style.setProperty('--home-user-hue', '220')
      document.documentElement.style.setProperty('--home-user-saturation', '70%')
    })
    const afterCustom = await inspectAll(page, elevatedSelectors)
    expect(new Set(afterCustom.map(item => item.background)).size).toBe(1)
  })

  test(`今日计划主卡片与浮起阴影几何保持稳定无遮罩 ${skin}`, async ({ page }) => {
    await open(page, skin)
    const box = await page.locator('.today-section--primary').boundingBox()
    expect(box).not.toBeNull()
    await expect(page.locator('.today-section--primary')).toHaveCSS('backdrop-filter', 'none')
    expect(await page.locator('.today-section--primary').evaluate(el => getComputedStyle(el).boxShadow)).not.toBe('none')
    expect(await page.locator('.today-section--primary').evaluate(el => getComputedStyle(el, '::before').content)).toBe('none')
    await expect(page.getByRole('button', { name: '加入今天', exact: true })).toBeVisible()
    expect(await page.locator('.today-section--primary').boundingBox()).toEqual(box)
  })

  test(`手机首页快速记录可在键盘上方保存并保留草稿 ${skin}`, async ({ page }, info) => {
    await open(page, skin, 390)
    await page.emulateMedia({ reducedMotion: 'reduce' })
    const requests: { content: string; capture_key: string }[] = []
    await page.route('**/api/v1/inbox', async route => {
      const body = route.request().postDataJSON()
      requests.push(body)
      if (requests.length === 1) {
        return route.fulfill({ status: 503, json: { error: { message: '网络暂时不可用，请重试。', code: 'UNAVAILABLE' } } })
      }
      return route.fulfill({ status: 201, json: { data: { id: 41, content: body.content, status: 'inbox' } } })
    })

    const trigger = page.getByRole('button', { name: '快速记录', exact: true })
    await page.locator('.home-recent-row').scrollIntoViewIfNeeded()
    await expect(trigger).toBeInViewport({ ratio: 1 })
    const scrollBefore = await page.evaluate(() => scrollY)
    expect((await trigger.boundingBox())?.height).toBeGreaterThanOrEqual(44)
    await trigger.click()

    const dialog = page.getByRole('dialog', { name: '快速记录' })
    const input = dialog.getByRole('textbox', { name: '记录内容' })
    const save = dialog.getByRole('button', { name: '保存到收集箱' })
    await expect(input).toBeFocused()
    await expect(save).toBeDisabled()
    const draft = '手机快速记录\nhttps://example.com/note'
    await input.fill(draft)
    await input.press('Escape')
    await expect(dialog).toBeHidden()
    await expect(trigger).toBeFocused()
    await trigger.click()
    await expect(input).toHaveValue(draft)

    // Chromium doesn't open the iOS keyboard. Exercise the VisualViewport events with a reduced visible area.
    const visibleBottom = await page.evaluate(() => {
      const viewport = window.visualViewport!
      Object.defineProperties(viewport, { height: { value: 370 }, offsetTop: { value: 40 } })
      viewport.dispatchEvent(new Event('resize'))
      viewport.dispatchEvent(new Event('scroll'))
      return viewport.offsetTop + viewport.height
    })
    await expect.poll(async () => {
      const box = (await save.boundingBox())!
      return box.y + box.height
    }).toBeLessThanOrEqual(visibleBottom)
    if (process.env.CAPTURE_VISUALS) await page.screenshot({ path: info.outputPath(`mobile-capture-${skin}-keyboard-area.png`) })

    await save.click()
    await expect(dialog.getByRole('alert')).toHaveText('网络暂时不可用，请重试。')
    await expect(input).toHaveValue(draft)
    await save.click()
    await expect(dialog).toBeHidden()
    await expect(trigger).toBeFocused()
    await expect(page.getByText('已保存到收集箱')).toBeVisible()
    expect(await page.evaluate(() => scrollY)).toBe(scrollBefore)
    expect(requests).toHaveLength(2)
    expect(requests[0]?.capture_key).toBeTruthy()
    expect(requests[1]).toEqual(requests[0])
    expect(requests[1]?.content).toBe(draft)
    await expect(page.locator('.capture-entry__input')).toHaveValue('')

    if (skin === 'aurora') {
      await page.setViewportSize({ width: 700, height: 844 })
      await expect(trigger).toBeInViewport()
      await trigger.click()
      await expect(dialog).toBeVisible()
      await page.setViewportSize({ width: 701, height: 844 })
      await expect(dialog).toBeHidden()
      await expect(trigger).toBeHidden()
      await page.setViewportSize({ width: 390, height: 844 })
      await page.goto('/?shell=desktop&ambient=css')
      await expect(page.locator('.workspace-home')).toBeVisible()
      await expect(page.locator('.home-mobile-capture')).toHaveCount(0)
    }
  })
}
