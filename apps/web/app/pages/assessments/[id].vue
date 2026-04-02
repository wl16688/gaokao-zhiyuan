<template>
  <section>
    <NuxtLink to="/assessments">← 返回模板列表</NuxtLink>

    <p v-if="pending">加载中…</p>
    <p v-else-if="error">加载失败：{{ error.message }}</p>

    <div v-else-if="tpl">
      <h1>{{ tpl.name }}</h1>
      <p class="hint">版本：{{ tpl.version }}</p>

      <div v-if="schema">
        <h3>{{ schema.title }}</h3>

        <div v-for="q in schema.questions" :key="q.id" class="q">
          <div class="q-title">{{ q.title }}</div>
          <label v-for="opt in q.options" :key="opt.id" class="opt">
            <input type="radio" :name="q.id" :value="opt.id" v-model="answers[q.id]" />
            {{ opt.text }}
          </label>
        </div>

        <button class="submit" :disabled="!allAnswered || submitting" @click="submit">
          {{ submitting ? '提交中…' : '提交并查看结果' }}
        </button>

        <p v-if="errMsg" class="error">{{ errMsg }}</p>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { useApiBase } from '~/utils/api'
import type { ApiResponse } from '~/utils/api'

type Template = { id: number; name: string; version: string; schemaJson: string }

type Schema = {
  title: string
  dimensions: Record<string, string>
  questions: Array<{
    id: string
    title: string
    options: Array<{ id: string; text: string; scores: Record<string, number> }>
  }>
}

const apiBase = useApiBase()
const route = useRoute()

const { data, pending, error } = await useFetch<ApiResponse<Template>>(`/api/assessments/templates/${route.params.id}`, {
  baseURL: apiBase
})
const tpl = computed(() => data.value?.data)
const schema = computed<Schema | null>(() => {
  const t = tpl.value
  if (!t?.schemaJson) return null
  try {
    return JSON.parse(t.schemaJson)
  } catch {
    return null
  }
})

const answers = reactive<Record<string, string>>({})
const allAnswered = computed(() => {
  const s = schema.value
  if (!s) return false
  return s.questions.every((q) => !!answers[q.id])
})

const submitting = ref(false)
const errMsg = ref('')

async function submit() {
  errMsg.value = ''
  submitting.value = true
  try {
    const s = schema.value!
    const payload = {
      userId: 1,
      templateId: Number(route.params.id),
      answers: s.questions.map((q) => ({ questionId: q.id, optionId: answers[q.id] }))
    }

    const resp = await $fetch<ApiResponse<any>>('/api/assessments/submit', {
      baseURL: apiBase,
      method: 'POST',
      body: payload
    })

    // 直接把结果塞进 query（MVP简化），真实项目应保存 resultId 再加载
    await navigateTo({
      path: `/assessments/${route.params.id}/result`,
      query: { data: encodeURIComponent(JSON.stringify(resp.data)) }
    })
  } catch (e: any) {
    errMsg.value = e?.data?.message || e?.message || '提交失败'
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.hint {
  color: #666;
}
.q {
  border: 1px solid #eee;
  border-radius: 10px;
  padding: 12px;
  margin: 12px 0;
}
.q-title {
  font-weight: 600;
  margin-bottom: 8px;
}
.opt {
  display: flex;
  gap: 8px;
  margin: 6px 0;
}
.submit {
  padding: 10px 14px;
}
.error {
  color: #b00020;
  margin-top: 10px;
}
</style>

