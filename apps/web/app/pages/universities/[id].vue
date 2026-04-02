<template>
  <section>
    <NuxtLink to="/universities">← 返回列表</NuxtLink>

    <p v-if="pending">加载中…</p>
    <p v-else-if="error">加载失败：{{ error.message }}</p>

    <div v-else-if="u">
      <h1>{{ u.name }}</h1>
      <p v-if="u.city">城市：{{ u.city }}</p>
      <p v-if="u.website">
        官网：<a :href="u.website" target="_blank" rel="noreferrer">{{ u.website }}</a>
      </p>
      <p v-if="u.levelTags">标签：{{ u.levelTags }}</p>
      <h3>简介</h3>
      <p class="intro">{{ u.intro || '暂无' }}</p>
    </div>
  </section>
</template>

<script setup lang="ts">
import { useApiBase } from '~/utils/api'
import type { ApiResponse } from '~/utils/api'

type University = {
  id: number
  name: string
  city?: string
  website?: string
  levelTags?: string
  intro?: string
}

const apiBase = useApiBase()
const route = useRoute()

const { data, pending, error } = await useFetch<ApiResponse<University>>(`/api/universities/${route.params.id}`, {
  baseURL: apiBase
})

const u = computed(() => data.value?.data)
</script>

<style scoped>
.intro {
  white-space: pre-wrap;
  color: #333;
}
</style>

