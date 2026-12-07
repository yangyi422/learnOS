<template>
  <PageShell class="media-page steam-page">
    <PageHeader title="游戏成就" :description="catalog ? `Steam · 共 ${catalog.games.length} 款` : 'Steam'">
      <template #breadcrumbs>
        <nav class="library-breadcrumb">
          <RouterLink to="/explore/library">我的资料库</RouterLink><span>/</span>
          <RouterLink to="/explore/library/media">媒体中心</RouterLink><span>/</span><span>游戏</span>
        </nav>
      </template>
      <template #actions>
        <RouterLink class="library-entry-link" to="/explore/library/media">返回媒体中心</RouterLink>
        <el-button v-if="catalog?.configured" :aria-expanded="setupOpen" aria-controls="steam-settings" :disabled="busy" @click="toggleSetup">Steam 设置</el-button>
      </template>
    </PageHeader>

    <p v-if="loading" role="status" class="steam-muted">正在读取游戏…</p>
    <div v-else-if="!catalog" class="steam-message">
      <p role="alert">{{ error }}</p>
      <el-button @click="loadCatalog">重新加载</el-button>
    </div>
    <template v-else>
      <section v-if="!catalog.configured || setupOpen" id="steam-settings" class="steam-message" aria-labelledby="steam-setup">
        <h2 id="steam-setup">{{ catalog.configured ? 'Steam 同步设置' : '配置 Steam 同步' }}</h2>
        <p v-if="catalog.configuration_source === 'environment'">当前由后端环境变量配置。可在服务端修改相应设置。</p>
        <p v-else-if="!secureContext">请通过本机地址（localhost 或 127.0.0.1）或 HTTPS 打开 LearnOS 后填写密钥。</p>
        <form v-else class="steam-config" @submit.prevent="saveSetup">
          <p v-if="catalog.configuration_source === 'page'">Steam 已配置。更新时请重新填写两项。</p>
          <label for="steam-id">SteamID64</label>
          <el-input id="steam-id" v-model="steamID" inputmode="numeric" autocomplete="off" :maxlength="17" placeholder="17 位数字" :disabled="configuring" />
          <label for="steam-key">Steam Web API Key</label>
          <el-input id="steam-key" v-model="steamKey" type="password" autocomplete="new-password" :maxlength="256" :disabled="configuring" />
          <a class="library-entry-link" href="https://steamcommunity.com/dev/apikey" target="_blank" rel="noopener noreferrer">获取或管理 Steam API Key</a>
          <div class="steam-config-actions">
            <el-button type="primary" native-type="submit" :loading="configuring" :disabled="busy || !/^\d{17}$/.test(steamID.trim()) || !steamKey.trim()">保存配置</el-button>
            <el-button v-if="catalog.configuration_source === 'page'" :disabled="busy" @click="clearSetup">清除配置</el-button>
          </div>
        </form>
      </section>

      <p v-if="setupStatus" class="steam-muted" role="status">{{ setupStatus }}</p>

      <section v-if="catalog.games.length" class="steam-summary" aria-label="游戏成就汇总">
        <article class="steam-stat-card">
          <span class="steam-stat-card__label">已追踪游戏</span>
          <strong class="steam-stat-card__value">{{ catalog.games.length }}</strong>
          <span class="steam-stat-card__hint">Steam 成就库</span>
        </article>
        <article class="steam-stat-card">
          <span class="steam-stat-card__label">累计已解锁</span>
          <strong class="steam-stat-card__value">{{ summary.unlocked }}</strong>
          <span class="steam-stat-card__hint">共 {{ summary.total }} 项成就</span>
        </article>
        <article class="steam-stat-card" :class="{ 'is-gold': summary.perfect > 0 }">
          <span class="steam-stat-card__label">全成就游戏</span>
          <strong class="steam-stat-card__value">{{ summary.perfect }}</strong>
          <span class="steam-stat-card__hint">100% 达成</span>
        </article>
      </section>

      <form v-if="catalog.games.length" class="media-toolbar" @submit.prevent="librarySearch = libraryQuery.trim()">
        <el-input v-model="libraryQuery" aria-label="搜索已添加的游戏" placeholder="搜索已添加的游戏" clearable @clear="librarySearch = ''" />
        <el-select v-model="sort" aria-label="排序">
          <el-option value="synced" label="最近同步" />
          <el-option value="progress" label="按完成度" />
          <el-option value="rating" label="按个人评分" />
          <el-option value="title" label="按名称" />
        </el-select>
        <div class="steam-toolbar-actions">
          <div class="media-view-toggle" role="group" aria-label="视图">
            <button type="button" :aria-pressed="gallery" @click="gallery = true">画廊</button>
            <button type="button" :aria-pressed="!gallery" @click="gallery = false">列表</button>
          </div>
          <el-button native-type="submit">搜索</el-button>
          <el-button v-if="catalog.configured" :aria-expanded="addOpen" :disabled="busy" @click="addOpen = !addOpen">{{ addOpen ? '收起添加' : '添加游戏' }}</el-button>
        </div>
      </form>

      <form v-if="catalog.configured && (addOpen || !catalog.games.length)" class="steam-add" @submit.prevent="findOrAddGame">
        <label for="steam-game-link">添加 Steam 游戏</label>
        <div class="steam-add-fields">
          <el-input id="steam-game-link" v-model="gameLink" placeholder="游戏名称、Steam 商店链接或 AppID" :maxlength="2048" :disabled="adding || searching" />
          <el-button type="primary" native-type="submit" :loading="adding || searching" :disabled="busy || !gameLink.trim()">
            {{ directInput ? '添加并同步' : '搜索游戏' }}
          </el-button>
        </div>
        <p v-if="searching" class="steam-muted" role="status">正在搜索 Steam 商店…</p>
        <template v-else-if="matches">
          <ul v-if="matches.length" class="steam-matches" aria-label="Steam 游戏搜索结果">
            <li v-for="game in matches" :key="game.app_id">
              <div><strong>{{ game.title }}</strong><span class="steam-muted">AppID {{ game.app_id }}</span></div>
              <el-button :disabled="busy" :aria-label="`添加并同步 ${game.title}（AppID ${game.app_id}）`" @click="addGame(String(game.app_id))">添加并同步</el-button>
            </li>
          </ul>
          <p v-else class="steam-muted" role="status">没有找到匹配的游戏。可以试试别名、英文名或 AppID。</p>
        </template>
      </form>

      <p v-if="error" class="steam-error" role="alert">{{ error }}</p>

      <section v-if="catalog.games.length" class="media-results">
        <ul v-if="filteredGames.length" :class="gallery ? 'steam-grid' : 'steam-list'" aria-label="我的游戏">
          <li v-for="game in filteredGames" :key="game.app_id">
            <RouterLink
              :to="`/explore/library/media/games/${game.app_id}`"
              :class="[gallery ? 'steam-game-card' : 'steam-game-row', { 'is-perfect': isPerfect(game) }]"
            >
              <div
                :class="[
                  gallery ? 'steam-game-cover' : 'steam-game-row__cover',
                  { 'is-header-fallback': coverFor(game)?.isHeader },
                ]"
                aria-hidden="true"
              >
                <template v-if="coverFor(game)">
                  <img
                    v-if="coverFor(game)?.isHeader"
                    class="steam-game-cover__backdrop"
                    :src="coverFor(game)?.url"
                    loading="lazy"
                    decoding="async"
                    referrerpolicy="no-referrer"
                    alt=""
                  />
                  <img
                    :class="coverFor(game)?.isHeader ? 'steam-game-cover__fg' : 'steam-game-cover__img'"
                    :src="coverFor(game)?.url"
                    loading="lazy"
                    decoding="async"
                    referrerpolicy="no-referrer"
                    alt=""
                    @error="advanceCover(game.app_id)"
                  />
                </template>
                <div v-else class="steam-game-cover__fallback">
                  <span class="steam-game-cover__monogram">{{ monogram(game) }}</span>
                  <span class="steam-game-cover__empty-label">暂无封面</span>
                </div>
                <SteamPerfectSeal v-if="gallery && isPerfect(game)" variant="corner" class="steam-perfect-corner" />
              </div>

              <div :class="gallery ? 'steam-game-card__body' : 'steam-game-row__body'">
                <div class="steam-game-card__head">
                  <strong class="steam-game-card__title" :title="displayTitle(game)">{{ displayTitle(game) }}</strong>
                  <SteamPerfectSeal v-if="!gallery && isPerfect(game)" variant="inline" />
                  <span v-if="game.rating != null" class="steam-rating-pill">{{ game.rating }} 分</span>
                </div>

                <div v-if="game.achievement_count > 0" class="steam-game-card__progress">
                  <div class="steam-progress-track" aria-hidden="true">
                    <div
                      class="steam-progress-fill"
                      :class="{ 'is-perfect': isPerfect(game) }"
                      :style="{ width: `${progressPercent(game)}%` }"
                    />
                  </div>
                  <div class="steam-game-card__meta">
                    <span>{{ game.unlocked_count }} / {{ game.achievement_count }} 已解锁</span>
                    <span class="steam-game-card__pct">{{ progressPercent(game) }}%</span>
                  </div>
                </div>
                <p v-else class="steam-game-card__empty">暂无 Steam 成就</p>
              </div>

              <span v-if="!gallery" class="steam-game-row__synced">
                {{ formatShortDate(game.synced_at) }}
              </span>
            </RouterLink>
          </li>
        </ul>
        <EmptyState
          v-else
          title="没有符合条件的游戏"
          description="清除搜索词后可以重新浏览已添加的游戏。"
          action-label="清除搜索"
          @action="clearSearch"
        />
      </section>
      <p v-else-if="catalog.configured && matches === null && !searching" class="media-muted">添加一款 Steam 游戏，开始追踪成就。</p>
    </template>
  </PageShell>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessageBox } from 'element-plus'
