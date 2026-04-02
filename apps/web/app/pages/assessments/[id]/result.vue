<template>
  <section>
    <NuxtLink :to="`/assessments/${route.params.id}`">← 返回答题</NuxtLink>

    <h1>测评结果</h1>

    <div v-if="!result" class="hint">
      未找到结果数据。请从 <NuxtLink to="/assessments">测评列表</NuxtLink> 重新提交一次。
    </div>

    <div v-else>
      <h3>维度得分（Top）</h3>
      <ul>
        <li v-for="d in result.topDimensions" :key="d.key">{{ d.name }}：{{ d.score }}</li>
      </ul>

      <h3>推荐方向</h3>
      <ol>
        <li v-for="(x, idx) in result.topDirections" :key="idx" class="card">
          <div class="title">{{ x.directionName }}</div>
          <div class="meta">来自维度：{{ x.dimensionName }}</div>
          <div class="meta">相关专业标签：{{ (x.majorTags || []).join('、') }}</div>
          <div class="meta">解释：{{ x.explanation }}</div>
        </li>
      </ol>

      <details>
        <summary>查看原始结果JSON</summary>
        <pre class="pre">{{ result }}</pre>
      </details>
    </div>
  </section>
</template>

<script setup lang="ts">
const route = useRoute()

const result = computed<any | null>(() => {
  const raw = route.query.data as string | undefined
  if (!raw) return null
  try {
    return JSON.parse(decodeURIComponent(raw))
  } catch {
    return null
  }
})
</script>

<style scoped>
.hint {
  color: #666;
}
.card {
  border: 1px solid #eee;
  border-radius: 10px;
  padding: 12px;
  margin: 10px 0;
}
.title {
  font-weight: 700;
}
.meta {
  color: #555;
  margin-top: 4px;
}
.pre {
  white-space: pre-wrap;
}
</style>

