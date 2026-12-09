<template>
  <PageShell class="library-page" variant="standard">
    <PageHeader
      title="我的资料库"
      description="整理个人小工具与数字媒体收藏"
    />

    <section class="library-entries" aria-label="内容入口">
      <article class="library-entry-card">
        <header class="library-entry-head">
          <h2>工具</h2>
          <span class="library-entry-badge">{{ tools.length }} 个</span>
        </header>
        <p class="library-entry-desc">规划与手账类小工具，进度随账号保存，Web 与桌面端共用。</p>
        <div class="library-entry-body">
          <a
            class="library-entry-item"
            :href="toolHref"
            :target="toolTarget"
            :rel="toolTarget ? 'noopener' : undefined"
          >
            <strong>万缕千丝 · 挖角手帐</strong>
            <span>四线挖角与培养规划：主力 / 板凳、名声与交涉条件、职业路线与备注。</span>
          </a>
        </div>
        <div class="library-entry-actions">
          <a
            class="library-entry-link is-primary"
            :href="toolHref"
            :target="toolTarget"
            :rel="toolTarget ? 'noopener' : undefined"
          >打开手帐</a>
          <span class="library-muted">Web 与桌面端共用</span>
        </div>
      </article>

      <article class="library-entry-card library-entry-card--media">
        <header class="library-entry-head">
          <h2>媒体中心</h2>
          <span class="library-entry-badge">{{ mediaBadge }}</span>
        </header>
        <p class="library-entry-desc">统一管理电子书、电影、电视剧与后续游戏收藏。</p>
        <div class="library-entry-body">
          <div v-if="loading" class="library-media-covers" aria-hidden="true">
            <span v-for="index in 6" :key="index" class="library-media-skeleton__cover" />
          </div>
          <template v-else-if="combinedTotal > 0">
            <div class="library-media-stats">
              <span><strong>{{ mediaCountLabel(bookCount) }}</strong>电子书</span>
              <span><strong>{{ mediaCountLabel(media.counts.movie) }}</strong>电影</span>
              <span><strong>{{ mediaCountLabel(media.counts.series) }}</strong>电视剧</span>
              <span class="is-reserved"><strong>—</strong>游戏 · 即将接入</span>
            </div>
            <div v-if="previewCovers.length" class="library-media-covers">
              <template v-for="cover in previewCovers" :key="cover.key">
                <img
                  v-if="!failedCovers.has(cover.src)"
                  :src="cover.src"
                  :alt="cover.alt"
                  loading="lazy"
                  decoding="async"
                  @error="failedCovers.add(cover.src)"
                />
                <span v-else class="library-media-cover-fallback" aria-hidden="true" />
              </template>
            </div>
            <p v-if="recentNames" class="library-media-recent">最近新增：{{ recentNames }}</p>
          </template>
          <div v-else class="library-media-empty">
            <svg class="library-media-empty__icon" viewBox="0 0 24 24" aria-hidden="true">
              <path d="M4 6.5A2.5 2.5 0 0 1 6.5 4h4l1.6 2H17.5A2.5 2.5 0 0 1 20 8.5v8A2.5 2.5 0 0 1 17.5 19h-11A2.5 2.5 0 0 1 4 16.5v-10Z" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linejoin="round" />
              <path d="M8 13.5h8" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" />
            </svg>
            <h3>{{ statsUnavailable ? "统计暂不可用" : "媒体中心尚未同步内容" }}</h3>
            <p>{{ statsUnavailable ? "无法读取媒体中心统计，请重试。" : "后续将在这里查看书籍、电影、电视剧与游戏收藏。" }}</p>
            <el-button v-if="statsUnavailable" @click="reloadMedia">重新读取</el-button>
          </div>
        </div>
        <div class="library-entry-actions">
          <RouterLink class="library-entry-link is-primary" to="/explore/library/media">进入媒体中心</RouterLink>
          <span class="library-muted">OPDS 书库 / Jellyfin / 后续 Steam</span>
        </div>
      </article>
    </section>
  </PageShell>
</template>

