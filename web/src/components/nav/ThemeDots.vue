<template>
  <div class="theme-dots" role="group" aria-label="切换胶片色系主题">
    <button
      v-for="item in THEMES"
      :key="item.id"
      type="button"
      class="theme-dot"
      :class="{ 'is-active': theme === item.id, 'is-dark': item.mode === 'dark' }"
      :style="{ '--dot-canvas': item.swatches[0], '--dot-accent': item.swatches[1] }"
      :aria-label="`切换到${item.label}主题`"
      :aria-pressed="theme === item.id"
      :title="`${item.label} · ${item.description}`"
      @click="setTheme(item.id)"
    />
  </div>
</template>

<script setup lang="ts">
import { THEMES, setTheme, useTheme } from '@/theme'

const { theme } = useTheme()
</script>

<style scoped>
.theme-dots {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 4px 8px;
  border-radius: 999px;
  background: color-mix(in srgb, var(--color-text) 4%, transparent);
}

.theme-dot {
  position: relative;
  width: 16px;
  height: 16px;
  padding: 0;
  border: 0;
  border-radius: 50%;
  cursor: pointer;
  background: radial-gradient(circle at 35% 32%, color-mix(in srgb, var(--dot-accent) 78%, #ffffff) 0%, var(--dot-accent) 68%);
  box-shadow:
    inset 0 0 0 1px color-mix(in srgb, var(--color-text) 16%, transparent),
    0 1px 2px color-mix(in srgb, var(--color-text) 10%, transparent);
  transition:
    transform var(--motion-fast) var(--ease-spring),
    box-shadow var(--motion-fast) ease;
}

.theme-dot.is-dark {
  background: radial-gradient(circle at 38% 35%, var(--dot-accent) 0%, var(--dot-canvas) 66%);
}

.theme-dot:hover {
  transform: scale(1.16);
}

.theme-dot:active {
  transform: scale(.9);
}

.theme-dot.is-active {
  transform: scale(1.12);
  box-shadow:
    0 0 0 2px var(--color-canvas),
    0 0 0 3.5px var(--dot-accent);
}

.theme-dot:focus-visible {
  outline: 2px solid var(--color-focus);
  outline-offset: 3px;
}

@media (prefers-reduced-motion: reduce) {
  .theme-dot {
    transition: none;
  }
  .theme-dot:hover,
  .theme-dot:active,
  .theme-dot.is-active {
    transform: none;
  }
}
</style>
