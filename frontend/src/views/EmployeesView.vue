<template>
  <div class="page">
    <div class="row row-between">
      <h2>Сотрудники</h2>
      <RouterLink class="btn" to="/employees/new">Добавить</RouterLink>
    </div>

    <form class="filters" @submit.prevent="fetchItems">
      <input v-model="q" placeholder="Поиск (ФИО / email / отдел)" />
      <button class="btn" type="submit">Найти</button>
    </form>

    <div v-if="error" class="error">{{ error }}</div>
    <div v-if="loading">Загрузка...</div>

    <table class="table" v-if="!loading">
      <thead>
        <tr>
          <th>ФИО</th>
          <th>Email</th>
          <th>Отдел</th>
          <th>Создан</th>
          <th></th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="it in items" :key="it.id">
          <td>{{ it.full_name }}</td>
          <td>{{ it.email || '-' }}</td>
          <td>{{ it.department || '-' }}</td>
          <td>{{ it.created_at }}</td>
          <td>
            <RouterLink :to="`/employees/${it.id}`">Открыть</RouterLink>
            <button class="danger" @click="remove(it.id)" type="button">Удалить</button>
          </td>
        </tr>
        <tr v-if="items.length === 0">
          <td colspan="5">Ничего не найдено</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue';
import { api } from '../api/client';

const items = ref([]);
const loading = ref(false);
const error = ref('');
const q = ref('');

async function fetchItems() {
  error.value = '';
  loading.value = true;
  try {
    const params = new URLSearchParams();
    if (q.value) params.set('q', q.value);
    const res = await api.get(`/employees${params.toString() ? `?${params.toString()}` : ''}`);
    items.value = res.items || [];
  } catch (e) {
    error.value = String(e.message || e);
  } finally {
    loading.value = false;
  }
}

async function remove(id) {
  if (!confirm('Удалить сотрудника?')) return;
  try {
    await api.del(`/employees/${id}`);
    await fetchItems();
  } catch (e) {
    alert(String(e.message || e));
  }
}

onMounted(fetchItems);
</script>

<style scoped>
.page {
  max-width: 1100px;
}
.row {
  display: flex;
  gap: 12px;
  align-items: center;
}
.row-between {
  justify-content: space-between;
}
.filters {
  display: flex;
  gap: 10px;
  margin: 14px 0;
}
input {
  padding: 8px 10px;
  border: 1px solid #ddd;
  border-radius: 6px;
  min-width: 320px;
}
.btn {
  padding: 10px 14px;
  border: 1px solid #ddd;
  border-radius: 6px;
  background: #fff;
  cursor: pointer;
  text-decoration: none;
}
.error {
  color: #b00020;
  margin: 10px 0;
}
.table {
  width: 100%;
  border-collapse: collapse;
}
.table th,
.table td {
  border-bottom: 1px solid #eee;
  padding: 10px 6px;
  text-align: left;
}
.danger {
  margin-left: 10px;
  padding: 8px 10px;
  border: 1px solid #ddd;
  border-radius: 6px;
  background: #fff;
  cursor: pointer;
  color: #b00020;
}
</style>

