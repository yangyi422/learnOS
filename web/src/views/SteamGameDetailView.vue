<template>
  <PageShell class="media-page steam-detail-page">
    <PageHeader :title="pageTitle" :description="detail ? `Steam AppID ${detail.app_id}` : 'Steam 游戏成就'">
      <template #breadcrumbs>
        <nav class="library-breadcrumb">
          <RouterLink to="/explore/library">我的资料库</RouterLink><span>/</span>
          <RouterLink to="/explore/library/media">媒体中心</RouterLink><span>/</span>
          <RouterLink to="/explore/library/media/games">游戏</RouterLink><span>/</span>
          <span>{{ pageTitle }}</span>
        </nav>
      </template>
      <template #actions>
        <RouterLink class="library-entry-link" to="/explore/library/media/games">返回游戏库</RouterLink>
      </template>
    </PageHeader>

    <p v-if="loading" role="status" class="steam-muted">正在读取成就…</p>

    <div v-else-if="!detail" class="steam-detail-card">
      <p v-if="error" class="steam-error" role="alert">{{ error }}</p>
      <div class="steam-empty-actions">
        <el-button @click="loadDetail">重试读取成就</el-button>
        <RouterLink class="library-entry-link" to="/explore/library/media/games">返回游戏库</RouterLink>
      </div>
    </div>

    <template v-else>
      <p v-if="error" class="steam-error" role="alert">{{ error }}</p>

      <section :class="['steam-hero', { 'is-perfect': isPerfect }]" aria-label="游戏概览">
        <div
          v-if="heroBackdropURL"
          class="steam-hero__backdrop"
          :style="{ backgroundImage: `url(${heroBackdropURL})` }"
          aria-hidden="true"
        />
        <div class="steam-hero__scrim" aria-hidden="true" />

        <div class="steam-hero__content">
          <div
            :class="[
              'steam-hero__cover',
              { 'is-header-fallback': activeCover?.isHeader, 'is-perfect': isPerfect },
            ]"
            aria-hidden="true"
          >
            <template v-if="activeCover">
              <img
                v-if="activeCover.isHeader"
                class="steam-hero__cover-blur"
                :src="activeCover.url"
                decoding="async"
                referrerpolicy="no-referrer"
                alt=""
              />
              <img
                :class="activeCover.isHeader ? 'steam-hero__cover-fg' : 'steam-hero__cover-img'"
                :src="activeCover.url"
                decoding="async"
                referrerpolicy="no-referrer"
                alt=""
                @error="advanceCover"
              />
            </template>
            <div v-else class="steam-hero__cover-fallback">
              <span>{{ monogram }}</span>
            </div>
          </div>

          <div class="steam-hero__info">
            <!-- 身份区：自定义名称与官方名 -->
            <div class="steam-hero__identity">
              <div class="steam-hero__title-row">
                <h2>{{ displayTitle }}</h2>
                <SteamPerfectSeal v-if="isPerfect" variant="inline" />
              </div>
              <p v-if="hasCustomTitle" class="steam-hero__official">官方名称：{{ detail.title }}</p>
            </div>

            <!-- 状态区：进度、同步时间与同步进度 -->
            <div class="steam-hero__status">
              <div v-if="detail.achievement_count > 0" class="steam-hero__progress">
                <div class="steam-hero__progress-head" role="status">
                  <p class="steam-hero__progress-numbers">
                    <strong>{{ detail.unlocked_count }} / {{ detail.achievement_count }}</strong> 已解锁
                    <span class="steam-muted">· 还差 {{ detail.achievement_count - detail.unlocked_count }} 项</span>
                  </p>
                  <span class="steam-hero__progress-pct">{{ progressPercent }}%</span>
                </div>
                <div class="steam-progress-track" aria-hidden="true">
                  <div
                    class="steam-progress-fill"
                    :class="{ 'is-perfect': isPerfect }"
                    :style="{ width: `${progressPercent}%` }"
                  />
                </div>
              </div>
              <p v-else class="steam-muted" role="status">这款游戏暂无 Steam 成就。</p>
              <p class="steam-hero__synced">上次同步 {{ syncedAt }}</p>
              <p v-if="syncProgress" class="steam-muted" role="status">{{ syncProgress }}</p>
            </div>

            <!-- 操作区：同步与编辑是主操作，删除收进次级菜单 -->
            <div class="steam-hero__actions">
              <el-button type="primary" :loading="syncing" :disabled="busy" @click="syncGame">同步成就</el-button>
              <el-button :disabled="busy" @click="openEditDialog">编辑名称 / 封面</el-button>
              <el-dropdown :disabled="busy" popper-class="steam-hero-menu" @command="handleHeroCommand">
                <el-button text>更多操作</el-button>
                <template #dropdown>
                  <el-dropdown-menu>
                    <el-dropdown-item command="delete" class="is-danger">删除游戏</el-dropdown-item>
                  </el-dropdown-menu>
                </template>
              </el-dropdown>
            </div>
          </div>
        </div>
      </section>

      <section v-if="!reviewEditing && !hasSavedReview" class="steam-review-prompt-wrap" aria-label="游戏随笔">
        <button
          type="button"
          class="steam-review-prompt"
          :disabled="busy"
          @click="openReviewEditor"
        >
          <span class="steam-review-prompt__text">记录个人评分与游玩想法…</span>
          <span class="steam-review-prompt__cta">写随笔</span>
        </button>
      </section>

      <section v-else-if="!reviewEditing" class="steam-review-card" aria-label="游戏随笔">
        <header class="steam-review-card__head">
          <div class="steam-review-card__meta">
            <h3 class="steam-review-card__title">游戏随笔</h3>
            <span v-if="detail.rating != null" class="steam-review-score">{{ detail.rating }} / 10 分</span>
            <time v-if="reviewUpdatedLabel" class="steam-review-time">{{ reviewUpdatedLabel }}</time>
          </div>
          <el-button size="small" :disabled="busy" @click="openReviewEditor">编辑随笔</el-button>
        </header>
        <div
          v-if="detail.notes?.trim()"
          class="library-markdown steam-review-body"
          v-html="renderedReviewHTML"
        />
        <p v-else class="steam-muted steam-review-empty-body">已记录个人评分，尚未写下文字想法。</p>
      </section>

      <section v-else class="steam-review-card is-editing" aria-label="编辑游戏随笔">
        <div class="steam-review-editor">
          <div class="steam-review-rating-row">
            <span id="steam-rating-label" class="steam-review-label">个人评分</span>
            <div class="steam-rating-picker" role="group" aria-labelledby="steam-rating-label">
              <button
                v-for="score in 10"
                :key="score"
                type="button"
                class="steam-rating-step"
                :class="{ 'is-selected': draftRating === score }"
                :aria-pressed="draftRating === score"
                :aria-label="`${score} 分`"
                :disabled="savingReview"
                @click="toggleDraftRating(score)"
              >
                {{ score }}
              </button>
            </div>
            <span class="steam-review-rating-hint steam-muted">
              {{ draftRating != null ? `${draftRating} / 10 分（再次点击可取消评分）` : '未打分（可选）' }}
            </span>
          </div>

          <label for="steam-review-textarea" class="steam-review-label">游玩想法（支持轻量 Markdown）</label>
          <textarea
            id="steam-review-textarea"
            ref="reviewInputEl"
            v-model="draftNotes"
            class="steam-review-textarea"
            rows="5"
            maxlength="10000"
            placeholder="写下通关感受、印象最深的关卡、全成就心得或随手吐槽……（Ctrl / Cmd + S 保存）"
            :disabled="savingReview"
            @keydown.ctrl.s.prevent="saveReview"
            @keydown.meta.s.prevent="saveReview"
          />

          <p v-if="reviewError" class="steam-error steam-review-error" role="alert">{{ reviewError }}</p>

          <footer class="steam-review-footer">
            <span class="steam-muted steam-review-count">{{ draftCharCount }} / 10000 字</span>
            <div class="steam-review-actions">
              <el-button
                v-if="hasSavedReview"
                text
                type="danger"
                :disabled="savingReview"
                @click="clearReview"
              >
                清空记录
              </el-button>
              <el-button :disabled="savingReview" @click="cancelReviewEditor">取消</el-button>
              <el-button type="primary" :loading="savingReview" @click="saveReview">保存随笔</el-button>
            </div>
          </footer>
        </div>
      </section>

      <section v-if="detail.achievement_count > 0" class="steam-achievements-section" aria-label="成就详情">
        <div class="steam-controls">
          <div class="media-view-toggle steam-filters" role="group" aria-label="筛选成就">
            <button
              v-for="option in filters"
              :key="option.value"
              type="button"
              :aria-pressed="filter === option.value"
              @click="setFilter(option.value)"
            >
              {{ option.label }}
              <span class="steam-filter-count">{{ filterCounts[option.value] }}</span>
            </button>
          </div>

          <div class="steam-sort-control">
            <label for="steam-sort-select" class="steam-muted">排序</label>
            <el-select id="steam-sort-select" v-model="sortMode" aria-label="成就排序方式" style="width: 152px">
              <el-option value="default" label="默认顺序" />
              <el-option value="rarity" label="按稀有度" />
            </el-select>
          </div>
        </div>

        <p v-if="!filtered.length" class="steam-muted steam-empty-note" role="status">
          {{ filter === 'remaining' ? '成就已全部解锁。' : '还没有解锁成就。' }}
        </p>

        <ul v-else class="steam-achievement-list" aria-label="成就清单">
          <li
            v-for="achievement in filtered.slice(0, visibleCount)"
            :key="achievement.key"
            :class="[
              'steam-achievement-card',
              {
                'is-unlocked': achievement.unlocked,
                'is-rare': isRare(achievement),
                'is-pinned': achievement.pinned,
              },
            ]"
          >
            <div
              :class="[
                'steam-achievement-icon',
                { 'is-locked': !achievement.unlocked, 'is-rare': isRare(achievement) },
              ]"
              aria-hidden="true"
            >
              <img
                v-if="iconSrc(achievement) && !failedIcons.has(achievement.key)"
                :src="iconSrc(achievement)"
                loading="lazy"
                decoding="async"
                referrerpolicy="no-referrer"
                alt=""
                @error="failedIcons.add(achievement.key)"
              />
              <span v-else class="steam-achievement-icon__fallback">
                {{ achievement.unlocked ? '★' : '☆' }}
              </span>
            </div>

            <div class="steam-achievement-copy">
              <div class="steam-achievement-title-row">
                <p class="steam-achievement-name">
                  {{ isMasked(achievement) ? '隐藏成就' : achievement.name }}
                </p>
                <span v-if="isRare(achievement)" class="steam-rare-badge">稀有</span>
                <span v-if="achievement.pinned" class="steam-pin-badge">已置顶</span>
                <span v-if="filter === 'all'" :class="['steam-status-pill', { 'is-unlocked': achievement.unlocked }]">
                  {{ achievement.unlocked ? '已解锁' : '未解锁' }}
                </span>
              </div>

              <p v-if="isMasked(achievement)" class="steam-achievement-desc">解锁后显示成就详情</p>
              <p v-else-if="achievement.description" class="steam-achievement-desc">{{ achievement.description }}</p>

              <div v-if="hasMetaRow(achievement)" class="steam-achievement-meta">
                <time v-if="achievement.unlocked && achievement.unlocked_at" :datetime="achievement.unlocked_at">
                  解锁于 {{ formatDateTime(achievement.unlocked_at) }}
                </time>
                <span v-if="achievement.global_percent != null" class="steam-achievement-meta__pct">
                  全球 {{ formatGlobalPercent(achievement.global_percent) }}% 玩家达成
                </span>
              </div>
            </div>

            <div class="steam-achievement-actions">
              <el-button
                v-if="achievement.hidden && !achievement.unlocked"
                :aria-pressed="revealedKeys.has(achievement.key)"
                @click="toggleReveal(achievement.key)"
              >
                {{ revealedKeys.has(achievement.key) ? '隐藏名称' : '显示名称' }}
              </el-button>
              <el-button
                v-if="!achievement.unlocked || achievement.pinned"
                :aria-label="`${achievement.pinned ? '取消置顶' : '置顶'}${isMasked(achievement) ? '隐藏成就' : achievement.name}`"
                :aria-disabled="busy"
                @click="togglePin(achievement)"
              >
                {{ achievement.pinned ? '取消置顶' : '置顶' }}
              </el-button>
            </div>
          </li>
        </ul>

        <div v-if="filtered.length > visibleCount" class="steam-load-more">
          <el-button @click="visibleCount += 50">显示更多（剩余 {{ filtered.length - visibleCount }} 项）</el-button>
        </div>
      </section>
    </template>

    <el-dialog
      v-model="editOpen"
      title="编辑游戏名称与封面"
      width="min(520px, 92vw)"
      :close-on-click-modal="!savingMeta"
      :close-on-press-escape="!savingMeta"
      destroy-on-close
    >
      <form class="steam-edit-form" @submit.prevent="saveMetadata">
        <p v-if="editError" class="steam-error" role="alert">{{ editError }}</p>
        <p class="steam-muted">自定义名称与封面会在同步成就时保留；留空保存即可恢复 Steam 官方值。</p>
        <label for="steam-edit-title">自定义名称</label>
        <el-input
          id="steam-edit-title"
          v-model="editTitle"
          :maxlength="255"
          :placeholder="detail?.title || '留空使用 Steam 官方名称'"
          clearable
          :disabled="savingMeta"
        />
        <label for="steam-edit-cover">自定义封面链接</label>
        <el-input
          id="steam-edit-cover"
          v-model="editCover"
          :maxlength="2048"
          placeholder="https://...（留空使用 Steam 官方封面）"
          clearable
          :disabled="savingMeta"
        />
        <div class="steam-edit-actions">
          <el-button :disabled="savingMeta" @click="editOpen = false">取消</el-button>
          <el-button type="primary" native-type="submit" :loading="savingMeta">保存</el-button>
        </div>
      </form>
    </el-dialog>
  </PageShell>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import PageHeader from '@/components/PageHeader.vue'
