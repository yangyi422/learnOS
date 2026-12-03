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
      <p v-if="statusMessage" class="steam-muted" role="status">{{ statusMessage }}</p>

      <section class="steam-hero" aria-label="游戏概览">
        <div
          v-if="heroBackdropURL"
          class="steam-hero__backdrop"
          :style="{ backgroundImage: `url(${heroBackdropURL})` }"
          aria-hidden="true"
        />
        <div class="steam-hero__scrim" aria-hidden="true" />

        <div class="steam-hero__content">
          <div
            :class="['steam-hero__cover', { 'is-header-fallback': activeCover?.isHeader }]"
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
            <div class="steam-hero__title-row">
              <h2>{{ displayTitle }}</h2>
              <span v-if="isPerfect" class="steam-perfect-pill">全成就</span>
            </div>
            <p v-if="hasCustomTitle" class="steam-hero__official">官方名称：{{ detail.title }}</p>
            <p class="steam-hero__synced">上次同步 {{ syncedAt }}</p>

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

            <div class="steam-hero__actions">
              <el-button type="primary" :loading="syncing" :disabled="busy" @click="syncGame">同步成就</el-button>
              <el-button :disabled="busy" @click="openEditDialog">编辑名称 / 封面</el-button>
              <el-button :loading="deleting" :disabled="busy" @click="confirmDelete">删除游戏</el-button>
            </div>
          </div>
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
                <span v-if="achievement.global_percent != null">
                  全球 {{ formatGlobalPercent(achievement.global_percent) }}% 玩家达成
                </span>
                <span v-if="achievement.unlocked && achievement.unlocked_at">
                  解锁于 {{ formatDateTime(achievement.unlocked_at) }}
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
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessageBox } from 'element-plus'
import PageHeader from '@/components/PageHeader.vue'
import PageShell from '@/components/PageShell.vue'
import {
  deleteSteamGame,
  getSteamGame,
  pinSteamAchievement,
  steamGameCoverCandidates,
  steamGameDisplayTitle,
  syncSteamGame,
  updateSteamGame,
  type SteamAchievement,
  type SteamGameDetail,
} from '@/api/steamGames'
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

const detail = ref<SteamGameDetail | null>(null)
const loading = ref(true)
const syncing = ref(false)
const pinning = ref(false)
const savingMeta = ref(false)
const deleting = ref(false)
const error = ref('')
const statusMessage = ref('')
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

const appId = computed(() => {
  const raw = String(route.params.appId ?? '').trim()
  if (!/^\d+$/.test(raw)) return null
  const parsed = Number(raw)
  return Number.isSafeInteger(parsed) && parsed > 0 ? parsed : null
})

const busy = computed(() => syncing.value || pinning.value || savingMeta.value || deleting.value)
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
  statusMessage.value = ''
  coverAttempt.value = 0
  failedIcons.clear()
  revealedKeys.clear()
  try {
    const data = await getSteamGame(id, req.signal)
    if (!req.signal.aborted) {
      detail.value = data
      setFilter('remaining')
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
  if (busy.value || !detail.value) return
  syncing.value = true
  error.value = ''
  statusMessage.value = ''
  try {
    detail.value = await syncSteamGame(detail.value.app_id, lifetime.signal)
    coverAttempt.value = 0
    failedIcons.clear()
    statusMessage.value = '成就数据已同步。'
  } catch (cause) {
    error.value = message(cause)
  } finally {
    syncing.value = false
  }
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
    statusMessage.value = '游戏信息已更新。'
  } catch (cause) {
    editError.value = message(cause)
  } finally {
    savingMeta.value = false
  }
}

async function confirmDelete() {
  if (!detail.value || busy.value) return
  try {
    await ElMessageBox.confirm(
      `确定移除「${displayTitle.value}」？将同时删除已保存的成就记录和置顶状态，后续可随时重新添加。`,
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
  margin-bottom: 24px;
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
  gap: 10px;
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
  transition: width 240ms ease;
}
.steam-progress-fill.is-perfect {
  background: #c88a2e;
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

.steam-perfect-pill {
  padding: 3px 10px;
  border-radius: var(--radius-pill);
  background: var(--steep-peach);
  color: var(--steep-sienna);
  font-size: 12px;
  font-weight: 650;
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
}
.steam-achievement-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  margin-top: 2px;
  font-size: 12px;
  color: var(--color-text-secondary);
  font-variant-numeric: tabular-nums;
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
