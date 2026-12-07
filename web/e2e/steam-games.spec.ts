import { expect, test, type Page } from '@playwright/test'
import type { SteamGameDetail } from '../src/api/steamGames'

const gamePath = '/explore/library/media/games'
const endpoint = '/api/v1/library/steam-games'
const clock = new Date('2026-12-03T08:00:00Z')

// Inline SVG data URLs so fixtures render crisp artwork deterministically offline.
const portraitSvg = 'data:image/svg+xml,' + encodeURIComponent(
  '<svg xmlns="http://www.w3.org/2000/svg" width="400" height="600" viewBox="0 0 400 600"><defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1"><stop offset="0%" stop-color="#1e293b"/><stop offset="100%" stop-color="#0f172a"/></linearGradient></defs><rect width="400" height="600" fill="url(#g)"/><circle cx="200" cy="240" r="90" fill="#f59e0b" opacity="0.22"/><text x="200" y="340" fill="#f8fafc" font-family="sans-serif" font-size="28" font-weight="700" text-anchor="middle">STAR ATLAS</text></svg>',
)
const headerSvg = 'data:image/svg+xml,' + encodeURIComponent(
  '<svg xmlns="http://www.w3.org/2000/svg" width="460" height="215" viewBox="0 0 460 215"><defs><linearGradient id="h" x1="0" y1="0" x2="1" y2="1"><stop offset="0%" stop-color="#312e81"/><stop offset="100%" stop-color="#1e1b4b"/></linearGradient></defs><rect width="460" height="215" fill="url(#h)"/><text x="230" y="118" fill="#e0e7ff" font-family="sans-serif" font-size="26" font-weight="700" text-anchor="middle">OUTER RIM</text></svg>',
)
const iconColorSvg = 'data:image/svg+xml,' + encodeURIComponent(
  '<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64" viewBox="0 0 64 64"><rect width="64" height="64" rx="10" fill="#1e293b"/><polygon points="32,12 38,26 53,27 41,37 45,52 32,44 19,52 23,37 11,27 26,26" fill="#f59e0b"/></svg>',
)
const iconGraySvg = 'data:image/svg+xml,' + encodeURIComponent(
  '<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64" viewBox="0 0 64 64"><rect width="64" height="64" rx="10" fill="#334155"/><polygon points="32,12 38,26 53,27 41,37 45,52 32,44 19,52 23,37 11,27 26,26" fill="#94a3b8"/></svg>',
)

const sample: SteamGameDetail = {
  app_id: 123,
  title: '星图档案：外环探索与深空航行记录',
  cover_url: '',
  header_url: headerSvg,
  custom_title: '',
  custom_cover_url: '',
  achievement_count: 4,
  unlocked_count: 1,
  synced_at: clock.toISOString(),
  achievements: [
    {
      key: 'landing',
      name: '首次着陆',
      description: '在任意行星上完成首次降落。',
      icon_url: iconColorSvg,
      icon_gray_url: iconGraySvg,
      unlocked: true,
      unlocked_at: '2026-11-28T10:30:00Z',
      global_percent: 78.4,
      hidden: false,
      pinned: false,
    },
    {
      key: 'trail',
      name: '遥远航迹',
      description: '在同一次探索中完成外环五个不同区域的导航记录。',
      icon_url: iconColorSvg,
      icon_gray_url: iconGraySvg,
      unlocked: false,
      unlocked_at: null,
      global_percent: 4.2,
      hidden: false,
      pinned: false,
    },
    {
      key: 'secret',
      name: '尚未公开的内容',
      description: '隐藏的完成条件',
      icon_url: iconColorSvg,
      icon_gray_url: iconGraySvg,
      unlocked: false,
      unlocked_at: null,
      global_percent: 1.8,
      hidden: true,
      pinned: false,
    },
    {
      key: 'survey',
      name: '完整调查',
      description: '记录北部高原及其周围的地貌和异常信号，并将观察结果写入航行日志。',
      icon_url: iconColorSvg,
      icon_gray_url: iconGraySvg,
      unlocked: false,
      unlocked_at: null,
      global_percent: 21.5,
      hidden: false,
      pinned: true,
    },
  ],
}

