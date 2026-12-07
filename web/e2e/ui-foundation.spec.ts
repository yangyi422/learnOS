import { expect, test } from '@playwright/test'

const stamp = '2026-09-20T08:00:00Z'
const course = { id: 1, name: '合成学习领域', description: '界面测试', goal: '', status: 'initializing', progress: 0, current_unit: '', current_lesson_id: null, generation_status: 'not_started', generation_progress: 0, learning_status: 'not_started', coverage_progress: 0, mastery_status: 'unseen', mastery_progress: 0, created_at: stamp, updated_at: stamp }
const routes = ['/', '/learn', '/courses', '/projects', '/inbox', '/life', '/life?view=goals', '/life/finance', '/life/reviews?month=2026-09', '/explore/library']

for (const width of [1920, 1440, 1280, 1024, 390]) {
  test(`shared page baselines, reading columns and overflow at ${width}px`, async ({ page }, info) => {
    test.setTimeout(120_000)
    await page.setViewportSize({ width, height: 960 })
    const errors: string[] = []
    page.on('pageerror', error => errors.push(`${page.url()}: ${error.message}`))
    await page.route('**/api/v1/**', async route => {
      const path = new URL(route.request().url()).pathname
      let data: unknown = []
      if (path.endsWith('/auth/me')) data = { id: 1, username: 'visual-fixture', role: 'admin', status: 'active' }
      else if (path === '/api/v1/workspace/home') data = { date: '2026-09-20', focus: { kind: 'empty', title: '从一件事开始' }, today: { date: '2026-09-20', doing: [], due: [], next: [] }, projects: [], learning: [], inbox: { count: 0, items: [] }, errors: {} }
      else if (path === '/api/v1/courses') data = [course]
      else if (path === '/api/v1/inbox') data = { items: [], counts: { inbox: 0, processed: 0, archived: 0 } }
      else if (/\/life\/reviews\/\d{4}-\d{2}(?:\/preview)?$/.test(path)) data = { review: null, facts_id: 1, history: [], facts: { month: '2026-09', timezone: 'Asia/Shanghai', from: '2026-09-01', to: '2026-09-30', generated_at: stamp, in_progress: false, actions: [], learning: [], events: [], goals: [], finance: [], assets: [], limits: [] } }
      await route.fulfill({ contentType: 'application/json', body: JSON.stringify({ data }) })
    })
    const baselines = new Map<string, number>()
    for (const [index, url] of routes.entries()) {
      await page.goto(url)
      await expect(page.locator('.page-header h1')).toBeVisible()
      await page.waitForTimeout(150)
      const metrics = await page.evaluate(() => {
        const shell = document.querySelector('.page-shell')!
        const heading = document.querySelector('.page-header h1')!
        const variant = [...shell.classList].find(c => c.startsWith('page-shell--'))!
        const headingBox = heading.getBoundingClientRect()
        const actions = document.querySelector('.page-header__actions')?.getBoundingClientRect()
        const buttons = [...document.querySelectorAll('.page-header__actions .el-button:not(.el-button--small):not(.el-button--large):not(.is-link):not(.is-circle)')].map(button => ({ height: button.getBoundingClientRect().height, text: button.classList.contains('is-text') }))
        const overlap = Boolean(actions && headingBox.right > actions.left + 1 && headingBox.left < actions.right - 1 && headingBox.bottom > actions.top + 1 && headingBox.top < actions.bottom - 1)
        return { variant, left: shell.getBoundingClientRect().left, headingLeft: headingBox.left, width: shell.getBoundingClientRect().width, overflow: document.documentElement.scrollWidth > window.innerWidth + 1, buttons, overlap }      })
      await expect(page.locator('h1'), url).toHaveCount(1)
      expect(metrics.overflow, url).toBe(false)
      expect(metrics.overlap, url).toBe(false)
      for (const button of metrics.buttons) expect(button.height, url).toBe(width <= 820 && !button.text ? 44 : 36)
      expect(Math.abs(metrics.left - metrics.headingLeft), url).toBeLessThan(1)
      const standardCap = await page.evaluate(() => parseFloat(getComputedStyle(document.documentElement).getPropertyValue('--width-standard')))
      if (metrics.variant.endsWith('standard')) expect(metrics.width, url).toBeLessThanOrEqual(standardCap + 0.5)
      else expect(metrics.width).toBeLessThanOrEqual(width)
      // The board keeps its own narrower frame (--width-board), so it is checked separately.
      if (url === '/projects') {
        const boardCap = await page.evaluate(() => parseFloat(getComputedStyle(document.documentElement).getPropertyValue('--width-board')))
        expect(metrics.width, url).toBeLessThanOrEqual(Math.min(width, boardCap) + 0.5)
      }
      // Home keeps its own 1120px studio frame; board keeps --width-board.
      if (url === '/') {
        expect(metrics.width, url).toBeLessThanOrEqual(Math.min(width, 1120) + 0.5)
      }
      if (url !== '/projects' && url !== '/') {
        if (baselines.has(metrics.variant)) expect(Math.abs(metrics.left - baselines.get(metrics.variant)!), url).toBeLessThan(1)
        else baselines.set(metrics.variant, metrics.left)
      }
      if (process.env.CAPTURE_VISUALS === '1') await page.screenshot({ path: info.outputPath(`page-${index}-${width}.png`), fullPage: true })
    }
    expect(errors).toEqual([])
  })
}

