<template>
  <div class="page">
    <div class="row row-between">
      <h2>Добавить оборудование</h2>
      <RouterLink class="link" to="/equipment">Назад</RouterLink>
    </div>

    <div v-if="error" class="error">{{ error }}</div>

    <form class="form" @submit.prevent="submit">
      <label>
        Инв. номер
        <input v-model="form.inventory_number" required />
      </label>
      <label>
        Название
        <input v-model="form.name" required />
      </label>
      <label>
        Категория
        <input v-model="form.category" />
      </label>
      <label>
        Статус
        <select v-model="form.status">
          <option value="in_stock">На складе</option>
          <option value="assigned">Выдано</option>
          <option value="written_off">Списано</option>
        </select>
      </label>
      <label>
        Серийный номер
        <input v-model="form.serial_number" />
      </label>
      <label>
        Заметки
        <textarea v-model="form.notes" />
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
  inventory_number: '',
  name: '',
  category: '',
  status: 'in_stock',
  serial_number: '',
  notes: '',
});

async function submit() {
  error.value = '';
  try {
    const payload = {
      inventory_number: form.inventory_number,
      name: form.name,
      category: form.category ? form.category : null,
      status: form.status,
      serial_number: form.serial_number ? form.serial_number : null,
      notes: form.notes ? form.notes : null,
    };
    const res = await api.post('/equipment', payload);
    await router.push(`/equipment/${res.id}`);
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
  grid-template-columns: 1fr;
  gap: 10px;
  margin-top: 12px;
}
label {
  display: grid;
  gap: 6px;
}
input,
select,
textarea {
  padding: 8px 10px;
  border: 1px solid #ddd;
  border-radius: 6px;
}
textarea {
  min-height: 90px;
  resize: vertical;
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

