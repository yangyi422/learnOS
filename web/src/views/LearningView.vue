<template>
  <PageShell class="learning-page editorial-learning-page" variant="lesson">
    <header class="learning-context-header">
      <div class="learning-context-header__copy">
        <nav class="editorial-breadcrumb"><button type="button" @click="router.push('/learn')">学习</button><span>›</span><span>{{ current?.course.name || '正在学习' }}</span><span v-if="current">›</span><strong v-if="current">{{ current.unit.title }}</strong></nav>
        <h1 v-if="current">{{ current.lesson.title }} <small v-if="conversation?.total" class="muted-text">{{ conversation.position }} / {{ conversation.total }}</small></h1>
      </div>
      <div class="learning-context-header__actions">
        <el-button text @click="router.push(`/courses/${courseID}/map`)">课程结构</el-button>
      </div>
    </header>

    <el-alert v-if="error" :title="error" type="error" show-icon :closable="false" />
    <AIRequestError v-if="requestError" :message="requestError.message" :retryable="requestError.retryable" :retry="retryAction" />
    <el-alert v-if="isExploration" title="这是支线节点预览，不会改变课程主线的当前学习位置。" type="info" show-icon :closable="false" />

    <div v-loading="loading" class="learning-layout editorial-layout">
      <main class="learning-main editorial-flow">
        <section v-if="current" class="lesson-notes">
          <button type="button" class="notes-toggle" :aria-expanded="!notesCollapsed" @click="notesCollapsed = !notesCollapsed">{{ notesCollapsed ? '展开课件' : '收起课件' }}</button>
          <div v-if="!notesCollapsed">
            <p v-if="current.lesson.content" class="lesson-copy">{{ current.lesson.content }}</p>
            <template v-else><p class="muted-text">本课保留原有学习要点。</p><p class="lesson-copy">{{ current.lesson.expected_understanding || current.unit.objective }}</p></template>
            <p class="guiding-question"><strong>想一想</strong> {{ current.lesson.core_question }}</p>
          </div>
        </section>

        <section ref="conversationRef" :class="{ 'is-empty': !conversation?.turns.length }" class="conversation-stream" aria-label="当前课程对话" aria-live="polite">
          <p v-if="!conversation?.turns.length" class="muted-text">可以回答上面的思考问题，也可以直接提问，或告诉我哪里不理解。</p>
          <article v-for="turn in conversation?.turns" :key="turn.id" class="conversation-turn">
            <p class="conversation-user"><strong>你</strong><span>{{ turn.user_answer }}</span></p>
            <p v-if="turn.feedback" class="conversation-assistant"><strong>{{ turn.evaluation_source === 'mock' ? 'AI · Mock' : 'AI' }}</strong><span>{{ turn.feedback }}</span></p>
            <p v-else class="muted-text">{{ submitting ? '正在回复…' : '这条消息已保存，回复尚未完成。' }}<el-button v-if="!submitting" text @click="retrySavedTurn(turn)">重试回复</el-button></p>
          </article>
          <p v-if="submitting" role="status" class="muted-text">正在思考，请稍候…</p>
        </section>

        <details class="learning-details">
          <summary>迁移挑战与掌握证据</summary>

          <section v-if="activeMisconceptions.length" class="editorial-section misconception-followup">
            <div class="section-heading-inline">
              <div><span class="eyebrow">后续澄清</span><h2>需要继续澄清的误区</h2></div>
              <StatusTag status="needs_review" label="优先处理" />
            </div>
            <div v-for="item in activeMisconceptions" :key="item.id" class="misconception-item misconception-item--active">
              <p><strong>{{ item.original_understanding }}</strong></p>
              <p class="muted-text">目标理解：{{ item.correct_understanding }}</p>
              <el-button size="small" plain :loading="challengeLoading" @click="startRecheck(item.id)">针对性重新测试</el-button>
            </div>
          </section>

          <section v-if="current && cognitiveDetail" class="editorial-section transfer-section">
            <div class="section-heading-inline">
              <div><span class="eyebrow">迁移挑战</span><h2>把理解带到新场景</h2></div>
              <StatusTag :status="canTransfer ? 'stable' : 'unseen'" :label="canTransfer ? '可以验证' : '尚未解锁'" />
            </div>
            <p class="muted-text">迁移挑战会把同一概念放进陌生场景，验证跨场景运用能力。</p>
            <p v-if="!canTransfer" class="challenge-unlock">解锁条件：{{ transferUnlockText }}</p>
            <el-button type="primary" plain :disabled="!canTransfer || challengeLoading" :loading="challengeLoading" @click="startTransfer">生成迁移挑战</el-button>
            <div v-if="challenge" class="challenge-box">
              <StatusTag :status="challenge.challenge_type === 'transfer' ? 'transfer' : 'needs_review'" :label="challenge.challenge_type === 'transfer' ? '迁移挑战' : '误区重新测试'" />
              <h3>{{ challenge.prompt }}</h3>
              <p>{{ challenge.scenario_context }}</p>
              <p v-if="challenge.why_this_is_transfer" class="muted-text">{{ challenge.why_this_is_transfer }}</p>
              <ul><li v-for="criterion in challenge.evaluation_criteria" :key="criterion">评价标准：{{ criterion }}</li></ul>
              <el-input v-model="challengeAnswer" type="textarea" :rows="5" maxlength="5000" show-word-limit :disabled="challengeSubmitting" placeholder="回答这个新挑战……" />
              <el-button type="primary" :loading="challengeSubmitting" :disabled="challengeSubmitting || !challengeAnswer.trim()" @click="submitChallenge">提交验证</el-button>
            </div>
            <div v-if="challengeResult" class="challenge-result">
              <el-alert :title="challengeResult.passed ? '验证通过' : (lastChallengeType === 'transfer' ? '迁移尚未验证' : '误区尚未修正')" :type="challengeResult.passed ? 'success' : 'warning'" :closable="false" />
              <p>{{ challengeResult.feedback }}</p>
              <p>{{ challengeResult.explanation }}</p>
              <p><strong>对掌握度的影响：</strong>{{ challengeResult.mastery_impact }}</p>
              <p class="muted-text">累计掌握度 {{ Math.round(challengeResult.mastery_score_before * 100) }}% → {{ Math.round(challengeResult.mastery_score_after * 100) }}%</p>
            </div>
          </section>

          <section v-if="cognitiveDetail" class="editorial-section cognitive-explanation">
            <div class="section-heading-inline">
              <div><span class="eyebrow">掌握证据</span><h2>当前状态：{{ learningStageText(cognitiveDetail.state.current_level) }}</h2></div>
              <StatusTag :status="cognitiveDetail.state.status" :label="learningStageText(cognitiveDetail.state.current_level)" />
            </div>
            <p>{{ learningStageDescription(cognitiveDetail.state.current_level, cognitiveDetail.state.status) }}</p>
            <div class="evidence-list">
              <article v-for="item in cognitiveDetail.evidence" :key="item.id">
                <div><StatusTag :status="item.polarity === 'support' ? 'stable' : 'needs_review'" :label="item.polarity === 'support' ? '支持证据' : '矛盾证据'" /><time>{{ formatDate(item.created_at) }}</time></div>
                <p>{{ item.description }}</p>
                <small>{{ evidenceTypeText(item.evidence_type) }} · 支持层级 {{ levelText(item.cognitive_level) }}</small>
              </article>
              <p v-if="!cognitiveDetail.evidence.length" class="muted-text">尚无掌握证据。完成交流或挑战验证后会逐步记录理解证据。</p>
            </div>
          </section>
        </details>
      </main>

      <details class="supplemental-rail">
        <summary>本课位置与课程信息</summary>
        <KnowledgeRail :current="current" :cognitive="cognitiveDetail" :relations="lessonRelations">
          <template #default>
            <div class="knowledge-rail__section knowledge-rail__actions">
              <el-button type="primary" plain @click="router.push(`/courses/${courseID}/map`)">查看知识地图 →</el-button>
              <el-button text @click="router.push(`/courses/${courseID}/map?tab=archive`)">覆盖与扩充</el-button>
              <el-button text @click="router.push(`/courses/${courseID}/map?tab=misconceptions`)">误区记录</el-button>
            </div>
          </template>
        </KnowledgeRail>
      </details>
    </div>

    <footer v-if="current" class="learning-composer">
      <el-form @submit.prevent="handleSubmit">
        <label class="sr-only" for="lesson-answer">与 AI 交流</label>
        <el-input ref="answerInput" id="lesson-answer" v-model="answer" type="textarea" :rows="2" maxlength="5000" placeholder="提问、说说你的理解，或继续追问…" :disabled="submitting || nextActionLoading" @keydown="handleAnswerShortcut" />
        <div class="composer-actions">
          <span class="muted-text" role="status">{{ lessonStateText }}<small v-if="draftStatus"> · {{ draftStatus }}</small></span>
          <el-button type="primary" native-type="submit" :loading="submitting" :disabled="!answer.trim() || submitting || nextActionLoading">发送</el-button>
          <el-button v-if="!isExploration && (!terminalLesson || conversation?.has_next)" :type="terminalLesson || conversation?.completion_suggested ? 'primary' : 'default'" :loading="nextActionLoading" :disabled="submitting || loading" @click="advanceLesson">{{ terminalLesson ? '继续下一课' : conversation?.completion_suggested ? '完成并进入下一课' : '跳过并进入下一课' }}</el-button>
          <el-button v-else-if="!isExploration" type="primary" @click="router.push(`/courses/${courseID}/map`)">返回课程结构</el-button>
        </div>
      </el-form>
    </footer>
  </PageShell>
