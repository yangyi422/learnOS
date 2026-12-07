<template>
  <PageShell class="dashboard-page" variant="wide">
    <PageHeader v-if="!loading && (error || courses.length > 0)" :title="pageTitle" />

    <el-alert v-if="error" :title="error" type="error" show-icon :closable="false"><el-button text @click="loadCourses">重新读取学习空间</el-button></el-alert>
    <div v-if="loading" v-loading="loading" class="dashboard-loading" aria-label="正在读取学习空间" />
    <template v-else-if="!error && courses.length === 0">
      <section class="dashboard-onboarding" aria-labelledby="dashboard-onboarding-title">
        <div class="dashboard-onboarding__mark" aria-hidden="true"><WorkspaceIcon name="courses" /></div>
        <h1 id="dashboard-onboarding-title" tabindex="-1">从一个好奇的问题开始</h1>
        <p>填写想学的主题与目标，系统会自动建立领域结构并直接带你进入第一课。</p>
        <el-button type="primary" @click="router.push('/domains/new')">创建第一个学习领域</el-button>
      </section>
      <p class="dashboard-onboarding__hint">开始学习后，这里会记住你最近学到哪里，并追踪覆盖与掌握进展。</p>
    </template>

    <template v-else-if="courses.length > 0">
      <CurrentFocusPanel v-if="focusCourse" :course="focusCourse" :lesson="focusLesson" :cognitive="focusCognitive" :loading="focusLoading" @continue="continueFocus" />

      <section class="dashboard-section">
        <SectionHeader title="知识世界">
          <template #actions>
            <el-radio-group v-model="viewMode" size="small" aria-label="知识世界视图" class="dashboard-view-switch">
              <el-radio-button value="cards">卡片</el-radio-button>
              <el-radio-button value="list">列表</el-radio-button>
            </el-radio-group>
            <el-button text @click="loadCourses">刷新</el-button>
            <el-button type="primary" @click="router.push('/domains/new')">+ 新建学习领域</el-button>
          </template>
        </SectionHeader>
        <div v-if="viewMode === 'cards'" class="domain-grid dashboard-domain-grid">
          <DomainTile v-for="course in courses" :key="course.id" :course="course" @open="openCourse(course)" @map="openMap(course)" @delete="loadCourses" />
        </div>
        <div v-else class="course-list" aria-label="课程列表">
          <div class="course-list__head" aria-hidden="true">
            <span>领域</span><span>状态</span><span>覆盖 / 掌握</span><span>最近学习</span><span>操作</span>
          </div>
          <div v-for="course in courses" :key="course.id" class="course-list__row">
            <button type="button" class="course-list__name" @click="openCourse(course)">
              <b>{{ course.name }}</b>
              <span>{{ course.current_unit || '尚未开始学习' }}</span>
            </button>
            <span class="course-list__status">{{ statusLabel(course.learning_status) }}</span>
            <span class="course-list__bars">
              <i class="bar bar--coverage"><b :style="{ width: course.coverage_progress + '%' }" /></i>
              <i class="bar bar--mastery"><b :style="{ width: course.mastery_progress + '%' }" /></i>
              <span class="course-list__nums">{{ course.coverage_progress }}% / {{ course.mastery_progress }}%</span>
            </span>
            <span class="course-list__time">{{ course.last_studied_at ? relativeDate(course.last_studied_at) : '—' }}</span>
            <span class="course-list__actions">
              <el-button text @click="openCourse(course)">继续</el-button>
              <el-button text @click="openMap(course)">课程结构</el-button>
            </span>
          </div>
        </div>
      </section>
    </template>
  </PageShell>
</template>

<script setup lang="ts">
import PageShell from '@/components/PageShell.vue'
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import CurrentFocusPanel from '@/components/CurrentFocusPanel.vue'
import DomainTile from '@/components/DomainTile.vue'
import PageHeader from '@/components/PageHeader.vue'
import SectionHeader from '@/components/SectionHeader.vue'
import WorkspaceIcon from '@/components/WorkspaceIcon.vue'
import { listCourses } from '@/api/courses'
import { getCurrentLesson, type CurrentLessonData } from '@/api/learning'
import { getLessonCognitiveState } from '@/api/cognitive'
import type { Course } from '@/types/course'
import type { CognitiveLevel, CognitiveStatus } from '@/types/cognitive'

