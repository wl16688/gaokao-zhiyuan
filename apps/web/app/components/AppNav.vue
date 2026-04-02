<template>
  <header class="nav">
    <NuxtLink to="/" class="brand">高考志愿（MVP）</NuxtLink>
    <nav class="links">
      <NuxtLink to="/universities">高校</NuxtLink>
      <NuxtLink to="/majors">专业</NuxtLink>
      <NuxtLink to="/articles">词典内容</NuxtLink>
      <NuxtLink to="/assessments">测评</NuxtLink>
      <NuxtLink to="/admissions">录取查询</NuxtLink>
      <NuxtLink to="/plans">志愿助手</NuxtLink>
      <NuxtLink to="/admin">后台</NuxtLink>
    </nav>
  </header>
</template>

<style scoped>
.nav {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  border-bottom: 1px solid #eee;
  padding-bottom: 12px;
}
.brand {
  font-weight: 700;
  text-decoration: none;
  color: #111;
}
.links {
  display: flex;
  gap: 12px;
}
.links a {
  color: #333;
  text-decoration: none;
}
.links a.router-link-active {
  font-weight: 600;
}
</style>