</template>

<script setup lang="ts">
import PageShell from '@/components/PageShell.vue'
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { onBeforeRouteLeave, useRoute, useRouter } from 'vue-router'
import { retryConversation, getConversation, sendConversation, advanceConversation, type ConversationData, type ConversationTurn, getCurrentLesson, getLessonForLearning, type CurrentLessonData } from '@/api/learning'
import { getLessonRelations } from '@/api/knowledgeGraph'
import { getLessonCognitiveState } from '@/api/cognitive'
import { answerChallenge, createChallenge } from '@/api/challenges'
import { listLessonMisconceptions } from '@/api/misconceptions'
import { APIRequestError, isRequestAborted } from '@/api/http'
import AIRequestError from '@/components/AIRequestError.vue'
import KnowledgeRail from '@/components/KnowledgeRail.vue'
import StatusTag from '@/components/StatusTag.vue'
import type { AssessmentChallenge, ChallengeAnswerResult } from '@/types/challenge'
import type { MisconceptionView } from '@/types/misconception'
import type { LessonRelations } from '@/types/knowledgeGraph'
import type { CognitiveLevel, CognitiveStateDetail, CognitiveStatus } from '@/types/cognitive'
import { cognitiveLevelText } from '@/utils/knowledgeNodeType'

const route = useRoute()
const router = useRouter()
const courseID = computed(() => Number(String(route.params.id)))
const branchLessonID = computed(() => Number(String(route.query.lesson_id ?? 0)))
const isExploration = computed(() => branchLessonID.value > 0)
const current = ref<CurrentLessonData | null>(null)
const lessonRelations = ref<LessonRelations | null>(null)
const cognitiveDetail = ref<CognitiveStateDetail | null>(null)
const answer = ref('')
const conversation = ref<ConversationData | null>(null)
const conversationRef = ref<HTMLElement | null>(null)
const notesCollapsed = ref(false)
const terminalLesson = computed(() => ['completed', 'skipped'].includes(current.value?.lesson.status ?? ''))
const lessonStateText = computed(() => current.value?.lesson.status === 'completed' ? '已完成 · 掌握度独立记录' : current.value?.lesson.status === 'skipped' ? '已跳过 · 理解未验证' : conversation.value?.completion_suggested ? '本课目标基本达成，可确认完成' : '学习中 · 理解尚未验证')
const answerInput = ref<{ focus: () => void } | null>(null)
const draftStatus = ref('')
const answerSubmissionKey = ref('')
const answerSubmissionMessage = ref('')
const loading = ref(true)
const submitting = ref(false)
const error = ref('')
const requestError = ref<APIRequestError | null>(null)
const retryAction = ref<(() => void) | undefined>()
const misconceptions = ref<MisconceptionView[]>([])
const challenge = ref<AssessmentChallenge | null>(null)
const challengeResult = ref<ChallengeAnswerResult | null>(null)
const challengeAnswer = ref('')
const challengeLoading = ref(false)
const challengeSubmitting = ref(false)
const challengeGenerationKey = ref('')
const challengeAnswerKey = ref('')
const lastChallengeType = ref<'transfer' | 'misconception_recheck'>('transfer')
const nextActionLoading = ref(false)
let draftTimer: number | undefined
let storedDraft: { storageKey: string; answer: string; submissionKey: string } | undefined
let readController: AbortController | null = null

