<template>
  <section>
    <h1>词典内容（文章/故事）</h1>

    <div class="toolbar">
      <select v-model="type">
        <option value="">全部类型</option>
        <option value="university_story">高校故事</option>
        <option value="major_story">专业科普</option>
      </select>
      <input v-model="keyword" placeholder="按标题搜索" />
      <button @click="refresh()">搜索</button>
    </div>

    <p v-if="pending">加载中…</p>
    <p v-else-if="error">加载失败：{{ error.message }}</p>

    <ul v-else class="list">
      <li v-for="a in page?.list || []" :key="a.id">
        <NuxtLink :to="`/articles/${a.id}`">{{ a.title }}</NuxtLink>
        <span class="meta">（{{ a.type }}）</span>
      </li>
    </ul>
  </section>
</template>

<script setup lang="ts">
import { useApiBase } from '~/utils/api'
import type { ApiResponse, PageResponse } from '~/utils/api'

type Article = {
  id: number
  type: string
  title: string
  summary?: string
  status: string
  publishedAt?: string
}

const apiBase = useApiBase()
const type = ref('')
const keyword = ref('')

const { data, pending, error, refresh } = await useFetch<ApiResponse<PageResponse<Article>>>('/api/articles', {
  baseURL: apiBase,
  query: computed(() => ({
    type: type.value || undefined,
    keyword: keyword.value || undefined,
    status: 'published',
    page: 1,
    pageSize: 50
  }))
})

const page = computed(() => data.value?.data)
</script>

<style scoped>
.toolbar {
  display: flex;
  gap: 8px;
  margin: 12px 0;
}
input,
select {
  padding: 8px;
  border: 1px solid #ddd;
  border-radius: 6px;
}
input {
  flex: 1;
}
button {
  padding: 8px 12px;
}
.list {
  padding-left: 18px;
}
.meta {
  color: #666;
}
</style>