import EmptyState from '@/components/EmptyState.vue'
import PageHeader from '@/components/PageHeader.vue'
import PageShell from '@/components/PageShell.vue'
import SteamPerfectSeal from '@/components/media/SteamPerfectSeal.vue'
import {
  addSteamGame,
  clearSteamConfiguration,
  listSteamGames,
  saveSteamConfiguration,
  searchSteamGames,
  steamGameCoverCandidates,
  steamGameDisplayTitle,
  type SteamCatalog,
  type SteamCoverCandidate,
  type SteamGame,
  type SteamSearchResult,
} from '@/api/steamGames'
import '@/library.css'

const router = useRouter()
const lifetime = new AbortController()
const catalog = ref<SteamCatalog | null>(null)
const gallery = ref(true)
const sort = ref<'synced' | 'progress' | 'rating' | 'title'>('synced')
const libraryQuery = ref('')
const librarySearch = ref('')
const addOpen = ref(false)
const gameLink = ref('')
const error = ref('')
const loading = ref(true)
const adding = ref(false)
const configuring = ref(false)
const searching = ref(false)
const setupOpen = ref(false)
const setupStatus = ref('')
const steamID = ref('')
const steamKey = ref('')
const matches = ref<SteamSearchResult[] | null>(null)
const coverAttempts = reactive<Record<number, number>>({})
const secureContext = window.isSecureContext
const directInput = computed(() => /^(?:\d+$|https?:\/\/)/i.test(gameLink.value.trim()))
const busy = computed(() => adding.value || configuring.value || searching.value)

