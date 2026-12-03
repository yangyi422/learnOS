<template>
  <span
    :class="['steam-perfect-seal', `steam-perfect-seal--${variant}`]"
    role="img"
    aria-label="100% 达成"
    title="100% 达成"
  >
    <svg viewBox="0 0 24 24" fill="none" aria-hidden="true">
      <path
        class="steam-perfect-seal__rosette"
        d="M12 2.2L14.6 5.7L18.9 5.1L18.3 9.4L21.8 12L18.3 14.6L18.9 18.9L14.6 18.3L12 21.8L9.4 18.3L5.1 18.9L5.7 14.6L2.2 12L5.7 9.4L5.1 5.1L9.4 5.7L12 2.2Z"
        stroke-width="1.2"
        stroke-linejoin="round"
      />
      <circle class="steam-perfect-seal__ring" cx="12" cy="12" r="5.6" stroke-width="1" />
      <path
        class="steam-perfect-seal__core"
        d="M12 7.4L13.35 10.65L16.6 12L13.35 13.35L12 16.6L10.65 13.35L7.4 12L10.65 10.65L12 7.4Z"
      />
    </svg>
  </span>
</template>

<script setup lang="ts">
withDefaults(defineProps<{
  variant?: 'corner' | 'inline'
}>(), {
  variant: 'inline',
})
</script>

<style scoped>
.steam-perfect-seal {
  display: inline-grid;
  place-items: center;
  flex: none;
  border-radius: 999px;
  box-sizing: border-box;
  user-select: none;
}

.steam-perfect-seal--corner {
  width: 28px;
  height: 28px;
  background: rgba(22, 19, 15, 0.88);
  border: 1px solid rgba(238, 201, 124, 0.76);
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.28), inset 0 0 0 1px rgba(255, 236, 190, 0.14);
}
.steam-perfect-seal--corner svg {
  width: 18px;
  height: 18px;
}
.steam-perfect-seal--corner .steam-perfect-seal__rosette {
  fill: rgba(218, 166, 70, 0.24);
  stroke: #f0c978;
}
.steam-perfect-seal--corner .steam-perfect-seal__ring {
  stroke: rgba(246, 218, 158, 0.55);
}
.steam-perfect-seal--corner .steam-perfect-seal__core {
  fill: #fae0a4;
}

.steam-perfect-seal--inline {
  --seal-gold: color-mix(in srgb, var(--color-text) 22%, #d49628 78%);
  width: 24px;
  height: 24px;
  background: color-mix(in srgb, var(--color-surface) 86%, #d89b2b 14%);
  border: 1px solid color-mix(in srgb, var(--color-surface) 42%, #cc8f24 58%);
  box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--color-surface) 50%, transparent);
}
.steam-perfect-seal--inline svg {
  width: 16px;
  height: 16px;
}
.steam-perfect-seal--inline .steam-perfect-seal__rosette {
  fill: rgba(212, 154, 52, 0.2);
  stroke: var(--seal-gold);
}
.steam-perfect-seal--inline .steam-perfect-seal__ring {
  stroke: color-mix(in srgb, var(--seal-gold) 56%, transparent);
}
.steam-perfect-seal--inline .steam-perfect-seal__core {
  fill: var(--seal-gold);
}
</style>