import PageShell from '@/components/PageShell.vue'
import SteamPerfectSeal from '@/components/media/SteamPerfectSeal.vue'
import {
  deleteSteamGame,
  getSteamGame,
  pinSteamAchievement,
  steamGameCoverCandidates,
  steamGameDisplayTitle,
  syncSteamGame,
  updateSteamGame,
  updateSteamGameReview,
  type SteamAchievement,
  type SteamGameDetail,
} from '@/api/steamGames'
import { markdownHTML } from '@/utils/libraryMarkdown'
import '@/library.css'

type Filter = 'remaining' | 'unlocked' | 'all'
type SortMode = 'default' | 'rarity'

const filters: { label: string; value: Filter }[] = [
  { label: '未解锁', value: 'remaining' },
  { label: '已解锁', value: 'unlocked' },
  { label: '全部', value: 'all' },
]

const route = useRoute()
const router = useRouter()
let activeRequest: AbortController | undefined
const lifetime = new AbortController()
// 同步有自己的控制器：离开页面不打断同步，用户也不再看到「点了没反应」。
let syncController: AbortController | undefined
let disposed = false

const detail = ref<SteamGameDetail | null>(null)
const loading = ref(true)
const syncing = ref(false)
const pinning = ref(false)
const savingMeta = ref(false)
const savingReview = ref(false)
const deleting = ref(false)
const error = ref('')
const syncProgress = ref('')
const filter = ref<Filter>('remaining')
const sortMode = ref<SortMode>('default')
const visibleCount = ref(50)
const coverAttempt = ref(0)
const failedIcons = reactive(new Set<string>())
const revealedKeys = reactive(new Set<string>())

