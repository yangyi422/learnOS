<template>
  <section class="current-focus" aria-labelledby="current-focus-title" :aria-busy="pending">
    <div class="current-focus__eyebrow">{{ pending ? '正在读取' : lesson ? '继续学习' : '下一步' }}</div>
    <div class="current-focus__body">
      <div class="current-focus__copy">
        <span class="current-focus__domain">{{ course.name }}</span>
        <h2 id="current-focus-title">
          <span v-if="pending" class="current-focus__placeholder current-focus__placeholder--title" aria-hidden="true" />
          <template v-else>{{ lesson?.lesson.title || course.current_unit || `打开${course.name}的知识结构` }}</template>
        </h2>
        <p v-if="pending" class="current-focus__placeholder current-focus__placeholder--body" aria-hidden="true" />
        <p v-else-if="lesson">{{ lesson.lesson.core_question }}</p>
        <p v-else>{{ course.goal || course.description || '查看领域地图，选择第一个想深入的问题。' }}</p>
        <div class="current-focus__meta">
          <template v-if="pending">
            <span class="current-focus__placeholder current-focus__placeholder--meta" aria-hidden="true" />
          </template>
          <template v-else>
            <span>{{ lesson?.unit.title || '尚无当前学习节点' }}</span>
            <span v-if="course.last_studied_at">最近学习：{{ relativeDate(course.last_studied_at) }}</span>
            <StatusTag v-if="cognitive" :status="cognitive.current_level" />
            <StatusTag v-if="cognitive" :status="cognitive.status" effect="plain" />
          </template>
        </div>
      </div>
      <el-button type="primary" class="current-focus__action" :disabled="pending" :loading="pending" @click="$emit('continue')">
        {{ pending ? '正在读取…' : lesson ? '继续学习' : '打开知识结构' }} <span aria-hidden="true">→</span>
      </el-button>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import StatusTag from '@/components/StatusTag.vue'
import type { CurrentLessonData } from '@/api/learning'
import type { Course } from '@/types/course'
import type { CognitiveLevel, CognitiveStatus } from '@/types/cognitive'

const props = withDefaults(defineProps<{
  course: Course
  lesson: CurrentLessonData | null
  cognitive?: { current_level: CognitiveLevel; status: CognitiveStatus }
  loading?: boolean
}>(), { loading: false })
defineEmits<{ continue: [] }>()

// 只有在还没有任何已确认内容时才显示占位，刷新时保留上一课标题不跳动。
const pending = computed(() => props.loading && !props.lesson)

function relativeDate(value: string): string {
  const date = new Date(value)
  const days = Math.floor((Date.now() - date.getTime()) / 86400000)
  if (days <= 0) return '今天'
  if (days === 1) return '昨天'
  if (days < 7) return `${days} 天前`
  return date.toLocaleDateString('zh-CN', { month: 'short', day: 'numeric' })
}
</script>

<style scoped>
.current-focus__placeholder {
  display: block;
  height: 12px;
  border-radius: 999px;
  background: var(--bg-subtle);
}
.current-focus__placeholder--title { width: min(72%, 340px); height: 22px; margin: 5px 0; }
.current-focus__placeholder--body { width: min(88%, 520px); margin: 12px 0; }
.current-focus__placeholder--meta { width: 168px; }
.current-focus__action { min-width: 152px; }
</style>
