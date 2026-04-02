<template>
  <section>
    <h1>专业</h1>

    <div class="toolbar">
      <input v-model="keyword" placeholder="搜索专业（名称/代码）" />
      <button @click="refresh()">搜索</button>
    </div>

    <p v-if="pending">加载中…</p>
    <p v-else-if="error">加载失败：{{ error.message }}</p>

    <ul v-else class="list">
      <li v-for="m in page?.list || []" :key="m.id">
        <NuxtLink :to="`/majors/${m.id}`">{{ m.name }}</NuxtLink>
        <span class="meta" v-if="m.categoryLv1">（{{ m.categoryLv1 }}{{ m.categoryLv2 ? ' / ' + m.categoryLv2 : '' }}）</span>
      </li>
    </ul>

    <div v-if="page" class="pager">
      <button :disabled="pageNum <= 1" @click="pageNum--">上一页</button>
      <span>第 {{ pageNum }} 页 / 共 {{ Math.ceil(page.total / page.pageSize) || 1 }} 页</span>
      <button :disabled="pageNum >= Math.ceil(page.total / page.pageSize)" @click="pageNum++">下一页</button>
    </div>
  </section>
</template>

<script setup lang="ts">
import { useApiBase } from '~/utils/api'
import type { ApiResponse, PageResponse } from '~/utils/api'

type Major = {
  id: number
  name: string
  code?: string
  categoryLv1?: string
  categoryLv2?: string
}

const apiBase = useApiBase()
const keyword = ref('')
const pageNum = ref(1)
const pageSize = ref(20)

const { data, pending, error, refresh } = await useFetch<ApiResponse<PageResponse<Major>>>('/api/majors', {
  baseURL: apiBase,
  query: computed(() => ({
    keyword: keyword.value || undefined,
    page: pageNum.value,
    pageSize: pageSize.value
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
input {
  flex: 1;
  padding: 8px;
  border: 1px solid #ddd;
  border-radius: 6px;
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
.pager {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-top: 16px;
}
</style>

