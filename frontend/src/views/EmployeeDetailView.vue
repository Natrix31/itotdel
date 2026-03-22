<template>
  <div class="page">
    <div class="row row-between">
      <h2>Сотрудник</h2>
      <RouterLink class="link" to="/employees">Назад</RouterLink>
    </div>

    <div v-if="error" class="error">{{ error }}</div>
    <div v-if="loading">Загрузка...</div>

    <div v-else-if="employee">
      <form class="form" @submit.prevent="submit">
        <label>
          ФИО
          <input v-model="form.full_name" required />
        </label>
        <label>
          Email
          <input v-model="form.email" />
        </label>
        <label>
          Отдел
          <input v-model="form.department" />
        </label>

        <div class="actions">
          <button class="btn" type="submit">Сохранить</button>
          <button class="danger" type="button" @click="remove">Удалить</button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue';
import { api } from '../api/client';
import { useRoute, useRouter } from 'vue-router';

const route = useRoute();
const router = useRouter();

const loading = ref(false);
const error = ref('');
const employee = ref(null);

const form = reactive({
  full_name: '',
  email: '',
  department: '',
});

async function load() {
  loading.value = true;
  error.value = '';
  try {
    const res = await api.get(`/employees/${route.params.id}`);
    employee.value = res;
    form.full_name = res.full_name || '';
    form.email = res.email || '';
    form.department = res.department || '';
  } catch (e) {
    error.value = String(e.message || e);
  } finally {
    loading.value = false;
  }
}

async function submit() {
  error.value = '';
  try {
    await api.patch(`/employees/${route.params.id}`, {
      full_name: form.full_name,
      email: form.email ? form.email : null,
      department: form.department ? form.department : null,
    });
    await load();
    alert('Сохранено');
  } catch (e) {
    error.value = String(e.message || e);
  }
}

async function remove() {
  if (!confirm('Удалить сотрудника?')) return;
  try {
    await api.del(`/employees/${route.params.id}`);
    router.push('/employees');
  } catch (e) {
    alert(String(e.message || e));
  }
}

onMounted(load);
</script>

<style scoped>
.page {
  max-width: 900px;
}
.row {
  display: flex;
  gap: 12px;
  align-items: center;
}
.row-between {
  justify-content: space-between;
}
.link {
  text-decoration: none;
}
.error {
  color: #b00020;
  margin: 10px 0;
}
.form {
  display: grid;
  gap: 10px;
  margin-top: 12px;
}
label {
  display: grid;
  gap: 6px;
}
input {
  padding: 8px 10px;
  border: 1px solid #ddd;
  border-radius: 6px;
}
.actions {
  display: flex;
  gap: 10px;
  align-items: center;
  margin-top: 8px;
}
.btn {
  padding: 10px 14px;
  border: 1px solid #ddd;
  border-radius: 6px;
  background: #fff;
  cursor: pointer;
}
.danger {
  padding: 10px 14px;
  border: 1px solid #ddd;
  border-radius: 6px;
  background: #fff;
  cursor: pointer;
  color: #b00020;
}
</style>

