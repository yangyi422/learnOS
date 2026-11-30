<template>
  <main class="login-page">
    <div class="login-ambient" aria-hidden="true"><HomeLightField /></div>
    <el-card class="login-card" shadow="never">
      <p class="eyebrow">LearnOS</p>
      <h1>登录你的学习空间</h1>
      <p class="muted">登录后只能访问属于自己的课程与学习记录。</p>
      <el-alert v-if="error" :title="error" type="error" show-icon :closable="false" />
      <el-form label-position="top" @submit.prevent="submit">
        <el-form-item label="用户名"><el-input v-model="username" autocomplete="username" /></el-form-item>
        <el-form-item label="密码"><el-input v-model="password" type="password" show-password autocomplete="current-password" /></el-form-item>
        <el-button type="primary" native-type="submit" :loading="loading" style="width:100%">登录</el-button>
      </el-form>
    </el-card>
  </main>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import HomeLightField from '@/components/HomeLightField.vue'
import { useRouter } from 'vue-router'
import { login } from '@/api/auth'

const router = useRouter()
const username = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

async function submit() {
  if (loading.value) return
  error.value = ''
  loading.value = true
  try { await login(username.value, password.value); await router.replace('/') }
  catch (reason) { error.value = reason instanceof Error ? reason.message : '登录失败' }
  finally { loading.value = false }
}
</script>

<style scoped>
.login-page { min-height: 100vh; display: grid; place-items: center; padding: 32px 20px; isolation: isolate; background: var(--color-canvas); color: var(--text-primary); }
.login-ambient { position: fixed; inset: 0; z-index: -1; pointer-events: none; }
.login-card { position: relative; width: min(100%, 420px); padding: 20px; border: 1px solid var(--color-border); border-radius: 20px; background: var(--color-surface); box-shadow: var(--studio-card-shadow); }
.login-card .eyebrow { display: inline-flex; align-items: center; margin: 0 0 14px; padding: 3px 10px; border-radius: 999px; background: var(--steep-peach); color: var(--steep-sienna); font-size: 11.5px; font-weight: 600; letter-spacing: .04em; }
.login-card h1 { font-size: 28px; font-family: var(--font-ui); font-weight: 600; line-height: 1.25; letter-spacing: -.025em; margin: 0 0 10px; }
.login-card .muted { margin: 0 0 24px; color: var(--text-secondary); }
.login-card .el-alert { margin-bottom: 18px; }
</style>