const canTransfer = computed(() => cognitiveRank(cognitiveDetail.value?.state.current_level ?? 'unseen') >= cognitiveRank('understand'))
const transferUnlockText = computed(() => `核心问题达到“初步理解”。当前状态为“${learningStageText(cognitiveDetail.value?.state.current_level ?? 'unseen')}”。`)
const draftKey = computed(() => current.value ? `learnos:answer-draft:${courseID.value}:${current.value.lesson.id}` : '')
const hasUnsubmittedContent = computed(() => Boolean(answer.value.trim() || challengeAnswer.value.trim()))
const activeMisconceptions = computed(() => misconceptions.value.filter((item) => item.status === 'active'))

async function loadCurrent() {
  const signal = readController?.signal
  current.value = isExploration.value ? await getLessonForLearning(courseID.value, branchLessonID.value, signal) : await getCurrentLesson(courseID.value, signal)
  const lessonID = current.value.lesson.id
  conversation.value = await getConversation(courseID.value, lessonID, signal)
  const [relationResult, cognitiveResult, misconceptionResult] = await Promise.allSettled([
    getLessonRelations(courseID.value, lessonID, signal),
    getLessonCognitiveState(courseID.value, lessonID, signal),
    listLessonMisconceptions(courseID.value, lessonID, signal),
  ])
  if (signal?.aborted) throw new DOMException('aborted', 'AbortError')
  lessonRelations.value = relationResult.status === 'fulfilled' ? relationResult.value : null
  cognitiveDetail.value = cognitiveResult.status === 'fulfilled' ? cognitiveResult.value : null
  misconceptions.value = misconceptionResult.status === 'fulfilled' ? misconceptionResult.value : []
}