<script setup lang="ts">
import PageShell from "@/components/PageShell.vue";
import { computed, onBeforeUnmount, onMounted, reactive, ref } from "vue";
import PageHeader from "@/components/PageHeader.vue";
import { listShelf, shelfCoverURL, type ShelfBook } from "@/api/bookshelf";
import { loadMediaOverview, mediaCoverURL, MEDIA_PREVIEW_LIMIT, type MediaOverview } from "@/api/media";
import { mediaCountLabel, recentMediaNames } from "@/utils/mediaHub";
import { isDesktopShell } from "@/shell";
import "@/library.css";

// 桌面端没有标签页：在那里 target="_blank" 会被交给 Windows 打开系统浏览器，
// 因此改为同窗口内打开；网页端保持新标签页。
const toolHref = "/library-tools/fefw-planner/planner.html?from=library";
const toolTarget = isDesktopShell() ? undefined : "_blank";
const tools = [{ key: "fefw-planner" }];
const emptyMedia: MediaOverview = { total: 0, counts: {}, recent: [], previews: {}, partial: false };
const media = ref<MediaOverview>(emptyMedia);
const loading = ref(true);
const loaded = ref(false);
const failedCovers = reactive(new Set<string>());
const shelfTotal = ref<number | undefined>(undefined);
const shelfBooks = ref<ShelfBook[]>([]);
const shelfFailed = ref(false);
let mediaSequence = 0;
let shelfController: AbortController | undefined;

const bookCount = computed(() => shelfTotal.value);
const combinedTotal = computed(() => (shelfTotal.value ?? 0) + media.value.total);
const previewCovers = computed(() => {
  const shelfCovers = shelfBooks.value
    .filter((book) => Boolean(book.cover_mime))
    .map((book) => ({ key: `book-${book.id}`, src: shelfCoverURL(book.id), alt: book.title }));
  // 后端只认 32 位小写 hex 的 cover_id，没有封面的条目不进预览，避免拼出必然 404 的图片地址。
  const jellyfinCovers = media.value.recent.flatMap(item =>
    item.cover_id ? [{ key: `media-${item.id}`, src: mediaCoverURL(item.cover_id), alt: item.Title }] : [],
  );
  return [...shelfCovers, ...jellyfinCovers].slice(0, MEDIA_PREVIEW_LIMIT);
});
const recentNames = computed(() =>
  recentMediaNames([
    ...shelfBooks.value.map((book) => ({ Title: book.title })),
    ...media.value.recent,
  ]),
);
const statsUnavailable = computed(() => (media.value.partial || shelfFailed.value) && combinedTotal.value === 0);
const mediaBadge = computed(() => {
  if (!loaded.value) return "读取中…";
  if (statsUnavailable.value) return "统计暂不可用";
  return `${combinedTotal.value} 件`;
});

// 概览失败不阻塞页面：卡片降级为“统计暂不可用 + 完整空状态”。
async function loadMedia() {
  const seq = ++mediaSequence;
  shelfController?.abort();
  const controller = new AbortController();
  shelfController = controller;
  loading.value = true;
  const [mediaResult, shelfResult] = await Promise.allSettled([
    loadMediaOverview(),
    listShelf(new URLSearchParams({ view: "shelf", page: "1" }), controller.signal),
  ]);
  if (seq !== mediaSequence) return;
  if (mediaResult.status === "fulfilled") {
    media.value = mediaResult.value;
  } else {
    media.value = { ...emptyMedia, partial: true };
  }
  if (shelfResult.status === "fulfilled") {
    const items = Array.isArray(shelfResult.value?.items) ? shelfResult.value.items : [];
    shelfTotal.value = Number(shelfResult.value?.total ?? items.length);
    shelfBooks.value = items;
    shelfFailed.value = false;
  } else {
    shelfTotal.value = undefined;
    shelfBooks.value = [];
    shelfFailed.value = true;
  }
  loading.value = false;
  loaded.value = true;
}

function reloadMedia() {
  void loadMedia();
}

onMounted(() => {
  void loadMedia();
});
onBeforeUnmount(() => {
  mediaSequence++;
  shelfController?.abort();
});
</script>
