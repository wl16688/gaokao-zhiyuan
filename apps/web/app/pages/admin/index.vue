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

        <div class="row">
          <input v-model="univKeyword" placeholder="搜索学校（名称/简称）" />
          <button class="small" :disabled="!adminToken" @click="univPage = 1; loadUniversities()">查询</button>
          <button class="small" :disabled="!adminToken" @click="loadUniversities()">刷新</button>
        </div>

        <table class="table" v-if="universities.length">
          <thead>
            <tr>
              <th>ID</th>
              <th>名称</th>
              <th>城市</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="u in universities" :key="u.id">
              <td>#{{ u.id }}</td>
              <td>{{ u.name }}</td>
              <td>{{ u.city || '—' }}</td>
              <td>
                <button class="small" :disabled="!adminToken" @click="selectUniversity(u)">编辑</button>
                <button class="small" :disabled="!adminToken" @click="removeUniversity(u.id)">删除</button>
              </td>
            </tr>
          </tbody>
        </table>

        <div class="pager" v-if="univTotal > 0">
          <button class="small" :disabled="univPage <= 1" @click="univPage--; loadUniversities()">上一页</button>
          <span class="hint">第 {{ univPage }} 页（共 {{ Math.ceil(univTotal / univPageSize) }} 页）</span>
          <button class="small" :disabled="univPage >= Math.ceil(univTotal / univPageSize)" @click="univPage++; loadUniversities()">
            下一页
          </button>
        </div>

        <div class="card inner" v-if="univEdit.id">
          <h4>编辑学校 #{{ univEdit.id }}</h4>
          <div class="row">
            <input v-model="univEdit.name" placeholder="名称" />
            <input v-model="univEdit.city" placeholder="城市" />
            <button :disabled="!adminToken || !univEdit.name" @click="updateUniversity">保存修改</button>
            <button class="small" @click="clearUniversityEdit">取消</button>
          </div>
        </div>
      </details>

      <details>
        <summary>专业管理</summary>
        <div class="row">
          <input v-model="major.name" placeholder="专业名称" />
          <input v-model="major.categoryLv1" placeholder="大类（可选）" />
          <button :disabled="!adminToken || !major.name" @click="createMajor">新增专业</button>
        </div>

        <div class="row">
          <input v-model="majorKeyword" placeholder="搜索专业（名称/代码）" />
          <button class="small" :disabled="!adminToken" @click="majorPage = 1; loadMajors()">查询</button>
          <button class="small" :disabled="!adminToken" @click="loadMajors()">刷新</button>
        </div>

        <table class="table" v-if="majors.length">
          <thead>
            <tr>
              <th>ID</th>
              <th>名称</th>
              <th>代码</th>
              <th>分类</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="m in majors" :key="m.id">
              <td>#{{ m.id }}</td>
              <td>{{ m.name }}</td>
              <td>{{ m.code || '—' }}</td>
              <td>{{ m.categoryLv1 || '—' }}{{ m.categoryLv2 ? ' / ' + m.categoryLv2 : '' }}</td>
              <td>
                <button class="small" :disabled="!adminToken" @click="selectMajor(m)">编辑</button>
                <button class="small" :disabled="!adminToken" @click="removeMajor(m.id)">删除</button>
              </td>
            </tr>
          </tbody>
        </table>

        <div class="pager" v-if="majorTotal > 0">
          <button class="small" :disabled="majorPage <= 1" @click="majorPage--; loadMajors()">上一页</button>
          <span class="hint">第 {{ majorPage }} 页（共 {{ Math.ceil(majorTotal / majorPageSize) }} 页）</span>
          <button class="small" :disabled="majorPage >= Math.ceil(majorTotal / majorPageSize)" @click="majorPage++; loadMajors()">
            下一页
          </button>
        </div>

        <div class="card inner" v-if="majorEdit.id">
          <h4>编辑专业 #{{ majorEdit.id }}</h4>
          <div class="grid">
            <label>名称 <input v-model="majorEdit.name" /></label>
            <label>代码 <input v-model="majorEdit.code" /></label>
            <label>大类 <input v-model="majorEdit.categoryLv1" /></label>
          </div>
          <div class="grid">
            <label>小类 <input v-model="majorEdit.categoryLv2" /></label>
            <label>（可选）简介 <input v-model="majorEdit.intro" /></label>
            <label>（可选）职业 <input v-model="majorEdit.careers" /></label>
          </div>
          <div class="row">
            <button :disabled="!adminToken || !majorEdit.name" @click="updateMajor">保存修改</button>
            <button class="small" @click="clearMajorEdit">取消</button>
          </div>
        </div>
      </details>

      <details>
        <summary>文章/故事（支持发布）</summary>
        <div class="grid">
          <label>类型 <input v-model="article.type" placeholder="university_story/major_story" /></label>
          <label>标题 <input v-model="article.title" /></label>
          <label>摘要 <input v-model="article.summary" /></label>
        </div>
        <div class="row">
          <label class="inline">
            状态：
            <select v-model="article.status">
              <option value="draft">draft</option>
              <option value="review">review</option>
              <option value="published">published</option>
            </select>
          </label>
          <input v-model="articleEditId" placeholder="编辑文章ID（可选）" />
          <button class="small" :disabled="!adminToken || !articleEditId" @click="loadArticle(Number(articleEditId))">载入</button>
        </div>
        <textarea v-model="article.contentMd" class="textarea" placeholder="Markdown正文"></textarea>
        <div class="row">
          <button v-if="!articleEditId" :disabled="!adminToken || !article.type || !article.title || !article.contentMd" @click="createArticle">
            新增文章（draft）
          </button>
          <button v-else :disabled="!adminToken || !article.type || !article.title || !article.contentMd" @click="updateArticle">
            保存修改
          </button>
          <button v-if="articleEditId" class="small" @click="clearArticleEdit">取消编辑</button>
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
        <div class="row">
          <input v-model="tplEditId" placeholder="编辑模板ID（可选）" />
          <button class="small" :disabled="!adminToken || !tplEditId" @click="loadTemplate(Number(tplEditId))">载入</button>
          <button v-if="!tplEditId" :disabled="!adminToken || !tpl.name || !tpl.version || !tpl.schemaJson" @click="createTemplate">创建模板</button>
          <button v-else :disabled="!adminToken || !tpl.name || !tpl.version || !tpl.schemaJson" @click="updateTemplate">保存修改</button>
          <button v-if="tplEditId" class="small" @click="clearTemplateEdit">取消编辑</button>
        </div>
      </details>

      <details>
        <summary>内容列表（快速管理）</summary>
        <button class="small" :disabled="!adminToken" @click="refreshAdminLists">刷新列表</button>

        <h4>文章（最近）</h4>
        <div class="row">
          <input v-model="adminArticleKeyword" placeholder="标题关键字" />
          <select v-model="adminArticleStatus">
            <option value="all">all</option>
            <option value="draft">draft</option>
            <option value="review">review</option>
            <option value="published">published</option>
          </select>
          <button class="small" :disabled="!adminToken" @click="adminArticlePage = 1; loadAdminArticles()">查询</button>
        </div>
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
                <button class="small" :disabled="!adminToken" @click="loadArticle(a.id)">编辑</button>
                <button class="small" :disabled="!adminToken" @click="publishArticleDirect(a.id)">发布</button>
                <button class="small" :disabled="!adminToken" @click="deleteArticle(a.id)">删除</button>
              </td>
            </tr>
          </tbody>
        </table>
        <div class="pager" v-if="adminArticleTotal > 0">
          <button class="small" :disabled="adminArticlePage <= 1" @click="adminArticlePage--; loadAdminArticles()">上一页</button>
          <span class="hint">第 {{ adminArticlePage }} 页（共 {{ Math.ceil(adminArticleTotal / adminArticlePageSize) }} 页）</span>
          <button
            class="small"
            :disabled="adminArticlePage >= Math.ceil(adminArticleTotal / adminArticlePageSize)"
            @click="adminArticlePage++; loadAdminArticles()"
          >
            下一页
          </button>
        </div>

        <h4>测评模板（最近）</h4>
        <ul class="list">
          <li v-for="t in templates" :key="t.id">
            #{{ t.id }} {{ t.name }}（{{ t.version }}）
            <button class="small" :disabled="!adminToken" @click="loadTemplate(t.id)">编辑</button>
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
            <button class="small" :disabled="!adminToken" @click="loadImportJob(j.id)">查看</button>
            <button class="small" :disabled="!adminToken" @click="runImportJob(j.id)">重跑</button>
          </li>
        </ul>
        <div v-if="importJobDetail" class="card inner">
          <h4>导入任务详情 #{{ importJobDetail.id }}</h4>
          <ul>
            <li>状态：{{ importJobDetail.status }}</li>
            <li>总行数：{{ importJobDetail.totalRows }}</li>
            <li>成功：{{ importJobDetail.successRows }}</li>
            <li>失败：{{ importJobDetail.failRows }}</li>
          </ul>
          <div>
            <div class="hint">错误（error_log）：</div>
            <pre class="pre">{{ importJobDetail.errorLog }}</pre>
          </div>
        </div>
      </details>

      <details>
        <summary>来源文件列表（最近）</summary>
        <button class="small" :disabled="!adminToken" @click="loadSourceFiles">刷新</button>
        <ul class="list">
          <li v-for="s in sourceFiles" :key="s.id">File #{{ s.id }}（type={{ s.fileType }}，status={{ s.parseStatus }}，path={{ s.storedPath }}）</li>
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
const article = reactive({ type: 'university_story', title: '', summary: '', contentMd: '', status: 'draft' })
const articleEditId = ref('')
const publishArticleId = ref('')
const tpl = reactive({ name: '兴趣与偏好测评', version: 'v1', schemaJson: '' })
const tplEditId = ref('')

