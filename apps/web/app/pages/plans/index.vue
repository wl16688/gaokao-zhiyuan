<template>
  <section>
    <h1>志愿助手（MVP）</h1>
    <p class="hint">当前版本：基于“最新年份最低位次（min_rank）”的简化冲稳保生成规则。</p>

    <div class="form">
      <label>
        省份：
        <select v-model="provinceId">
          <option value="">请选择</option>
          <option v-for="p in provinces" :key="p.id" :value="String(p.id)">{{ p.name }}</option>
        </select>
      </label>

      <label>
        科类/选科：
        <input v-model="subjectType" placeholder="如 物理/历史/理科…" />
      </label>

      <label>
        位次（必填）：
        <input v-model="rank" placeholder="如 12000" />
      </label>
    </div>

    <div class="toolbar">
      <button :disabled="!canSubmit" @click="createAndGenerate">生成冲稳保清单</button>
      <span v-if="planId" class="hint">
        已生成方案：<NuxtLink :to="`/plans/${planId}`">查看方案详情</NuxtLink>
      </span>
    </div>

    <p v-if="loading">处理中…</p>
    <p v-if="errMsg" class="error">{{ errMsg }}</p>

    <div v-if="items.length">
      <h3>推荐清单（前 {{ items.length }} 条）</h3>
      <table class="table">
        <thead>
          <tr>
            <th>#</th>
            <th>学校</th>
            <th>专业</th>
            <th>批次</th>
            <th>风险</th>
            <th>解释</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="it in items" :key="it.id">
            <td>{{ it.sortNo }}</td>
            <td><NuxtLink :to="`/universities/${it.universityId}`">#{{ it.universityId }}</NuxtLink></td>
            <td>
              <span v-if="it.majorId"><NuxtLink :to="`/majors/${it.majorId}`">#{{ it.majorId }}</NuxtLink></span>
              <span v-else>—</span>
            </td>
            <td>{{ it.batchCode }}</td>
            <td>
              <span :class="['risk', it.riskLevel]">{{ riskText(it.riskLevel) }}</span>
            </td>
            <td class="reason">{{ it.reasonJson }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>

<script setup lang="ts">
import { useApiBase } from '~/utils/api'
import type { ApiResponse } from '~/utils/api'

type Province = { id: number; name: string; code: string }
type Plan = { id: number }
type PlanItem = {
  id: number
  planId: number
  universityId: number
  majorId?: number | null
  batchCode: string
  riskLevel: 'chong' | 'wen' | 'bao'
  reasonJson?: string
  sortNo: number
}

const apiBase = useApiBase()

const provinceId = ref('')
const subjectType = ref('物理')
const rank = ref('')

const loading = ref(false)
const errMsg = ref('')
const planId = ref<number | null>(null)
const items = ref<PlanItem[]>([])

const { data: provData } = await useFetch<ApiResponse<Province[]>>('/api/provinces', { baseURL: apiBase })
const provinces = computed(() => provData.value?.data || [])

const canSubmit = computed(() => provinceId.value && subjectType.value && Number(rank.value) > 0)

function riskText(v: string) {
  if (v === 'chong') return '冲'
  if (v === 'wen') return '稳'
  return '保'
}

async function createAndGenerate() {
  errMsg.value = ''
  loading.value = true
  items.value = []
  planId.value = null
  try {
    const planResp = await $fetch<ApiResponse<Plan>>('/api/plans', {
      baseURL: apiBase,
      method: 'POST',
      body: {
        userId: 1,
        provinceId: Number(provinceId.value),
        subjectType: subjectType.value,
        rank: Number(rank.value)
      }
    })
    planId.value = planResp.data.id

    const genResp = await $fetch<ApiResponse<PlanItem[]>>(`/api/plans/${planId.value}/generate`, {
      baseURL: apiBase,
      method: 'POST'
    })
    items.value = genResp.data
  } catch (e: any) {
    errMsg.value = e?.data?.message || e?.message || '请求失败'
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.hint {
  color: #666;
}
.form {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
  margin: 12px 0;
}
label {
  display: flex;
  gap: 8px;
  align-items: center;
}
input,
select {
  flex: 1;
  padding: 8px;
  border: 1px solid #ddd;
  border-radius: 6px;
}
.toolbar {
  display: flex;
  align-items: center;
  gap: 12px;
  margin: 12px 0;
}
.error {
  color: #b00020;
}
.table {
  width: 100%;
  border-collapse: collapse;
  font-size: 14px;
}
.table th,
.table td {
  border: 1px solid #eee;
  padding: 6px 8px;
  vertical-align: top;
}
.risk {
  padding: 2px 6px;
  border-radius: 6px;
  display: inline-block;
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
.reason {
  color: #666;
  max-width: 360px;
  word-break: break-all;
}
</style>

