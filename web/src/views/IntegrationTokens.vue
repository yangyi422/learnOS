<template>
  <el-card shadow="never" :aria-labelledby="panel.id">
    <template #header><span :id="panel.id">{{ panel.title }}</span></template>
    <template v-if="kind === 'opds'">
      <p>在阅读器中添加下方目录，用户名填写 <code>learnos</code>，密码填写此处生成的令牌。令牌只读，有效期为 90 天。</p>
      <div class="opds-address">
        <code>{{ catalogURL }}</code>
        <el-button text @click="copy(catalogURL, '目录地址')">复制目录地址</el-button>
      </div>
    </template>
    <p v-else-if="kind === 'ical'">供手机或桌面系统自带日历只读订阅提醒（仅输出克制的「贴心周期提醒」与生日/纪念日，不含任何亲密记录），有效期为 365 天。</p>
    <template v-else-if="kind === 'finance'">
      <p>供 iOS 快捷指令推送截屏 OCR 文本自动解析并写入财务主账本，权限为 <code>finance:sync</code>，有效期为 365 天。</p>
      <div class="opds-address">
        <code>POST {{ financeSyncURL }}</code>
        <el-button text @click="copy(financeSyncURL, '同步接口地址')">复制接口地址</el-button>
      </div>
    </template>
    <template v-else-if="kind === 'finance-widget'">
      <p>供 iOS Scriptable 桌面小组件只读展示本月支出、今日支出与缓存 AI 建议，权限为 <code>finance:read</code>，有效期为 365 天。</p>
      <div class="opds-address">
        <code>GET {{ financeWidgetURL }}</code>
        <el-button text @click="copy(financeWidgetURL, '小组件接口地址')">复制接口地址</el-button>
      </div>
    </template>
    <p v-else>供 LifeOS Media Agent 同步媒体使用，权限为 <code>media:sync</code>，有效期为 90 天。</p>
    <form class="media-token-actions" @submit.prevent="create">
      <el-input v-model="name" maxlength="60" :aria-label="panel.inputLabel" />
      <el-button type="primary" native-type="submit" :loading="creating">创建令牌</el-button>
    </form>
    <el-alert v-if="created" type="success" :closable="false" title="令牌只显示这一次">
      <p>请妥善保存并录入{{ panel.client }}。隐藏、离开或刷新页面后无法再次查看。</p>
      <code class="media-token-secret">{{ createdDisplayValue }}</code>
      <el-button text @click="copy(createdDisplayValue, kind === 'ical' ? '订阅地址' : '令牌')">{{ kind === 'ical' ? '复制订阅地址' : '复制令牌' }}</el-button>
      <el-button text @click="created = null">隐藏令牌</el-button>
    </el-alert>
    <el-empty v-if="!tokens.length" :description="`还没有 ${panel.title}`" :image-size="60" />
    <ul v-else class="media-token-list">
      <li v-for="token in tokens" :key="token.id">
        <strong>{{ token.name }}</strong>
        <code>{{ token.prefix }}…</code>
        <span v-if="token.revoked_at">已撤销</span>
        <template v-else>
          <span>{{ token.expired ? '已过期' : '有效至 ' + new Date(token.expires_at).toLocaleDateString() }}</span>
          <el-button text type="danger" @click="revoke(token)">撤销</el-button>
        </template>
      </li>
    </ul>
  </el-card>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { createAPIToken, revokeAPIToken, type APITokenView } from '@/api/apiTokens'