const summary = computed(() => {
  const games = catalog.value?.games ?? []
  let unlocked = 0
  let total = 0
  let perfect = 0
  for (const game of games) {
    unlocked += game.unlocked_count
    total += game.achievement_count
    if (game.achievement_count > 0 && game.unlocked_count >= game.achievement_count) {
      perfect++
    }
  }
  return { unlocked, total, perfect }
})

const filteredGames = computed(() => {
  const term = librarySearch.value.toLocaleLowerCase()
  const games = (catalog.value?.games ?? []).filter(game => {
    if (!term) return true
    const primary = displayTitle(game).toLocaleLowerCase()
    const official = game.title.toLocaleLowerCase()
    return primary.includes(term) || official.includes(term)
  })
  const list = [...games]
  if (sort.value === 'title') {
    list.sort((left, right) => displayTitle(left).localeCompare(displayTitle(right), 'zh-CN'))
  } else if (sort.value === 'progress') {
    list.sort((left, right) => {
      const diff = progressRatio(right) - progressRatio(left)
      if (diff !== 0) return diff
      return right.unlocked_count - left.unlocked_count
    })
  } else if (sort.value === 'rating') {
    list.sort((left, right) => {
      const lr = left.rating ?? -1
      const rr = right.rating ?? -1
      if (rr !== lr) return rr - lr
      return progressRatio(right) - progressRatio(left)
    })
  }
  return list
})