async function loadPage() {
  readController?.abort()
  const controller = new AbortController()
  readController = controller
  loading.value = true
  error.value = ''
  try {
    await loadCurrent()
  } catch (reason) {
    if (isRequestAborted(reason)) return
    error.value = reason instanceof Error ? reason.message : '课程读取失败'
  } finally {
    if (readController === controller) loading.value = false
  }
}

async function scrollConversation() {
  await nextTick()
  conversationRef.value?.scrollTo({ top: conversationRef.value.scrollHeight, behavior: 'smooth' })
}
async function handleSubmit() {
  if (submitting.value || nextActionLoading.value || !current.value || !answer.value.trim()) return
  submitting.value = true
  requestError.value = null
  error.value = ''
  const lessonID = current.value.lesson.id
  const message = answer.value.trim()
  if (!answerSubmissionKey.value || answerSubmissionMessage.value !== message) answerSubmissionKey.value = newIdempotencyKey('chat')
  answerSubmissionMessage.value = message
  saveAnswerDraft()
  try {
    conversation.value = await sendConversation(courseID.value, lessonID, message, answerSubmissionKey.value)
    answer.value = ''
    answerSubmissionKey.value = ''
    clearAnswerDraft()
    notesCollapsed.value = true
    void loadCognitiveState()
    void loadMisconceptions()
    await scrollConversation()
  } catch (reason) {
    if (reason instanceof APIRequestError) {
      requestError.value = new APIRequestError({ code: reason.code, message: reason.code === 'AI_NOT_CONFIGURED' ? 'AI 尚未配置，请先在设置中配置。你的输入已保留。' : 'AI 回复未完成，你的输入已保留，可重试。', retryable: reason.retryable }, reason.status)
      retryAction.value = handleSubmit
    } else {
      error.value = reason instanceof Error ? reason.message : '回复失败，可重试'
    }
    try { conversation.value = await getConversation(courseID.value, lessonID) } catch { /* retain loaded history */ }
  } finally {
    submitting.value = false
  }
}

