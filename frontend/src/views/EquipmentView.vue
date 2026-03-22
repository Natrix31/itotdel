<template>
  <div class="page">
    <div class="row row-between">
      <h2>Оборудование</h2>
      <RouterLink class="btn" to="/equipment/new">Добавить</RouterLink>
    </div>

    <form class="filters" @submit.prevent="fetchItems">
      <input v-model="filters.q" placeholder="Поиск (номер/название)" />
      <select v-model="filters.status">
        <option value="">Статус: любой</option>
        <option value="in_stock">На складе</option>
        <option value="assigned">Выдано</option>
        <option value="written_off">Списано</option>
      </select>
      <input v-model="filters.category" placeholder="Категория" />
      <button class="btn" type="submit">Найти</button>
    </form>

    <div v-if="error" class="error">{{ error }}</div>
    <div v-if="loading">Загрузка...</div>

    <table class="table" v-if="!loading">
      <thead>
        <tr>
          <th>Инв. номер</th>
          <th>Название</th>
          <th>Категория</th>
          <th>Статус</th>
          <th>Кто использует</th>
          <th></th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="it in items" :key="it.id">
          <td>{{ it.inventory_number }}</td>
          <td>{{ it.name }}</td>
          <td>{{ it.category || '-' }}</td>
          <td>{{ formatStatus(it.status) }}</td>
          <td>{{ it.current_employee ? it.current_employee.full_name : '-' }}</td>
          <td>
            <RouterLink :to="`/equipment/${it.id}`">Открыть</RouterLink>
          </td>
        </tr>
        <tr v-if="items.length === 0">
          <td colspan="6">Ничего не найдено</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue';
import { api } from '../api/client';

const items = ref([]);
const loading = ref(false);
const error = ref('');

const filters = reactive({
  q: '',
  status: '',
  category: '',
});

function formatStatus(s) {
  if (!s) return '';
  if (s === 'in_stock') return 'На складе';
  if (s === 'assigned') return 'Выдано';
  if (s === 'written_off') return 'Списано';
  return s;
}

async function fetchItems() {
  error.value = '';
  loading.value = true;
  try {
    const params = new URLSearchParams();
    if (filters.q) params.set('q', filters.q);
    if (filters.status) params.set('status', filters.status);
    if (filters.category) params.set('category', filters.category);
    const res = await api.get(`/equipment?${params.toString()}`);
    items.value = res.items || [];
  } catch (e) {
    error.value = String(e.message || e);
  } finally {
    loading.value = false;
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
  align-items: center;
}
.btn {
  padding: 8px 12px;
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
</style>

