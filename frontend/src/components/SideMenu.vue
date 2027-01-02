<script setup lang="ts">
import { useRouter } from 'vue-router';
import { useAuthStore } from '@/stores/auth';

const auth = useAuthStore();
const router = useRouter();

async function handleLogout() {
  await auth.logout();
  router.push('/login');
}
</script>

<template>
  <nav class="side" aria-label="Main navigation">
    <div class="side__menu">
      <RouterLink to="/sales" class="side__item">លក់</RouterLink>
      <RouterLink to="/product" class="side__item">ផលិតផល</RouterLink>
      <RouterLink to="/category" class="side__item">ក្រុមផលិតផល</RouterLink>
      <RouterLink to="/customer" class="side__item">អតិថិជន</RouterLink>
      <RouterLink to="/user" class="side__item">អ្នកប្រើប្រាស់</RouterLink>
      <RouterLink to="/supplier" class="side__item">អ្នកផ្គត់ផ្គង់</RouterLink>
       <RouterLink to="/purchases" class="side__item">ទិញចូល</RouterLink>
        <RouterLink to="/stock-movements" class="side__item">ស្តុក(ចេញ/ចូល)</RouterLink>
      <RouterLink to="/about" class="side__item">អំពីយើង</RouterLink>
      <RouterLink to="/" class="side__item">ការកំណត់</RouterLink>
      <RouterLink to="/salereport" class="side__item">របាយការណ៍លក់ប្រចាំថ្ងៃ</RouterLink>
      <RouterLink to="/salereportmonthly" class="side__item">របាយការណ៍លក់ប្រចាំខែ</RouterLink>
      <RouterLink to="/salereportyear" class="side__item">របាយការណ៍លក់ប្រចាំឆ្នាំ</RouterLink>
      <RouterLink to="/report/top-selling" class="side__item">ផលិតផលលក់បានច្រើន</RouterLink>
      <RouterLink to="/report/top-revenue" class="side__item">ផលិតផលរកចំណូលច្រើន</RouterLink>
      <RouterLink to="/report/top-profit" class="side__item">ផលិតផលចំណេញច្រើន</RouterLink>
      <RouterLink to="/report/top-category" class="side__item">ក្រុមផលិតផលលក់បានច្រើន</RouterLink>
      <RouterLink to="/report/slow-selling" class="side__item">ផលិតផលលក់បានតិច</RouterLink>
      <RouterLink to="/salespending" class="side__item">របាយការណ៍លក់ជំពាក់</RouterLink>
      <RouterLink to="/payment" class="side__item">របាយការណ៍ទូទាត់</RouterLink>
      <!-- Add new menu items here. -->
    </div>

    <button type="button" class="side__item side__logout" @click="handleLogout">
      ចាកចេញ
    </button>
  </nav>
</template>

<style scoped>
.side {
  display: flex;
  flex-direction: column;
  justify-content: space-between; /* pushes logout to the bottom */
  background: var(--panel);
  border-right: 1px solid var(--border);
}
.side__menu {
  display: flex;
  flex-direction: column;
}
.side__item {
  padding: 6px 12px;
  color: var(--text);
  text-decoration: none;
  border-bottom: 1px solid var(--border-light);
}
.side__item:hover {
  background: #dde2e8;
}
.side__item.router-link-exact-active {
  background: var(--navy);
  color: #fff;
}

.side__logout {
  background: none;
  border: none;
  border-top: 1px solid var(--border);
  border-bottom: none;
  font: inherit;
  text-align: left;
  cursor: pointer;
  width: 100%;
}
.side__logout:hover {
  background: #f8d7da;
  color: #b02a37;
}

@media (max-width: 768px) {
  .side {
    flex-direction: row;
    justify-content: flex-start;
    overflow-x: auto;
    border-right: none;
    border-bottom: 1px solid var(--border);
  }
  .side__menu {
    flex-direction: row;
  }
  .side__item {
    border-bottom: none;
    border-right: 1px solid var(--border-light);
    white-space: nowrap;
  }
  .side__logout {
    width: auto;
    border-top: none;
    margin-left: auto; /* keeps logout at the far end on mobile */
  }
}
</style>