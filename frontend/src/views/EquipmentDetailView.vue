<template>
  <div class="page">
    <div class="row row-between">
      <h2>Оборудование</h2>
      <RouterLink class="link" to="/equipment">Назад</RouterLink>
    </div>

    <div v-if="error" class="error">{{ error }}</div>
    <div v-if="loading">Загрузка...</div>

    <div v-else-if="equipment">
      <div class="card">
        <div class="card-row">
          <div>
            <div class="muted">Инв. номер</div>
            <div>{{ equipment.inventory_number }}</div>
          </div>
          <div>
            <div class="muted">Название</div>
            <div>{{ equipment.name }}</div>
          </div>
          <div>
            <div class="muted">Статус</div>
            <div>{{ formatStatus(equipment.status) }}</div>
          </div>
        </div>

        <div class="card-row">
          <div>
            <div class="muted">Категория</div>
            <div>{{ equipment.category || '-' }}</div>
          </div>
          <div>
            <div class="muted">Серийный номер</div>
            <div>{{ equipment.serial_number || '-' }}</div>
          </div>
          <div>
            <div class="muted">Использует</div>
            <div>{{ equipment.current_employee ? equipment.current_employee.full_name : '-' }}</div>
          </div>
        </div>

        <div>
          <div class="muted">Заметки</div>
          <div class="pre">{{ equipment.notes || '-' }}</div>
        </div>
      </div>

      <h3>Редактирование</h3>
      <form class="form edit-form" @submit.prevent="submitEdit">
        <label>
          Инв. номер
          <input v-model="editForm.inventory_number" />
        </label>
        <label>
          Название
          <input v-model="editForm.name" required />
        </label>
        <label>
          Категория
          <input v-model="editForm.category" />
        </label>
        <label>
          Серийный номер
          <input v-model="editForm.serial_number" />
        </label>
        <label>
          Заметки
          <textarea v-model="editForm.notes" />
        </label>

        <button class="btn" type="submit">Сохранить</button>
      </form>

      <h3>История событий</h3>
      <div class="card">
        <div class="events">
          <div v-if="events.length === 0" class="muted">Событий нет</div>
          <div v-for="ev in events" :key="ev.id" class="event">
            <div class="event-top">
              <div class="event-type">{{ formatEventType(ev.event_type) }}</div>
              <div class="event-date">{{ ev.occurred_at }}</div>
            </div>
            <div class="event-row">
              <div class="muted">Кто</div>
              <div>{{ ev.performed_by }}</div>
            </div>
            <div class="event-row">
              <div class="muted">Сотрудник</div>
              <div>{{ ev.employee ? ev.employee.full_name : '-' }}</div>
            </div>
            <div v-if="ev.comment" class="event-row">
              <div class="muted">Комментарий</div>
              <div>{{ ev.comment }}</div>
            </div>
          </div>
        </div>

        <div class="actions">
          <button v-if="nextCursor !== null" class="btn" @click="loadMore">Показать ещё</button>
        </div>
      </div>

      <h3>Добавить событие</h3>
      <form class="form" @submit.prevent="submitEvent">
        <label>
          Тип события
          <select v-model="eventForm.event_type">
            <option value="assign">Выдача</option>
            <option value="return">Возврат</option>
            <option value="write_off">Списание</option>
          </select>
        </label>

        <label v-if="eventForm.event_type === 'assign'">
          Сотрудник
          <select v-model="eventForm.employee_id">
            <option value="">Выберите...</option>
            <option v-for="e in employees" :key="e.id" :value="e.id">{{ e.full_name }}</option>
          </select>
        </label>

        <label>
          Кто оформляет (performed_by)
          <input v-model="eventForm.performed_by" required />
        </label>

        <label>
          Комментарий
          <textarea v-model="eventForm.comment" placeholder="опционально" />
        </label>

        <button class="btn" type="submit" :disabled="submitting || (eventForm.event_type === 'assign' && !eventForm.employee_id)">
          {{ submitting ? 'Отправка...' : 'Создать' }}
        </button>
      </form>
    </div>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue';
import { api } from '../api/client';
import { useRoute } from 'vue-router';

const route = useRoute();

const equipment = ref(null);
const loading = ref(false);
const error = ref('');

const events = ref([]);
const nextCursor = ref(null);

const employees = ref([]);

const pageSize = 20;
const submitting = ref(false);
const patching = ref(false);

const editForm = reactive({
  inventory_number: '',
  name: '',
  category: '',
  serial_number: '',
  notes: '',
});

