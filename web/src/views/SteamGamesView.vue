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
      <form v-if="catalog.games.length" class="media-toolbar" @submit.prevent="librarySearch = libraryQuery.trim()">
        <el-input v-model="libraryQuery" aria-label="搜索已添加的游戏" placeholder="搜索已添加的游戏" clearable @clear="librarySearch = ''" />
        <el-select v-model="sort" aria-label="排序">
          <el-option value="synced" label="最近同步" />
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
        <MediaCatalogItems v-if="catalogItems.length" :items="catalogItems" :gallery="gallery" :disabled="busy" label="我的游戏" @open="openGame" />
        <el-empty v-else description="没有符合条件的游戏" />
      </section>
      <p v-else-if="catalog.configured && matches === null && !searching" class="media-muted">添加一款 Steam 游戏，开始追踪成就。</p>

      <el-dialog
        :model-value="selectedID !== null" :title="selectedTitle" width="min(760px, 92vw)"
        :show-close="!syncing && !pinning" :close-on-click-modal="!syncing && !pinning"
        :close-on-press-escape="!syncing && !pinning" destroy-on-close @close="closeGame"
      >
        <p v-if="detailError" class="steam-error" role="alert">{{ detailError }}</p>
        <p v-if="reading" role="status" class="steam-muted">正在读取成就…</p>
        <section v-else-if="detail" class="steam-detail" aria-label="成就详情">
          <div class="steam-detail-header">
            <p class="steam-muted">上次同步 {{ syncedAt }}</p>
            <el-button v-if="catalog.configured" :loading="syncing" :disabled="busy" @click="syncGame">同步成就</el-button>
          </div>

          <div v-if="detail.achievement_count" class="steam-progress">
            <p role="status">
              <strong>{{ detail.unlocked_count }} / {{ detail.achievement_count }}</strong> 已解锁
              <span class="steam-muted">· 还差 {{ detail.achievement_count - detail.unlocked_count }} 项</span>
            </p>
            <progress :value="detail.unlocked_count" :max="detail.achievement_count" aria-label="成就完成进度" />
          </div>
          <p v-else class="steam-muted" role="status">这款游戏暂无 Steam 成就。</p>

          <template v-if="detail.achievement_count">
            <div class="media-view-toggle steam-filters" role="group" aria-label="筛选成就">
              <button v-for="option in filters" :key="option.value" type="button" :aria-pressed="filter === option.value" @click="setFilter(option.value)">
                {{ option.label }}
              </button>
            </div>
            <p v-if="!filtered.length" class="steam-muted" role="status">
              {{ filter === 'remaining' ? '成就已全部解锁。' : '还没有解锁成就。' }}
            </p>
            <ul v-else class="steam-achievements" aria-label="成就清单">
              <li v-for="achievement in filtered.slice(0, visibleCount)" :key="achievement.key">
                <div class="steam-achievement-copy">
                  <p class="steam-achievement-name">{{ achievement.hidden && !achievement.unlocked ? '隐藏成就' : achievement.name }}</p>
                  <p v-if="achievement.hidden && !achievement.unlocked" class="steam-muted">解锁后显示成就详情</p>
                  <p v-else-if="achievement.description" class="steam-muted">{{ achievement.description }}</p>
                  <p v-if="filter === 'all'" class="steam-muted">{{ achievement.unlocked ? '已解锁' : '未解锁' }}</p>
                </div>
                <el-button
                  v-if="!achievement.unlocked || achievement.pinned"
                  :aria-label="`${achievement.pinned ? '取消置顶' : '置顶'}${achievement.hidden && !achievement.unlocked ? '隐藏成就' : achievement.name}`"
                  :aria-disabled="busy"
                  @click="togglePin(achievement)"
                >{{ achievement.pinned ? '取消置顶' : '置顶' }}</el-button>
              </li>
            </ul>
            <el-button v-if="filtered.length > visibleCount" @click="visibleCount += 50">显示更多</el-button>
          </template>
        </section>
        <el-button v-else-if="selectedID !== null" @click="openGame(selectedID)">重试读取成就</el-button>
      </el-dialog>
    </template>
  </PageShell>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { ElMessageBox } from 'element-plus'
