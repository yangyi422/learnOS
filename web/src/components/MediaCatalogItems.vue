<template>
  <ul :class="['media-catalog', gallery ? 'media-grid' : 'media-list']" :aria-label="label">
    <li v-for="item in items" :key="item.id">
      <button v-tilt-holo="gallery && !disabled" type="button" :class="gallery ? 'media-card' : 'media-list__row'" :disabled="disabled" @click="emit('open', item.id)">
        <span :class="['media-catalog-cover', gallery ? 'media-cover' : 'media-list__cover']" aria-hidden="true">
          <img v-if="item.cover && !failedCovers.has(item.cover)" :src="item.cover" loading="lazy" decoding="async" referrerpolicy="no-referrer" alt="" @error="failedCovers.add(item.cover)" />
          <span v-else>{{ item.coverLabel || '无封面' }}</span>
        </span>
        <span :class="['media-list__text', { 'tilt-holo__depth': gallery }]">
          <strong :title="item.title">{{ item.title }}</strong>
          <span v-if="item.meta" class="media-card__meta">{{ item.meta }}</span>
          <span v-if="item.status" class="media-card__meta">{{ item.status }}</span>
        </span>
      </button>
    </li>
  </ul>
</template>

<script setup lang="ts">
import { reactive } from 'vue'

defineProps<{
  items: { id: number; title: string; cover?: string; coverLabel?: string; meta?: string; status?: string }[]
  gallery: boolean
  label: string
  disabled?: boolean
}>()

const emit = defineEmits<{ open: [id: number] }>()
const failedCovers = reactive(new Set<string>())
</script>

<style scoped>
.media-catalog {
  list-style: none;
  margin: 0;
  padding: 0;
}
.media-catalog > li { min-width: 0; }
.media-card {
  width: 100%;
  height: 100%;
  align-content: start;
}
.media-catalog-cover {
  position: relative;
  display: grid;
  place-items: center;
  overflow: hidden;
  background: var(--color-surface-subtle);
  color: var(--color-text-secondary);
  font-size: var(--font-meta);
}
.media-catalog-cover img {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  /* 与 .media-cover、Steam 域保持同一套封面比例（2/3 + cover）。 */
  object-fit: cover;
}
.media-list__cover img { object-fit: cover; }
.media-list__cover span { font-size: 10px; }
.media-list__text strong, .media-card__meta {
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  overflow: hidden;
  overflow-wrap: anywhere;
}
.media-list__row:focus-visible { outline: 2px solid var(--color-focus); outline-offset: 2px; }
.media-catalog button:disabled { cursor: default; }
</style>