const perfectSample: SteamGameDetail = {
  app_id: 450,
  title: '星图档案：序章',
  cover_url: portraitSvg,
  header_url: headerSvg,
  custom_title: '',
  custom_cover_url: '',
  rating: 10,
  notes: '**神作**，星际航行氛围拉满。',
  notes_updated_at: clock.toISOString(),
  achievement_count: 2,
  unlocked_count: 2,
  synced_at: clock.toISOString(),
  achievements: [
    { key: 'p1', name: '启程', description: '离开近地轨道。', icon_url: iconColorSvg, icon_gray_url: iconGraySvg, unlocked: true, unlocked_at: '2026-11-20T09:00:00Z', global_percent: 91.0, hidden: false, pinned: false },
    { key: 'p2', name: '全星系制图', description: '收集全部星标。', icon_url: iconColorSvg, icon_gray_url: iconGraySvg, unlocked: true, unlocked_at: '2026-11-25T15:00:00Z', global_percent: 6.5, hidden: false, pinned: false },
  ],
}

async function steamFixture(page: Page, { configured = true, imported = true, includePerfect = false, fromEnvironment = false } = {}) {
  const games = new Map<number, SteamGameDetail>()
  if (imported) games.set(sample.app_id, structuredClone(sample))
  if (includePerfect) games.set(perfectSample.app_id, structuredClone(perfectSample))
  const state = { failSync: false, detailReads: 0, payloads: [] as unknown[] }

  await page.route('https://shared.fastly.steamstatic.com/store_item_assets/steam/apps/**', route => route.fulfill({ status: 404 }))
  await page.route('**/api/v1/**', async route => {
    const request = route.request()
    const path = new URL(request.url()).pathname
    const ok = (data: unknown) => route.fulfill({ json: { data } })
    if (path === '/api/v1/auth/me') return ok({ id: 1, username: 'fixture', role: 'admin', status: 'active' })
    if (path === endpoint && request.method() === 'GET') {
      return ok({
        configured,
        configuration_source: configured ? fromEnvironment ? 'environment' : 'page' : 'none',
        games: Array.from(games.values()),
      })
    }
    if (path === `${endpoint}/configuration`) {
      configured = request.method() === 'PUT'
      if (configured) state.payloads.push(request.postDataJSON())
      return ok({ configured, configuration_source: configured ? 'page' : 'none' })
    }
    if (path === `${endpoint}/search`) {
      const input = request.postDataJSON()
      state.payloads.push(input)
      return ok(input.query === '星图' ? [{ app_id: 123, title: sample.title }, { app_id: 450, title: '星图档案：序章' }] : [])
    }
    if (path === endpoint && request.method() === 'POST') {
      state.payloads.push(request.postDataJSON())
      const created = structuredClone(sample)
      games.set(created.app_id, created)
      return ok(created)
    }
    const idMatch = path.match(/^\/api\/v1\/library\/steam-games\/(\d+)(?:\/(pin|sync|review))?$/)
    if (idMatch) {
      const appId = Number(idMatch[1])
      const action = idMatch[2]
      const current = games.get(appId)
      if (!current) {
        return route.fulfill({ status: 404, json: { error: { code: 'STEAM_NOT_FOUND', message: '找不到这款游戏或成就。', retryable: false } } })
      }
      if (!action && request.method() === 'GET') {
        state.detailReads++
        return ok(current)
      }
      if (!action && request.method() === 'PATCH') {
        const input = request.postDataJSON()
        state.payloads.push(input)
        current.custom_title = input.custom_title ?? ''
        current.custom_cover_url = input.custom_cover_url ?? ''
        return ok(current)
      }
      if (action === 'review' && request.method() === 'PUT') {
        const input = request.postDataJSON()
        state.payloads.push(input)
        current.rating = input.rating ?? null
        current.notes = (input.notes ?? '').trim()
        current.notes_updated_at = current.rating != null || current.notes ? clock.toISOString() : null
        return ok(current)
      }
      if (!action && request.method() === 'DELETE') {
        games.delete(appId)
        return ok({ deleted: true })
      }
      if (action === 'pin') {
        const input = request.postDataJSON()
        state.payloads.push(input)
        current.achievements.find(x => x.key === input.key)!.pinned = input.pinned
        return ok({ pinned: input.pinned })
      }
      if (action === 'sync') {
        if (state.failSync) {
          return route.fulfill({ status: 502, json: { error: { code: 'STEAM_REMOTE_ERROR', message: 'Steam 暂时无法读取，请稍后重试。', retryable: true } } })
        }
        current.achievements[1].unlocked = true
        current.achievements[1].unlocked_at = clock.toISOString()
        current.unlocked_count = 2
        return ok(current)
      }
    }
    return ok({})
  })
  return state
}