// university list/edit
const univKeyword = ref('')
const univPage = ref(1)
const univPageSize = 10
const univTotal = ref(0)
const universities = ref<any[]>([])
const univEdit = reactive({ id: '', name: '', city: '' })

// major list/edit
const majorKeyword = ref('')
const majorPage = ref(1)
const majorPageSize = 10
const majorTotal = ref(0)
const majors = ref<any[]>([])
const majorEdit = reactive({ id: '', name: '', code: '', categoryLv1: '', categoryLv2: '', intro: '', careers: '' })

async function createUniversity() {
  await adminFetch('/api/admin/universities', { method: 'POST', body: { name: univ.name, city: univ.city } }, adminToken.value, apiBase)
  msg.value = `已新增学校：${univ.name}`
  univ.name = ''
  univ.city = ''
  await loadUniversities()
}

async function createMajor() {
  await adminFetch('/api/admin/majors', { method: 'POST', body: { name: major.name, categoryLv1: major.categoryLv1 } }, adminToken.value, apiBase)
  msg.value = `已新增专业：${major.name}`
  major.name = ''
  major.categoryLv1 = ''
  await loadMajors()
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
  await refreshAdminLists()
  article.title = ''
  article.summary = ''
  article.contentMd = ''
}

async function publishArticle() {
  await adminFetch(`/api/admin/articles/${publishArticleId.value}/publish`, { method: 'POST' }, adminToken.value, apiBase)
  msg.value = `已发布文章：#${publishArticleId.value}`
  await refreshAdminLists()
}

