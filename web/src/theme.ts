import { ref } from 'vue'

/**
 * 三套皮肤各自锁定明暗模式：霓虹电路与全息 HUD 只做深色，流体玻璃只做浅色。
 * 它们不是同一套设计语言的深浅两版，所以不再保留独立的明暗偏好与「跟随系统」。
 */
export type SkinId = 'neon' | 'holo' | 'aurora'
export type SkinMode = 'light' | 'dark'

export interface SkinDefinition {
  id: SkinId
  label: string
  description: string
  mode: SkinMode
  /** 浏览器地址栏/状态栏跟随的底色。 */
  themeColor: string
  /** 外观面板上的识别色板（主色 → 状态色）。 */
  swatch: string
}

const SKIN_MAP: Record<SkinId, SkinDefinition> = {
  holo: {
    id: 'holo',
    label: '全息 HUD',
    description: '发丝线框、顶边受光、准星弧与扫描带',
    mode: 'dark',
    themeColor: '#05070a',
    swatch: 'linear-gradient(135deg, #39ffb4, #ffb454)',
  },
  neon: {
    id: 'neon',
    label: '霓虹电路',
    description: '青为结构、品红为状态，电流脉冲走线',
    mode: 'dark',
    themeColor: '#06070b',
    swatch: 'linear-gradient(135deg, #3ef0e0, #ff3d81)',
  },
  aurora: {
    id: 'aurora',
    label: '流体玻璃',
    description: '半透明玻璃、漂移色场与分区色相',
    mode: 'light',
    themeColor: '#f1f3fc',
    swatch: 'linear-gradient(135deg, #2f7df6, #8b5cf6)',
  },
}

export const SKINS: readonly SkinDefinition[] = Object.values(SKIN_MAP)

const DEFAULT_SKIN: SkinId = 'holo'
const storageKey = 'learnos-skin'
/** 皮肤上线前的明暗偏好键；只在没有皮肤偏好时用于一次性迁移。 */
const legacyThemeKey = 'learnos-theme'
const skin = ref<SkinId>(DEFAULT_SKIN)

export function isSkinId(value: unknown): value is SkinId {
  return typeof value === 'string' && Object.prototype.hasOwnProperty.call(SKIN_MAP, value)
}

function savedSkin(): SkinId {
  try {
    const value = window.localStorage.getItem(storageKey)
    if (isSkinId(value)) return value
    // 迁移：旧版只存明暗偏好，按明暗落到最接近的一套皮肤。
    // 不删除旧键——用户显式选过皮肤后新键优先，旧键自然失效。
    const legacy = window.localStorage.getItem(legacyThemeKey)
    if (legacy === 'light') return 'aurora'
    if (legacy === 'dark') return 'holo'
    if (legacy === 'system') return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'holo' : 'aurora'
    return DEFAULT_SKIN
  } catch {
    return DEFAULT_SKIN
  }
}

function applySkin() {
  const root = document.documentElement
  const current = SKIN_MAP[skin.value]
  root.dataset.skin = current.id
  // data-theme 仍然写入：Element Plus 派生、既有 [data-theme='dark'] 规则与
  // index.html 的启动脚本都依赖它，皮肤只是把它锁定成自己的模式。
  root.dataset.theme = current.mode
  root.style.colorScheme = current.mode
  document.querySelector('meta[name="theme-color"]')?.setAttribute('content', current.themeColor)
}

export function initializeTheme() {
  skin.value = savedSkin()
  applySkin()
}

export function useTheme() {
  return { skin }
}

export function setSkin(value: SkinId) {
  if (!isSkinId(value)) return
  skin.value = value
  try { window.localStorage.setItem(storageKey, value) } catch { /* storage may be disabled */ }
  applySkin()
}
