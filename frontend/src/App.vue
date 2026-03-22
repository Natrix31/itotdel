<template>
  <div class="app">
    <header class="header">
      <h1>ITOTDEL</h1>
      <nav class="nav">
        <RouterLink to="/equipment">Оборудование</RouterLink>
        <RouterLink to="/employees">Сотрудники</RouterLink>
      </nav>
    </header>

    <main class="main">
      <RouterView />
    </main>
  </div>
</template>

<script setup>
// UI MVP: минимальная оболочка, страницы появятся в следующих to-dos.
</script>

<style scoped>
.app {
  font-family: system-ui, -apple-system, Segoe UI, Roboto, Arial, sans-serif;
}
.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 16px;
  border-bottom: 1px solid #e5e5e5;
}
.nav {
  display: flex;
  gap: 12px;
}
.main {
  padding: 16px;
}
</style>

