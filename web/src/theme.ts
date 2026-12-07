import { ref } from 'vue'

/**
 * 5 套实体胶片色系。它们是同一套设计语言（森系胶片 · 实体手账风）的换色，
 * 不是「明暗两版」：4 套浅色 + 1 套深色（复古暗房）。
 * 色值只写在 src/theme.css 的 :root[data-theme='...'] 里，这里只管 id 与元数据。
 */
export type ThemeId = 'botanical' | 'terracotta' | 'nordic' | 'plum' | 'darkroom'
export type ThemeMode = 'light' | 'dark'

export interface ThemeDefinition {
  id: ThemeId
  label: string
  description: string
  mode: ThemeMode
  /** 浏览器地址栏/状态栏跟随的画布底色。 */
  themeColor: string
  /** 主题圆点：画布 / 强调色 / 辅助点缀。 */
  swatches: readonly [string, string, string]
}

const THEME_MAP: Record<ThemeId, ThemeDefinition> = {
  botanical: {
    id: 'botanical',
    label: '森系棉纸',
    description: '暖白棉纸、森林墨绿与暖陶土点缀',
    mode: 'light',
    themeColor: '#F4F1EA',
    swatches: ['#F4F1EA', '#2E4A3B', '#B85D43'],
  },
  terracotta: {
    id: 'terracotta',
    label: '京都暖陶',
    description: '陶土红棕与墨绿点缀',
    mode: 'light',
    themeColor: '#F5EFE8',
    swatches: ['#F5EFE8', '#A84A32', '#2E4A3B'],
  },
  nordic: {
    id: 'nordic',
    label: '北欧雾蓝',
    description: '冷雾蓝灰与暖陶土点缀',
    mode: 'light',
    themeColor: '#EEF2F5',
    swatches: ['#EEF2F5', '#3B5B76', '#B85D43'],
  },
  plum: {
    id: 'plum',
    label: '烟雨梅墨',
    description: '梅墨紫与暖陶土点缀',
    mode: 'light',
    themeColor: '#F3EFF2',
    swatches: ['#F3EFF2', '#6B435B', '#B85D43'],
  },
  darkroom: {
    id: 'darkroom',
    label: '复古暗房',
    description: '深色暗房、暖琥珀金与苔绿点缀',
    mode: 'dark',
    themeColor: '#141513',
    swatches: ['#141513', '#C89B6E', '#7FA08A'],
  },
}

export const THEMES: readonly ThemeDefinition[] = Object.values(THEME_MAP)

export const DEFAULT_THEME: ThemeId = 'botanical'
/**
 * 全新键：旧版皮肤轴（learnos-skin）与明暗偏好（learnos-theme）一律忽略，
 * 不做迁移——两套设计语言不可互换，硬映射只会得到半新半旧的界面。
 */
const storageKey = 'learnos-film-theme'
const theme = ref<ThemeId>(DEFAULT_THEME)

export function isThemeId(value: unknown): value is ThemeId {
  return typeof value === 'string' && Object.prototype.hasOwnProperty.call(THEME_MAP, value)
}

function savedTheme(): ThemeId {
  try {
    const value = window.localStorage.getItem(storageKey)
    return isThemeId(value) ? value : DEFAULT_THEME
  } catch {
    return DEFAULT_THEME
  }
}

function applyTheme() {
  const root = document.documentElement
  const current = THEME_MAP[theme.value]
  root.dataset.theme = current.id
  root.style.colorScheme = current.mode
  document.querySelector('meta[name="theme-color"]')?.setAttribute('content', current.themeColor)
}

export function initializeTheme() {
  theme.value = savedTheme()
  applyTheme()
  // 多标签页同步：另一个标签页换主题时这里跟着换。
  window.addEventListener('storage', event => {
    if (event.key !== storageKey && event.key !== null) return
    theme.value = savedTheme()
    applyTheme()
  })
}

export function useTheme() {
  return { theme }
}

export function setTheme(value: ThemeId) {
  if (!isThemeId(value)) return
  theme.value = value
  try { window.localStorage.setItem(storageKey, value) } catch { /* storage may be disabled */ }
  applyTheme()
}
