<script setup lang="ts">
import AppShell from '@/components/AppShell.vue'
import { useRoute } from 'vue-router'
import SkinBackdrop from '@/components/ambient/SkinBackdrop.vue'

const route = useRoute()
const messageConfig = { offset: 76 }
</script>

<template>
  <SkinBackdrop />
  <el-config-provider :message="messageConfig">
    <RouterView v-if="route.path === '/login'" />
    <AppShell v-else />
  </el-config-provider>
</template>
