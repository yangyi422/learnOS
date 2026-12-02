<template>
  <PageShell class="domain-init-page" variant="standard">
    <PageHeader eyebrow="新建学习领域" title="创建学习领域" description="填写主题与学习目标后，系统会自动建立领域结构、准备起步课程并直接进入第一课。">
      <template #actions><el-button text @click="router.push('/learn')">返回学习空间</el-button></template>
    </PageHeader>

    <AIRequestError v-if="requestError && requestError.code !== 'DOMAIN_ALREADY_EXISTS'" :message="requestError.message" :retryable="requestError.retryable" :retry="resumePipeline" />
    <el-card v-if="requestError?.code === 'DOMAIN_ALREADY_EXISTS'" shadow="never" class="duplicate-domain-card">
      <h3>这个学习领域已经存在。</h3>
      <p class="muted">可以直接进入已有课程继续学习，或修改名称创建其他领域。</p>
      <div class="actions">
        <el-button type="primary" @click="enterExistingCourse">进入已有课程</el-button>
        <el-button @click="router.push('/learn?view=list')">返回课程列表</el-button>
      </div>
    </el-card>
    <el-alert v-if="error" :title="error" type="error" show-icon :closable="false" class="domain-init-alert" />

    <el-card v-if="!view && !loading" shadow="never" class="form-card">
      <el-form label-position="top" @submit.prevent="startOneClickCreate">
        <el-form-item label="领域名称" required>
          <el-input
            v-model="form.domain_name"
            maxlength="50"
            show-word-limit
            placeholder="例如：营养学、摄影、统计学"
            :aria-invalid="Boolean(fieldErrors.domain_name)"
            :aria-describedby="fieldErrors.domain_name ? 'domain-name-error' : undefined"
            @blur="validateField('domain_name')"
            @input="validateIfTouched('domain_name')"
          />
          <p v-if="fieldErrors.domain_name" id="domain-name-error" class="field-error" role="alert">{{ fieldErrors.domain_name }}</p>
        </el-form-item>
        <el-form-item label="为什么想学" required>
          <el-input
            v-model="form.learning_goal"
            type="textarea"
            :rows="4"
            maxlength="4000"
            show-word-limit
            placeholder="例如：改善日常饮食，并系统理解营养学基础"
            :aria-invalid="Boolean(fieldErrors.learning_goal)"
            :aria-describedby="fieldErrors.learning_goal ? 'learning-goal-error' : undefined"
            @blur="validateField('learning_goal')"
            @input="validateIfTouched('learning_goal')"
          />
          <p v-if="fieldErrors.learning_goal" id="learning-goal-error" class="field-error" role="alert">{{ fieldErrors.learning_goal }}</p>
        </el-form-item>
        <el-form-item label="期望深度" required>
          <el-radio-group v-model="form.target_depth" :aria-invalid="Boolean(fieldErrors.target_depth)" :aria-describedby="fieldErrors.target_depth ? 'target-depth-error' : undefined" @change="validateField('target_depth')">
            <el-radio-button value="overview" label="overview">快速了解</el-radio-button>
            <el-radio-button value="foundation" label="foundation">基础入门</el-radio-button>
            <el-radio-button value="systematic" label="systematic">系统学习</el-radio-button>
          </el-radio-group>
          <p v-if="fieldErrors.target_depth" id="target-depth-error" class="field-error" role="alert">{{ fieldErrors.target_depth }}</p>
        </el-form-item>
        <el-button type="primary" native-type="submit" :loading="loading" :disabled="loading">
          创建并开始第一课
        </el-button>
      </el-form>
    </el-card>

    <el-card v-else shadow="never" class="progress-card">
      <div class="progress-head">
        <div>
          <span class="progress-eyebrow">{{ loading ? '正在自动构建课程' : '已保存构建进度' }}</span>
          <h2>{{ view?.skeleton?.course.name || view?.draft.domain_name || form.domain_name }}</h2>
          <p class="muted">{{ activeStepLabel }}</p>
        </div>
        <el-tag v-if="loading" effect="plain">生成中…</el-tag>
        <el-tag v-else type="warning" effect="plain">等待继续</el-tag>
      </div>

      <ol class="stage-steps" aria-label="创建学习领域进度">
        <li v-for="step in steps" :key="step.index" :class="`is-${step.state}`">
          <span class="stage-steps__badge">{{ step.state === 'done' ? '✓' : step.index }}</span>
          <div class="stage-steps__body">
            <strong>{{ step.title }}</strong>
            <small>{{ step.detail }}</small>
          </div>
        </li>
      </ol>

      <div v-if="!loading && view" class="actions">
        <el-button type="primary" @click="resumePipeline">从当前进度继续</el-button>
        <el-button @click="resetDraft">重新填写其他主题</el-button>
      </div>
    </el-card>
  </PageShell>
</template>

