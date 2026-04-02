<template>
  <section>
    <h1>后台（MVP）</h1>
    <p class="hint">当前后台采用极简 Token：请求头 <code>X-Admin-Token</code>。</p>

    <div class="card">
      <h3>1) 管理员 Token</h3>
      <input v-model="adminToken" placeholder="输入 ADMIN_TOKEN（默认 devtoken）" />
    </div>

    <div class="card">
      <h3>2) 词典内容管理（极简CRUD入口）</h3>
      <p class="hint">
        为了“最快上线”，这里先提供最小化的“新增/发布”能力。更完整的编辑体验可后续再做。
      </p>

      <details>
        <summary>学校管理</summary>
        <div class="row">
          <input v-model="univ.name" placeholder="学校名称" />
          <input v-model="univ.city" placeholder="城市（可选）" />
          <button :disabled="!adminToken || !univ.name" @click="createUniversity">新增学校</button>
        </div>
      </details>

      <details>
        <summary>专业管理</summary>
        <div class="row">
          <input v-model="major.name" placeholder="专业名称" />
          <input v-model="major.categoryLv1" placeholder="大类（可选）" />
          <button :disabled="!adminToken || !major.name" @click="createMajor">新增专业</button>
        </div>
      </details>

      <details>
        <summary>文章/故事（支持发布）</summary>
        <div class="grid">
          <label>类型 <input v-model="article.type" placeholder="university_story/major_story" /></label>
          <label>标题 <input v-model="article.title" /></label>
          <label>摘要 <input v-model="article.summary" /></label>
        </div>
        <textarea v-model="article.contentMd" class="textarea" placeholder="Markdown正文"></textarea>
        <div class="row">
          <button :disabled="!adminToken || !article.type || !article.title || !article.contentMd" @click="createArticle">
            新增文章（draft）
          </button>
          <input v-model="publishArticleId" placeholder="要发布的文章ID" />
          <button :disabled="!adminToken || !publishArticleId" @click="publishArticle">发布</button>
        </div>
      </details>

      <details>
        <summary>测评模板（创建）</summary>
        <p class="hint">
          schemaJson 可参考仓库：<code>docs/assessment_schema_example.json</code>
        </p>
        <div class="grid">
          <label>名称 <input v-model="tpl.name" /></label>
          <label>版本 <input v-model="tpl.version" placeholder="v1" /></label>
          <label>（可选）粘贴schemaJson</label>
        </div>
        <textarea v-model="tpl.schemaJson" class="textarea" placeholder="schemaJson（JSON字符串）"></textarea>
        <button :disabled="!adminToken || !tpl.name || !tpl.version || !tpl.schemaJson" @click="createTemplate">创建模板</button>
      </details>

      <details>
        <summary>内容列表（快速管理）</summary>
        <button class="small" :disabled="!adminToken" @click="refreshAdminLists">刷新列表</button>

        <h4>文章（最近）</h4>
        <table class="table">
          <thead>
            <tr>
              <th>ID</th>
              <th>标题</th>
              <th>类型</th>
              <th>状态</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="a in adminArticles" :key="a.id">
              <td>#{{ a.id }}</td>
              <td>{{ a.title }}</td>
              <td>{{ a.type }}</td>
              <td>{{ a.status }}</td>
              <td>
                <button class="small" :disabled="!adminToken" @click="publishArticleDirect(a.id)">发布</button>
                <button class="small" :disabled="!adminToken" @click="deleteArticle(a.id)">删除</button>
              </td>
            </tr>
          </tbody>
        </table>

        <h4>测评模板（最近）</h4>
        <ul class="list">
          <li v-for="t in templates" :key="t.id">
            #{{ t.id }} {{ t.name }}（{{ t.version }}）
            <button class="small" :disabled="!adminToken" @click="deleteTemplate(t.id)">删除</button>
          </li>
        </ul>
      </details>
    </div>

    <div class="card">
      <h3>3) 上传录取数据文件（CSV / XLSX）并导入</h3>

      <div class="grid">
        <label>省份ID（可选）<input v-model="provinceId" /></label>
        <label>年份（可选）<input v-model="year" /></label>
        <label>文件类型（可选）<input v-model="fileType" placeholder="csv/xlsx（不填自动判断）" /></label>
      </div>

      <input type="file" @change="onFileChange" />

      <div class="toolbar">
        <button :disabled="!selectedFile || !adminToken" @click="uploadAndImport">上传并导入</button>
      </div>

      <p v-if="busy">处理中…</p>
      <p v-if="msg" class="hint">{{ msg }}</p>
      <p v-if="err" class="error">{{ err }}</p>

      <div v-if="job">
        <h4>导入结果（Job #{{ job.id }}）</h4>
        <ul>
          <li>状态：{{ job.status }}</li>
          <li>总行数：{{ job.totalRows }}</li>
          <li>成功：{{ job.successRows }}</li>
          <li>失败：{{ job.failRows }}</li>
          <li>错误（error_log）：<pre class="pre">{{ job.errorLog }}</pre></li>
        </ul>
      </div>

      <details>
        <summary>导入任务列表（最近）</summary>
        <button class="small" :disabled="!adminToken" @click="refreshAdminLists">刷新列表</button>
        <ul class="list">
          <li v-for="j in importJobs" :key="j.id">
            Job #{{ j.id }}（status={{ j.status }}，success={{ j.successRows }}/{{ j.totalRows }}，fail={{ j.failRows }}）
          </li>
        </ul>
      </details>
    </div>

    <div class="card">
      <h3>4) 别名映射（用于导入纠错）</h3>
      <p class="hint">
        当官方文件里的学校/专业名称与库中不一致时，可在这里建立“别名 → 目标ID”的映射，导入时会优先命中别名。
      </p>

      <div class="grid2">
        <div>
          <h4>高校别名</h4>
          <div class="row">
            <input v-model="ua.aliasName" placeholder="别名（如 XX大学(北京)）" />
            <input v-model="ua.universityId" placeholder="目标学校ID" />
            <button :disabled="!adminToken" @click="createUniversityAlias">新增</button>
          </div>
          <button class="small" :disabled="!adminToken" @click="loadAliases">刷新</button>
          <ul class="list">
            <li v-for="a in universityAliases" :key="a.id">
              {{ a.aliasName }} → #{{ a.universityId }}
              <button class="small" :disabled="!adminToken" @click="deleteUniversityAlias(a.id)">删除</button>
            </li>
          </ul>
        </div>

        <div>
          <h4>专业别名</h4>
          <div class="row">
            <input v-model="ma.aliasName" placeholder="别名（如 计科）" />
            <input v-model="ma.majorId" placeholder="目标专业ID" />
            <button :disabled="!adminToken" @click="createMajorAlias">新增</button>
          </div>
          <button class="small" :disabled="!adminToken" @click="loadAliases">刷新</button>
          <ul class="list">
            <li v-for="a in majorAliases" :key="a.id">
              {{ a.aliasName }} → #{{ a.majorId }}
              <button class="small" :disabled="!adminToken" @click="deleteMajorAlias(a.id)">删除</button>
            </li>
          </ul>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { useApiBase } from '~/utils/api'
