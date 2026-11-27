<template>
  <div class="home-ambient-host" :class="{ 'is-home': route.path === '/' }">
    <HomeLightField />
  </div>
</template>

<script setup lang="ts">
import { useRoute } from 'vue-router'
import HomeLightField from '@/components/HomeLightField.vue'

const route = useRoute()
</script>

<style scoped>
.home-ambient-host { position: absolute; inset: 0; background: var(--home-environment); }
/* 光场 token 已统一到 workspace-theme.css（全站同一套光色/中心/半径）；
   本组件只负责宿主，不再定义路由局部光场。 */
</style>