<script setup lang="ts">
import PageShell from '@/components/PageShell.vue'
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { APIRequestError } from '@/api/http'
import AIRequestError from '@/components/AIRequestError.vue'
import PageHeader from '@/components/PageHeader.vue'
import { listCourses } from '@/api/courses'
import { applyDomainDraft, createDomainDraft, expandStarter, generateInitialWorld, getDomainDraft } from '@/api/domainInitialization'
import type { Course } from '@/types/course'
import type { DomainInitializationView } from '@/types/domainInitialization'
import { normalizeDomainForm, validateDomainForm, type DomainFormErrors, type DomainFormField } from '@/utils/domainForm'

const router = useRouter()
const view = ref<DomainInitializationView | null>(null)
const loading = ref(false)
const currentStage = ref<1 | 2 | 3 | 4>(1)
const error = ref('')
const requestError = ref<APIRequestError | null>(null)
const existingCourseID = ref<number | null>(null)
const form = ref({ domain_name: '', learning_goal: '', target_depth: 'systematic' as 'overview' | 'foundation' | 'systematic' })
const fieldErrors = reactive<DomainFormErrors>({})
const touched = reactive<Record<DomainFormField, boolean>>({ domain_name: false, learning_goal: false, target_depth: false })
const recoverDraftKey = 'learnos:active-domain-draft'
let disposed = false

const starterTitles = computed(() => {
  const keys = pickStarterUnitKeys(view.value)
  return keys.map((key) => view.value?.skeleton?.blueprint.units.find((unit) => unit.key === key)?.title ?? key)
})

const activeStepLabel = computed(() => {
  if (!loading.value) return '上一次生成在中途暂停，可直接从已完成阶段继续，无需重头等待。'
  if (currentStage.value === 1) return '正在梳理学科核心脉络与知识地图（约需 30–60 秒）…'
  if (currentStage.value === 2) return `正在展开推荐起步区域（${starterTitles.value.join('、') || '核心单元'}）…`
  if (currentStage.value === 3) return '正在准备第一批正式课程节点与引导问题…'
  return '正在创建课程并准备进入第一课…'
})

const steps = computed(() => {
  const hasSkeleton = Boolean(view.value?.skeleton)
  const hasStarter = Boolean(view.value?.starter_blueprint)
  const hasWorld = Boolean(view.value?.initial_world)
  const stateOf = (index: 1 | 2 | 3 | 4, completed: boolean): 'done' | 'active' | 'pending' => {
    if (completed) return 'done'
    if (loading.value && currentStage.value === index) return 'active'
    return 'pending'
  }
  return [
    {
      index: 1,
      title: '建立领域知识地图',
      detail: hasSkeleton ? `已划分 ${view.value?.skeleton?.blueprint.units.length ?? 0} 个知识区域` : '根据学习目标规划核心与进阶知识区域',
      state: stateOf(1, hasSkeleton),
    },
    {
      index: 2,
      title: '展开推荐起步区域',
      detail: hasStarter ? `已展开：${starterTitles.value.join('、')}` : '自动选取最适合入门的 1–2 个核心区域细化章节',
      state: stateOf(2, hasStarter),
    },
    {
      index: 3,
      title: '生成第一批课程内容',
      detail: hasWorld ? `已准备 ${view.value?.initial_world?.initial_lessons.length ?? 0} 节起步课` : '生成首批课程要点、核心问题与理解目标',
      state: stateOf(3, hasWorld),
    },
    {
      index: 4,
      title: '落库并直达第一课',
      detail: '写入正式课程结构并直接开始第一课对话学习',
      state: stateOf(4, view.value?.draft.status === 'applied'),
    },
  ]
})

function pickStarterUnitKeys(current: DomainInitializationView | null): string[] {
  const recommended = (current?.skeleton?.recommended_starter_unit_keys ?? []).filter(Boolean).slice(0, 2)
  if (recommended.length > 0) return recommended
  return (current?.skeleton?.blueprint.units ?? []).slice(0, 2).map((unit) => unit.key)
}

function clearError() {
  error.value = ''
  requestError.value = null
  existingCourseID.value = null
}

function normalizedDomainName(value: string) {
  return value.trim().toLowerCase()
}

async function findExistingCourse() {
  try {
    const courses: Course[] = await listCourses()
    const match = courses.find((course) => normalizedDomainName(course.name) === normalizedDomainName(form.value.domain_name))
    existingCourseID.value = match?.id ?? null
  } catch {
    existingCourseID.value = null
  }
}

function validateField(field: DomainFormField) {
  touched[field] = true
  fieldErrors[field] = validateDomainForm(form.value)[field]
}
function validateIfTouched(field: DomainFormField) {
  if (touched[field]) validateField(field)
}
function validateCreateForm() {
  const errors = validateDomainForm(form.value)
  const fields: DomainFormField[] = ['domain_name', 'learning_goal', 'target_depth']
  for (const field of fields) {
    touched[field] = true
    fieldErrors[field] = errors[field]
  }
  return fields.every((field) => !errors[field])
}

function persistDraft(next: DomainInitializationView): DomainInitializationView {
  view.value = next
  if (next.draft.status !== 'applied') {
    window.localStorage.setItem(recoverDraftKey, String(next.draft.id))
  }
  return next
}