const eventForm = reactive({
  event_type: 'assign',
  employee_id: '',
  performed_by: '',
  comment: '',
});

function formatStatus(s) {
  if (!s) return '';
  if (s === 'in_stock') return 'На складе';
  if (s === 'assigned') return 'Выдано';
  if (s === 'written_off') return 'Списано';
  return s;
}

function formatEventType(t) {
  if (t === 'assign') return 'Выдача';
  if (t === 'return') return 'Возврат';
  if (t === 'write_off') return 'Списание';
  return t;
}

async function loadEmployees() {
  const res = await api.get('/employees');
  employees.value = res.items || res || [];
}

async function loadEquipment() {
  const id = route.params.id;
  const res = await api.get(`/equipment/${id}`);
  equipment.value = res.equipment;

  editForm.inventory_number = equipment.value?.inventory_number || '';
  editForm.name = equipment.value?.name || '';
  editForm.category = equipment.value?.category || '';
  editForm.serial_number = equipment.value?.serial_number || '';
  editForm.notes = equipment.value?.notes || '';
}

async function loadEvents(reset = false) {
  const id = route.params.id;
  const cursor = reset ? 0 : nextCursor.value;

  const params = new URLSearchParams();
  params.set('limit', pageSize);
  if (cursor !== null) params.set('cursor', cursor);

  const res = await api.get(`/equipment/${id}/events?${params.toString()}`);
  const items = res.items || [];
  if (reset) {
    events.value = items;
  } else {
    events.value = [...events.value, ...items];
  }
  nextCursor.value = res.next_cursor ?? null;
}

async function loadAll() {
  loading.value = true;
  error.value = '';
  try {
    await Promise.all([loadEquipment(), loadEmployees()]);
    await loadEvents(true);
  } catch (e) {
    error.value = String(e.message || e);
  } finally {
    loading.value = false;
  }
}

async function submitEvent() {
  submitting.value = true;
  error.value = '';
  try {
    const id = route.params.id;

    const payload = {
      event_type: eventForm.event_type,
      performed_by: eventForm.performed_by,
      comment: eventForm.comment ? eventForm.comment : null,
      employee_id: eventForm.event_type === 'assign' ? eventForm.employee_id : null,
    };

    await api.post(`/equipment/${id}/events`, payload);

    // сбрасываем форму и перезагружаем карточку
    eventForm.employee_id = '';
    eventForm.performed_by = '';
    eventForm.comment = '';

    await loadAll();
  } catch (e) {
    error.value = String(e.message || e);
  } finally {
    submitting.value = false;
  }
}

async function submitEdit() {
  if (!equipment.value) return;
  patching.value = true;
  error.value = '';
  try {
    const id = route.params.id;
    await api.patch(`/equipment/${id}`, {
      inventory_number: editForm.inventory_number,
      name: editForm.name,
      category: editForm.category,
      serial_number: editForm.serial_number,
      notes: editForm.notes,
    });
    await loadAll();
    alert('Сохранено');
  } catch (e) {
    error.value = String(e.message || e);
  } finally {
    patching.value = false;
  }
}

async function loadMore() {
  try {
    await loadEvents(false);
  } catch (e) {
    error.value = String(e.message || e);
  }
}

onMounted(loadAll);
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
.link {
  text-decoration: none;
}
.error {
  color: #b00020;
  margin: 10px 0;
}
.card {
  border: 1px solid #eee;
  border-radius: 10px;
  padding: 14px;
  margin: 12px 0;
}
.card-row {
  display: flex;
  gap: 20px;
  margin-bottom: 10px;
}
.muted {
  color: #666;
  font-size: 13px;
}
.pre {
  white-space: pre-wrap;
}
.events {
  display: grid;
  gap: 10px;
}
.event {
  border: 1px solid #eee;
  border-radius: 10px;
  padding: 12px;
}
.event-top {
  display: flex;
  justify-content: space-between;
  gap: 10px;
}
.event-type {
  font-weight: 600;
}
.event-row {
  display: flex;
  gap: 12px;
  align-items: baseline;
  margin-top: 6px;
}
.actions {
  margin-top: 12px;
}
.btn {
  padding: 10px 14px;
  border: 1px solid #ddd;
  border-radius: 6px;
  background: #fff;
  cursor: pointer;
}
.form {
  display: grid;
  grid-template-columns: 1fr;
  gap: 10px;
}
.edit-form {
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
</style>