async function retrySavedTurn(turn: ConversationTurn) {
  if (submitting.value || !current.value) return
  submitting.value = true
  error.value = ''
  requestError.value = null
  try {
    conversation.value = await retryConversation(courseID.value, current.value.lesson.id, turn.id)
    if (answer.value.trim() === turn.user_answer) { answer.value = ''; answerSubmissionKey.value = ''; clearAnswerDraft() }
    await scrollConversation()
  } catch (reason) {
    error.value = reason instanceof Error ? reason.message : '重试失败'
  } finally {
    submitting.value = false
  }
}

async function advanceLesson() {
  if (!current.value || nextActionLoading.value || submitting.value) return
  nextActionLoading.value = true
  error.value = ''
  saveAnswerDraft()
  try {
    await advanceConversation(courseID.value, current.value.lesson.id, terminalLesson.value ? 'continue' : conversation.value?.completion_suggested ? 'complete' : 'skip')
    challenge.value = null
    challengeResult.value = null
    notesCollapsed.value = false
    await loadPage()
  } catch (reason) {
    error.value = reason instanceof Error ? reason.message : '推进失败，可重试'
  } finally {
    nextActionLoading.value = false
  }
}

async function loadCognitiveState() {
  if (!current.value) return
  try {
    cognitiveDetail.value = await getLessonCognitiveState(courseID.value, current.value.lesson.id, readController?.signal)
  } catch (reason) {
    if (isRequestAborted(reason)) return
    error.value = reason instanceof Error ? reason.message : '认知状态读取失败'
  }
}

async function loadMisconceptions() {
  if (!current.value) return
  try {
    misconceptions.value = await listLessonMisconceptions(courseID.value, current.value.lesson.id, readController?.signal)
  } catch (reason) {
    if (isRequestAborted(reason)) return
    error.value = reason instanceof Error ? reason.message : '误区读取失败'
  }
}

async function startTransfer() {
  if (challengeLoading.value || !current.value || !canTransfer.value) return
  challengeLoading.value = true
  error.value = ''
  requestError.value = null
  challengeResult.value = null
  try {
    if (!challengeGenerationKey.value) challengeGenerationKey.value = newIdempotencyKey('challenge')
    challenge.value = await createChallenge(courseID.value, current.value.lesson.id, 'transfer', challengeGenerationKey.value)
    challengeGenerationKey.value = ''
    challengeAnswerKey.value = ''
    lastChallengeType.value = 'transfer'
    challengeAnswer.value = ''
  } catch (reason) {
    if (reason instanceof APIRequestError) { requestError.value = reason; retryAction.value = startTransfer }
    else error.value = reason instanceof Error ? reason.message : '迁移挑战生成失败'
  } finally {
    challengeLoading.value = false
  }
}

async function startRecheck(misconceptionID: number) {
  if (challengeLoading.value || !current.value) return
  challengeLoading.value = true
  error.value = ''
  requestError.value = null
  challengeResult.value = null
  try {
    if (!challengeGenerationKey.value) challengeGenerationKey.value = newIdempotencyKey('challenge')
    challenge.value = await createChallenge(courseID.value, current.value.lesson.id, 'misconception_recheck', challengeGenerationKey.value, misconceptionID)
    challengeGenerationKey.value = ''
    challengeAnswerKey.value = ''
    lastChallengeType.value = 'misconception_recheck'
    challengeAnswer.value = ''
  } catch (reason) {
    if (reason instanceof APIRequestError) { requestError.value = reason; retryAction.value = () => startRecheck(misconceptionID) }
    else error.value = reason instanceof Error ? reason.message : '误区测试生成失败'
  } finally {
    challengeLoading.value = false
  }
}

