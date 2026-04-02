<template>
  <section>
    <NuxtLink to="/majors">← 返回列表</NuxtLink>

    <p v-if="pending">加载中…</p>
    <p v-else-if="error">加载失败：{{ error.message }}</p>

    <div v-else-if="m">
      <h1>{{ m.name }}</h1>
      <p v-if="m.code">专业代码：{{ m.code }}</p>
      <p v-if="m.categoryLv1">分类：{{ m.categoryLv1 }}{{ m.categoryLv2 ? ' / ' + m.categoryLv2 : '' }}</p>

      <h3>简介</h3>
      <p class="block">{{ m.intro || '暂无' }}</p>

      <h3>核心课程</h3>
      <p class="block">{{ m.coreCourses || '暂无' }}</p>

      <h3>典型职业</h3>
      <p class="block">{{ m.careers || '暂无' }}</p>
    </div>
  </section>
</template>

<script setup lang="ts">
import { useApiBase } from '~/utils/api'
import type { ApiResponse } from '~/utils/api'

type Major = {
  id: number
  name: string
  code?: string
  categoryLv1?: string
  categoryLv2?: string
  intro?: string
  coreCourses?: string
  careers?: string
}

const apiBase = useApiBase()
const route = useRoute()

const { data, pending, error } = await useFetch<ApiResponse<Major>>(`/api/majors/${route.params.id}`, {
  baseURL: apiBase
})

const m = computed(() => data.value?.data)
</script>

<style scoped>
.block {
  white-space: pre-wrap;
  color: #333;
}
</style>

