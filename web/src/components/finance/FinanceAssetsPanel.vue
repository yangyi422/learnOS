<template>
  <section class="finance-assets-panel" aria-label="资产与物品">
    <div class="assets-subtabs" role="tablist" aria-label="资产与物品切换">
      <button type="button" role="tab" :aria-selected="sub === 'assets'" class="assets-subtab" @click="sub = 'assets'">资产快照</button>
      <button type="button" role="tab" :aria-selected="sub === 'value-items'" class="assets-subtab" @click="sub = 'value-items'">物品价值</button>
    </div>
    <AssetArchive v-if="sub === 'assets'" />
    <ValueItemsArchive v-else />
  </section>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import AssetArchive from '@/components/finance/AssetArchive.vue'
import ValueItemsArchive from '@/components/finance/ValueItemsArchive.vue'

const props = defineProps<{ initialSub?: 'assets' | 'value-items' }>()
const sub = ref<'assets' | 'value-items'>(props.initialSub ?? 'assets')
watch(() => props.initialSub, v => { if (v) sub.value = v })
</script>

<style scoped>
.finance-assets-panel { display: flex; flex-direction: column; gap: var(--space-4); }
.assets-subtabs {
  display: inline-flex; align-self: flex-start; gap: 4px; padding: 4px;
  border-radius: var(--radius-pill); background: color-mix(in srgb, var(--color-text) 5%, transparent);
}
.assets-subtab {
  padding: 6px 14px; border: 0; border-radius: var(--radius-pill);
  background: transparent; color: var(--color-text-secondary); font-size: var(--font-meta);
  cursor: pointer; transition: background-color var(--motion-base), color var(--motion-base);
}
.assets-subtab[aria-selected="true"] {
  background: var(--color-surface); color: var(--color-text-primary); font-weight: 600;
}
</style>