import { adminFetch, useAdminToken } from '~/utils/admin'
import type { ApiResponse } from '~/utils/api'

const apiBase = useApiBase()
const adminToken = useAdminToken()

// content crud
const univ = reactive({ name: '', city: '' })
const major = reactive({ name: '', categoryLv1: '' })
const article = reactive({ type: 'university_story', title: '', summary: '', contentMd: '' })
const publishArticleId = ref('')
const tpl = reactive({ name: '兴趣与偏好测评', version: 'v1', schemaJson: '' })

async function createUniversity() {
  await adminFetch('/api/admin/universities', { method: 'POST', body: { name: univ.name, city: univ.city } }, adminToken.value, apiBase)
  msg.value = `已新增学校：${univ.name}`
  univ.name = ''
  univ.city = ''
}

async function createMajor() {
  await adminFetch('/api/admin/majors', { method: 'POST', body: { name: major.name, categoryLv1: major.categoryLv1 } }, adminToken.value, apiBase)
  msg.value = `已新增专业：${major.name}`
  major.name = ''
  major.categoryLv1 = ''
}

async function createArticle() {
  const res = await adminFetch<ApiResponse<any>>(
    '/api/admin/articles',
    { method: 'POST', body: { type: article.type, title: article.title, summary: article.summary, contentMd: article.contentMd, status: 'draft' } },
    adminToken.value,
    apiBase
  )
  msg.value = `已新增文章 draft：#${res.data.id}`
  publishArticleId.value = String(res.data.id)
  article.title = ''
  article.summary = ''
  article.contentMd = ''
}

