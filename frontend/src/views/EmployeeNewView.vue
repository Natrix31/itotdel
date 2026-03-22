<template>
  <div class="page">
    <div class="row row-between">
      <h2>Добавить сотрудника</h2>
      <RouterLink class="link" to="/employees">Назад</RouterLink>
    </div>

    <div v-if="error" class="error">{{ error }}</div>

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

      <button class="btn" type="submit">Создать</button>
    </form>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue';
import { api } from '../api/client';
import { useRouter } from 'vue-router';

const router = useRouter();
const error = ref('');

const form = reactive({
  full_name: '',
  email: '',
  department: '',
});

async function submit() {
  error.value = '';
  try {
    const payload = {
      full_name: form.full_name,
      email: form.email ? form.email : null,
      department: form.department ? form.department : null,
    };
    const res = await api.post('/employees', payload);
    await router.push(`/employees/${res.id}`);
  } catch (e) {
    error.value = String(e.message || e);
  }
}
</script>

<style scoped>
.page {
  max-width: 900px;
}
.row {
  display: flex;
  align-items: center;
  gap: 12px;
}
.row-between {
  justify-content: space-between;
}
.link {
  text-decoration: none;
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
.btn {
  padding: 10px 14px;
  border: 1px solid #ddd;
  border-radius: 6px;
  background: #fff;
  cursor: pointer;
  width: fit-content;
}
.error {
  color: #b00020;
  margin: 10px 0;
}
</style>