const shortDateFormat = new Intl.DateTimeFormat('zh-CN', { month: 'short', day: 'numeric' })

function displayTitle(game: SteamGame) {
  return steamGameDisplayTitle(game)
}

function monogram(game: SteamGame) {
  const text = displayTitle(game).trim()
  return text ? Array.from(text).slice(0, 2).join('') : 'GM'
}

// 封面候选按 AppID 缓存一次：模板里不再重复求值，也不需要非空断言。
const coverByApp = computed(() => {
  const map = new Map<number, SteamCoverCandidate | null>()
  for (const game of catalog.value?.games ?? []) {
    const candidates = steamGameCoverCandidates(game)
    const index = coverAttempts[game.app_id] ?? 0
    map.set(game.app_id, candidates[index] ?? null)
  }
  return map
})

function coverFor(game: SteamGame) {
  return coverByApp.value.get(game.app_id) ?? undefined
}

function advanceCover(appId: number) {
  coverAttempts[appId] = (coverAttempts[appId] ?? 0) + 1
}

function clearSearch() {
  libraryQuery.value = ''
  librarySearch.value = ''
}

function progressRatio(game: SteamGame) {
  if (!game.achievement_count) return 0
  return Math.min(1, game.unlocked_count / game.achievement_count)
}

function progressPercent(game: SteamGame) {
  return Math.round(progressRatio(game) * 100)
}

function isPerfect(game: SteamGame) {
  return game.achievement_count > 0 && game.unlocked_count >= game.achievement_count
}

function formatShortDate(iso: string) {
  const date = new Date(iso)
  return Number.isNaN(date.getTime()) ? '' : shortDateFormat.format(date)
}

function message(cause: unknown) {
  return cause instanceof Error ? cause.message : '操作失败，请重试。'
}

function resetSetup() {
  steamID.value = ''
  steamKey.value = ''
}

function toggleSetup() {
  setupOpen.value = !setupOpen.value
  setupStatus.value = ''
  resetSetup()
}

async function saveSetup() {
  if (!catalog.value || busy.value || !secureContext || catalog.value.configuration_source === 'environment' ||
      !/^\d{17}$/.test(steamID.value.trim()) || !steamKey.value.trim()) return
  configuring.value = true
  error.value = ''
  setupStatus.value = ''
  try {
    Object.assign(catalog.value, await saveSteamConfiguration(steamID.value.trim(), steamKey.value.trim(), lifetime.signal))
    resetSetup()
    setupOpen.value = false
    setupStatus.value = 'Steam 配置已保存，可以添加或同步游戏。'
  } catch (cause) {
    error.value = message(cause)
  } finally {
    configuring.value = false
  }
}

async function clearSetup() {
  if (!catalog.value || busy.value || !secureContext || catalog.value.configuration_source !== 'page') return
  configuring.value = true
  error.value = ''
  setupStatus.value = ''
  try {
    try {
      await ElMessageBox.confirm('清除后将停止 Steam 同步，已保存的成就和置顶记录仍可查看。', '清除 Steam 配置？', {
        confirmButtonText: '清除配置', cancelButtonText: '取消',
      })
    } catch {
      return
    }
    Object.assign(catalog.value, await clearSteamConfiguration(lifetime.signal))
    resetSetup()
    setupOpen.value = false
  } catch (cause) {
    error.value = message(cause)
  } finally {
    configuring.value = false
  }
}