async function submitChallenge() {
  if (challengeSubmitting.value) return
  if (!challenge.value || !challengeAnswer.value.trim()) {
    error.value = '请先输入挑战回答'
    return
  }
  challengeSubmitting.value = true
  error.value = ''
  requestError.value = null
  try {
    if (!challengeAnswerKey.value) challengeAnswerKey.value = newIdempotencyKey('challenge-answer')
    challengeResult.value = await answerChallenge(courseID.value, challenge.value.id, challengeAnswer.value.trim(), challengeAnswerKey.value)
    challengeAnswerKey.value = ''
    challenge.value = null
    challengeAnswer.value = ''
    await Promise.all([loadCognitiveState(), loadMisconceptions()])
  } catch (reason) {
    if (reason instanceof APIRequestError) { requestError.value = reason; retryAction.value = submitChallenge }
    else error.value = reason instanceof Error ? reason.message : '挑战提交失败'
  } finally {
    challengeSubmitting.value = false
  }
}

function cognitiveRank(level: string): number {
  return { unseen: 0, exposed: 1, recognize: 2, understand: 3, apply: 4, transfer: 5 }[level] ?? 0
}

function levelText(level: CognitiveLevel | string): string {
  return cognitiveLevelText(level)
}

function learningStageText(level: CognitiveLevel | string): string {
  if (level === 'unseen') return '未接触'
  if (level === 'exposed' || level === 'recognize') return '学习中'
  if (level === 'understand') return '初步理解'
  return '掌握'
}

function learningStageDescription(level: CognitiveLevel | string, status: CognitiveStatus | string): string {
  if (status === 'needs_review') return '历史证据仍然保留，但最新回答出现缺口或矛盾，需要再次修正和验证。'
  if (level === 'unseen') return '尚未形成可验证的回答证据。'
  if (level === 'exposed') return '已经接触问题，但目前证据不足以证明能识别核心判断。'
  if (level === 'recognize') return '能够识别核心概念或判断，但还缺少完整解释。'
  if (level === 'understand') return '能够用自己的话解释核心机制或重要边界，接下来可以通过新场景验证迁移。'
  if (level === 'apply') return '已经能在具体案例中使用知识，但仍需跨场景证据确认迁移。'
  return '已经在陌生或跨场景任务中成功使用知识，形成了迁移证据。'
}

function evidenceTypeText(type: string): string {
  return { recognition: '概念识别', concept_explanation: '概念解释', boundary_awareness: '边界意识', application: '场景应用', transfer: '迁移验证', contradiction: '矛盾记录' }[type] ?? type
}

function handleAnswerShortcut(event: KeyboardEvent) {
  if (event.key !== 'Enter' || (!event.ctrlKey && !event.metaKey)) return
  event.preventDefault()
  void handleSubmit()
}

function newIdempotencyKey(prefix: string): string {
  const suffix = typeof crypto !== 'undefined' && 'randomUUID' in crypto ? crypto.randomUUID() : `${Date.now()}-${Math.random().toString(16).slice(2)}`
  return `${prefix}-${suffix}`
}

function restoreAnswerDraft() {
  const storageKey = draftKey.value
  if (!storageKey) return
  const raw = window.localStorage.getItem(storageKey)
  if (!raw) return
  try {
    const draft = JSON.parse(raw) as { answer?: string; updated_at?: string; key?: string }
    if (draft.answer?.trim()) {
      answer.value = draft.answer
      answerSubmissionKey.value = draft.key ?? ''
      answerSubmissionMessage.value = draft.answer.trim()
      storedDraft = { storageKey, answer: draft.answer, submissionKey: answerSubmissionKey.value }
      draftStatus.value = `已恢复 ${draft.updated_at ? formatDate(draft.updated_at) : ''} 的本机草稿`
    }
  } catch {
    window.localStorage.removeItem(draftKey.value)
  }
}

function saveAnswerDraft() {
  const storageKey = draftKey.value
  if (!storageKey) return
  if (!answer.value.trim()) {
    clearAnswerDraft()
    return
  }
  const submissionKey = answer.value.trim() === answerSubmissionMessage.value ? answerSubmissionKey.value : ''
  if (storedDraft?.storageKey === storageKey && storedDraft.answer === answer.value && storedDraft.submissionKey === submissionKey) return
  const updatedAt = new Date().toISOString()
  window.localStorage.setItem(storageKey, JSON.stringify({ answer: answer.value, key: submissionKey, updated_at: updatedAt }))
  storedDraft = { storageKey, answer: answer.value, submissionKey }
  draftStatus.value = `草稿已自动保存于 ${formatDate(updatedAt)}`
}