const editOpen = ref(false)
const editTitle = ref('')
const editCover = ref('')
const editError = ref('')

const reviewEditing = ref(false)
const draftRating = ref<number | null>(null)
const draftNotes = ref('')
const reviewError = ref('')
const reviewInputEl = ref<HTMLTextAreaElement | null>(null)

const appId = computed(() => {
  const raw = String(route.params.appId ?? '').trim()
  if (!/^\d+$/.test(raw)) return null
  const parsed = Number(raw)
  return Number.isSafeInteger(parsed) && parsed > 0 ? parsed : null
})

const busy = computed(() => syncing.value || pinning.value || savingMeta.value || savingReview.value || deleting.value)
const displayTitle = computed(() => detail.value ? steamGameDisplayTitle(detail.value) : '')
const pageTitle = computed(() => displayTitle.value || '游戏成就详情')
const hasCustomTitle = computed(() => Boolean(detail.value?.custom_title?.trim() && detail.value.custom_title.trim() !== detail.value.title))
const monogram = computed(() => {
  const text = displayTitle.value.trim()
  return text ? Array.from(text).slice(0, 2).join('') : 'GM'
})

const coverCandidates = computed(() => detail.value ? steamGameCoverCandidates(detail.value) : [])
const activeCover = computed(() => coverCandidates.value[coverAttempt.value] ?? null)
const heroBackdropURL = computed(() => {
  if (!detail.value) return ''
  return detail.value.header_url?.trim() || activeCover.value?.url || ''
})