async function loadCatalog() {
  loading.value = true
  error.value = ''
  try {
    catalog.value = await listSteamGames(lifetime.signal)
  } catch (cause) {
    error.value = message(cause)
  } finally {
    loading.value = false
  }
}

async function findOrAddGame() {
  const query = gameLink.value.trim()
  if (busy.value || !catalog.value?.configured || !query) return
  if (directInput.value) {
    await addGame(query)
    return
  }
  searching.value = true
  matches.value = null
  error.value = ''
  try {
    matches.value = await searchSteamGames(query, lifetime.signal)
  } catch (cause) {
    error.value = message(cause)
  } finally {
    searching.value = false
  }
}

async function addGame(input: string) {
  if (busy.value || !catalog.value?.configured) return
  adding.value = true
  error.value = ''
  try {
    const added = await addSteamGame(input, lifetime.signal)
    const { achievements: _achievements, ...summaryItem } = added
    catalog.value.games = [summaryItem, ...catalog.value.games.filter(item => item.app_id !== added.app_id)]
    addOpen.value = false
    libraryQuery.value = ''
    librarySearch.value = ''
    gameLink.value = ''
    matches.value = null
    await router.push(`/explore/library/media/games/${added.app_id}`)
  } catch (cause) {
    error.value = message(cause)
  } finally {
    adding.value = false
  }
}

watch(gameLink, () => { matches.value = null })
onMounted(loadCatalog)
onBeforeUnmount(() => {
  lifetime.abort()
})
</script>

<style scoped>
.steam-page h2 { margin: 0; font-size: 18px; font-weight: 600; overflow-wrap: anywhere; }
.steam-muted { color: var(--color-text-secondary); }
.steam-message, .steam-add {
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-surface);
  box-shadow: var(--studio-card-shadow);
  padding: 20px;
  margin: 0 0 20px;
  min-width: 0;
}
.steam-message p { margin: 6px 0 0; color: var(--color-text-secondary); }
.steam-message p[role='alert'] { margin: 0 0 12px; }
.steam-config { display: grid; max-width: 440px; gap: 8px; margin-top: 12px; }
.steam-config label { font-weight: 600; }
.steam-config :deep(.el-input__wrapper) { min-height: 44px; }
.steam-config a { width: fit-content; }
.steam-config-actions { display: flex; flex-wrap: wrap; gap: 8px; }
.steam-config-actions .el-button + .el-button { margin-left: 0; }
.steam-add { display: grid; gap: 8px; }
.steam-add label { font-weight: 600; }
.steam-add-fields { display: flex; align-items: stretch; gap: 8px; max-width: 620px; }
.steam-add-fields .el-input { min-width: 0; }
.steam-add p[role='status'] { margin: 4px 0 0; }
.steam-matches { list-style: none; margin: 6px 0 0; padding: 0; max-width: 620px; }
.steam-matches li { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 8px 0; border-top: 1px solid var(--color-border); }
.steam-matches li div { display: grid; min-width: 0; gap: 4px; overflow-wrap: anywhere; }
.steam-matches li span { font-size: 13px; }
.steam-page .el-button { min-height: 44px; }
.steam-error { color: var(--color-danger); overflow-wrap: anywhere; }
.steam-toolbar-actions { display: flex; flex: 1 0 100%; flex-wrap: wrap; gap: 12px; align-items: center; }
.steam-toolbar-actions > .el-button { min-height: 32px; margin-left: 0; }
.steam-page .el-button:focus-visible { outline: 2px solid var(--color-focus); outline-offset: 2px; }

