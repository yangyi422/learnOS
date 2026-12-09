<template>
  <button ref="trigger" type="button" class="home-mobile-capture" aria-haspopup="dialog" @click="open">
    <span aria-hidden="true">＋</span>
    快速记录
  </button>

  <dialog ref="dialog" class="home-mobile-capture-dialog" :aria-labelledby="titleID" @cancel.prevent="dismiss" @close="closed">
    <form class="home-mobile-capture-form" @submit.prevent="emit('submit')">
      <header>
        <h2 :id="titleID">快速记录</h2>
        <button type="button" class="home-mobile-capture-close" :disabled="saving" aria-label="关闭快速记录" @click="dismiss">×</button>
      </header>
      <div class="home-mobile-capture-fields">
        <textarea
          ref="input"
          v-model="content"
          rows="3"
          maxlength="10000"
          :readonly="saving"
          aria-label="记录内容"
          placeholder="记下一个想法，或一条链接…"
        />
        <p v-if="error" role="alert">{{ error }}</p>
      </div>
      <footer>
        <el-button type="primary" native-type="submit" :loading="saving" :disabled="saving || !content.trim()">保存到收集箱</el-button>
      </footer>
    </form>
  </dialog>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, useId } from 'vue'

const content = defineModel<string>({ required: true })
const props = defineProps<{ saving: boolean; error: string }>()
const emit = defineEmits<{ submit: []; closed: [] }>()
const trigger = ref<HTMLButtonElement | null>(null)
const dialog = ref<HTMLDialogElement | null>(null)
const input = ref<HTMLTextAreaElement | null>(null)
const titleID = useId()
const phoneWidth = window.matchMedia('(max-width: 700px)')
const viewport = window.visualViewport

function positionInViewport() {
  if (!dialog.value || !viewport) return
  dialog.value.style.setProperty('--capture-viewport-top', `${viewport.offsetTop}px`)
  dialog.value.style.setProperty('--capture-viewport-height', `${viewport.height}px`)
}

function open() {
  const element = dialog.value
  if (!element || element.open) return
  positionInViewport()
  viewport?.addEventListener('resize', positionInViewport)
  viewport?.addEventListener('scroll', positionInViewport)
  element.showModal()
  // Focus inside the tap handler so iOS can open the software keyboard.
  input.value?.focus({ preventScroll: true })
}

function stopPositioning() {
  viewport?.removeEventListener('resize', positionInViewport)
  viewport?.removeEventListener('scroll', positionInViewport)
}

function close() {
  if (dialog.value?.open) dialog.value.close()
}

function dismiss() {
  if (!props.saving) close()
}

function closed() {
  stopPositioning()
  if (phoneWidth.matches) trigger.value?.focus({ preventScroll: true })
  emit('closed')
}

function closeOnWideScreen() {
  if (!phoneWidth.matches) close()
}

onMounted(() => phoneWidth.addEventListener('change', closeOnWideScreen))
onBeforeUnmount(() => {
  stopPositioning()
  phoneWidth.removeEventListener('change', closeOnWideScreen)
})
defineExpose({ close })
</script>

<style scoped>
.home-mobile-capture { display: none; }
.home-mobile-capture-dialog[open] {
  position: fixed;
  inset: var(--capture-viewport-top, 0px) 0 auto;
  display: grid;
  align-items: end;
  width: 100%;
  height: var(--capture-viewport-height, 100dvh);
  max-width: none;
  max-height: none;
  margin: 0;
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--color-text);
  overscroll-behavior: contain;
}
.home-mobile-capture-dialog::backdrop { background: rgb(0 0 0 / 40%); }
.home-mobile-capture-form {
  display: grid;
  grid-template-rows: auto minmax(0, 1fr) auto;
  width: 100%;
  max-height: 100%;
  padding-inline: max(var(--space-4), env(safe-area-inset-left, 0px)) max(var(--space-4), env(safe-area-inset-right, 0px));
  border: 1px solid var(--color-border);
  border-radius: var(--radius-surface) var(--radius-surface) 0 0;
  background: var(--color-surface);
  box-shadow: var(--shadow-modal);
}
.home-mobile-capture-form header { display: flex; align-items: center; justify-content: space-between; gap: var(--space-3); padding-block: var(--space-2) var(--space-1); }
.home-mobile-capture-form h2 { margin: 0; font-family: var(--font-display); font-size: var(--font-section-title); font-weight: 600; }
.home-mobile-capture-close {
  min-width: 44px;
  min-height: 44px;
  border: 0;
  border-radius: var(--radius-pill);
  background: transparent;
  color: var(--color-text-muted);
  font: inherit;
  font-size: 22px;
}
.home-mobile-capture-close:disabled { opacity: .5; }
.home-mobile-capture-fields { min-height: 0; overflow-y: auto; padding: var(--space-1); }
.home-mobile-capture-fields textarea {
  display: block;
  width: 100%;
  padding: var(--space-2) var(--space-3);
  border: 1px solid var(--control-border);
  border-radius: var(--radius-field);
  background: var(--color-surface);
  color: var(--color-text);
  font: inherit;
  font-size: var(--font-body);
  line-height: 1.5;
  resize: none;
}
.home-mobile-capture-fields textarea::placeholder { color: var(--color-text-muted); }
.home-mobile-capture-fields p { margin: var(--space-2) 0 0; color: var(--color-danger); font-size: var(--font-meta); }
.home-mobile-capture-form footer { display: flex; justify-content: end; padding-block: var(--space-2) max(var(--space-3), env(safe-area-inset-bottom, 0px)); }
.home-mobile-capture-form footer :deep(.el-button) { min-height: 44px; }
.home-mobile-capture:focus-visible,
.home-mobile-capture-close:focus-visible,
.home-mobile-capture-fields textarea:focus-visible { outline: 2px solid var(--color-focus); outline-offset: 1px; }

@media (max-width: 700px) {
  .home-mobile-capture {
    position: fixed;
    z-index: 20;
    inset-inline-end: max(var(--space-4), env(safe-area-inset-right, 0px));
    inset-block-end: calc(var(--space-3) + env(safe-area-inset-bottom, 0px));
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    min-height: 44px;
    padding-inline: var(--space-4);
    border: 0;
    border-radius: var(--radius-pill);
    background: var(--color-accent);
    color: var(--button-primary-text);
    box-shadow: var(--shadow-popover);
    font: inherit;
    font-size: var(--font-body);
    font-weight: 600;
    cursor: pointer;
  }
  .home-mobile-capture span { font-size: var(--font-section-title); line-height: 1; }
}
</style>