const progressPercent = computed(() => {
  if (!detail.value || !detail.value.achievement_count) return 0
  return Math.round(Math.min(1, detail.value.unlocked_count / detail.value.achievement_count) * 100)
})
const isPerfect = computed(() => Boolean(detail.value && detail.value.achievement_count > 0 && detail.value.unlocked_count >= detail.value.achievement_count))

const filterCounts = computed(() => {
  const list = detail.value?.achievements ?? []
  const unlocked = list.filter(item => item.unlocked).length
  return {
    remaining: list.length - unlocked,
    unlocked,
    all: list.length,
  }
})

const filtered = computed(() => {
  const list = (detail.value?.achievements ?? []).filter(
    item => filter.value === 'all' || item.unlocked === (filter.value === 'unlocked'),
  )
  return [...list].sort((a, b) => {
    const pinDiff = Number(b.pinned) - Number(a.pinned)
    if (pinDiff !== 0) return pinDiff
    if (sortMode.value === 'rarity') {
      const aPct = a.global_percent ?? Number.POSITIVE_INFINITY
      const bPct = b.global_percent ?? Number.POSITIVE_INFINITY
      if (aPct !== bPct) return aPct - bPct
    }
    return 0
  })
})

const dateFormat = new Intl.DateTimeFormat('zh-CN', { dateStyle: 'medium', timeStyle: 'short' })
const syncedAt = computed(() => detail.value ? formatDateTime(detail.value.synced_at) : '')
const hasSavedReview = computed(() => Boolean(detail.value && (detail.value.rating != null || detail.value.notes?.trim())))
const reviewUpdatedLabel = computed(() => {
  const iso = detail.value?.notes_updated_at
  if (!iso) return ''
  const formatted = formatDateTime(iso)
  return formatted ? `更新于 ${formatted}` : ''
})
const draftCharCount = computed(() => Array.from(draftNotes.value.trim()).length)
const renderedReviewHTML = computed(() => {
  const raw = detail.value?.notes?.trim()
  if (!raw) return ''
  const container = document.createElement('div')
  container.innerHTML = markdownHTML(raw, 0)
  container.querySelectorAll('h1, h2').forEach(heading => {
    const sub = document.createElement('h4')
    sub.append(...heading.childNodes)
    heading.replaceWith(sub)
  })
  return container.innerHTML
})

function formatDateTime(iso: string) {
  const date = new Date(iso)
  return Number.isNaN(date.getTime()) ? '' : dateFormat.format(date)
}

function formatGlobalPercent(value: number) {
  if (value < 0.1 && value > 0) return '<0.1'
  return value.toFixed(1)
}

function isRare(achievement: SteamAchievement) {
  return achievement.global_percent != null && achievement.global_percent < 10
}

function isMasked(achievement: SteamAchievement) {
  return achievement.hidden && !achievement.unlocked && !revealedKeys.has(achievement.key)
}

function iconSrc(achievement: SteamAchievement) {
  if (achievement.unlocked) {
    return achievement.icon_url?.trim() || achievement.icon_gray_url?.trim() || ''
  }
  return achievement.icon_gray_url?.trim() || achievement.icon_url?.trim() || ''
}