async function runPipeline() {
  if (loading.value) return
  loading.value = true
  clearError()
  try {
    let current = view.value
    if (!current) {
      currentStage.value = 1
      const payload = normalizeDomainForm(form.value)
      current = persistDraft(await createDomainDraft(payload))
      if (disposed) return
    }
    if (!current.starter_blueprint) {
      currentStage.value = 2
      const keys = pickStarterUnitKeys(current)
      current = persistDraft(await expandStarter(current.draft.id, keys))
      if (disposed) return
    }
    if (!current.initial_world) {
      currentStage.value = 3
      current = persistDraft(await generateInitialWorld(current.draft.id))
      if (disposed) return
    }
    currentStage.value = 4
    const applied = await applyDomainDraft(current.draft.id)
    if (disposed) return
    view.value = applied
    window.localStorage.removeItem(recoverDraftKey)
    const courseID = applied.draft.applied_course_id
    ElMessage.success(`“${applied.draft.domain_name}”已创建，开始第一课`)
    await router.push(courseID ? `/courses/${courseID}/learn` : '/learn')
  } catch (reason) {
    if (disposed) return
    if (reason instanceof APIRequestError) {
      requestError.value = reason
      if (reason.code === 'DOMAIN_ALREADY_EXISTS') await findExistingCourse()
    } else {
      error.value = reason instanceof Error ? reason.message : '创建学习领域失败，可点击继续重试'
    }
  } finally {
    if (!disposed) loading.value = false
  }
}

async function startOneClickCreate() {
  if (loading.value || !validateCreateForm()) return
  await runPipeline()
}

function resumePipeline() {
  if (!view.value && !validateCreateForm()) return
  void runPipeline()
}

function resetDraft() {
  window.localStorage.removeItem(recoverDraftKey)
  view.value = null
  clearError()
}

function enterExistingCourse() {
  void router.push(existingCourseID.value ? `/courses/${existingCourseID.value}/learn` : '/learn')
}

onMounted(async () => {
  const draftID = Number(window.localStorage.getItem(recoverDraftKey))
  if (!Number.isInteger(draftID) || draftID <= 0) return
  try {
    const recovered = await getDomainDraft(draftID)
    if (recovered.draft.status === 'applied' || recovered.draft.status === 'rejected') {
      window.localStorage.removeItem(recoverDraftKey)
    } else {
      view.value = recovered
    }
  } catch {
    window.localStorage.removeItem(recoverDraftKey)
  }
})

onBeforeUnmount(() => {
  disposed = true
})
</script>

<style scoped>
.form-card,
.progress-card,
.duplicate-domain-card,
.domain-init-alert {
  max-width: 680px;
  margin-inline: auto;
}
.duplicate-domain-card,
.domain-init-alert {
  margin-bottom: 18px;
}
.duplicate-domain-card h3 { margin: 0 0 8px; }
.progress-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 22px;
}
.progress-eyebrow {
  display: block;
  font-size: 12px;
  font-weight: 600;
  letter-spacing: .04em;
  color: var(--text-tertiary);
  margin-bottom: 4px;
}
.progress-head h2 {
  margin: 0 0 6px;
  font-size: 20px;
  font-weight: 600;
  color: var(--text-primary);
}
.muted {
  margin: 0;
  color: var(--text-secondary);
  font-size: 13.5px;
  line-height: 1.6;
}
.stage-steps {
  list-style: none;
  margin: 0;
  padding: 0;
  display: grid;
  gap: 12px;
}
.stage-steps li {
  display: grid;
  grid-template-columns: 28px minmax(0, 1fr);
  align-items: start;
  gap: 12px;
  padding: 14px 16px;
  border: 1px solid var(--border-default);
  border-radius: 14px;
  background: var(--bg-subtle);
}
.stage-steps li.is-active {
  border-color: var(--color-primary);
  background: var(--color-surface);
  box-shadow: var(--studio-card-shadow);
}
.stage-steps li.is-done {
  background: var(--color-surface);
}
.stage-steps__badge {
  display: grid;
  place-items: center;
  width: 26px;
  height: 26px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 600;
  background: var(--color-surface);
  border: 1px solid var(--border-default);
  color: var(--text-secondary);
}
.stage-steps li.is-active .stage-steps__badge {
  border-color: var(--color-primary);
  color: var(--color-primary);
}
.stage-steps li.is-done .stage-steps__badge {
  background: var(--steep-peach);
  border-color: transparent;
  color: var(--steep-sienna);
}
.stage-steps__body {
  display: grid;
  gap: 3px;
}
.stage-steps__body strong {
  font-size: 14.5px;
  font-weight: 600;
  color: var(--text-primary);
}
.stage-steps__body small {
  font-size: 12.5px;
  color: var(--text-secondary);
  line-height: 1.5;
}
.actions {
  display: flex;
  gap: 10px;
  margin-top: 20px;
  flex-wrap: wrap;
}
.field-error {
  width: 100%;
  margin: 5px 0 0;
  color: var(--color-danger);
  font-size: 12px;
  line-height: 1.45;
}
</style>