import MediaCatalogItems from '@/components/MediaCatalogItems.vue'
import PageHeader from '@/components/PageHeader.vue'
import PageShell from '@/components/PageShell.vue'
import { addSteamGame, clearSteamConfiguration, getSteamGame, listSteamGames, pinSteamAchievement, saveSteamConfiguration, searchSteamGames, syncSteamGame, type SteamAchievement, type SteamCatalog, type SteamGameDetail, type SteamSearchResult } from '@/api/steamGames'
import '@/library.css'

type Filter = 'remaining' | 'unlocked' | 'all'
const filters: { label: string; value: Filter }[] = [
  { label: '未解锁', value: 'remaining' },
  { label: '已解锁', value: 'unlocked' },
  { label: '全部', value: 'all' },
]
const lifetime = new AbortController()
const catalog = ref<SteamCatalog | null>(null)
const detail = ref<SteamGameDetail | null>(null)
const selectedID = ref<number | null>(null)
const gallery = ref(true)
const sort = ref<'synced' | 'title'>('synced')
const libraryQuery = ref('')
const librarySearch = ref('')
const addOpen = ref(false)
const gameLink = ref('')
const filter = ref<Filter>('remaining')
const visibleCount = ref(50)
const error = ref('')
const detailError = ref('')
const loading = ref(true)
const adding = ref(false)
const syncing = ref(false)
const pinning = ref(false)
const reading = ref(false)
const configuring = ref(false)
const searching = ref(false)
const setupOpen = ref(false)
const setupStatus = ref('')
const steamID = ref('')
const steamKey = ref('')
const matches = ref<SteamSearchResult[] | null>(null)
let detailRequest: AbortController | undefined
const secureContext = window.isSecureContext
const directInput = computed(() => /^(?:\d+$|https?:\/\/)/i.test(gameLink.value.trim()))
const busy = computed(() => adding.value || syncing.value || pinning.value || reading.value || configuring.value || searching.value)
const selectedTitle = computed(() => catalog.value?.games.find(game => game.app_id === selectedID.value)?.title ?? '游戏成就')
const catalogItems = computed(() => {
  const term = librarySearch.value.toLocaleLowerCase()
  const games = (catalog.value?.games ?? []).filter(game => game.title.toLocaleLowerCase().includes(term))
  if (sort.value === 'title') games.sort((left, right) => left.title.localeCompare(right.title, 'zh-CN'))
  return games.map(game => ({
    id: game.app_id,
    title: game.title,
    cover: `https://shared.fastly.steamstatic.com/store_item_assets/steam/apps/${game.app_id}/library_600x900.jpg`,
    meta: game.achievement_count ? `${game.unlocked_count} / ${game.achievement_count} 已解锁` : '暂无 Steam 成就',
  }))
})
const filtered = computed(() => (detail.value?.achievements ?? [])
  .filter(item => filter.value === 'all' || item.unlocked === (filter.value === 'unlocked'))
  .sort((a, b) => Number(b.pinned) - Number(a.pinned)))
const dateFormat = new Intl.DateTimeFormat('zh-CN', { dateStyle: 'medium', timeStyle: 'short' })
const syncedAt = computed(() => detail.value ? dateFormat.format(new Date(detail.value.synced_at)) : '')

function message(cause: unknown) {
  return cause instanceof Error ? cause.message : '操作失败，请重试。'
}