const skins = [
  { id: 'holo', mode: 'dark', themeColor: '#05070a' },
  { id: 'neon', mode: 'dark', themeColor: '#06070b' },
  { id: 'aurora', mode: 'light', themeColor: '#f1f3fc' },
] as const

for (const skin of skins) {
  test(`semantic contrast and native control focus in ${skin.id}`, async ({ page }) => {
    await page.addInitScript(value => localStorage.setItem('learnos-skin', value), skin.id)
    await page.route('**/api/v1/**', route => route.fulfill({ contentType: 'application/json', body: JSON.stringify({ data: new URL(route.request().url()).pathname.endsWith('/auth/me') ? { id: 1, role: 'admin' } : { date: stamp, focus: { kind: 'empty' }, today: { doing: [], due: [], next: [] }, projects: [], learning: [], inbox: { count: 0, items: [] }, errors: {} } }) }))
    await page.goto('/')
    await expect(page.locator('.page-header h1')).toBeVisible()
    await expect(page.locator('.page-header h1')).toHaveCSS('font-size', '36px')
    await expect(page.locator('html')).toHaveAttribute('data-skin', skin.id)
    await expect(page.locator('html')).toHaveAttribute('data-theme', skin.mode)
    await expect(page.locator('meta[name="theme-color"]')).toHaveAttribute('content', skin.themeColor)
    const colors = await page.evaluate(() => {
      const resolve = (name: string) => {
        const element = document.createElement('span'); element.style.color = `var(${name})`; document.body.append(element)
        const value = getComputedStyle(element).color; element.remove(); return value
      }
      return Object.fromEntries(['--skin-canvas', '--color-text', '--color-text-secondary', '--color-text-muted', '--color-surface', '--color-surface-subtle', '--color-surface-hover', '--color-accent-soft', '--color-border-strong', '--color-accent', '--button-primary-text', '--color-focus'].map(name => [name, resolve(name)]))
    })
    // 皮肤表面是半透明的：解析出 rgba 后先合成到皮肤画布色上，才是真正看到的颜色。
    type Rgba = { r: number; g: number; b: number; a: number }
    const parseColor = (value: string): Rgba => {
      const text = value.trim()
      const parts = text.startsWith('color(')
        ? text.slice(text.indexOf('(') + 1, text.lastIndexOf(')')).split(/[\s,/]+/).filter(Boolean).map(Number)
        : (text.match(/[\d.]+/g) ?? []).map(Number)
      const [r = 0, g = 0, b = 0, a = 1] = parts
      return text.startsWith('color(') ? { r: r * 255, g: g * 255, b: b * 255, a } : { r, g, b, a }
    }
    const blend = (foreground: Rgba, backdrop: Rgba): Rgba => ({
      r: foreground.r * foreground.a + backdrop.r * (1 - foreground.a),
      g: foreground.g * foreground.a + backdrop.g * (1 - foreground.a),
      b: foreground.b * foreground.a + backdrop.b * (1 - foreground.a),
      a: 1,
    })
    const luminance = (color: Rgba) => {
      const channels = [color.r, color.g, color.b].map(v => v / 255).map(v => v <= .04045 ? v / 12.92 : ((v + .055) / 1.055) ** 2.4)
      return channels[0]! * .2126 + channels[1]! * .7152 + channels[2]! * .0722
    }
    const ratio = (a: Rgba, b: Rgba) => { const [low, high] = [luminance(a), luminance(b)].sort((a,b) => a-b); return (high! + .05) / (low! + .05) }
    const canvas = parseColor(colors['--skin-canvas']!)
    const surfaceOf = (name: string) => blend(parseColor(colors[name]!), canvas)
    for (const surface of ['--color-surface', '--color-surface-subtle', '--color-surface-hover', '--color-accent-soft']) {
      const backdrop = surfaceOf(surface)
      for (const text of ['--color-text', '--color-text-secondary', '--color-text-muted']) expect(ratio(blend(parseColor(colors[text]!), backdrop), backdrop), `${text} on ${surface}`).toBeGreaterThanOrEqual(4.5)
    }
    // 描边画在表面之上，按真实叠加顺序合成后再比较。
    const surface = surfaceOf('--color-surface')
    expect(ratio(blend(parseColor(colors['--color-border-strong']!), surface), surface)).toBeGreaterThanOrEqual(3)
    expect(ratio(blend(parseColor(colors['--button-primary-text']!), parseColor(colors['--color-accent']!)), parseColor(colors['--color-accent']!))).toBeGreaterThanOrEqual(4.5)
    const inboxLink = page.locator('.capture-inbox-link')
    await inboxLink.focus()
    await expect(inboxLink).toHaveCSS('outline-style', 'solid')
    await expect(inboxLink).toHaveCSS('outline-width', '2px')
    await expect(inboxLink).toHaveCSS('outline-offset', '3px')
    const semanticButtons = await page.evaluate(() => {
      const values: { kind: string; plain: boolean; text: string; background: string }[] = []
      for (const kind of ['primary', 'success', 'warning', 'danger']) for (const plain of [false, true]) {
        const button = document.createElement('button')
        button.className = `el-button el-button--${kind}${plain ? ' is-plain' : ''}`
        document.querySelector('.app-shell')!.append(button)
        const style = getComputedStyle(button)
        values.push({ kind, plain, text: style.color, background: style.backgroundColor })
        button.remove()
      }
      return values
    })
    for (const button of semanticButtons) {
      const background = blend(parseColor(button.background), canvas)
      expect(ratio(blend(parseColor(button.text), background), background), `${button.kind} plain=${button.plain}`).toBeGreaterThanOrEqual(4.5)
    }
  })
}

