<template>
  <section class="course-archive-panel">
    <div v-if="lifeSource?.eligible || lifeSource?.can_graduate" class="course-archive-panel__bar">
      <p class="course-archive-panel__bar-copy">
        {{ lifeSource?.eligible ? '本课程已完成结业，可将学习成果收录进生活时间线。' : '课程节点均已走完学习流程，可确认结业。' }}
      </p>
      <LifeCaptureButton v-if="lifeSource?.eligible" source-type="course" :source-id="courseId" />
      <el-button v-else-if="lifeSource?.can_graduate" :loading="graduating" @click="graduate">确认课程结业</el-button>
    </div>

    <el-alert v-if="lifeSourceError" :title="lifeSourceError" type="warning" :closable="false"><el-button text @click="loadLifeSource">重试成果状态</el-button></el-alert>
    <el-alert v-if="loadError" :title="loadError" type="error" show-icon :closable="false"><el-button text @click="load">重试读取</el-button></el-alert>
    <AIRequestError v-if="draftError" :message="draftError.message" :retryable="draftError.retryable" :retry="retryDraft" />
    <CoverageSummary v-if="coverage" :metrics="coverage.metrics" />

    <nav class="coverage-tabs" aria-label="课程覆盖与扩充子视图">
      <button type="button" :class="{ 'is-active': activeMode === 'coverage' }" @click="setMode('coverage')">课程覆盖 <span v-if="coverage">{{ coverage.units.length }}</span></button>
      <button type="button" :class="{ 'is-active': activeMode === 'drafts' }" @click="setMode('drafts')">课程扩充草案 <span>{{ drafts.length }}</span></button>
    </nav>

    <section v-if="activeMode === 'coverage'" class="coverage-content">
      <SectionHeader title="知识区域" description="每个区域代表课程蓝图中的一组知识，节点状态表示课程内容是否已经映射。" />
      <div v-loading="loading" class="coverage-panel__body">
        <div v-if="coverage" class="coverage-unit-list"><CoverageUnitSection v-for="unit in coverage.units" :key="unit.unit.id" :unit="unit" /></div>
        <EmptyState v-else-if="!loading && !loadError" title="暂无课程覆盖信息" description="课程蓝图还没有产出可展示的覆盖数据。" />
      </div>
    </section>

    <section v-else class="coverage-content">
      <SectionHeader title="课程扩充草案" description="AI 只能生成待审核草案；确认应用后才会新增正式课程节点。">
        <template #actions><el-button type="primary" :loading="generating" :disabled="!coverage?.metrics.core_missing" @click="generateDraft">生成核心缺口草案 →</el-button></template>
      </SectionHeader>
      <div v-loading="loading" class="coverage-panel__body">
        <EmptyState v-if="loaded && !loadError && !drafts.length" title="暂无课程扩充草案" description="当课程蓝图出现核心缺口时，可以在这里生成待审核草案。" />
        <div v-else-if="drafts.length" class="curriculum-draft-list"><CurriculumDraftRow v-for="item in drafts" :key="item.draft.id" :item="item" :busy="pendingDraftID === item.draft.id" :pending-action="pendingAction" @reject="rejectDraft" @apply="applyDraft" /></div>
      </div>
    </section>
  </section>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { applyCurriculumDraft, createCurriculumDraft, getCurriculumCoverage, listCurriculumDrafts, rejectCurriculumDraft } from '@/api/curriculum'
import { APIRequestError } from '@/api/http'
import LifeCaptureButton from '@/components/life/LifeCaptureButton.vue'
import { getLifeSource, graduateCourse, type LifeSource } from '@/api/life'
import AIRequestError from '@/components/AIRequestError.vue'
import SectionHeader from '@/components/SectionHeader.vue'
import CoverageSummary from '@/components/CoverageSummary.vue'
import CoverageUnitSection from '@/components/CoverageUnitSection.vue'
import CurriculumDraftRow from '@/components/CurriculumDraftRow.vue'
import EmptyState from '@/components/EmptyState.vue'
import type { CurriculumCoverageView, CurriculumDraftView } from '@/types/curriculum'

const props = defineProps<{
  courseId: number
  mode?: 'coverage' | 'drafts'
}>()
const emit = defineEmits<{
  'update:mode': [mode: 'coverage' | 'drafts']
  applied: []
}>()

const activeMode = ref<'coverage' | 'drafts'>(props.mode ?? 'coverage')
watch(() => props.mode, (next) => {
  if (next && next !== activeMode.value) activeMode.value = next
})
function setMode(mode: 'coverage' | 'drafts') {
  activeMode.value = mode
  emit('update:mode', mode)
}

const lifeSource = ref<LifeSource | null>(null)
const graduating = ref(false)
const lifeSourceError = ref('')
const coverage = ref<CurriculumCoverageView | null>(null)
const drafts = ref<CurriculumDraftView[]>([])
const loading = ref(true)
const loaded = ref(false)
const loadError = ref('')
const pendingDraftID = ref(0)
const pendingAction = ref<'reject' | 'apply' | null>(null)
const generating = ref(false)
const draftError = ref<APIRequestError | null>(null)
const retryDraft = () => { void generateDraft() }
let generationPollTimer: number | null = null