async function publishArticle() {
  await adminFetch(`/api/admin/articles/${publishArticleId.value}/publish`, { method: 'POST' }, adminToken.value, apiBase)
  msg.value = `已发布文章：#${publishArticleId.value}`
}

async function createTemplate() {
  await adminFetch(
    '/api/admin/assessments/templates',
    { method: 'POST', body: { name: tpl.name, version: tpl.version, schemaJson: tpl.schemaJson } },
    adminToken.value,
    apiBase
  )
  msg.value = `已创建测评模板：${tpl.name}（${tpl.version}）`
}

// lists
const adminArticles = ref<any[]>([])
const templates = ref<any[]>([])
const importJobs = ref<any[]>([])

async function refreshAdminLists() {
  if (!adminToken.value) return
  // articles（admin）
  const a = await adminFetch<ApiResponse<any>>('/api/admin/articles?page=1&pageSize=20&status=all', { method: 'GET' }, adminToken.value, apiBase)
  adminArticles.value = a.data.list || []

  // templates（public list）
  const t = await $fetch<ApiResponse<any[]>>('/api/assessments/templates', { baseURL: apiBase })
  templates.value = t.data || []

  // import jobs（admin）
  const j = await adminFetch<ApiResponse<any>>('/api/admin/import-jobs?page=1&pageSize=20', { method: 'GET' }, adminToken.value, apiBase)
  importJobs.value = j.data.list || []
}

async function publishArticleDirect(id: number) {
  await adminFetch(`/api/admin/articles/${id}/publish`, { method: 'POST' }, adminToken.value, apiBase)
  await refreshAdminLists()
}

async function deleteArticle(id: number) {
  await adminFetch(`/api/admin/articles/${id}`, { method: 'DELETE' }, adminToken.value, apiBase)
  await refreshAdminLists()
}

async function deleteTemplate(id: number) {
  await adminFetch(`/api/admin/assessments/templates/${id}`, { method: 'DELETE' }, adminToken.value, apiBase)
  await refreshAdminLists()
}

const provinceId = ref('')
const year = ref('')
const fileType = ref('')
const selectedFile = ref<File | null>(null)

const busy = ref(false)
const msg = ref('')
const err = ref('')
const job = ref<any>(null)

function onFileChange(e: Event) {
  const input = e.target as HTMLInputElement
  selectedFile.value = input.files?.[0] || null
}

