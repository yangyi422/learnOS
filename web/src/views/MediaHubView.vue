<template>
  <PageShell class="media-page" variant="standard">
    <PageHeader title="媒体中心" description="统一管理电子书、电影、电视剧和游戏成就">
      <template #breadcrumbs><nav class="library-breadcrumb">
        <RouterLink to="/explore/library">我的资料库</RouterLink><span>/</span><span>媒体中心</span>
      </nav></template>
    </PageHeader>

    <div v-if="loadNotice" class="media-hub__notice" role="alert">
      <p>{{ loadNotice }}</p>
      <el-button @click="reload">重新读取</el-button>
    </div>

    <div class="media-entry-grid">
      <RouterLink
        v-for="entry in entries"
        :key="entry.kind"
        v-tilt-holo
        :to="entry.route"
        class="media-entry-card"
      >
        <div class="media-entry-preview" :class="{ 'is-empty': !entry.covers.length }">
          <div v-if="entry.covers.length" class="media-entry-mosaic">
            <template v-for="(cover, index) in entry.covers" :key="cover + index">
              <img
                v-if="!failedCovers.has(cover)"
                :src="cover"
                alt=""
                loading="lazy"
                decoding="async"
                referrerpolicy="no-referrer"
                @error="failedCovers.add(cover)"
              />
              <span v-else class="media-entry-mosaic__filler" aria-hidden="true" />
            </template>
            <span
              v-for="slot in Math.max(0, MEDIA_PREVIEW_LIMIT - entry.covers.length)"
              :key="'slot-' + slot"
              class="media-entry-mosaic__filler"
              aria-hidden="true"
            />
          </div>
          <span v-else class="media-entry-placeholder">
            <span class="media-entry-placeholder__glyph" aria-hidden="true">
              <svg viewBox="0 0 24 24">
                <path :d="entry.icon" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linejoin="round" stroke-linecap="round" />
              </svg>
            </span>
            <em>{{ entry.placeholder }}</em>
          </span>
        </div>
        <div class="media-entry-body tilt-holo__depth">
          <div class="media-entry-title">
            <span class="media-entry-glyph" aria-hidden="true">
              <svg viewBox="0 0 24 24">
                <path :d="entry.icon" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linejoin="round" stroke-linecap="round" />
              </svg>
            </span>
            <h2>{{ entry.label }}</h2>
            <span class="media-entry-status" :class="{ 'is-unavailable': entry.unavailable }">{{ entry.status }}</span>
          </div>
          <div class="media-entry-foot">
            <p class="media-entry-source">{{ entry.source }}</p>
            <p class="media-entry-count">{{ entry.count }}</p>
          </div>
        </div>
      </RouterLink>
    </div>
  </PageShell>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from "vue";
import PageHeader from "../components/PageHeader.vue";
import PageShell from "../components/PageShell.vue";
import { loadMediaOverview, MEDIA_PREVIEW_LIMIT, mediaCoverURL, type MediaOverview } from "@/api/media";
import { listShelf, shelfCoverURL, type ShelfBook } from "@/api/bookshelf";
import { listSteamGames, type SteamCatalog } from "@/api/steamGames";
import {
  mediaCategoryRoutes,
  mediaCountLabel,
  mediaKindBadges,
  mediaSources,
  mediaStatusLabel,
  steamEntrySummary,
  steamPreviewCovers,
  type MediaCategoryKind,
} from "@/utils/mediaHub";
import "@/library.css";

const ICONS: Record<MediaCategoryKind, string> = {
  book: "M6 5.5h4.5v13H6a1.5 1.5 0 0 1-1.5-1.5v-10A1.5 1.5 0 0 1 6 5.5Zm12 0h-4.5v13H18a1.5 1.5 0 0 0 1.5-1.5v-10A1.5 1.5 0 0 0 18 5.5Z",
  movie: "M4 7.5h16v9H4v-9Zm4 0 1.6 9m4.4-9 1.6 9",
  series: "M4 8.5h16v9H4v-9Zm5-3h6v3",
  game: "M7.5 8h9a3.5 3.5 0 0 1 3.5 3.5v3a3.5 3.5 0 0 1-3.5 3.5c-1 0-1.9-.43-2.53-1.16L13.1 15.9a1.5 1.5 0 0 0-2.2 0l-.87.94A3.4 3.4 0 0 1 7.5 18 3.5 3.5 0 0 1 4 14.5v-3A3.5 3.5 0 0 1 7.5 8Zm.5 3.2v2.6M6.7 12.5h2.6M15.2 11.9h.01M16.9 13.4h.01",
};

