<template>
  <section>
    <NuxtLink to="/plans">← 返回志愿助手</NuxtLink>

    <p v-if="pending">加载中…</p>
    <p v-else-if="error">加载失败：{{ error.message }}</p>

    <div v-else-if="data?.data">
      <h1>方案 #{{ data.data.plan.id }}</h1>
      <p class="hint">
        省份ID：{{ data.data.plan.provinceId }}；科类：{{ data.data.plan.subjectType }}；位次：{{ data.data.plan.rank ?? '—' }}
      </p>

      <h3>志愿条目（{{ data.data.items.length }}）</h3>
      <ul>
        <li v-for="it in data.data.items" :key="it.id">
          {{ it.sortNo }}.
          <span :class="['risk', it.riskLevel]">{{ riskText(it.riskLevel) }}</span>
          学校 <NuxtLink :to="`/universities/${it.universityId}`">#{{ it.universityId }}</NuxtLink>
          <span v-if="it.majorId"> / 专业 <NuxtLink :to="`/majors/${it.majorId}`">#{{ it.majorId }}</NuxtLink></span>
          （{{ it.batchCode }}）
        </li>
      </ul>
    </div>
  </section>
</template>

<script setup lang="ts">
import { useApiBase } from '~/utils/api'
import type { ApiResponse } from '~/utils/api'

type Plan = { id: number; provinceId: number; subjectType: string; rank?: number | null }
type PlanItem = { id: number; sortNo: number; universityId: number; majorId?: number | null; batchCode: string; riskLevel: string }
type PlanWithItems = { plan: Plan; items: PlanItem[] }

const apiBase = useApiBase()
const route = useRoute()

function riskText(v: string) {
  if (v === 'chong') return '冲'
  if (v === 'wen') return '稳'
  return '保'
}

const { data, pending, error } = await useFetch<ApiResponse<PlanWithItems>>(`/api/plans/${route.params.id}`, {
  baseURL: apiBase
})
</script>

<style scoped>
.hint {
  color: #666;
}
.risk {
  padding: 2px 6px;
  border-radius: 6px;
  margin-right: 6px;
}
.risk.chong {
  background: #ffe3e3;
  color: #c10000;
}
.risk.wen {
  background: #e7f5ff;
  color: #005d9c;
}
.risk.bao {
  background: #e6fcf5;
  color: #087f5b;
}
</style>

