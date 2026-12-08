import type { ObjectDirective } from 'vue'

export interface TiltHoloOptions {
  /** 最大倾角（单位 deg），默认 13，即 ±13deg */
  maxTilt?: number
  /** 反向动态投影最大偏移（单位 px），默认 18 */
  shadowShift?: number
  /** 是否禁用倾斜与全息扫光 */
  disabled?: boolean
}

type TiltHoloBindingValue = boolean | TiltHoloOptions | undefined

interface TiltState {
  maxTilt: number
  shadowShift: number
  disabled: boolean
  rafId: number
  pendingEvent: MouseEvent | null
  glareEl: HTMLSpanElement | null
  parentEl: HTMLElement | null
  onMove: (event: MouseEvent) => void
  onLeave: () => void
}

const STATE_KEY = Symbol('tilt-holo-state')
type TiltHost = HTMLElement & { [STATE_KEY]?: TiltState }

function parseOptions(value: TiltHoloBindingValue): { maxTilt: number; shadowShift: number; disabled: boolean } {
  if (value === false) return { maxTilt: 8, shadowShift: 14, disabled: true }
  if (typeof value === 'object' && value !== null) {
    return {
      maxTilt: typeof value.maxTilt === 'number' ? value.maxTilt : 8,
      shadowShift: typeof value.shadowShift === 'number' ? value.shadowShift : 14,
      disabled: Boolean(value.disabled),
    }
  }
  return { maxTilt: 8, shadowShift: 14, disabled: false }
}

function prefersReducedOrCoarse(): boolean {
  if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') return false
  return (
    window.matchMedia('(prefers-reduced-motion: reduce)').matches ||
    window.matchMedia('(hover: none) and (pointer: coarse)').matches
  )
}

function resetStyles(el: HTMLElement) {
  el.classList.remove('is-tilting')
  el.style.setProperty('--tilt-rx', '0deg')
  el.style.setProperty('--tilt-ry', '0deg')
  el.style.setProperty('--tilt-shadow-x', '0px')
  el.style.setProperty('--tilt-shadow-y', '16px')
  el.style.setProperty('--mx', '50%')
  el.style.setProperty('--my', '50%')
  el.style.setProperty('--beam-x', '50%')
  el.style.setProperty('--beam-y', '50%')
}

function mountGlare(el: HTMLElement): HTMLSpanElement {
  const existing = el.querySelector<HTMLSpanElement>(':scope > .tilt-holo__glare')
  if (existing) return existing
  const glare = document.createElement('span')
  glare.className = 'tilt-holo__glare'
  glare.setAttribute('aria-hidden', 'true')
  el.appendChild(glare)
  return glare
}

function attach(el: TiltHost, value: TiltHoloBindingValue) {
  const opts = parseOptions(value)

  const state: TiltState = {
    maxTilt: opts.maxTilt,
    shadowShift: opts.shadowShift,
    disabled: opts.disabled,
    rafId: 0,
    pendingEvent: null,
    glareEl: null,
    parentEl: el.parentElement,
    onMove(event: MouseEvent) {
      if (state.disabled || prefersReducedOrCoarse()) return
      state.pendingEvent = event
      if (state.rafId) return
      state.rafId = window.requestAnimationFrame(() => {
        state.rafId = 0
        const ev = state.pendingEvent
        state.pendingEvent = null
        if (!ev) return
        const rect = el.getBoundingClientRect()
        if (rect.width <= 0 || rect.height <= 0) return

        const px = Math.min(1, Math.max(0, (ev.clientX - rect.left) / rect.width))
        const py = Math.min(1, Math.max(0, (ev.clientY - rect.top) / rect.height))
        const nx = (px - 0.5) * 2
        const ny = (py - 0.5) * 2

        const rx = (-ny * state.maxTilt).toFixed(2)
        const ry = (nx * state.maxTilt).toFixed(2)
        const sx = (-nx * state.shadowShift).toFixed(1)
        const sy = (-ny * state.shadowShift + 16).toFixed(1)

        el.classList.add('is-tilting')
        el.style.setProperty('--tilt-rx', `${rx}deg`)
        el.style.setProperty('--tilt-ry', `${ry}deg`)
        el.style.setProperty('--tilt-shadow-x', `${sx}px`)
        el.style.setProperty('--tilt-shadow-y', `${sy}px`)
        el.style.setProperty('--mx', `${(px * 100).toFixed(1)}%`)
        el.style.setProperty('--my', `${(py * 100).toFixed(1)}%`)
        el.style.setProperty('--beam-x', `${((1 - px) * 100).toFixed(1)}%`)
        el.style.setProperty('--beam-y', `${((1 - py) * 100).toFixed(1)}%`)
      })
    },
    onLeave() {
      if (state.rafId) {
        window.cancelAnimationFrame(state.rafId)
        state.rafId = 0
      }
      state.pendingEvent = null
      resetStyles(el)
    },
  }

  el[STATE_KEY] = state
  syncEnabled(el, state)
  el.addEventListener('mousemove', state.onMove, { passive: true })
  el.addEventListener('mouseleave', state.onLeave, { passive: true })
}

function syncEnabled(el: TiltHost, state: TiltState) {
  if (state.disabled) {
    resetStyles(el)
    el.classList.remove('tilt-holo')
    if (state.glareEl && state.glareEl.parentElement === el) {
      state.glareEl.remove()
      state.glareEl = null
    }
    return
  }
  el.classList.add('tilt-holo')
  if (el.parentElement) {
    state.parentEl = el.parentElement
    el.parentElement.classList.add('tilt-holo-stage')
  }
  state.glareEl = mountGlare(el)
  resetStyles(el)
}

function detach(el: TiltHost) {
  const state = el[STATE_KEY]
  if (!state) return
  if (state.rafId) window.cancelAnimationFrame(state.rafId)
  el.removeEventListener('mousemove', state.onMove)
  el.removeEventListener('mouseleave', state.onLeave)
  resetStyles(el)
  el.classList.remove('tilt-holo')
  if (state.glareEl && state.glareEl.parentElement === el) {
    state.glareEl.remove()
  }
  delete el[STATE_KEY]
}

export const vTiltHolo: ObjectDirective<HTMLElement, TiltHoloBindingValue> = {
  mounted(el, binding) {
    attach(el as TiltHost, binding.value)
  },
  updated(el, binding) {
    const host = el as TiltHost
    const state = host[STATE_KEY]
    if (!state) {
      attach(host, binding.value)
      return
    }
    const opts = parseOptions(binding.value)
    state.maxTilt = opts.maxTilt
    state.shadowShift = opts.shadowShift
    const disabledChanged = state.disabled !== opts.disabled
    state.disabled = opts.disabled
    if (disabledChanged) {
      syncEnabled(host, state)
    } else if (!state.disabled && !state.glareEl) {
      state.glareEl = mountGlare(host)
    }
  },
  unmounted(el) {
    detach(el as TiltHost)
  },
}