async function loadLifeSource() {
  lifeSourceError.value = ''
  try {
    const result = await getLifeSource('course', props.courseId)
    if (result.type === 'course') lifeSource.value = result
  } catch (reason) {
    lifeSource.value = null
    lifeSourceError.value = reason instanceof Error ? reason.message : '成果状态暂时无法读取'
  }
}

async function graduate() {
  if (graduating.value) return
  try {
    await ElMessageBox.confirm('课程内容已完成学习流程（可能包含跳过的课）。结业不会提高掌握度，也不会自动收录生活档案。确认结业？', '确认课程结业', { confirmButtonText: '确认结业', cancelButtonText: '继续学习' })
    graduating.value = true
    await graduateCourse(props.courseId)
    await loadLifeSource()
    ElMessage.success('课程已正式结业')
  } catch (reason) {
    if (reason !== 'cancel' && reason !== 'close') ElMessage.error(reason instanceof Error ? reason.message : '结业失败')
  } finally {
    graduating.value = false
  }
}

function scheduleGenerationPoll() {
  if (generationPollTimer !== null) window.clearTimeout(generationPollTimer)
  if (!drafts.value.some((item) => item.draft.status === 'generating')) return
  generationPollTimer = window.setTimeout(async () => {
    generationPollTimer = null
    await refreshDrafts()
  }, 1500)
}

async function refreshDrafts() {
  try {
    drafts.value = await listCurriculumDrafts(props.courseId)
    scheduleGenerationPoll()
  } catch (error) {
    ElMessage.error(error instanceof Error ? error.message : '加载课程草案失败')
  }
}

async function load() {
  loading.value = true
  loadError.value = ''
  const [coverageResult, draftsResult] = await Promise.allSettled([
    getCurriculumCoverage(props.courseId),
    listCurriculumDrafts(props.courseId),
  ])
  if (coverageResult.status === 'fulfilled') coverage.value = coverageResult.value
  else loadError.value = coverageResult.reason instanceof Error ? coverageResult.reason.message : '加载课程覆盖度失败'
  if (draftsResult.status === 'fulfilled') {
    drafts.value = draftsResult.value
    scheduleGenerationPoll()
  } else if (!loadError.value) {
    loadError.value = draftsResult.reason instanceof Error ? draftsResult.reason.message : '加载课程草案失败'
  }
  loading.value = false
  loaded.value = true
}

async function generateDraft() {
  if (generating.value) return
  generating.value = true
  draftError.value = null
  try {
    drafts.value.unshift(await createCurriculumDraft(props.courseId))
    setMode('drafts')
    ElMessage.success('草案已生成，请审核后确认应用')
  } catch (error) {
    if (error instanceof APIRequestError) {
      draftError.value = error
      if (error.code === 'CURRICULUM_DRAFT_GENERATION_IN_PROGRESS') {
        setMode('drafts')
        await refreshDrafts()
      }
    } else {
      ElMessage.error(error instanceof Error ? error.message : '生成草案失败')
    }
  } finally {
    generating.value = false
  }
}

async function applyDraft(id: number) {
  if (pendingDraftID.value) return
  pendingDraftID.value = id
  pendingAction.value = 'apply'
  try {
    await ElMessageBox.confirm('应用草案只会新增课程节点，不会改变当前课程节点、学习历史或个人认知状态。继续？', '确认课程扩充')
    await applyCurriculumDraft(props.courseId, id)
    void loadLifeSource()
    ElMessage.success('草案已应用')
    await load()
    emit('applied')
  } catch (error) {
    if (error !== 'cancel' && error !== 'close') ElMessage.error(error instanceof Error ? error.message : '应用失败')
  } finally {
    pendingDraftID.value = 0
    pendingAction.value = null
  }
}

async function rejectDraft(id: number) {
  if (pendingDraftID.value) return
  pendingDraftID.value = id
  pendingAction.value = 'reject'
  try {
    await ElMessageBox.confirm('拒绝后这份课程草案会被直接丢弃，无法撤销。确认拒绝这份草案？', '确认拒绝草案', { confirmButtonText: '确认拒绝', cancelButtonText: '取消', type: 'warning' })
    await rejectCurriculumDraft(props.courseId, id)
    ElMessage.success('草案已拒绝')
    await load()
  } catch (error) {
    if (error !== 'cancel' && error !== 'close') ElMessage.error(error instanceof Error ? error.message : '拒绝失败')
  } finally {
    pendingDraftID.value = 0
    pendingAction.value = null
  }
}

defineExpose({ reload: load })

onMounted(() => {
  void load()
  void loadLifeSource()
})
onBeforeUnmount(() => {
  if (generationPollTimer !== null) window.clearTimeout(generationPollTimer)
})
</script>

<style scoped>
.course-archive-panel { display: grid; gap: 18px; }
.coverage-panel__body { min-height: 200px; }
.course-archive-panel__bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
  padding: 14px 18px;
  border: 1px solid var(--color-border);
  border-radius: 16px;
  background: var(--color-surface);
  box-shadow: var(--studio-card-shadow);
}
.course-archive-panel__bar-copy {
  margin: 0;
  font-size: 13.5px;
  color: var(--text-secondary);
}
</style>