const overview = ref<MediaOverview | null>(null);
const shelfOverview = ref<{ total: number; items: ShelfBook[] } | null>(null);
const steamCatalog = ref<SteamCatalog | null>(null);
const loading = ref(true);
const mediaFailed = ref(false);
const shelfFailed = ref(false);
const steamFailed = ref(false);
// 封面地址可能失效（Steam 外链被拦截、封面已下架）：坏图换占位格，不留破碎图标。
const failedCovers = reactive(new Set<string>());
let shelfRequest: AbortController | undefined;
let requestSeq = 0;
const games = computed(() => steamCatalog.value?.games ?? []);
const entries = computed(() =>
  mediaKindBadges.map(badge => {
    const kind = badge.value as MediaCategoryKind;
    const isGame = kind === "game";
    const isBook = kind === "book";
    const covers = isGame
      ? steamPreviewCovers(games.value, MEDIA_PREVIEW_LIMIT)
      : isBook
        ? (shelfOverview.value
            ? shelfOverview.value.items.filter(item => Boolean(item.cover_mime)).slice(0, MEDIA_PREVIEW_LIMIT).map(item => shelfCoverURL(item.id))
            : [])
        : (overview.value?.previews[kind as "movie" | "series"] ?? [])
            .map(item => item.cover_id)
            .filter((id): id is string => Boolean(id))
            .slice(0, MEDIA_PREVIEW_LIMIT)
            .map(id => mediaCoverURL(id));
    const count = isGame
      ? undefined
      : isBook
        ? shelfOverview.value?.total
        : overview.value?.counts[kind as "movie" | "series"];
    // 读取失败要显示成失败，不能伪装成「没有内容」。
    const failed = isGame
      ? steamFailed.value
      : isBook
        ? shelfFailed.value
        : mediaFailed.value && overview.value?.counts[kind as "movie" | "series"] === undefined;
    return {
      kind,
      label: badge.label,
      route: mediaCategoryRoutes[kind],
      icon: ICONS[kind],
      source: mediaSources[kind],
      status: failed ? "统计暂不可用" : mediaStatusLabel(kind),
      covers,
      count: failed ? "—" : isGame ? steamEntrySummary(games.value) : `${mediaCountLabel(count)} 件`,
      unavailable: failed,
      placeholder: failed
        ? "统计暂不可用"
        : loading.value
          ? "读取中…"
          : isGame
            ? "还没有添加游戏"
            : "暂无封面",
    };
  }),
);

const loadNotice = computed(() => {
  if (loading.value) return "";
  const parts: string[] = [];
  if (mediaFailed.value) parts.push("电影与电视剧");
  if (shelfFailed.value) parts.push("电子书");
  if (steamFailed.value) parts.push("游戏");
  if (!parts.length) return "";
  return `${parts.join("、")}统计暂时无法读取，请重试。`;
});

async function load() {
  const seq = ++requestSeq;
  loading.value = true;
  mediaFailed.value = false;
  shelfFailed.value = false;
  steamFailed.value = false;
  shelfRequest?.abort();
  const controller = new AbortController();
  shelfRequest = controller;
  const [mediaResult, shelfResult, steamResult] = await Promise.allSettled([
    loadMediaOverview(),
    listShelf(new URLSearchParams({ view: "shelf", page: "1" }), controller.signal),
    listSteamGames(controller.signal),
  ]);
  if (seq !== requestSeq) return;
  if (mediaResult.status === "fulfilled") {
    overview.value = mediaResult.value;
    mediaFailed.value = mediaResult.value.partial;
  } else {
    overview.value = { total: 0, counts: {}, recent: [], previews: {}, partial: true };
    mediaFailed.value = true;
  }
  if (shelfResult.status === "fulfilled" && Array.isArray(shelfResult.value?.items) && typeof shelfResult.value.total === "number") {
    shelfOverview.value = { total: shelfResult.value.total, items: shelfResult.value.items };
  } else {
    shelfFailed.value = true;
  }
  if (steamResult.status === "fulfilled" && Array.isArray(steamResult.value?.games)) {
    steamCatalog.value = steamResult.value;
  } else {
    steamFailed.value = true;
  }
  loading.value = false;
}

function reload() {
  void load();
}

onMounted(() => {
  void load();
});

onBeforeUnmount(() => {
  requestSeq += 1;
  shelfRequest?.abort();
});
</script>
