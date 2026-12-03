import { expect, test, type Page } from '@playwright/test'
import type { SteamGameDetail } from '../src/api/steamGames'

const gamePath = '/explore/library/media/games'
const endpoint = '/api/v1/library/steam-games'
const clock = new Date('2026-12-03T08:00:00Z')
const sample: SteamGameDetail = {
  app_id: 123,
  title: '星图档案：外环探索与深空航行记录',
  achievement_count: 4,
  unlocked_count: 1,
  synced_at: clock.toISOString(),
  achievements: [
    { key: 'landing', name: '首次着陆', description: '在任意行星上完成首次降落。', unlocked: true, hidden: false, pinned: false },
    { key: 'trail', name: '遥远航迹', description: '在同一次探索中完成外环五个不同区域的导航记录。', unlocked: false, hidden: false, pinned: false },
    { key: 'secret', name: '尚未公开的内容', description: '隐藏的完成条件', unlocked: false, hidden: true, pinned: false },
    { key: 'survey', name: '完整调查', description: '记录北部高原及其周围的地貌和异常信号，并将观察结果写入航行日志。', unlocked: false, hidden: false, pinned: true },
  ],
}

async function steamFixture(page: Page, { configured = true, imported = true, fromEnvironment = false } = {}) {
  let game = imported ? structuredClone(sample) : undefined
  const state = { failSync: false, detailReads: 0, payloads: [] as unknown[] }
  await page.route('https://shared.fastly.steamstatic.com/store_item_assets/steam/apps/**', route => route.fulfill({ status: 404 }))
  await page.route('**/api/v1/**', async route => {
    const request = route.request()
    const path = new URL(request.url()).pathname
    const ok = (data: unknown) => route.fulfill({ json: { data } })
    if (path === '/api/v1/auth/me') return ok({ id: 1, username: 'fixture', role: 'admin', status: 'active' })
    if (path === endpoint && request.method() === 'GET') {
      return ok({ configured, configuration_source: configured ? fromEnvironment ? 'environment' : 'page' : 'none', games: game ? [game] : [] })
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
      game = structuredClone(sample)
      return ok(game)
    }
    if (game && path === `${endpoint}/123`) {
      state.detailReads++
      return ok(game)
    }
    if (game && path === `${endpoint}/123/pin`) {
      const input = request.postDataJSON()
      state.payloads.push(input)
      game.achievements.find(x => x.key === input.key)!.pinned = input.pinned
      return ok({ pinned: input.pinned })
    }
    if (game && path === `${endpoint}/123/sync`) {
      if (state.failSync) {
        return route.fulfill({ status: 502, json: { error: { code: 'STEAM_REMOTE_ERROR', message: 'Steam 暂时无法读取，请稍后重试。', retryable: true } } })
      }
      game.achievements[1].unlocked = true
      game.unlocked_count = 2
      return ok(game)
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

test('用游戏名称搜索，选择对应版本并同步', async ({ page }) => {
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
  await expect(page.getByText('还差 3 项')).toBeVisible()
  await expect(matches).toHaveCount(0)
  expect(state.payloads).toEqual([{ query: '找不到的游戏' }, { query: '星图' }, { game: '123' }])
})

test('添加游戏、置顶、同步进度并在失败后保留快照', async ({ page }) => {
  const state = await steamFixture(page, { imported: false })
  await page.goto(gamePath)
  await expect(page.getByText('添加一款 Steam 游戏，开始追踪成就。')).toBeVisible()
  await expect(page.getByRole('button', { name: '搜索游戏' })).toBeDisabled()
  const storeLink = 'https://store.steampowered.com/app/123/fixture/'
  await page.getByRole('textbox', { name: '添加 Steam 游戏' }).fill(storeLink)
  await page.getByRole('button', { name: '添加并同步' }).click()
  await expect(page.getByText('还差 3 项')).toBeVisible()
  await expect(page.getByText('首次着陆')).toHaveCount(0)
  await expect(page.getByText('尚未公开的内容')).toHaveCount(0)
  const list = page.getByRole('list', { name: '成就清单' })
  await expect(list.getByRole('listitem').first()).toContainText('完整调查')
  await page.getByRole('button', { name: '置顶遥远航迹', exact: true }).focus()
  await page.keyboard.press('Space')
  await expect(page.getByRole('button', { name: '取消置顶遥远航迹', exact: true })).toBeVisible()
  expect(state.payloads).toEqual([{ game: storeLink }, { key: 'trail', pinned: true }])
  await page.getByRole('button', { name: '同步成就', exact: true }).click()
  await expect(page.getByText('还差 2 项')).toBeVisible()
  state.failSync = true
  await page.getByRole('button', { name: '同步成就', exact: true }).click()
  await expect(page.getByRole('alert')).toContainText('Steam 暂时无法读取')
  await expect(page.getByText('还差 2 项')).toBeVisible()
  await page.getByRole('button', { name: '已解锁', exact: true }).click()
  await expect(list.getByText('遥远航迹')).toBeVisible()
  await expect(list.getByText('首次着陆')).toBeVisible()
  await page.reload()
  await page.getByRole('button', { name: /星图档案：外环探索/ }).click()
  await expect(page.getByText('还差 2 项')).toBeVisible()
})

test('已添加的游戏可搜索和切换列表，打开条目后才读取成就', async ({ page }) => {
  const state = await steamFixture(page)
  await page.goto(gamePath)
  const gallery = page.getByRole('list', { name: '我的游戏' })
  await expect(gallery.locator('.media-card')).toHaveCount(1)
  await expect(gallery.getByText('无封面', { exact: true })).toBeVisible()
  expect(state.detailReads).toBe(0)
  const search = page.getByRole('textbox', { name: '搜索已添加的游戏' })
  await search.fill('没有这个游戏')
  await search.press('Enter')
  await expect(page.getByText('没有符合条件的游戏')).toBeVisible()
  await search.fill('深空')
  await search.press('Enter')
  await page.getByRole('button', { name: '列表', exact: true }).click()
  const game = gallery.locator('.media-list__row')
  await expect(game).toHaveCount(1)
  await game.click()
  await expect(page.getByRole('dialog').getByText('还差 3 项')).toBeVisible()
  expect(state.detailReads).toBe(1)
  await page.keyboard.press('Escape')
  await expect(page.getByRole('dialog')).toBeHidden()
  await expect(game).toBeFocused()
  await page.getByRole('button', { name: '添加游戏', exact: true }).click()
  await expect(page.getByRole('textbox', { name: '添加 Steam 游戏' })).toBeVisible()
})

for (const theme of ['light', 'dark'] as const) {
  for (const width of [1440, 1024, 390]) {
    test(`Steam 游戏成就外观 ${theme} ${width}`, async ({ page }, info) => {
      await page.setViewportSize({ width, height: 1000 })
      await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
      await page.addInitScript(theme => localStorage.setItem('learnos-theme', theme), theme)
      await page.clock.setFixedTime(clock)
      await steamFixture(page)
      await page.goto(gamePath)
      await expect(page.locator('html')).toHaveAttribute('data-theme', theme)
      const card = page.getByRole('list', { name: '我的游戏' }).locator('.media-card')
      await expect(card).toContainText('1 / 4 已解锁')
      await expect(card.getByText('无封面')).toBeVisible()
      await expect(page.getByRole('dialog')).toBeHidden()
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
      await page.evaluate(() => document.fonts.ready)
      await page.screenshot({ path: info.outputPath('steam-games.png'), fullPage: true, animations: 'disabled' })
      await card.focus()
      await page.keyboard.press('Enter')
      await expect(page.getByRole('dialog').getByText('还差 3 项')).toBeVisible()
      await expect(page.getByRole('button', { name: '未解锁', exact: true })).toHaveAttribute('aria-pressed', 'true')
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true)
      await page.screenshot({ path: info.outputPath('achievements.png'), animations: 'disabled' })
    })
  }
}

for (const theme of ['light', 'dark'] as const) {
  for (const width of [1440, 390]) {
    test(`Steam 配置和搜索外观 ${theme} ${width}`, async ({ page }, info) => {
      await page.setViewportSize({ width, height: 1000 })
      await page.emulateMedia({ colorScheme: theme, reducedMotion: 'reduce' })
      await page.addInitScript(theme => localStorage.setItem('learnos-theme', theme), theme)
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
