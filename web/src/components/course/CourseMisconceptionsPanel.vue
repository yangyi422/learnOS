<template>
  <section class="course-misconceptions-panel">
    <el-alert v-if="error" :title="error" type="error" show-icon :closable="false" />
    <div v-loading="showLoading" class="misconception-network">
      <el-card shadow="never">
        <template #header>
          <div class="card-header-row">
            <span>底层思维模式</span>
            <el-button text size="small" :loading="loading" @click="reload">刷新</el-button>
          </div>
        </template>
        <el-empty v-if="network && network.patterns.length === 0" description="尚无经过重复证据或用户确认的稳定模式。一次 AI 评价只会记录为推测。">
          <el-button type="primary" plain @click="router.push(`/courses/${courseId}/learn`)">返回学习对话</el-button>
        </el-empty>
        <div v-else class="pattern-grid">
          <div v-for="pattern in network?.patterns" :key="pattern.key" class="pattern-card">
            <strong>{{ pattern.name }}</strong>
            <small>{{ pattern.key }}</small>
            <span>活跃 {{ pattern.active_count }} · 已修正 {{ pattern.resolved_count }}</span>
          </div>
        </div>
      </el-card>

      <el-card shadow="never">
        <template #header>具体误区与事件</template>
        <el-empty v-if="network && network.misconceptions.length === 0" description="完成回答后，AI 可能提出误区线索；你可以确认、纠正或忽略。">
          <el-button type="primary" plain @click="router.push(`/courses/${courseId}/learn`)">返回学习对话</el-button>
        </el-empty>
        <div v-for="item in network?.misconceptions" :key="item.id" class="misconception-network-item">
          <div class="card-header-row">
            <strong>{{ item.lesson_title }}</strong>
            <div>
              <el-tag :type="misconceptionReviewTagType(item.review_status)">{{ misconceptionReviewText(item.review_status, item.occurrence_count) }}</el-tag>
              <el-tag v-if="item.stable_pattern_evidence" type="warning" effect="plain">重复证据</el-tag>
              <el-tag v-if="item.status === 'resolved'" type="success">已修正</el-tag>
            </div>
          </div>
          <p><strong>原理解：</strong>{{ item.original_understanding }}</p>
          <p><strong>正确理解：</strong>{{ item.correct_understanding }}</p>
          <p v-if="item.boundary_notes"><strong>边界：</strong>{{ item.boundary_notes }}</p>
          <p class="muted-text">AI 观察 {{ item.occurrence_count }} 次 · 模式线索：{{ item.pattern_keys.join('、') || '未标注' }}</p>
          <p v-if="!item.stable_pattern_evidence" class="muted-text">当前证据不足以认定为稳定的底层思维模式。</p>
          <div class="event-list">
            <div v-for="event in item.events" :key="event.id" class="misconception-event">
              <span>{{ misconceptionEventText(event.event_type) }} · {{ formatTime(event.created_at) }}：{{ event.notes }}</span>
              <blockquote v-if="event.user_answer">依据回答：{{ event.user_answer }}</blockquote>
            </div>
          </div>
          <div v-if="item.review_status === 'ai_inferred'" class="exploration-actions">
            <el-button size="small" type="primary" plain @click="review(item.id, 'confirm')">确认推测</el-button>
            <el-button size="small" @click="openCorrection(item.id)">纠正推测</el-button>
            <el-button size="small" text @click="review(item.id, 'ignore')">忽略</el-button>
          </div>
          <el-button v-if="item.status === 'active'" size="small" plain @click="router.push(`/courses/${courseId}/learn`)" title="回到当前课程节点进行针对性重新测试">去验证修正</el-button>
        </div>
      </el-card>
    </div>

    <el-dialog v-model="correctionOpen" title="纠正推测" width="min(92vw, 480px)" :close-on-click-modal="false" @closed="resetCorrection">
      <p class="muted-text">写下你认为更准确的理解或需要纠正之处。提交后这条推测会标记为「用户已纠正」，取消不会产生任何改动。</p>
      <el-input v-model="correctionNote" type="textarea" :rows="5" maxlength="1000" show-word-limit :disabled="correctionSubmitting" placeholder="例如：结论只在小样本下成立，边界在于……" />
      <template #footer>
        <el-button :disabled="correctionSubmitting" @click="correctionOpen = false">取消</el-button>
        <el-button type="primary" :loading="correctionSubmitting" :disabled="correctionSubmitting || !correctionNote.trim()" @click="submitCorrection">提交纠正</el-button>
      </template>
    </el-dialog>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { getMisconceptionNetwork, reviewMisconception } from '@/api/misconceptions'
import { useAsyncResource } from '@/composables/useAsyncResource'
import { misconceptionEventText, misconceptionReviewTagType, misconceptionReviewText } from '@/utils/knowledgeNodeType'

const props = defineProps<{ courseId: number }>()
const router = useRouter()
const { data: network, loading, loaded, error: loadError, reload } = useAsyncResource((signal) => getMisconceptionNetwork(props.courseId, signal))
const actionError = ref('')
const error = computed(() => actionError.value || loadError.value)
const showLoading = computed(() => loading.value || (!loaded.value && !loadError.value))

const correctionOpen = ref(false)
const correctionTargetID = ref(0)
const correctionNote = ref('')
const correctionSubmitting = ref(false)

async function review(id: number, action: 'confirm' | 'correct' | 'ignore', note = ''): Promise<boolean> {
  actionError.value = ''
  try {
    await reviewMisconception(props.courseId, id, action, note)
    await reload()
    return true
  } catch (reason) {
    actionError.value = reason instanceof Error ? reason.message : '误区审阅失败'
    return false
  }
}

function openCorrection(id: number) {
  correctionTargetID.value = id
  correctionNote.value = ''
  correctionOpen.value = true
}

function resetCorrection() {
  correctionTargetID.value = 0
  correctionNote.value = ''
}

async function submitCorrection() {
  const id = correctionTargetID.value
  const note = correctionNote.value.trim()
  if (!id || !note || correctionSubmitting.value) return
  correctionSubmitting.value = true
  try {
    if (await review(id, 'correct', note)) correctionOpen.value = false
  } finally {
    correctionSubmitting.value = false
  }
}

function formatTime(value: string): string {
  return new Date(value).toLocaleString('zh-CN')
}

onMounted(() => {
  void reload()
})
</script>

<style scoped>
.misconception-network { min-height: 320px; }
</style>