function clearAnswerDraft() {
  if (draftKey.value) window.localStorage.removeItem(draftKey.value)
  storedDraft = undefined
  draftStatus.value = ''
}

function handleBeforeUnload(event: BeforeUnloadEvent) {
  if (!hasUnsubmittedContent.value || submitting.value || challengeSubmitting.value) return
  event.preventDefault()
  event.returnValue = ''
}

function formatDate(value: string): string {
  return new Date(value).toLocaleString('zh-CN', { dateStyle: 'short', timeStyle: 'short' })
}

watch(answer, () => {
  window.clearTimeout(draftTimer)
  draftTimer = window.setTimeout(saveAnswerDraft, 300)
})

watch(() => current.value?.lesson.id, (lessonID, previousLessonID) => {
  if (!lessonID || lessonID === previousLessonID) return
  answer.value = ''
  draftStatus.value = ''
  answerSubmissionKey.value = ''
  restoreAnswerDraft()
})

// 路由参数变化时重新读取，避免复用同一路由实例后停留在旧课程。
watch([courseID, branchLessonID], () => {
  void loadPage()
})

onBeforeRouteLeave(() => {
  if (!hasUnsubmittedContent.value || submitting.value || challengeSubmitting.value) return true
  return window.confirm('尚未提交的回答已保存在本机草稿中，仍要离开当前学习页吗？')
})

onMounted(() => {
  window.addEventListener('beforeunload', handleBeforeUnload)
  void loadPage()
})

onBeforeUnmount(() => {
  readController?.abort()
  window.clearTimeout(draftTimer)
  saveAnswerDraft()
  window.removeEventListener('beforeunload', handleBeforeUnload)
})
</script>

<style scoped>
/* 学习页 · 视觉层
   两级表面：学习流是本页唯一纸面，知识栏与折叠分区直接落在画布上。
   字号只用 5 档（34 / 20 / 16 / 13 / 12），间距只取 --space-*，
   圆角只留 --radius-surface / --radius-field / --radius-pill，动效只走 motion token。 */

.learning-page { --composer-reserve: calc(var(--space-12) * 4); position: relative; padding-bottom: var(--composer-reserve); }

/* 双栏：主栏 + 260px 知识栏；窄屏回落单列。 */
.learning-page .editorial-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 260px;
  gap: var(--space-8);
  align-items: start;
  min-height: 320px;
}

/* 学习流：本页唯一焦点纸面。 */
.learning-page .learning-main {
  gap: var(--space-6);
  min-width: 0;
  padding: var(--card-padding);
  border-radius: var(--radius-surface);
  background: var(--color-surface);
}

.learning-context-header h1 { font-family: var(--font-display); font-size: var(--font-page-title); font-weight: 600; letter-spacing: -.025em; }
/* 进度计数：等宽数字裸排，不做药丸。 */
.learning-context-header h1 small { font-family: var(--font-numeric); font-variant-numeric: tabular-nums; font-size: var(--font-meta); font-weight: 400; margin-left: var(--space-3); color: var(--text-secondary); }

/* 课件：去掉分割线，靠留白分组。 */
.lesson-notes { padding: var(--space-4) 0; }
.notes-toggle { display: inline-flex; align-items: center; margin-bottom: var(--space-3); padding: var(--space-1) var(--space-3); border: 1px solid var(--border-default); border-radius: var(--radius-pill); background: transparent; color: var(--text-secondary); cursor: pointer; font: inherit; font-size: var(--font-caption); font-weight: 500; transition: border-color var(--motion-fast) var(--motion-ease-standard), color var(--motion-fast) var(--motion-ease-standard), background-color var(--motion-fast) var(--motion-ease-standard); }
.notes-toggle:hover { border-color: var(--control-border-hover); background: var(--color-surface-subtle); color: var(--text-primary); }
.lesson-copy, .guiding-question { font-size: var(--font-reading); white-space: pre-wrap; line-height: 1.85; max-width: 78ch; }