test('管理员可保存配置，重开仅显示状态并可清除', async ({ page }) => {
  await steamFixture(page, { configured: false, imported: false })
  await page.goto(gamePath)
  await expect(page.getByRole('heading', { name: '配置 Steam 同步' })).toBeVisible()
  const key = page.getByLabel('Steam Web API Key', { exact: true })
  await expect(key).toHaveAttribute('type', 'password')
  await expect(page.getByRole('button', { name: '保存配置' })).toBeDisabled()
  await page.getByLabel('SteamID64', { exact: true }).fill('76561198000000000')
  await key.fill('synthetic-key')
  await page.getByRole('button', { name: '保存配置' }).click()
  await expect(page.getByText('Steam 配置已保存，可以添加或同步游戏。')).toBeVisible()
  await expect(page.getByRole('textbox', { name: '添加 Steam 游戏' })).toBeVisible()
  await page.getByRole('button', { name: 'Steam 设置' }).click()
  await expect(key).toHaveValue('')
  await page.reload()
  await page.getByRole('button', { name: 'Steam 设置' }).click()
  await expect(key).toHaveValue('')
  await page.getByRole('button', { name: '清除配置' }).click()
  await page.getByRole('dialog').getByRole('button', { name: '清除配置' }).click()
  await expect(page.getByRole('heading', { name: '配置 Steam 同步' })).toBeVisible()
  await expect(page.getByRole('textbox', { name: '添加 Steam 游戏' })).toHaveCount(0)
})

test('已有环境变量时可查看配置来源', async ({ page }) => {
  await steamFixture(page, { fromEnvironment: true })
  await page.goto(gamePath)
  await page.getByRole('button', { name: 'Steam 设置' }).click()
  await expect(page.getByText('当前由后端环境变量配置。可在服务端修改相应设置。')).toBeVisible()
  await expect(page.getByLabel('Steam Web API Key', { exact: true })).toHaveCount(0)
})

test('用游戏名称搜索，选择对应版本并跳转到详情页', async ({ page }) => {
  const state = await steamFixture(page, { imported: false })
  await page.goto(gamePath)
  const title = page.getByRole('textbox', { name: '添加 Steam 游戏' })
  await title.fill('找不到的游戏')
  await title.press('Enter')
  await expect(page.getByText('没有找到匹配的游戏。', { exact: false })).toBeVisible()
  await title.fill('星图')
  await page.getByRole('button', { name: '搜索游戏' }).click()
  const matches = page.getByRole('list', { name: 'Steam 游戏搜索结果' })
  await expect(matches.getByRole('listitem')).toHaveCount(2)
  await matches.getByRole('button', { name: /外环探索/ }).click()
  await expect(page).toHaveURL(/\/explore\/library\/media\/games\/123$/)
  await expect(page.getByText('还差 3 项')).toBeVisible()
  expect(state.payloads).toEqual([{ query: '找不到的游戏' }, { query: '星图' }, { game: '123' }])
})

