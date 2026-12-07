<script setup lang="ts">
import { onErrorCaptured, ref } from 'vue'
import { useRoute } from 'vue-router'
import AppShell from '@/components/AppShell.vue'
import SkinBackdrop from '@/components/ambient/SkinBackdrop.vue'

const route = useRoute()
const messageConfig = { offset: 76 }
const renderError = ref('')

function reload() {
  window.location.reload()
}

// 渲染期异常兜底：没有它时任何渲染错误都是整页白屏且没有恢复入口。
onErrorCaptured((error) => {
  renderError.value = error instanceof Error ? error.message : '页面出现异常'
  return false
})
</script>

<template>
  <SkinBackdrop />
  <el-config-provider :message="messageConfig">
    <div v-if="renderError" class="app-fatal" role="alert">
      <h1>页面出现异常</h1>
      <p>{{ renderError }}</p>
      <div class="app-fatal__actions">
        <el-button type="primary" @click="renderError = ''">重试</el-button>
        <el-button @click="reload">刷新页面</el-button>
      </div>
    </div>
    <RouterView v-else-if="route.path === '/login'" />
    <AppShell v-else />
  </el-config-provider>
</template>

<style scoped>
.app-fatal { max-width: 560px; margin: 16vh auto; padding: 0 24px; text-align: center; }
.app-fatal h1 { margin: 0 0 12px; font-size: var(--font-page-title, 30px); font-weight: 600; }
.app-fatal p { margin: 0 0 20px; color: var(--color-text-secondary); line-height: 1.7; overflow-wrap: anywhere; }
.app-fatal__actions { display: flex; flex-wrap: wrap; gap: 10px; justify-content: center; }
</style>
