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
            <img
              v-for="(cover, index) in entry.covers"
              :key="cover + index"
              :src="cover"
              alt=""
              loading="lazy"
              decoding="async"
            />
          </div>
          <span v-else class="media-entry-placeholder">
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <path :d="entry.icon" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linejoin="round" stroke-linecap="round" />
            </svg>
            <em v-if="entry.kind !== 'game'">{{ entry.placeholder }}</em>
          </span>
        </div>
        <div class="media-entry-body tilt-holo__depth">
          <div class="media-entry-title">
            <h2>{{ entry.label }}</h2>
            <span class="media-entry-status" :class="{ 'is-unavailable': entry.unavailable }">{{ entry.status }}</span>
          </div>
          <p class="media-entry-source">{{ entry.source }}</p>
          <p v-if="entry.kind !== 'game'" class="media-entry-count">{{ entry.count }}</p>
        </div>
      </RouterLink>
    </div>
  </PageShell>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import PageHeader from "../components/PageHeader.vue";
import PageShell from "../components/PageShell.vue";
import { loadMediaOverview, mediaCoverURL, type MediaOverview } from "@/api/media";
import { listShelf, shelfCoverURL, type ShelfBook } from "@/api/bookshelf";
import {
  mediaCategoryRoutes,
  mediaCountLabel,
  mediaKindBadges,
  mediaSources,
  mediaStatusLabel,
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
const loading = ref(true);
const mediaFailed = ref(false);
const shelfFailed = ref(false);
let shelfRequest: AbortController | undefined;
let requestSeq = 0;
const entries = computed(() =>
  mediaKindBadges.map(badge => {
    const kind = badge.value as MediaCategoryKind;
    const isGame = kind === "game";
    const isBook = kind === "book";
    const covers = isGame
      ? []
      : isBook
        ? (shelfOverview.value
            ? shelfOverview.value.items.filter(item => Boolean(item.cover_mime)).slice(0, 6).map(item => shelfCoverURL(item.id))
            : [])
        : (overview.value?.previews[kind as "movie" | "series"] ?? [])
            .map(item => item.cover_id)
            .filter((id): id is string => Boolean(id))
            .slice(0, 6)
            .map(id => mediaCoverURL(id));
    const count = isGame
      ? undefined
      : isBook
        ? shelfOverview.value?.total
        : overview.value?.counts[kind as "movie" | "series"];
    // 读取失败要显示成失败，不能伪装成「没有内容」。
    const failed = isGame
      ? false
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
      count: failed ? "—" : `${mediaCountLabel(count)} 件`,
      unavailable: failed,
      placeholder: failed ? "统计暂不可用" : loading.value ? "读取中…" : "暂无封面",
    };
  }),
);

const loadNotice = computed(() => {
  if (loading.value) return "";
  if (mediaFailed.value && shelfFailed.value) return "媒体中心统计暂时无法读取，请重试。";
  if (mediaFailed.value) return "部分媒体统计暂时无法读取，请重试。";
  if (shelfFailed.value) return "电子书统计暂时无法读取，请重试。";
  return "";
});

async function load() {
  const seq = ++requestSeq;
  loading.value = true;
  mediaFailed.value = false;
  shelfFailed.value = false;
  shelfRequest?.abort();
  const controller = new AbortController();
  shelfRequest = controller;
  const [mediaResult, shelfResult] = await Promise.allSettled([
    loadMediaOverview(),
    listShelf(new URLSearchParams({ view: "shelf", page: "1" }), controller.signal),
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