function hasMetaRow(achievement: SteamAchievement) {
  return achievement.global_percent != null || (achievement.unlocked && Boolean(achievement.unlocked_at))
}

function toggleReveal(key: string) {
  if (revealedKeys.has(key)) {
    revealedKeys.delete(key)
  } else {
    revealedKeys.add(key)
  }
}

function advanceCover() {
  coverAttempt.value++
}

function setFilter(value: Filter) {
  filter.value = value
  visibleCount.value = 50
}

function message(cause: unknown) {
  return cause instanceof Error ? cause.message : '操作失败，请重试。'
}

async function loadDetail() {
  activeRequest?.abort()
  const id = appId.value
  if (id === null) {
    detail.value = null
    loading.value = false
    error.value = '无效的游戏 AppID。'
    return
  }
  const req = new AbortController()
  activeRequest = req
  loading.value = true
  error.value = ''
  syncProgress.value = ''
  coverAttempt.value = 0
  failedIcons.clear()
  revealedKeys.clear()
  reviewEditing.value = false
  reviewError.value = ''
  try {
    const data = await getSteamGame(id, req.signal)
    if (!req.signal.aborted) {
      detail.value = data
      const allUnlocked = data.achievement_count > 0 && data.unlocked_count >= data.achievement_count
      setFilter(allUnlocked ? 'unlocked' : 'remaining')
    }
  } catch (cause) {
    if (!req.signal.aborted) {
      detail.value = null
      error.value = message(cause)
    }
  } finally {
    if (activeRequest === req) {
      loading.value = false
      activeRequest = undefined
    }
  }
}

async function syncGame() {
  if (busy.value || syncing.value || !detail.value) return
  syncing.value = true
  error.value = ''
  syncProgress.value = '正在同步 Steam 成就…'
  syncController?.abort()
  const controller = new AbortController()
  syncController = controller
  try {
    detail.value = await syncSteamGame(detail.value.app_id, controller.signal)
    coverAttempt.value = 0
    failedIcons.clear()
    syncProgress.value = ''
    if (!disposed) ElMessage.success('成就数据已同步。')
  } catch (cause) {
    syncProgress.value = ''
    if (!disposed) error.value = message(cause)
  } finally {
    if (syncController === controller) syncController = undefined
    syncing.value = false
  }
}

function handleHeroCommand(command: string | number | object) {
  if (command === 'delete') void confirmDelete()
}

async function togglePin(achievement: SteamAchievement) {
  if (busy.value || !detail.value) return
  pinning.value = true
  error.value = ''
  const pinned = !achievement.pinned
  try {
    await pinSteamAchievement(detail.value.app_id, achievement.key, pinned, lifetime.signal)
    achievement.pinned = pinned
  } catch (cause) {
    error.value = message(cause)
  } finally {
    pinning.value = false
  }
}

function openEditDialog() {
  if (!detail.value || busy.value) return
  editTitle.value = detail.value.custom_title ?? ''
  editCover.value = detail.value.custom_cover_url ?? ''
  editError.value = ''
  editOpen.value = true
}

async function saveMetadata() {
  if (!detail.value || savingMeta.value) return
  savingMeta.value = true
  editError.value = ''
  try {
    const updated = await updateSteamGame(
      detail.value.app_id,
      { custom_title: editTitle.value.trim(), custom_cover_url: editCover.value.trim() },
      lifetime.signal,
    )
    detail.value = { ...detail.value, ...updated }
    coverAttempt.value = 0
    editOpen.value = false
    ElMessage.success('游戏信息已更新。')
  } catch (cause) {
    editError.value = message(cause)
  } finally {
    savingMeta.value = false
  }
}

function openReviewEditor() {
  if (!detail.value || busy.value) return
  draftRating.value = detail.value.rating ?? null
  draftNotes.value = detail.value.notes ?? ''
  reviewError.value = ''
  reviewEditing.value = true
  void nextTick(() => { reviewInputEl.value?.focus() })
}

function cancelReviewEditor() {
  if (savingReview.value) return
  reviewEditing.value = false
  reviewError.value = ''
}

function toggleDraftRating(score: number) {
  draftRating.value = draftRating.value === score ? null : score
}

async function persistReview(rating: number | null, notes: string, doneMessage: string) {
  if (!detail.value || savingReview.value) return
  savingReview.value = true
  reviewError.value = ''
  try {
    const updated = await updateSteamGameReview(
      detail.value.app_id,
      { rating, notes },
      lifetime.signal,
    )
    detail.value = {
      ...detail.value,
      ...updated,
      rating: updated.rating ?? null,
      notes: updated.notes ?? '',
      notes_updated_at: updated.notes_updated_at ?? null,
    }
    reviewEditing.value = false
    ElMessage.success(doneMessage)
  } catch (cause) {
    reviewError.value = message(cause)
  } finally {
    savingReview.value = false
  }
}

async function saveReview() {
  await persistReview(draftRating.value, draftNotes.value, '游戏随笔已保存。')
}

