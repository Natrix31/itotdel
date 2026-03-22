import { createRouter, createWebHistory } from 'vue-router';
import EquipmentView from '../views/EquipmentView.vue';
import EquipmentNewView from '../views/EquipmentNewView.vue';
import EquipmentDetailView from '../views/EquipmentDetailView.vue';
import EmployeesView from '../views/EmployeesView.vue';
import EmployeeNewView from '../views/EmployeeNewView.vue';
import EmployeeDetailView from '../views/EmployeeDetailView.vue';

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', redirect: '/equipment' },
    { path: '/equipment', component: EquipmentView },
    { path: '/equipment/new', component: EquipmentNewView },
    { path: '/equipment/:id', component: EquipmentDetailView },
    { path: '/employees', component: EmployeesView },
    { path: '/employees/new', component: EmployeeNewView },
    { path: '/employees/:id', component: EmployeeDetailView },
  ],
});

