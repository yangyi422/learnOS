<template>
  <div class="tilt-holo-stage">
    <component
      :is="tag"
      v-tilt-holo="{ maxTilt, shadowShift, disabled }"
      class="tilt-card"
      v-bind="$attrs"
    >
      <slot />
      <div v-if="$slots.foreground" class="tilt-holo__depth">
        <slot name="foreground" />
      </div>
    </component>
  </div>
</template>

<script setup lang="ts">
import { vTiltHolo } from '@/directives/tiltHolo'

defineOptions({ inheritAttrs: false })

withDefaults(defineProps<{
  tag?: string
  maxTilt?: number
  shadowShift?: number
  disabled?: boolean
}>(), {
  tag: 'article',
  maxTilt: 8,
  shadowShift: 14,
  disabled: false,
})
</script>

<style scoped>
.tilt-card {
  border-radius: var(--radius-surface);
  background: var(--color-surface);
  box-shadow: var(--studio-card-shadow);
}
</style>
