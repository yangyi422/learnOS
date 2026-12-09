import { describe, expect, it } from 'vitest'
import { formatEpisodeCode, formatRuntime, mediaCategoryByRoute, mediaCategoryRoutes, mediaCountLabel, mediaKindBadges, mediaKindName, mediaKindOptions, mediaSortOptions, mediaSources, mediaStatusLabel, mediaSubtitle, recentMediaNames, seasonLabel, sortMediaItems, steamEntrySummary, steamPreviewCovers } from './mediaHub'

describe('media hub kinds', () => {
  it('lists the four media entries in order', () => {
    expect(mediaKindOptions.map(option => option.label)).toEqual(['全部类型', '电子书', '电影', '电视剧', '游戏'])
    expect(mediaKindOptions.map(option => option.value)).toEqual(['all', 'book', 'movie', 'series', 'game'])
    expect(mediaKindBadges.map(option => option.value)).toEqual(['book', 'movie', 'series', 'game'])
  })

  it('resolves display names and falls back to the raw value', () => {
    expect(mediaKindName('book')).toBe('电子书')
    expect(mediaKindName('game')).toBe('游戏')
    expect(mediaKindName('unexpected')).toBe('unexpected')
  })

  it('shows a dash for unknown counts so a failed request never reads as zero items', () => {
    expect(mediaCountLabel(undefined)).toBe('—')
    expect(mediaCountLabel(0)).toBe('0')
    expect(mediaCountLabel(12)).toBe('12')
  })

  it('builds the gallery subtitle from type, source, year and authors', () => {
    expect(mediaSubtitle({ Type: 'book', Source: 'opds', Year: 2021, Authors: ['卡尔·纽波特'] })).toBe('电子书 · opds · 2021 · 卡尔·纽波特')
    expect(mediaSubtitle({ Type: 'movie', Source: 'jellyfin' })).toBe('电影 · jellyfin')
    expect(mediaSubtitle({ Type: 'series', Source: 'jellyfin', Authors: ['甲', '乙', '丙'] })).toBe('电视剧 · jellyfin · 甲、乙')
  })

  it('caps the recent names shown on the library entry card', () => {
    expect(recentMediaNames([{ Title: '深度工作' }, { Title: '沙丘' }, { Title: '第三部' }])).toBe('深度工作、沙丘')
    expect(recentMediaNames([])).toBe('')
  })
})
describe('media categories', () => {
  it('maps each entry card to its category route', () => {
    expect(mediaCategoryRoutes).toEqual({
      book: '/explore/library/media/books',
      movie: '/explore/library/media/movies',
      series: '/explore/library/media/series',
      game: '/explore/library/media/games',
    })
    expect(mediaCategoryByRoute.movies).toBe('movie')
    expect(mediaCategoryByRoute.games).toBeUndefined()
    expect(mediaCategoryByRoute.unknown).toBeUndefined()
  })

  it('labels media sources and the Steam achievements entry', () => {
    expect(mediaSources.book).toBe('EPUB / PDF · OPDS')
    expect(mediaSources.game).toBe('Steam')
    expect(mediaStatusLabel('book')).toBe('已接入')
    expect(mediaStatusLabel('game')).toBe('成就管理')
  })

  it('sorts within the loaded page without mutating the input', () => {
    const rows = [
      { id: 1, Title: '沙丘', Year: 2021 },
      { id: 3, Title: '深度工作', Year: 2016 },
      { id: 2, Title: '没有年份', Year: 0 },
    ]
    expect(sortMediaItems(rows, 'recent').map(row => row.id)).toEqual([3, 2, 1])
    expect(sortMediaItems(rows, 'year').map(row => row.id)).toEqual([1, 3, 2])
    expect(sortMediaItems(rows, 'title').map(row => row.Title)).toEqual(['没有年份', '沙丘', '深度工作'].sort((a, b) => a.localeCompare(b, 'zh-Hans-CN')))
    expect(rows.map(row => row.id)).toEqual([1, 3, 2])
  })
})
describe('steam entry card', () => {
  it('takes the first cover candidate per game and caps the preview', () => {
    const games = [
      { app_id: 1, cover_url: 'https://cdn/1-600x900.jpg', header_url: 'https://cdn/1-header.jpg' },
      { app_id: 2, custom_cover_url: 'https://cdn/2-custom.jpg', cover_url: 'https://cdn/2-600x900.jpg' },
      { app_id: 3 },
    ]
    expect(steamPreviewCovers(games)).toEqual([
      'https://cdn/1-600x900.jpg',
      'https://cdn/2-custom.jpg',
      'https://shared.fastly.steamstatic.com/store_item_assets/steam/apps/3/library_600x900.jpg',
    ])
    expect(steamPreviewCovers(Array.from({ length: 9 }, (_, index) => ({ app_id: index })), 2)).toHaveLength(2)
    expect(steamPreviewCovers([])).toEqual([])
  })

  it('summarises game count and cumulative achievement progress', () => {
    expect(steamEntrySummary([
      { achievement_count: 10, unlocked_count: 4 },
      { achievement_count: 5, unlocked_count: 5 },
    ])).toBe('2 款 · 已解锁 9 / 15')
    expect(steamEntrySummary([{ achievement_count: 0, unlocked_count: 0 }])).toBe('1 款')
    expect(steamEntrySummary([])).toBe('0 款')
  })
})
describe('episode presentation', () => {
  it('formats episode codes with two digits', () => {
    expect(formatEpisodeCode(1, 1)).toBe('S01E01')
    expect(formatEpisodeCode(12, 105)).toBe('S12E105')
    expect(formatEpisodeCode(-1, 3)).toBe('S00E03')
  })

  it('labels seasons, including specials', () => {
    expect(seasonLabel(0)).toBe('特别篇')
    expect(seasonLabel(3)).toBe('第 3 季')
  })

  it('formats runtimes and skips unknown values', () => {
    expect(formatRuntime(undefined)).toBe('')
    expect(formatRuntime(0)).toBe('')
    expect(formatRuntime(45 * 60)).toBe('45 分钟')
    expect(formatRuntime(3600)).toBe('1 小时')
    expect(formatRuntime(96 * 60)).toBe('1 小时 36 分')
  })
})