/* Summary strip */
.steam-summary {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
  margin: 4px 0 6px;
}
.steam-stat-card {
  display: grid;
  gap: 2px;
  padding: 14px 18px;
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  border-radius: 16px;
  box-shadow: var(--studio-card-shadow);
  min-width: 0;
}
.steam-stat-card__label {
  font-size: 12px;
  color: var(--color-text-secondary);
}
.steam-stat-card__value {
  font-size: 26px;
  font-weight: 650;
  line-height: 1.2;
  letter-spacing: -0.02em;
  font-variant-numeric: tabular-nums;
  color: var(--color-text);
}
.steam-stat-card.is-gold .steam-stat-card__value {
  color: var(--steep-sienna);
}
.steam-stat-card__hint {
  font-size: 12px;
  color: var(--color-text-secondary);
}

/* Gallery grid */
.steam-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(196px, 1fr));
  gap: 18px;
  list-style: none;
  margin: 0;
  padding: 0;
}
.steam-grid > li { min-width: 0; }
.steam-game-card {
  display: flex;
  flex-direction: column;
  height: 100%;
  padding: 12px;
  gap: 12px;
  text-decoration: none;
  color: inherit;
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  border-radius: 18px;
  box-shadow: var(--studio-card-shadow);
  transition: transform var(--motion-base) var(--motion-ease-standard),
    border-color var(--motion-base) var(--motion-ease-standard),
    box-shadow var(--motion-base) var(--motion-ease-standard);
}
@media (hover: hover) {
  .steam-game-card:hover {
    transform: translateY(-2px);
    border-color: var(--control-border-hover);
    box-shadow: var(--studio-card-shadow-hover);
  }
}
.steam-game-card:focus-visible,
.steam-game-row:focus-visible {
  outline: 2px solid var(--color-focus);
  outline-offset: 2px;
}

.steam-game-cover {
  position: relative;
  width: 100%;
  aspect-ratio: 2 / 3;
  border-radius: 12px;
  overflow: hidden;
  background: var(--color-surface-subtle);
  border: 1px solid var(--color-border);
}
.steam-game-cover__img {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}
.steam-game-cover__backdrop {
  position: absolute;
  inset: -12%;
  width: 124%;
  height: 124%;
  object-fit: cover;
  filter: blur(18px) saturate(1.15);
  opacity: 0.55;
  transform: scale(1.06);
}
.steam-game-cover__fg {
  position: relative;
  z-index: 1;
  width: 100%;
  height: 100%;
  object-fit: contain;
  display: block;
  padding: 6px;
  box-sizing: border-box;
}
.steam-game-cover__fallback {
  position: absolute;
  inset: 0;
  display: grid;
  place-content: center;
  justify-items: center;
  gap: 8px;
  padding: 16px;
  text-align: center;
  background: linear-gradient(155deg, var(--color-surface-subtle), var(--color-surface-hover));
  color: var(--color-text-secondary);
}
.steam-game-cover__monogram {
  font-size: 28px;
  font-weight: 700;
  letter-spacing: -0.02em;
  color: var(--color-text);
  opacity: 0.72;
}
.steam-game-cover__empty-label {
  font-size: 12px;
  color: var(--color-text-secondary);
}

.steam-perfect-corner {
  position: absolute;
  top: 8px;
  right: 8px;
  z-index: 3;
}