test('详情页支持置顶、同步、隐藏成就揭晓、编辑名称封面与删除游戏', async ({ page }) => {
  const state = await steamFixture(page, { imported: false })
  await page.goto(gamePath)
  await expect(page.getByText('添加一款 Steam 游戏，开始追踪成就。')).toBeVisible()
  await expect(page.getByRole('button', { name: '搜索游戏' })).toBeDisabled()
  const storeLink = 'https://store.steampowered.com/app/123/fixture/'
  await page.getByRole('textbox', { name: '添加 Steam 游戏' }).fill(storeLink)
  await page.getByRole('button', { name: '添加并同步' }).click()
  await expect(page).toHaveURL(/\/explore\/library\/media\/games\/123$/)
  await expect(page.getByText('还差 3 项')).toBeVisible()
  await expect(page.getByText('首次着陆')).toHaveCount(0)
  await expect(page.getByText('尚未公开的内容')).toHaveCount(0)

  const list = page.getByRole('list', { name: '成就清单' })
  await expect(list.getByRole('listitem').first()).toContainText('完整调查')

  // Reveal hidden achievement name
  await page.getByRole('button', { name: '显示名称', exact: true }).click()
  await expect(list.getByText('尚未公开的内容')).toBeVisible()

  // Pin achievement via keyboard
  await page.getByRole('button', { name: '置顶遥远航迹', exact: true }).focus()
  await page.keyboard.press('Space')
  await expect(page.getByRole('button', { name: '取消置顶遥远航迹', exact: true })).toBeVisible()

  // Sync & verify error fallback
  await page.getByRole('button', { name: '同步成就', exact: true }).click()
  await expect(page.getByText('还差 2 项')).toBeVisible()
  state.failSync = true
  await page.getByRole('button', { name: '同步成就', exact: true }).click()
  await expect(page.locator('.steam-error')).toContainText('Steam 暂时无法读取')
  await expect(page.getByText('还差 2 项')).toBeVisible()

  // Switch to unlocked tab
  await page.getByRole('button', { name: /已解锁/ }).click()
  await expect(list.getByText('遥远航迹')).toBeVisible()
  await expect(list.getByText('首次着陆')).toBeVisible()

  // Edit custom title
  await page.getByRole('button', { name: '编辑名称 / 封面' }).click()
  await page.getByLabel('自定义名称').fill('星图档案（重命名）')
  await page.getByRole('dialog').getByRole('button', { name: '保存' }).click()
  await expect(page.getByRole('heading', { name: '星图档案（重命名）' }).first()).toBeVisible()

  // Personal rating + lightweight Markdown review lifecycle
  await page.getByRole('button', { name: /记录个人评分与游玩想法/ }).click()
  await page.getByRole('button', { name: '9 分', exact: true }).click()
  await page.getByLabel('游玩想法（支持轻量 Markdown）').fill('### 航行小记\n**节奏克制**，外环探索很有宿命感。')
  await page.getByRole('button', { name: '保存随笔' }).click()
  const reviewCard = page.getByRole('region', { name: '游戏随笔' })
  await expect(reviewCard.getByText('9 / 10 分')).toBeVisible()
  await expect(reviewCard.locator('strong')).toHaveText('节奏克制')

  // Clear review back to prompt bar
  await reviewCard.getByRole('button', { name: '编辑随笔' }).click()
  await page.getByRole('button', { name: '清空记录' }).click()
  await page.getByRole('dialog').getByRole('button', { name: '清空记录' }).click()
  await expect(page.getByRole('button', { name: /记录个人评分与游玩想法/ })).toBeVisible()

  // Delete game and return to library
  await page.getByRole('button', { name: '更多操作' }).click()
  await page.getByRole('menuitem', { name: '删除游戏' }).click()
  await page.getByRole('dialog').getByRole('button', { name: '删除游戏' }).click()
  await expect(page).toHaveURL(/\/explore\/library\/media\/games$/)
  await expect(page.getByText('添加一款 Steam 游戏，开始追踪成就。')).toBeVisible()
})

test('游戏库页展示汇总统计、搜索与列表切换，点击后跳转详情页读取成就', async ({ page }) => {
  const state = await steamFixture(page, { imported: true, includePerfect: true })
  await page.goto(gamePath)
  await expect(page.getByLabel('游戏成就汇总')).toContainText('全成就游戏')
  const gallery = page.getByRole('list', { name: '我的游戏' })
  await expect(gallery.locator('.steam-game-card')).toHaveCount(2)
  await expect(gallery.locator('.steam-game-card.is-perfect')).toHaveCount(1)
  await expect(gallery.locator('.steam-perfect-seal')).toHaveCount(1)
  await expect(gallery.getByText('全成就', { exact: true })).toHaveCount(0)
  await expect(gallery.getByText('10 分', { exact: true })).toBeVisible()
  expect(state.detailReads).toBe(0)

  // Sort by personal rating puts rated 10-point game first
  await page.locator('.el-select').filter({ has: page.getByRole('combobox', { name: '排序' }) }).click()
  await page.getByRole('option', { name: '按个人评分', exact: true }).click()
  await expect(gallery.locator('.steam-game-card__title').first()).toContainText('星图档案：序章')

  // Clicking 100% game opens detail on '已解锁' tab by default with saved review visible
  await gallery.locator('.steam-game-card.is-perfect').click()
  await expect(page).toHaveURL(/\/explore\/library\/media\/games\/450$/)
  await expect(page.getByRole('button', { name: /已解锁/ })).toHaveAttribute('aria-pressed', 'true')
  await expect(page.getByRole('region', { name: '游戏随笔' })).toContainText('10 / 10 分')
  await page.getByRole('link', { name: '返回游戏库' }).click()
  await expect(page).toHaveURL(/\/explore\/library\/media\/games$/)

  const search = page.getByRole('textbox', { name: '搜索已添加的游戏' })
  await search.fill('没有这个游戏')
  await search.press('Enter')
  await expect(page.getByText('没有符合条件的游戏')).toBeVisible()
  await search.fill('深空')
  await search.press('Enter')
  await page.getByRole('button', { name: '列表', exact: true }).click()
  const row = gallery.locator('.steam-game-row')
  await expect(row).toHaveCount(1)
  await row.click()
  await expect(page).toHaveURL(/\/explore\/library\/media\/games\/123$/)
  await expect(page.getByText('还差 3 项')).toBeVisible()
  expect(state.detailReads).toBe(2)
})