async function clearReview() {
  if (!detail.value || savingReview.value) return
  try {
    await ElMessageBox.confirm(
      '确定清空这款游戏的个人评分与随笔内容？',
      '清空游戏随笔？',
      { confirmButtonText: '清空记录', cancelButtonText: '取消', type: 'warning' },
    )
  } catch {
    return
  }
  await persistReview(null, '', '游戏随笔已清空。')
}

async function confirmDelete() {
  if (!detail.value || busy.value) return
  try {
    await ElMessageBox.confirm(
      `确定移除「${displayTitle.value}」？将同时删除已保存的成就记录、个人评分与随笔，后续可随时重新添加。`,
      '删除游戏？',
      { confirmButtonText: '删除游戏', cancelButtonText: '取消', type: 'warning' },
    )
  } catch {
    return
  }
  deleting.value = true
  error.value = ''
  try {
    await deleteSteamGame(detail.value.app_id, lifetime.signal)
    await router.push('/explore/library/media/games')
  } catch (cause) {
    error.value = message(cause)
  } finally {
    deleting.value = false
  }
}

watch(appId, () => { loadDetail() })
onMounted(loadDetail)
onBeforeUnmount(() => {
  disposed = true
  activeRequest?.abort()
  lifetime.abort()
})
</script>

<style scoped>
.steam-muted { color: var(--color-text-secondary); }
.steam-error { color: var(--color-danger); overflow-wrap: anywhere; margin: 0 0 12px; }
.steam-detail-card {
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-surface);
  box-shadow: var(--studio-card-shadow);
  padding: 20px;
}
.steam-empty-actions { display: flex; flex-wrap: wrap; align-items: center; gap: 14px; }

/* Immersive Hero Banner */
.steam-hero {
  position: relative;
  overflow: hidden;
  border-radius: var(--radius-surface);
  border: 1px solid var(--color-border);
  background: var(--color-surface);
  box-shadow: var(--studio-card-shadow);
  margin-bottom: 18px;
}
.steam-hero.is-perfect {
  border-color: color-mix(in srgb, var(--color-surface) 42%, #c98c24 58%);
  box-shadow: inset 0 0 0 1px rgba(212, 162, 68, 0.2), var(--studio-card-shadow);
}
.steam-hero__backdrop {
  position: absolute;
  inset: -16px;
  background-size: cover;
  background-position: center;
  filter: blur(26px) saturate(1.1);
  opacity: 0.22;
  transform: scale(1.06);
}
.steam-hero__scrim {
  position: absolute;
  inset: 0;
  background: linear-gradient(
    95deg,
    var(--color-surface) 0%,
    color-mix(in srgb, var(--color-surface) 88%, transparent) 55%,
    color-mix(in srgb, var(--color-surface) 76%, transparent) 100%
  );
}
.steam-hero__content {
  position: relative;
  z-index: 1;
  display: flex;
  gap: 24px;
  padding: 24px;
  align-items: flex-start;
}
.steam-hero__cover {
  position: relative;
  flex: none;
  width: 148px;
  aspect-ratio: 2 / 3;
  border-radius: 14px;
  overflow: hidden;
  background: var(--color-surface-subtle);
  border: 1px solid var(--color-border);
  box-shadow: var(--studio-card-shadow);
}
.steam-hero__cover.is-perfect {
  border-color: rgba(186, 132, 38, 0.52);
}
.steam-hero__cover.is-perfect::after {
  content: '';
  position: absolute;
  inset: 5px;
  border-radius: 9px;
  border: 1px solid rgba(244, 210, 140, 0.56);
  pointer-events: none;
  z-index: 2;
}
.steam-hero__cover-img {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}
.steam-hero__cover-blur {
  position: absolute;
  inset: -12%;
  width: 124%;
  height: 124%;
  object-fit: cover;
  filter: blur(16px);
  opacity: 0.55;
}
.steam-hero__cover-fg {
  position: relative;
  z-index: 1;
  width: 100%;
  height: 100%;
  object-fit: contain;
  padding: 6px;
  box-sizing: border-box;
}
.steam-hero__cover-fallback {
  position: absolute;
  inset: 0;
  display: grid;
  place-items: center;
  background: linear-gradient(155deg, var(--color-surface-subtle), var(--color-surface-hover));
  font-size: 32px;
  font-weight: 700;
  color: var(--color-text);
  opacity: 0.72;
}
.steam-hero__info {
  flex: 1 1 auto;
  min-width: 0;
  display: grid;
  gap: 14px;
}
.steam-hero__identity {
  display: grid;
  gap: 4px;
  min-width: 0;
}
.steam-hero__status {
  display: grid;
  gap: 6px;
  min-width: 0;
}
.steam-hero__title-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
}
.steam-hero__title-row h2 {
  margin: 0;
  font-size: 24px;
  font-weight: 650;
  letter-spacing: -0.02em;
  line-height: 1.3;
  overflow-wrap: anywhere;
}
.steam-hero__official {
  margin: -4px 0 0;
  font-size: 13px;
  color: var(--color-text-secondary);
}
.steam-hero__synced {
  margin: 0;
  font-size: var(--font-meta);
  color: var(--color-text-secondary);
}
.steam-hero__progress {
  display: grid;
  gap: 8px;
  max-width: 520px;
  margin-top: 4px;
}
.steam-hero__progress-head {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  gap: 12px;
}
.steam-hero__progress-numbers {
  margin: 0;
  font-variant-numeric: tabular-nums;
}
.steam-hero__progress-numbers strong {
  font-size: 22px;
  font-weight: 650;
}
.steam-hero__progress-pct {
  font-size: 18px;
  font-weight: 650;
  font-variant-numeric: tabular-nums;
  color: var(--color-text);
}
.steam-progress-track {
  width: 100%;
  height: 8px;
  border-radius: var(--radius-pill);
  background: var(--color-surface-subtle);
  overflow: hidden;
}
.steam-progress-fill {
  height: 100%;
  border-radius: var(--radius-pill);
  background: var(--color-link);
  transition: width var(--motion-base) var(--motion-ease-standard);
}
.steam-progress-fill.is-perfect {
  background: linear-gradient(90deg, #b87d1e, #e2af4f);
}
.steam-hero__actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 6px;
}
.steam-hero__actions .el-button {
  min-height: 40px;
  margin-left: 0;
}
/* 删除是破坏性操作：次级菜单里的条目也要能一眼看出危险。 */
:global(.steam-hero-menu .el-dropdown-menu__item.is-danger) {
  color: var(--color-danger);
}