function setFilter(value: Filter) {
  filter.value = value
  visibleCount.value = 50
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

async function openGame(appId: number) {
  if (busy.value || detail.value?.app_id === appId) return
  const request = new AbortController()
  detailRequest = request
  selectedID.value = appId
  detail.value = null
  reading.value = true
  detailError.value = ''
  setFilter('remaining')
  try {
    const game = await getSteamGame(appId, request.signal)
    if (!request.signal.aborted) detail.value = game
  } catch (cause) {
    if (!request.signal.aborted) detailError.value = message(cause)
  } finally {
    if (detailRequest === request) {
      reading.value = false
      detailRequest = undefined
    }
  }
}

function closeGame() {
  if (syncing.value || pinning.value) return
  detailRequest?.abort()
  detailRequest = undefined
  selectedID.value = null
  detail.value = null
  detailError.value = ''
  reading.value = false
}

function updateGame(game: SteamGameDetail) {
  if (!catalog.value) return
  const { achievements, ...summary } = game
  catalog.value.games = [summary, ...catalog.value.games.filter(item => item.app_id !== game.app_id)]
  selectedID.value = game.app_id
  detail.value = { ...summary, achievements }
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
    updateGame(await addSteamGame(input, lifetime.signal))
    setFilter('remaining')
    detailError.value = ''
    addOpen.value = false
    libraryQuery.value = ''
    librarySearch.value = ''
    gameLink.value = ''
  } catch (cause) {
    error.value = message(cause)
  } finally {
    adding.value = false
  }
}

async function syncGame() {
  if (busy.value || !catalog.value?.configured || !detail.value) return
  syncing.value = true
  detailError.value = ''
  try {
    updateGame(await syncSteamGame(detail.value.app_id, lifetime.signal))
  } catch (cause) {
    detailError.value = message(cause)
  } finally {
    syncing.value = false
  }
}

async function togglePin(achievement: SteamAchievement) {
  if (busy.value || !detail.value) return
  pinning.value = true
  detailError.value = ''
  const pinned = !achievement.pinned
  try {
    await pinSteamAchievement(detail.value.app_id, achievement.key, pinned, lifetime.signal)
    achievement.pinned = pinned
  } catch (cause) {
    detailError.value = message(cause)
  } finally {
    pinning.value = false
  }
}

watch(gameLink, () => { matches.value = null })
onMounted(loadCatalog)
onBeforeUnmount(() => {
  lifetime.abort()
  detailRequest?.abort()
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
.steam-filters button:focus-visible, .steam-page .el-button:focus-visible { outline: 2px solid var(--color-focus); outline-offset: 2px; }
.steam-detail { max-height: 62dvh; overflow: auto; padding: 2px 4px 4px 2px; }
.steam-detail-header { display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center; gap: 12px; }
.steam-detail-header p { margin: 0; font-size: var(--font-meta); }
:deep(.el-dialog__title) { overflow-wrap: anywhere; }
.steam-progress { margin: 18px 0; }
.steam-progress p { margin: 0 0 6px; }
.steam-progress strong { font-size: 22px; }
.steam-progress progress { display: block; width: 100%; max-width: 440px; height: 8px; accent-color: var(--color-link); }
.steam-filters { width: fit-content; margin: 16px 0 4px; }
.steam-filters button { min-height: 44px; }
.steam-achievements { list-style: none; margin: 8px 0; padding: 0; }
.steam-achievements li { display: flex; justify-content: space-between; align-items: center; gap: 12px; padding: 12px 0; border-top: 1px solid var(--color-border); }
.steam-achievement-copy { min-width: 0; overflow-wrap: anywhere; }
.steam-achievement-copy p { margin: 4px 0 0; }
.steam-achievement-name { font-weight: 600; }
.steam-achievements .el-button[aria-disabled='true'] { opacity: .7; cursor: default; }
@media (max-width: 700px) {
  .steam-toolbar-actions > .el-button, .steam-toolbar-actions .media-view-toggle button { min-height: 44px; }
}
@media (max-width: 480px) {
  .steam-message, .steam-add { padding: 14px; }
  .steam-add-fields { display: grid; }
}
</style>