for (const skin of ['holo', 'neon', 'aurora'] as const) {
  for (const width of [1440, 1024, 390]) {
    test(`Steam 游戏库与详情页外观 ${skin} ${width}`, async ({ page }, info) => {
      await page.setViewportSize({ width, height: 1000 })
      await page.emulateMedia({ reducedMotion: 'reduce' })
      await page.addInitScript(value => localStorage.setItem('learnos-skin', value), skin)
      await page.clock.setFixedTime(clock)
      await steamFixture(page, { imported: true, includePerfect: true })
      await page.goto(gamePath)
      await expect(page.locator('html')).toHaveAttribute('data-skin', skin)
      const cards = page.getByRole('list', { name: '我的游戏' }).locator('.steam-game-card')
      await expect(cards).toHaveCount(2)
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
      await page.evaluate(() => document.fonts.ready)
      await page.screenshot({ path: info.outputPath('steam-games.png'), fullPage: true, animations: 'disabled' })

      await cards.first().click()
      await expect(page).toHaveURL(/\/explore\/library\/media\/games\/123$/)
      await expect(page.getByText('还差 3 项')).toBeVisible()
      await expect(page.getByRole('button', { name: /未解锁/ })).toHaveAttribute('aria-pressed', 'true')
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
      await page.screenshot({ path: info.outputPath('steam-game-detail.png'), fullPage: true, animations: 'disabled' })

      await page.goto(`${gamePath}/450`)
      await expect(page.getByRole('button', { name: /已解锁/ })).toHaveAttribute('aria-pressed', 'true')
      await expect(page.getByRole('region', { name: '游戏随笔' })).toContainText('10 / 10 分')
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
      await page.screenshot({ path: info.outputPath('steam-game-perfect-detail.png'), fullPage: true, animations: 'disabled' })
    })
  }
}

for (const skin of ['holo', 'neon', 'aurora'] as const) {
  for (const width of [1440, 390]) {
    test(`Steam 配置和搜索外观 ${skin} ${width}`, async ({ page }, info) => {
      await page.setViewportSize({ width, height: 1000 })
      await page.emulateMedia({ reducedMotion: 'reduce' })
      await page.addInitScript(value => localStorage.setItem('learnos-skin', value), skin)
      await page.clock.setFixedTime(clock)
      await steamFixture(page, { configured: false, imported: false })
      await page.goto(gamePath)
      await expect(page.getByRole('heading', { name: '配置 Steam 同步' })).toBeVisible()
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
      await page.evaluate(() => document.fonts.ready)
      await page.screenshot({ path: info.outputPath('setup.png'), fullPage: true, animations: 'disabled' })
      await page.getByLabel('SteamID64', { exact: true }).fill('76561198000000000')
      await page.getByLabel('Steam Web API Key', { exact: true }).fill('synthetic-key')
      await page.getByRole('button', { name: '保存配置' }).click()
      await page.getByRole('textbox', { name: '添加 Steam 游戏' }).fill('星图')
      await page.getByRole('button', { name: '搜索游戏' }).click()
      await expect(page.getByRole('list', { name: 'Steam 游戏搜索结果' }).getByRole('listitem')).toHaveCount(2)
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
      await page.screenshot({ path: info.outputPath('search.png'), fullPage: true, animations: 'disabled' })
    })
  }
}