/* 「想一想」是语义标签，不是卡片：不再套描边、底色与阴影。 */
.guiding-question {
  margin: var(--space-5) 0 var(--space-1);
  padding: 0;
  border: 0;
  border-radius: 0;
  background: transparent;
  box-shadow: none;
  color: var(--text-primary);
}
.guiding-question strong {
  display: inline-flex;
  align-items: center;
  height: 20px;
  padding: 0 var(--space-2);
  border-radius: var(--radius-pill);
  background: var(--color-accent-soft);
  color: var(--color-accent);
  font-size: var(--font-caption);
  font-weight: 600;
  letter-spacing: .02em;
  margin-right: var(--space-2);
}

/* 对话流：扁平两栏文本，用户与 AI 只靠标签区分，不再套气泡。 */
.conversation-stream { height: clamp(240px, 45dvh, 650px); overflow-y: auto; overscroll-behavior: contain; padding: var(--space-4) 0 var(--space-5); }
.conversation-stream.is-empty { height: auto; min-height: 100px; }
.conversation-turn { margin-bottom: var(--space-6); }
.conversation-user, .conversation-assistant { font-size: var(--font-reading); display: flex; gap: var(--space-3); margin: 0; white-space: pre-wrap; line-height: 1.8; max-width: 78ch; }
.conversation-turn strong { flex: 0 0 auto; min-width: var(--space-8); font-size: var(--font-caption); font-weight: 600; color: var(--text-secondary); }

/* 折叠分区：去掉顶部分割线，靠留白分组。 */
.learning-details { width: 100%; margin: var(--space-4) 0 0; padding-top: 0; border-top: 0; color: var(--text-secondary); }
.learning-details summary, .supplemental-rail summary { cursor: pointer; padding: var(--space-3) 0; font-size: var(--font-meta); font-weight: 500; transition: color var(--motion-fast) var(--motion-ease-standard); }
.learning-details summary:hover, .supplemental-rail summary:hover { color: var(--text-primary); }

/* 知识栏：不再画卡片壳，直接落在画布上。 */
.supplemental-rail { width: 100%; min-width: 0; margin: 0; padding: 0; border: 0; border-radius: 0; background: transparent; box-shadow: none; color: var(--text-secondary); }
.knowledge-rail { background: transparent; border: 0; box-shadow: none; }

/* 输入条是浮层：保留浮层阴影，静态不再有描边。 */
.learning-composer { position: fixed; z-index: 20; bottom: var(--space-4); left: calc(var(--sidebar-width) + var(--page-gutter)); right: var(--page-gutter); max-width: var(--width-lesson); margin-inline: auto; padding: var(--space-4); background: var(--color-surface); border: 0; border-radius: var(--radius-surface); box-shadow: var(--shadow-popover); }
.learning-composer form { max-width: 940px; margin: auto; }
.composer-actions { display: flex; align-items: center; gap: var(--space-2); margin-top: var(--space-3); }
.composer-actions > span { flex: 1; font-size: var(--font-caption); }
.composer-actions small { font-size: inherit; }

/* 挑战与证据：靠留白分组，不再套卡片。 */
.challenge-unlock { padding: var(--space-3) var(--space-4); border-left: 0; border-radius: var(--radius-field); background: var(--bg-subtle); }
.evidence-list { display: grid; gap: var(--space-3); margin-top: var(--space-3); }
.evidence-list article { padding: 0; border: 0; border-radius: 0; }
.evidence-list article > div { display: flex; align-items: center; justify-content: space-between; gap: var(--space-3); }
.evidence-list time, .evidence-list small { color: var(--text-secondary); font-size: var(--font-caption); }
/* 日期：等宽数字裸排。 */
.evidence-list time { font-family: var(--font-numeric); font-variant-numeric: tabular-nums; }

@media (max-width: 820px) {
  .learning-page .editorial-layout { grid-template-columns: minmax(0, 1fr); gap: var(--space-6); }
  .learning-page .learning-main { padding: var(--space-4); }
  .learning-composer { left: var(--space-3); right: var(--space-3); bottom: max(var(--space-2), env(safe-area-inset-bottom)); padding: var(--space-3); }
  .composer-actions { flex-wrap: wrap; }
  .composer-actions > span { flex-basis: 100%; }
  .learning-page { --composer-reserve: calc(var(--space-12) * 4 + var(--space-6)); }
  .conversation-user, .conversation-assistant { gap: var(--space-2); }
}
</style>
