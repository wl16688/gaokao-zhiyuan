<template>
  <section>
    <NuxtLink to="/articles">← 返回列表</NuxtLink>

    <p v-if="pending">加载中…</p>
    <p v-else-if="error">加载失败：{{ error.message }}</p>

    <article v-else-if="a">
      <h1>{{ a.title }}</h1>
      <p class="meta">类型：{{ a.type }}；状态：{{ a.status }}</p>
      <p v-if="a.summary" class="summary">{{ a.summary }}</p>
      <hr />
      <pre class="content">{{ a.contentMd }}</pre>
    </article>
  </section>
</template>

<script setup lang="ts">
import { useApiBase } from '~/utils/api'
import type { ApiResponse } from '~/utils/api'

type Article = {
  id: number
  type: string
  title: string
  summary?: string
  contentMd: string
  status: string
}

const apiBase = useApiBase()
const route = useRoute()

const { data, pending, error } = await useFetch<ApiResponse<Article>>(`/api/articles/${route.params.id}`, {
  baseURL: apiBase
})

const a = computed(() => data.value?.data)
</script>

<style scoped>
.meta {
  color: #666;
}
.summary {
  color: #333;
}
.content {
  white-space: pre-wrap;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", "Courier New", monospace;
}
</style>

