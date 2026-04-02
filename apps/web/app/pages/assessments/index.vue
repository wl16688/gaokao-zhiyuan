<template>
  <section>
    <h1>测评</h1>
    <p class="hint">从模板列表选择一个测评开始答题。</p>

    <p v-if="pending">加载中…</p>
    <p v-else-if="error">加载失败：{{ error.message }}</p>

    <ul v-else class="list">
      <li v-for="t in templates" :key="t.id">
        <NuxtLink :to="`/assessments/${t.id}`">{{ t.name }}</NuxtLink>
        <span class="meta">（{{ t.version }}）</span>
      </li>
    </ul>

    <div class="hint">
      没有模板？去 <NuxtLink to="/admin">后台</NuxtLink> 创建模板（可参考 <code>docs/assessment_schema_example.json</code>）。
    </div>
  </section>
</template>

<script setup lang="ts">
import { useApiBase } from '~/utils/api'
import type { ApiResponse } from '~/utils/api'

type TemplateItem = { id: number; name: string; version: string }

const apiBase = useApiBase()
const { data, pending, error } = await useFetch<ApiResponse<TemplateItem[]>>('/api/assessments/templates', { baseURL: apiBase })
const templates = computed(() => data.value?.data || [])
</script>

<style scoped>
.hint {
  color: #666;
  margin-top: 12px;
}
.list {
  padding-left: 18px;
}
.meta {
  color: #666;
}
</style>