.steam-game-card.is-perfect,
.steam-game-row.is-perfect {
  border-color: color-mix(in srgb, var(--color-surface) 42%, #c98c24 58%);
  box-shadow: inset 0 0 0 1px rgba(212, 162, 68, 0.2), var(--studio-card-shadow);
}
@media (hover: hover) {
  .steam-game-card.is-perfect:hover,
  .steam-game-row.is-perfect:hover {
    border-color: color-mix(in srgb, var(--color-surface) 22%, #d69a2e 78%);
    box-shadow: inset 0 0 0 1px rgba(212, 162, 68, 0.3), var(--studio-card-shadow-hover);
  }
}

.steam-game-card.is-perfect .steam-game-cover {
  border-color: color-mix(in srgb, var(--color-surface) 48%, #c98c24 52%);
}
.steam-game-card.is-perfect .steam-game-cover::after {
  content: '';
  position: absolute;
  inset: 5px;
  border-radius: 8px;
  border: 1px solid rgba(244, 210, 140, 0.56);
  pointer-events: none;
  z-index: 2;
}
.steam-game-row.is-perfect .steam-game-row__cover {
  border-color: color-mix(in srgb, var(--color-surface) 42%, #c98c24 58%);
}

.steam-rating-pill {
  flex: none;
  margin-left: auto;
  padding: 2px 7px;
  border-radius: var(--radius-pill);
  background: var(--color-surface-subtle);
  border: 1px solid var(--color-border);
  color: var(--color-text);
  font-size: 11px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  line-height: 1.4;
}

.steam-game-card__body {
  display: flex;
  flex-direction: column;
  gap: 8px;
  flex: 1 1 auto;
  min-width: 0;
}
.steam-game-card__head {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}
.steam-game-card__title {
  font-size: var(--font-card-title);
  font-weight: 600;
  line-height: 1.4;
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  overflow: hidden;
  overflow-wrap: anywhere;
}
.steam-game-card__progress {
  margin-top: auto;
  display: grid;
  gap: 6px;
}
.steam-progress-track {
  width: 100%;
  height: 6px;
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
.steam-game-card__meta {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  gap: 8px;
  font-size: 12px;
  color: var(--color-text-secondary);
  font-variant-numeric: tabular-nums;
}
.steam-game-card__pct {
  font-weight: 600;
  color: var(--color-text);
}
.steam-game-card__empty {
  margin: auto 0 0;
  font-size: 12px;
  color: var(--color-text-secondary);
}

/* List view */
.steam-list {
  display: grid;
  gap: 10px;
  list-style: none;
  margin: 0;
  padding: 0;
}
.steam-list > li { min-width: 0; }
.steam-game-row {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 12px 16px;
  text-decoration: none;
  color: inherit;
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  border-radius: 16px;
  box-shadow: var(--studio-card-shadow);
  transition: border-color var(--motion-base) var(--motion-ease-standard),
    box-shadow var(--motion-base) var(--motion-ease-standard);
}
@media (hover: hover) {
  .steam-game-row:hover {
    border-color: var(--control-border-hover);
    box-shadow: var(--studio-card-shadow-hover);
  }
}
.steam-game-row__cover {
  position: relative;
  flex: none;
  width: 48px;
  height: 68px;
  border-radius: 8px;
  overflow: hidden;
  background: var(--color-surface-subtle);
  border: 1px solid var(--color-border);
}
.steam-game-row__cover .steam-game-cover__monogram {
  font-size: 14px;
}
.steam-game-row__cover .steam-game-cover__empty-label {
  display: none;
}
.steam-game-row__body {
  display: grid;
  gap: 6px;
  flex: 1 1 auto;
  min-width: 0;
}
.steam-game-row__body .steam-progress-track {
  max-width: 280px;
}
.steam-game-row__body .steam-game-card__meta {
  justify-content: flex-start;
  gap: 12px;
}
.steam-game-row__synced {
  flex: none;
  font-size: 12px;
  color: var(--color-text-secondary);
  font-variant-numeric: tabular-nums;
}

@media (max-width: 700px) {
  .steam-summary { grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 8px; }
  .steam-stat-card { padding: 12px; }
  .steam-stat-card__value { font-size: 20px; }
  .steam-grid { grid-template-columns: repeat(auto-fill, minmax(150px, 1fr)); gap: 12px; }
  .steam-toolbar-actions > .el-button, .steam-toolbar-actions .media-view-toggle button { min-height: 44px; }
  .steam-game-row__synced { display: none; }
}
@media (max-width: 480px) {
  .steam-message, .steam-add { padding: 14px; }
  .steam-add-fields { display: grid; }
}

/* 减弱动效偏好下不做位移与渐变，只保留颜色与描边变化。 */
@media (prefers-reduced-motion: reduce) {
  .steam-game-card:hover,
  .steam-game-row:hover {
    transform: none;
  }
  .steam-progress-fill {
    transition: none;
  }
}
</style>