const courses = ref<Course[]>([])
const loading = ref(true)
const error = ref('')
const focusLesson = ref<CurrentLessonData | null>(null)
const focusCognitive = ref<{ current_level: CognitiveLevel; status: CognitiveStatus } | undefined>()
const focusLoading = ref(false)
let focusRequestID = 0
const router = useRouter()
const route = useRoute()

const viewMode = computed<'cards' | 'list'>({
  get: () => (route.query.view === 'list' ? 'list' : 'cards'),
  set: (value) => { void router.replace({ query: { ...route.query, view: value === 'list' ? 'list' : undefined } }) },
})

function statusLabel(status: Course['learning_status']) {
  return status === 'in_progress' ? '学习中' : status === 'paused' ? '暂停' : status === 'completed' ? '已完成' : '未开始'
}
function relativeDate(value: string) {
  const days = Math.floor((Date.now() - new Date(value).getTime()) / 86400000)
  if (days <= 0) return '今天'
  if (days === 1) return '昨天'
  if (days < 30) return days + ' 天前'
  return new Date(value).toLocaleDateString('zh-CN', { month: 'numeric', day: 'numeric' })
}
const pageTitle = computed(() => {
  if (error.value) return '学习空间'
  return courses.value.some(course => course.current_lesson_id) ? '继续你的学习' : '让学习从这里展开'
})

const focusCourse = computed<Course | null>(() => [...courses.value].sort((left, right) => {
  const lessonDifference = Number(Boolean(right.current_lesson_id)) - Number(Boolean(left.current_lesson_id))
  if (lessonDifference) return lessonDifference
  const leftTime = left.last_studied_at ? new Date(left.last_studied_at).getTime() : 0
  const rightTime = right.last_studied_at ? new Date(right.last_studied_at).getTime() : 0
  return rightTime - leftTime || right.coverage_progress - left.coverage_progress || right.mastery_progress - left.mastery_progress
})[0] ?? null)

async function loadCourses() {
  loading.value = true
  error.value = ''
  try {
    courses.value = await listCourses()
  } catch (reason) {
    error.value = reason instanceof Error ? reason.message : '课程读取失败'
    return
  } finally {
    loading.value = false
  }
  // 焦点卡单独加载：列表先出来，卡片内部用占位避免标题跳动。
  void loadFocus()
}

async function loadFocus() {
  const requestID = ++focusRequestID
  const course = focusCourse.value
  if (!course?.current_lesson_id) {
    focusLesson.value = null
    focusCognitive.value = undefined
    focusLoading.value = false
    return
  }
  focusLoading.value = true
  try {
    const lesson = await getCurrentLesson(course.id)
    const cognitive = await getLessonCognitiveState(course.id, lesson.lesson.id)
    if (requestID !== focusRequestID) return
    focusLesson.value = lesson
    focusCognitive.value = { current_level: cognitive.state.current_level, status: cognitive.state.status }
  } catch {
    if (requestID !== focusRequestID) return
    focusLesson.value = null
    focusCognitive.value = undefined
  } finally {
    if (requestID === focusRequestID) focusLoading.value = false
  }
}

function continueFocus() {
  if (!focusCourse.value) return
  router.push(focusLesson.value ? `/courses/${focusCourse.value.id}/learn` : `/courses/${focusCourse.value.id}/map`)
}

function openCourse(course: Course) { router.push(course.current_lesson_id ? `/courses/${course.id}/learn` : `/courses/${course.id}/map`) }
function openMap(course: Course) { router.push(`/courses/${course.id}/map`) }

onMounted(loadCourses)
</script>

