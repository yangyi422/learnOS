<template>
  <nav ref="navRef" class="home-topnav nav-slider" :aria-label="ariaLabel">
    <span
      class="nav-slider__indicator"
      :class="{ 'is-ready': ready, 'is-visible': visible }"
      :style="indicatorStyle"
      aria-hidden="true"
    />
    <RouterLink
      v-for="item in items"
      :key="item.to"
      :to="item.to"
      class="nav-slider__item"
      :aria-current="activePath === item.to ? 'page' : undefined"
    >
      <WorkspaceIcon :name="item.icon" />
      <span>{{ item.label }}</span>
    </RouterLink>
  </nav>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import WorkspaceIcon from '@/components/WorkspaceIcon.vue'

export interface NavSliderItem {
  to: string
  label: string
  icon: 'home' | 'courses' | 'projects' | 'life' | 'finance' | 'inbox' | 'explore' | 'settings' | 'users'
}

const props = withDefaults(defineProps<{
  items: readonly NavSliderItem[]
  activePath: string
  ariaLabel?: string
}>(), {
  ariaLabel: '主要导航',
})

const navRef = ref<HTMLElement | null>(null)
const left = ref(0)
const width = ref(0)
const visible = ref(false)
const ready = ref(false)

let resizeObserver: ResizeObserver | null = null

const indicatorStyle = computed(() => ({
  transform: `translate3d(${left.value}px, 0, 0)`,
  width: `${width.value}px`,
}))

function measure(enableTransition = false) {
  const nav = navRef.value
  if (!nav) return
  const activeEl = nav.querySelector<HTMLElement>('a[aria-current="page"]')
  if (!activeEl) {
    visible.value = false
    return
  }
  const nextLeft = activeEl.offsetLeft
  const nextWidth = activeEl.offsetWidth
  if (nextWidth <= 0) {
    visible.value = false
    return
  }
  left.value = nextLeft
  width.value = nextWidth
  visible.value = true
  if (enableTransition && !ready.value) {
    requestAnimationFrame(() => {
      ready.value = true
    })
  }
}

watch(
  () => [props.activePath, props.items.length],
  () => {
    void nextTick(() => measure(true))
  },
  { flush: 'post' },
)

onMounted(() => {
  void nextTick(() => measure(true))
  if (typeof ResizeObserver !== 'undefined' && navRef.value) {
    resizeObserver = new ResizeObserver(() => measure(false))
    resizeObserver.observe(navRef.value)
  }
  if (document.fonts && typeof document.fonts.ready?.then === 'function') {
    void document.fonts.ready.then(() => measure(false))
  }
})

onBeforeUnmount(() => {
  resizeObserver?.disconnect()
  resizeObserver = null
})
</script>

<style scoped>
.nav-slider {
  position: relative;
  display: flex;
  align-items: center;
  gap: 2px;
  padding: 3px;
  border-radius: 999px;
  background: color-mix(in srgb, var(--color-text) 4%, transparent);
}

.nav-slider__indicator {
  position: absolute;
  top: 3px;
  bottom: 3px;
  left: 0;
  z-index: 0;
  border-radius: 999px;
  background: var(--home-nav-active);
  box-shadow: var(--home-nav-active-shadow);
  opacity: 0;
  pointer-events: none;
  will-change: transform, width;
}

.nav-slider__indicator.is-visible {
  opacity: 1;
}

.nav-slider__indicator.is-ready {
  transition:
    transform var(--motion-spring) var(--ease-spring),
    width var(--motion-spring) var(--ease-spring),
    opacity var(--motion-fast) ease;
}

.nav-slider__item {
  position: relative;
  z-index: 1;
  display: flex;
  align-items: center;
  gap: 6px;
  flex: none;
  height: 32px;
  padding: 0 13px;
  border-radius: 999px;
  color: var(--home-secondary);
  text-decoration: none;
  font-size: var(--font-meta);
  font-weight: 500;
  transition:
    color var(--motion-fast) ease,
    background-color var(--motion-fast) ease,
    transform var(--motion-fast) var(--ease-spring);
}

.nav-slider__item:not([aria-current='page']):hover {
  color: var(--home-ink);
  background: color-mix(in srgb, var(--color-text) 4%, transparent);
}

.nav-slider__item[aria-current='page'] {
  color: var(--home-nav-active-text);
  background: transparent;
  box-shadow: none;
}

.nav-slider__item:active {
  transform: scale(.96);
}

.nav-slider__item :deep(svg) {
  display: none;
}

@media (max-width: 1399px) {
  .nav-slider__item {
    padding-inline: 11px;
  }
}

@media (min-width: 1180px) and (max-width: 1279px) {
  .nav-slider {
    gap: 1px;
  }
  .nav-slider__item {
    padding-inline: 9px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .nav-slider__indicator.is-ready,
  .nav-slider__item {
    transition: none;
  }
  .nav-slider__item:active {
    transform: none;
  }
}
</style>