async function createTemplate() {
  await adminFetch(
    '/api/admin/assessments/templates',
    { method: 'POST', body: { name: tpl.name, version: tpl.version, schemaJson: tpl.schemaJson } },
    adminToken.value,
    apiBase
  )
  msg.value = `已创建测评模板：${tpl.name}（${tpl.version}）`
  await refreshAdminLists()
}

// lists
const adminArticles = ref<any[]>([])
const templates = ref<any[]>([])
const importJobs = ref<any[]>([])
const sourceFiles = ref<any[]>([])
const importJobDetail = ref<any | null>(null)

const adminArticleKeyword = ref('')
const adminArticleStatus = ref<'all' | 'draft' | 'review' | 'published'>('all')
const adminArticlePage = ref(1)
const adminArticlePageSize = 20
const adminArticleTotal = ref(0)

async function loadUniversities() {
  if (!adminToken.value) return
  const res = await adminFetch<ApiResponse<any>>(
    `/api/admin/universities?keyword=${encodeURIComponent(univKeyword.value)}&page=${univPage.value}&pageSize=${univPageSize}`,
    { method: 'GET' },
    adminToken.value,
    apiBase
  )
  universities.value = res.data.list || []
  univTotal.value = res.data.total || 0
}

function selectUniversity(u: any) {
  univEdit.id = String(u.id)
  univEdit.name = u.name || ''
  univEdit.city = u.city || ''
}
function clearUniversityEdit() {
  univEdit.id = ''
  univEdit.name = ''
  univEdit.city = ''
}
async function updateUniversity() {
  await adminFetch(
    `/api/admin/universities/${univEdit.id}`,
    { method: 'PUT', body: { name: univEdit.name, city: univEdit.city } },
    adminToken.value,
    apiBase
  )
  msg.value = `已更新学校：#${univEdit.id}`
  clearUniversityEdit()
  await loadUniversities()
}
async function removeUniversity(id: number) {
  await adminFetch(`/api/admin/universities/${id}`, { method: 'DELETE' }, adminToken.value, apiBase)
  msg.value = `已删除学校：#${id}`
  await loadUniversities()
}

