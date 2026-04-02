<template>
  <section>
    <h1>高考志愿填报（MVP）</h1>
    <p>当前为开发阶段的基础页面骨架：高校词典/专业库/文章展示 + 后端接口联调。</p>

    <ul>
      <li><NuxtLink to="/universities">高校列表</NuxtLink></li>
      <li><NuxtLink to="/majors">专业列表</NuxtLink></li>
      <li><NuxtLink to="/articles">词典内容（文章/故事）</NuxtLink></li>
      <li><NuxtLink to="/assessments">测评</NuxtLink></li>
      <li><NuxtLink to="/admissions">录取查询</NuxtLink></li>
      <li><NuxtLink to="/plans">志愿助手</NuxtLink></li>
      <li><NuxtLink to="/admin">后台</NuxtLink></li>
    </ul>

    <p class="hint">
      API 默认地址：<code>{{ apiBase }}</code>（可用环境变量 <code>NUXT_PUBLIC_API_BASE</code> 覆盖）
    </p>
  </section>
</template>

<script setup lang="ts">
import { useApiBase } from '~/utils/api'

const apiBase = useApiBase()
</script>

<style scoped>
.hint {
  margin-top: 16px;
  color: #666;
}
</style>