<style scoped>
.dashboard-loading { min-height: 160px; }
.dashboard-onboarding { width: min(100%, 680px); margin: clamp(58px, 11vh, 108px) auto 0; padding: 38px 42px; border: 1px solid var(--color-border); border-radius: 20px; background: var(--color-surface); box-shadow: var(--studio-card-shadow); }
.dashboard-onboarding__mark { display: grid; width: 43px; height: 43px; place-items: center; margin-bottom: 20px; border: 1px solid var(--border-default); border-radius: 9px; background: var(--bg-surface); color: var(--color-primary); }
.dashboard-onboarding__mark svg { width: 22px; height: 22px; }
.dashboard-onboarding h1 { margin: 0; font-size: var(--font-page-title); font-weight: 680; letter-spacing: normal; line-height: 1.3; }
.dashboard-onboarding p { margin: 13px 0 24px; color: var(--text-secondary); font-size: 15px; line-height: 1.7; }
.dashboard-onboarding .el-button { min-height: 40px; padding: 0 18px; }
.dashboard-onboarding__hint { margin: 17px auto 0; color: var(--text-tertiary); font-size: 13px; text-align: center; }
.dashboard-page .dashboard-section { margin-top: 24px; }
.dashboard-page .dashboard-section .section-header { margin-bottom: 13px; }
.dashboard-page .dashboard-section .section-header h2 { font-size: 19px; }
.dashboard-domain-grid { grid-template-columns: repeat(auto-fill, minmax(220px, 270px)); gap: 12px; }
.dashboard-domain-grid :deep(.domain-tile) { min-height: 0; }
.dashboard-domain-grid :deep(.domain-tile h3) { margin: 14px 0 12px; }
.dashboard-domain-grid :deep(.domain-tile p) { margin: 10px 0 8px; }
@media (max-width: 760px) { .dashboard-onboarding { margin-top: 26px; padding: 28px 24px; } .dashboard-domain-grid { grid-template-columns: repeat(auto-fit, minmax(min(100%, 220px), 1fr)); } }

.dashboard-view-switch { margin-right: 8px; }
.course-list { display: grid; gap: 0; border: 1px solid var(--color-border); border-radius: var(--radius-surface); background: var(--color-surface); box-shadow: var(--studio-card-shadow); overflow: hidden; }
.course-list__head, .course-list__row { display: grid; grid-template-columns: minmax(0,1.6fr) 84px minmax(0,1.2fr) 88px 148px; align-items: center; gap: 16px; padding: 12px 18px; }
.course-list__head { font-size: var(--font-meta); letter-spacing: .04em; color: var(--text-tertiary); background: var(--bg-subtle); border-bottom: 1px solid var(--border-default); }
.course-list__row { border-bottom: 1px solid var(--border-default); }
.course-list__row:last-child { border-bottom: 0; }
.course-list__row:hover { background: var(--bg-subtle); }
.course-list__name { display: grid; gap: 3px; padding: 0; border: 0; background: none; text-align: left; font: inherit; color: var(--text-primary); cursor: pointer; }
.course-list__name b { font-weight: 500; font-size: var(--font-card-title); }
.course-list__name span { font-size: var(--font-meta); color: var(--text-tertiary); }
.course-list__status { font-size: var(--font-meta); color: var(--text-secondary); }
.course-list__bars { display: grid; gap: 4px; max-width: 340px; }
.course-list__bars .bar { display: block; height: 4px; border-radius: 999px; background: var(--bg-subtle); overflow: hidden; }
.course-list__bars .bar b { display: block; height: 100%; border-radius: 999px; }
.course-list__bars .bar--coverage b { background: var(--color-primary); }
.course-list__bars .bar--mastery b { background: var(--color-focus, var(--color-primary)); opacity: .55; }
.course-list__nums { font-size: var(--font-caption); color: var(--text-tertiary); }
.course-list__time { font-size: var(--font-meta); color: var(--text-tertiary); }
.course-list__actions { display: flex; gap: 4px; justify-content: flex-end; }
@media (max-width: 900px) {
  .course-list__head { display: none; }
  .course-list__row { grid-template-columns: 1fr auto; gap: 8px 12px; }
  .course-list__bars, .course-list__time { grid-column: 1 / -1; }
  .course-list__actions { justify-content: flex-end; grid-column: 1 / -1; }
}
</style>