async function loadMajors() {
  if (!adminToken.value) return
  const res = await adminFetch<ApiResponse<any>>(
    `/api/admin/majors?keyword=${encodeURIComponent(majorKeyword.value)}&page=${majorPage.value}&pageSize=${majorPageSize}`,
    { method: 'GET' },
    adminToken.value,
    apiBase
  )
  majors.value = res.data.list || []
  majorTotal.value = res.data.total || 0
}

function selectMajor(m: any) {
  majorEdit.id = String(m.id)
  majorEdit.name = m.name || ''
  majorEdit.code = m.code || ''
  majorEdit.categoryLv1 = m.categoryLv1 || ''
  majorEdit.categoryLv2 = m.categoryLv2 || ''
  majorEdit.intro = m.intro || ''
  majorEdit.careers = m.careers || ''
}
function clearMajorEdit() {
  majorEdit.id = ''
  majorEdit.name = ''
  majorEdit.code = ''
  majorEdit.categoryLv1 = ''
  majorEdit.categoryLv2 = ''
  majorEdit.intro = ''
  majorEdit.careers = ''
}
async function updateMajor() {
  await adminFetch(
    `/api/admin/majors/${majorEdit.id}`,
    {
      method: 'PUT',
      body: {
        code: majorEdit.code,
        name: majorEdit.name,
        categoryLv1: majorEdit.categoryLv1,
        categoryLv2: majorEdit.categoryLv2,
        intro: majorEdit.intro,
        careers: majorEdit.careers
      }
    },
    adminToken.value,
    apiBase
  )
  msg.value = `已更新专业：#${majorEdit.id}`
  clearMajorEdit()
  await loadMajors()
}
async function removeMajor(id: number) {
  await adminFetch(`/api/admin/majors/${id}`, { method: 'DELETE' }, adminToken.value, apiBase)
  msg.value = `已删除专业：#${id}`
  await loadMajors()
}