const props = defineProps<{ kind: 'media' | 'opds' | 'ical' | 'finance' | 'finance-widget'; tokens: APITokenView[] }>()
const emit = defineEmits<{ changed: [] }>()
const panels = {
  media: {
    id: 'media-token-title', title: 'Agent 访问令牌', name: 'LifeOS Media Agent',
    inputLabel: 'Agent 令牌名称', client: ' Media Agent', scope: 'media:sync', days: 90,
    revokeMessage: '撤销后，使用该令牌的 Agent 将无法同步。', revokeTitle: '撤销 Agent 令牌',
  },
  opds: {
    id: 'opds-token-title', title: 'OPDS 访问令牌', name: 'OPDS 阅读器',
    inputLabel: 'OPDS 令牌名称', client: '阅读器', scope: 'bookshelf:read', days: 90,
    revokeMessage: '撤销后，使用该令牌的阅读器将无法访问书库。', revokeTitle: '撤销 OPDS 令牌',
  },
  ical: {
    id: 'ical-token-title', title: '生活日历 iCal 订阅', name: '手机日历订阅',
    inputLabel: '日历订阅名称', client: '手机系统日历', scope: 'calendar:ical', days: 365,
    revokeMessage: '撤销后，订阅该地址的日历客户端将停止同步提醒。', revokeTitle: '撤销日历订阅',
  },
  finance: {
    id: 'finance-token-title', title: '快捷记账同步令牌', name: 'iOS 快捷指令记账',
    inputLabel: '快捷记账令牌名称', client: ' iOS 快捷指令（Authorization: Bearer <令牌>）', scope: 'finance:sync', days: 365,
    revokeMessage: '撤销后，使用该令牌的 iOS 快捷指令将无法推送账单。', revokeTitle: '撤销快捷记账令牌',
  },
  'finance-widget': {
    id: 'finance-widget-token-title', title: '财务小组件只读令牌', name: 'iOS 财务小组件',
    inputLabel: '财务小组件令牌名称', client: ' iOS Scriptable 小组件（Authorization: Bearer <令牌>）', scope: 'finance:read', days: 365,
    revokeMessage: '撤销后，使用该令牌的桌面小组件将无法读取财务摘要。', revokeTitle: '撤销财务小组件令牌',
  },
} as const
const panel = panels[props.kind]
const catalogURL = new URL('/api/v1/library/bookshelf/opds', window.location.origin).href
const financeSyncURL = new URL('/api/v1/finance/sync', window.location.origin).href
const financeWidgetURL = new URL('/api/v1/finance/widget-summary', window.location.origin).href
const name = ref<string>(panel.name)
const creating = ref(false)
const created = ref<{ id: number; token: string } | null>(null)
const createdDisplayValue = computed(() => {
  if (!created.value) return ''
  if (props.kind === 'ical') {
    return new URL(`/api/v1/life/calendar/ical/${created.value.token}/calendar.ics`, window.location.origin).href
  }
  return created.value.token
})

async function create() {
  if (creating.value) return
  creating.value = true
  created.value = null
  try {
    const token = await createAPIToken({ name: name.value.trim() || panel.name, expires_in_days: panel.days, scope: panel.scope })
    created.value = { id: token.id, token: token.token }
    emit('changed')
  } catch {
    ElMessage.error('令牌创建失败')
  } finally {
    creating.value = false
  }
}

async function copy(value: string, label: string) {
  try {
    await navigator.clipboard.writeText(value)
    ElMessage.success(`已复制${label}`)
  } catch {
    ElMessage.error(`复制失败，请手动选择${label}`)
  }
}

async function revoke(token: APITokenView) {
  try {
    await ElMessageBox.confirm(panel.revokeMessage, panel.revokeTitle, {
      type: 'warning', confirmButtonText: '撤销', cancelButtonText: '取消',
    })
  } catch { return }
  try {
    await revokeAPIToken(token.id)
    if (created.value?.id === token.id) created.value = null
    emit('changed')
  } catch {
    ElMessage.error('令牌撤销失败')
  }
}
</script>

<style scoped>
.media-token-actions, .media-token-list li, .opds-address { display: flex; flex-wrap: wrap; align-items: center; gap: 12px; }
.media-token-actions { margin-block: 12px; }
.media-token-actions .el-input { max-width: 260px; }
.media-token-list { list-style: none; padding: 0; }
.media-token-secret, .media-token-list strong, .opds-address { overflow-wrap: anywhere; }
</style>