async function uploadAndImport() {
  err.value = ''
  msg.value = ''
  job.value = null
  if (!selectedFile.value) return

  busy.value = true
  try {
    const fd = new FormData()
    fd.append('file', selectedFile.value)
    if (provinceId.value) fd.append('provinceId', provinceId.value)
    if (year.value) fd.append('year', year.value)
    if (fileType.value) fd.append('fileType', fileType.value)

    const sf = await adminFetch<ApiResponse<any>>('/api/admin/source-files/upload', { method: 'POST', body: fd }, adminToken.value, apiBase)
    msg.value = `已上传 source_file #${sf.data.id}，开始创建导入任务...`

    const created = await adminFetch<ApiResponse<any>>(
      '/api/admin/import-jobs',
      { method: 'POST', body: { sourceFileId: sf.data.id } },
      adminToken.value,
      apiBase
    )
    msg.value = `已创建 import_job #${created.data.id}，开始运行导入...`

    const ran = await adminFetch<ApiResponse<any>>(
      `/api/admin/import-jobs/${created.data.id}/run`,
      { method: 'POST' },
      adminToken.value,
      apiBase
    )
    job.value = ran.data
    msg.value = '导入完成'
  } catch (e: any) {
    err.value = e?.data?.message || e?.message || '请求失败'
  } finally {
    busy.value = false
  }
}

// aliases
const universityAliases = ref<any[]>([])
const majorAliases = ref<any[]>([])
const ua = reactive({ aliasName: '', universityId: '' })
const ma = reactive({ aliasName: '', majorId: '' })

async function loadAliases() {
  if (!adminToken.value) return
  const u = await adminFetch<ApiResponse<any[]>>('/api/admin/aliases/universities', { method: 'GET' }, adminToken.value, apiBase)
  const m = await adminFetch<ApiResponse<any[]>>('/api/admin/aliases/majors', { method: 'GET' }, adminToken.value, apiBase)
  universityAliases.value = u.data
  majorAliases.value = m.data
}

async function createUniversityAlias() {
  if (!ua.aliasName || !ua.universityId) return
  await adminFetch('/api/admin/aliases/universities', { method: 'POST', body: { aliasName: ua.aliasName, universityId: Number(ua.universityId) } }, adminToken.value, apiBase)
  ua.aliasName = ''
  ua.universityId = ''
  await loadAliases()
}

async function deleteUniversityAlias(id: number) {
  await adminFetch(`/api/admin/aliases/universities/${id}`, { method: 'DELETE' }, adminToken.value, apiBase)
  await loadAliases()
}

async function createMajorAlias() {
  if (!ma.aliasName || !ma.majorId) return
  await adminFetch('/api/admin/aliases/majors', { method: 'POST', body: { aliasName: ma.aliasName, majorId: Number(ma.majorId) } }, adminToken.value, apiBase)
  ma.aliasName = ''
  ma.majorId = ''
  await loadAliases()
}

async function deleteMajorAlias(id: number) {
  await adminFetch(`/api/admin/aliases/majors/${id}`, { method: 'DELETE' }, adminToken.value, apiBase)
  await loadAliases()
}

watch(
  () => adminToken.value,
  (v) => {
    if (v) {
      loadAliases()
      refreshAdminLists()
    }
  }
)
</script>

<style scoped>
.hint {
  color: #666;
}
.error {
  color: #b00020;
}
.card {
  border: 1px solid #eee;
  border-radius: 10px;
  padding: 12px;
  margin: 12px 0;
}
input {
  width: 100%;
  padding: 8px;
  border: 1px solid #ddd;
  border-radius: 6px;
}
.textarea {
  width: 100%;
  min-height: 160px;
  padding: 8px;
  border: 1px solid #ddd;
  border-radius: 6px;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", "Courier New", monospace;
}
.grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px;
  margin: 10px 0;
}
.grid2 {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 18px;
}
.row {
  display: flex;
  gap: 8px;
  margin: 8px 0;
}
.row input {
  width: auto;
  flex: 1;
}
.toolbar {
  margin: 10px 0;
}
button {
  padding: 8px 12px;
}
button.small {
  padding: 4px 8px;
  margin-left: 8px;
}
.table {
  width: 100%;
  border-collapse: collapse;
  font-size: 14px;
  margin: 8px 0;
}
.table th,
.table td {
  border: 1px solid #eee;
  padding: 6px 8px;
  vertical-align: top;
}
.list {
  padding-left: 18px;
}
.pre {
  white-space: pre-wrap;
  background: #fafafa;
  padding: 8px;
  border-radius: 8px;
}
</style>