/* Personal Review & Notes */
.steam-review-prompt-wrap {
  margin-bottom: 24px;
}
.steam-review-prompt {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 13px 18px;
  border-radius: 16px;
  border: 1px dashed var(--control-border);
  background: var(--color-surface);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: 14px;
  text-align: left;
  cursor: pointer;
  transition: border-color var(--motion-base) var(--motion-ease-standard),
    background-color var(--motion-base) var(--motion-ease-standard),
    color var(--motion-base) var(--motion-ease-standard);
}
.steam-review-prompt:hover:not(:disabled) {
  border-color: var(--control-border-hover);
  background: var(--color-surface-hover);
  color: var(--color-text);
}
.steam-review-prompt:focus-visible {
  outline: 2px solid var(--color-focus);
  outline-offset: 2px;
}
.steam-review-prompt:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}
.steam-review-prompt__cta {
  flex: none;
  font-size: 13px;
  font-weight: 600;
  color: var(--color-link);
}

.steam-review-card {
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  border-radius: 18px;
  box-shadow: var(--studio-card-shadow);
  padding: 18px 22px;
  margin-bottom: 24px;
}
.steam-review-card__head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}
.steam-review-card__meta {
  flex: 1 1 auto;
  min-width: 0;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px 10px;
}
.steam-review-card__title {
  margin: 0;
  font-size: 16px;
  font-weight: 650;
  letter-spacing: -0.01em;
}
.steam-review-score {
  padding: 2px 9px;
  border-radius: var(--radius-pill);
  background: var(--steep-peach);
  color: var(--steep-sienna);
  font-size: 12px;
  font-weight: 650;
  font-variant-numeric: tabular-nums;
}
.steam-review-time {
  font-size: 12px;
  color: var(--color-text-secondary);
}
.steam-review-body {
  max-width: 74ch;
  font-size: 14.5px;
  line-height: 1.72;
  color: var(--color-text);
  overflow-wrap: anywhere;
}
.steam-review-body :deep(> :first-child) {
  margin-top: 0;
}
.steam-review-body :deep(> :last-child) {
  margin-bottom: 0;
}
.steam-review-empty-body {
  margin: 0;
  font-size: 14px;
}

.steam-review-editor {
  display: grid;
  gap: 12px;
}
.steam-review-rating-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px 14px;
}
.steam-review-label {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text);
}
.steam-rating-picker {
  display: grid;
  grid-template-columns: repeat(10, minmax(34px, 1fr));
  gap: 6px;
  max-width: 410px;
}
.steam-rating-step {
  min-height: 34px;
  padding: 0 6px;
  border-radius: 10px;
  border: 1px solid var(--control-border);
  background: var(--color-surface);
  color: var(--color-text);
  font: inherit;
  font-size: 13px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  cursor: pointer;
  transition: border-color var(--motion-base) var(--motion-ease-standard),
    background-color var(--motion-base) var(--motion-ease-standard),
    color var(--motion-base) var(--motion-ease-standard);
}
.steam-rating-step:hover:not(:disabled) {
  border-color: var(--control-border-hover);
  background: var(--color-surface-hover);
}
.steam-rating-step.is-selected {
  background: var(--color-accent);
  border-color: var(--color-accent);
  color: var(--color-canvas);
}
.steam-rating-step:focus-visible {
  outline: 2px solid var(--color-focus);
  outline-offset: 2px;
}
.steam-review-rating-hint {
  font-size: 12px;
}
.steam-review-textarea {
  width: 100%;
  min-height: 124px;
  padding: 12px 14px;
  box-sizing: border-box;
  border-radius: var(--radius-field);
  border: 1px solid var(--control-border);
  background: var(--color-surface);
  color: var(--color-text);
  font: inherit;
  font-size: 14px;
  line-height: 1.65;
  resize: vertical;
}
.steam-review-textarea:focus {
  outline: none;
  border-color: var(--color-focus);
  box-shadow: var(--focus-ring);
}
.steam-review-error {
  margin: 0;
  font-size: 13px;
}
.steam-review-footer {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.steam-review-count {
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}
.steam-review-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.steam-review-actions .el-button + .el-button {
  margin-left: 0;
}

/* Controls */
.steam-controls {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 16px;
}
.steam-filters button {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 40px;
}
.steam-filter-count {
  font-size: 12px;
  opacity: 0.78;
  font-variant-numeric: tabular-nums;
}
.steam-sort-control {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: var(--font-meta);
}
.steam-empty-note {
  padding: 20px 0;
}

/* Achievement cards */
.steam-achievement-list {
  display: grid;
  gap: 10px;
  list-style: none;
  margin: 0;
  padding: 0;
}
.steam-achievement-card {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 14px 16px;
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  border-radius: 16px;
  box-shadow: var(--studio-card-shadow);
  min-width: 0;
}
.steam-achievement-card.is-pinned {
  border-color: var(--control-border-hover);
}
.steam-achievement-icon {
  position: relative;
  flex: none;
  width: 56px;
  height: 56px;
  border-radius: 12px;
  overflow: hidden;
  background: var(--color-surface-subtle);
  border: 1px solid var(--color-border);
  display: grid;
  place-items: center;
}
.steam-achievement-icon img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}
.steam-achievement-icon.is-locked img {
  filter: grayscale(1) opacity(0.75);
}
.steam-achievement-icon.is-rare {
  border-color: #c88a2e;
  box-shadow: 0 0 0 2px rgba(200, 138, 46, 0.22);
}
.steam-achievement-icon__fallback {
  font-size: 22px;
  color: var(--color-text-secondary);
}