async function loadArticle(id: number) {
  if (!adminToken.value) return
  const res = await adminFetch<ApiResponse<any>>(`/api/admin/articles/${id}`, { method: 'GET' }, adminToken.value, apiBase)
  const a = res.data
  articleEditId.value = String(a.id)
  article.type = a.type || 'university_story'
  article.title = a.title || ''
  article.summary = a.summary || ''
  article.contentMd = a.contentMd || ''
  article.status = a.status || 'draft'
}
function clearArticleEdit() {
  articleEditId.value = ''
  article.type = 'university_story'
  article.title = ''
  article.summary = ''
  article.contentMd = ''
  article.status = 'draft'
}
async function updateArticle() {
  await adminFetch(
    `/api/admin/articles/${articleEditId.value}`,
    { method: 'PUT', body: { type: article.type, title: article.title, summary: article.summary, contentMd: article.contentMd, status: article.status } },
    adminToken.value,
    apiBase
  )
  msg.value = `已更新文章：#${articleEditId.value}`
  await refreshAdminLists()
}

async function loadTemplate(id: number) {
  if (!adminToken.value) return
  const res = await adminFetch<ApiResponse<any>>(`/api/admin/assessments/templates/${id}`, { method: 'GET' }, adminToken.value, apiBase)
  const t = res.data
  tplEditId.value = String(t.id)
  tpl.name = t.name || ''
  tpl.version = t.version || ''
  tpl.schemaJson = t.schemaJson || ''
}
function clearTemplateEdit() {
  tplEditId.value = ''
}
async function updateTemplate() {
  await adminFetch(
    `/api/admin/assessments/templates/${tplEditId.value}`,
    { method: 'PUT', body: { name: tpl.name, version: tpl.version, schemaJson: tpl.schemaJson } },
    adminToken.value,
    apiBase
  )
  msg.value = `已更新测评模板：#${tplEditId.value}`
  await refreshAdminLists()
}

async function refreshAdminLists() {
  if (!adminToken.value) return
  await loadAdminArticles()
  await loadTemplates()
  await loadImportJobs()
  await loadSourceFiles()

  await loadUniversities()
  await loadMajors()
}

async function loadAdminArticles() {
  if (!adminToken.value) return
  const url =
    `/api/admin/articles?status=${adminArticleStatus.value}` +
    `&keyword=${encodeURIComponent(adminArticleKeyword.value)}` +
    `&page=${adminArticlePage.value}&pageSize=${adminArticlePageSize}`
  const a = await adminFetch<ApiResponse<any>>(url, { method: 'GET' }, adminToken.value, apiBase)
  adminArticles.value = a.data.list || []
  adminArticleTotal.value = a.data.total || 0
}

async function loadTemplates() {
  if (!adminToken.value) return
  const t = await adminFetch<ApiResponse<any>>('/api/admin/assessments/templates?page=1&pageSize=20', { method: 'GET' }, adminToken.value, apiBase)
  templates.value = t.data.list || []
}

async function loadImportJobs() {
  if (!adminToken.value) return
  const j = await adminFetch<ApiResponse<any>>('/api/admin/import-jobs?page=1&pageSize=20', { method: 'GET' }, adminToken.value, apiBase)
  importJobs.value = j.data.list || []
}

async function loadImportJob(id: number) {
  if (!adminToken.value) return
  const j = await adminFetch<ApiResponse<any>>(`/api/admin/import-jobs/${id}`, { method: 'GET' }, adminToken.value, apiBase)
  importJobDetail.value = j.data
}

async function runImportJob(id: number) {
  if (!adminToken.value) return
  await adminFetch(`/api/admin/import-jobs/${id}/run`, { method: 'POST' }, adminToken.value, apiBase)
  await loadImportJob(id)
  await loadImportJobs()
}

async function loadSourceFiles() {
  if (!adminToken.value) return
  const s = await adminFetch<ApiResponse<any>>('/api/admin/source-files?page=1&pageSize=20', { method: 'GET' }, adminToken.value, apiBase)
  sourceFiles.value = s.data.list || []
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
.pager {
  display: flex;
  align-items: center;
  gap: 10px;
  margin: 8px 0;
}
.inline {
  display: flex;
  align-items: center;
  gap: 8px;
}
.inner {
  margin-top: 10px;
  padding: 10px;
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
