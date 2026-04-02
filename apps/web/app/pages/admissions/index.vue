<template>
  <section>
    <h1>历年录取查询（MVP）</h1>

    <div class="filters">
      <label>
        省份：
        <select v-model="provinceId">
          <option value="">请选择</option>
          <option v-for="p in provinces" :key="p.id" :value="String(p.id)">{{ p.name }}</option>
        </select>
      </label>

      <label>
        年份：
        <input v-model="year" placeholder="如 2024" />
      </label>

      <label>
        批次：
        <input v-model="batchCode" placeholder="如 UNDERGRAD_A/本科批…" />
      </label>

      <label>
        科类/选科：
        <input v-model="subjectType" placeholder="如 物理/历史/理科…" />
      </label>

      <label>
        学校ID：
        <input v-model="universityId" placeholder="可选" />
      </label>

      <label>
        专业ID：
        <input v-model="majorId" placeholder="可选" />
      </label>
    </div>

    <div class="toolbar">
      <button :disabled="!provinceId" @click="page = 1; refresh()">查询</button>
    </div>

    <p v-if="pending">加载中…</p>
    <p v-else-if="error">加载失败：{{ error.message }}</p>

    <div v-else>
      <p class="hint" v-if="!provinceId">请先选择省份。</p>

      <div v-if="result">
        <p class="hint">共 {{ result.total }} 条，展示第 {{ result.page }} 页。</p>
        <table class="table">
          <thead>
            <tr>
              <th>年份</th>
              <th>学校</th>
              <th>专业</th>
              <th>批次</th>
              <th>科类</th>
              <th>最低分</th>
              <th>最低位次</th>
              <th>平均分</th>
              <th>计划数</th>
              <th>投档线</th>
              <th>质量</th>
              <th>来源</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in result.list" :key="r.id">
              <td>{{ r.year }}</td>
              <td>
                <NuxtLink :to="`/universities/${r.universityId}`">{{ r.universityName }}</NuxtLink>
              </td>
              <td>
                <span v-if="r.majorId">
                  <NuxtLink :to="`/majors/${r.majorId}`">{{ r.majorName || `#${r.majorId}` }}</NuxtLink>
                </span>
                <span v-else>—</span>
              </td>
              <td>{{ r.batchCode }}</td>
              <td>{{ r.subjectType }}</td>
              <td>{{ r.minScore ?? '—' }}</td>
              <td>{{ r.minRank ?? '—' }}</td>
              <td>{{ r.avgScore ?? '—' }}</td>
              <td>{{ r.planCount ?? '—' }}</td>
              <td>{{ r.filedScore ?? '—' }}</td>
              <td>{{ r.dataQualityLevel }}</td>
              <td>#{{ r.sourceFileId }}</td>
            </tr>
          </tbody>
        </table>

        <div class="pager">
          <button :disabled="page <= 1" @click="page--; refresh()">上一页</button>
          <span>第 {{ page }} 页</span>
          <button :disabled="page >= maxPage" @click="page++; refresh()">下一页</button>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { useApiBase } from '~/utils/api'
import type { ApiResponse, PageResponse } from '~/utils/api'

type Province = { id: number; name: string; code: string }
type AdmissionRow = {
  id: number
  provinceId: number
  year: number
  batchCode: string
  subjectType: string
  universityId: number
  majorId?: number | null
  minScore?: number | null
  minRank?: number | null
  avgScore?: number | null
  planCount?: number | null
  filedScore?: number | null
  dataQualityLevel: string
  sourceFileId: number
  universityName: string
  majorName?: string | null
}

const apiBase = useApiBase()

const provinceId = ref('')
const year = ref('')
const batchCode = ref('')
const subjectType = ref('')
const universityId = ref('')
const majorId = ref('')
const page = ref(1)
const pageSize = ref(20)

const { data: provData } = await useFetch<ApiResponse<Province[]>>('/api/provinces', { baseURL: apiBase })
const provinces = computed(() => provData.value?.data || [])

const { data, pending, error, refresh } = await useFetch<ApiResponse<PageResponse<AdmissionRow>>>('/api/admissions/query', {
  baseURL: apiBase,
  query: computed(() => ({
    provinceId: provinceId.value || undefined,
    year: year.value || undefined,
    batchCode: batchCode.value || undefined,
    subjectType: subjectType.value || undefined,
    universityId: universityId.value || undefined,
    majorId: majorId.value || undefined,
    page: page.value,
    pageSize: pageSize.value
  })),
  immediate: false
})

const result = computed(() => data.value?.data)
const maxPage = computed(() => {
  const r = result.value
  if (!r) return 1
  return Math.max(1, Math.ceil(r.total / r.pageSize))
})
</script>

<style scoped>
.filters {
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
  margin: 12px 0;
}
.hint {
  color: #666;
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
.pager {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-top: 12px;
}
</style>