.steam-achievement-copy {
  flex: 1 1 auto;
  min-width: 0;
  display: grid;
  gap: 4px;
  overflow-wrap: anywhere;
}
.steam-achievement-title-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}
.steam-achievement-name {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text);
}
.steam-rare-badge {
  padding: 1px 8px;
  border-radius: var(--radius-pill);
  background: var(--steep-peach);
  color: var(--steep-sienna);
  font-size: 11px;
  font-weight: 650;
}
.steam-pin-badge {
  padding: 1px 8px;
  border-radius: var(--radius-pill);
  background: var(--color-surface-subtle);
  color: var(--color-text-secondary);
  font-size: 11px;
  font-weight: 600;
}
.steam-status-pill {
  padding: 1px 8px;
  border-radius: var(--radius-pill);
  background: var(--color-surface-subtle);
  color: var(--color-text-secondary);
  font-size: 11px;
}
.steam-status-pill.is-unlocked {
  color: var(--color-success, #2a7a4b);
}
.steam-achievement-desc {
  margin: 0;
  font-size: 13px;
  line-height: 1.55;
  color: var(--color-text-secondary);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
.steam-achievement-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  justify-content: space-between;
  gap: 6px 12px;
  margin-top: 2px;
  font-size: 12px;
  color: var(--color-text-secondary);
  font-variant-numeric: tabular-nums;
}
.steam-achievement-meta__pct {
  margin-left: auto;
  text-align: right;
}

.steam-achievement-actions {
  flex: none;
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
}
.steam-achievement-actions .el-button {
  min-height: 36px;
  margin-left: 0;
}
.steam-achievement-actions .el-button[aria-disabled='true'] {
  opacity: 0.7;
  cursor: default;
}

.steam-load-more {
  display: flex;
  justify-content: center;
  margin-top: 18px;
}

/* Edit dialog */
.steam-edit-form {
  display: grid;
  gap: 10px;
}
.steam-edit-form p {
  margin: 0;
  font-size: 13px;
}
.steam-edit-form label {
  font-weight: 600;
  font-size: 13px;
  margin-top: 4px;
}
.steam-edit-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 8px;
}
.steam-edit-actions .el-button + .el-button {
  margin-left: 0;
}

.steam-detail-page .el-button:focus-visible,
.steam-filters button:focus-visible {
  outline: 2px solid var(--color-focus);
  outline-offset: 2px;
}

@media (prefers-reduced-motion: reduce) {
  .steam-progress-fill {
    transition: none;
  }
}

@media (max-width: 700px) {
  .steam-hero__content {
    flex-direction: column;
    padding: 18px;
    gap: 16px;
  }
  .steam-hero__cover {
    width: 112px;
  }
  .steam-hero__title-row h2 {
    font-size: 20px;
  }
  .steam-review-card {
    padding: 14px 16px;
  }
  .steam-rating-picker {
    width: 100%;
    max-width: none;
    grid-template-columns: repeat(5, minmax(0, 1fr));
  }
  .steam-rating-step {
    min-height: 40px;
  }
  .steam-review-actions .el-button {
    min-height: 40px;
  }
  .steam-filters button {
    min-height: 44px;
  }
  .steam-achievement-card {
    flex-wrap: wrap;
    padding: 12px 14px;
    gap: 12px;
  }
  .steam-achievement-actions {
    width: 100%;
    justify-content: flex-end;
  }
  .steam-achievement-actions .el-button {
    min-height: 40px;
  }
}
</style>
