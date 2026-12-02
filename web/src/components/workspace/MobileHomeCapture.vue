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
  color: var(--home-ink);
  overscroll-behavior: contain;
}
.home-mobile-capture-dialog::backdrop { background: rgb(0 0 0 / 40%); }
.home-mobile-capture-form {
  display: grid;
  grid-template-rows: auto minmax(0, 1fr) auto;
  width: 100%;
  max-height: 100%;
  padding-inline: max(16px, env(safe-area-inset-left, 0px)) max(16px, env(safe-area-inset-right, 0px));
  border: 1px solid var(--home-card-border);
  border-radius: var(--radius-surface) var(--radius-surface) 0 0;
  background: var(--home-card-bg);
  box-shadow: var(--shadow-modal);
}
.home-mobile-capture-form header { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding-block: 8px 4px; }
.home-mobile-capture-form h2 { margin: 0; font-size: 17px; font-weight: 600; }
.home-mobile-capture-close {
  min-width: 44px;
  min-height: 44px;
  border: 0;
  border-radius: var(--radius-pill);
  background: transparent;
  color: var(--home-muted);
  font: inherit;
  font-size: 22px;
}
.home-mobile-capture-close:disabled { opacity: .5; }
.home-mobile-capture-fields { min-height: 0; overflow-y: auto; padding: 3px; }
.home-mobile-capture-fields textarea {
  display: block;
  width: 100%;
  padding: 10px 12px;
  border: 1px solid var(--control-border);
  border-radius: var(--radius-field);
  background: var(--home-card-bg);
  color: var(--home-ink);
  font: inherit;
  font-size: 16px;
  line-height: 1.5;
  resize: none;
}
.home-mobile-capture-fields textarea::placeholder { color: var(--home-muted); }
.home-mobile-capture-fields p { margin: 8px 0 0; color: var(--color-danger); font-size: 13px; }
.home-mobile-capture-form footer { display: flex; justify-content: end; padding-block: 10px max(12px, env(safe-area-inset-bottom, 0px)); }
.home-mobile-capture-form footer :deep(.el-button) { min-height: 44px; }
.home-mobile-capture:focus-visible,
.home-mobile-capture-close:focus-visible,
.home-mobile-capture-fields textarea:focus-visible { outline: 2px solid var(--home-link); outline-offset: 1px; }

@media (max-width: 700px) {
  .home-mobile-capture {
    position: fixed;
    z-index: 20;
    inset-inline-end: max(16px, env(safe-area-inset-right, 0px));
    inset-block-end: calc(12px + env(safe-area-inset-bottom, 0px));
    display: inline-flex;
    align-items: center;
    gap: 6px;
    min-height: 44px;
    padding-inline: 14px;
    border: 1px solid transparent;
    border-radius: var(--radius-pill);
    background: var(--home-primary);
    color: var(--home-primary-text);
    box-shadow: var(--home-card-shadow);
    font: inherit;
    font-size: 14px;
    font-weight: 600;
    cursor: pointer;
  }
  .home-mobile-capture span { font-size: 18px; line-height: 1; }
}
</style>