test('default skin is holo and legacy theme keys migrate to skins', async ({ page }) => {
  await page.route('**/api/v1/**', route => route.fulfill({ status: 401, contentType: 'application/json', body: '{}' }))
  // A new install starts on the default skin; the OS color scheme no longer picks light or dark.
  await page.emulateMedia({ colorScheme: 'dark' })
  await page.goto('/login')
  await expect(page.locator('html')).toHaveAttribute('data-skin', 'holo')
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark')
  await expect(page.locator('meta[name="theme-color"]')).toHaveAttribute('content', '#05070a')
  // An explicit skin choice wins and locks its own mode.
  await page.evaluate(() => localStorage.setItem('learnos-skin', 'aurora'))
  await page.reload()
  await expect(page.locator('html')).toHaveAttribute('data-skin', 'aurora')
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'light')
  await expect(page.locator('meta[name="theme-color"]')).toHaveAttribute('content', '#f1f3fc')
  // Legacy preference keys migrate once: light -> aurora, dark -> holo.
  await page.evaluate(() => { localStorage.removeItem('learnos-skin'); localStorage.setItem('learnos-theme', 'light') })
  await page.reload()
  await expect(page.locator('html')).toHaveAttribute('data-skin', 'aurora')
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'light')
  await page.evaluate(() => { localStorage.removeItem('learnos-skin'); localStorage.setItem('learnos-theme', 'dark') })
  await page.reload()
  await expect(page.locator('html')).toHaveAttribute('data-skin', 'holo')
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark')
  // The legacy 'system' value still resolves through the OS while migrating.
  await page.evaluate(() => { localStorage.removeItem('learnos-skin'); localStorage.setItem('learnos-theme', 'system') })
  await page.reload()
  await expect(page.locator('html')).toHaveAttribute('data-skin', 'holo')
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark')
})
