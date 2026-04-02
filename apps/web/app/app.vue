<template>
  <div class="container">
    <AppNav />
    <main class="main">
      <NuxtPage />
    </main>
  </div>
</template>

<style scoped>
.container {
  max-width: 1024px;
  margin: 0 auto;
  padding: 16px;
  font-family: ui-sans-serif, system-ui, -apple-system, Segoe UI, Roboto, Arial, "Noto Sans", "PingFang SC",
    "Hiragino Sans GB", "Microsoft YaHei", sans-serif;
}
.main {
  padding-top: 16px;
}
</style>
