
<script setup lang="ts">
import { useAuthStore } from '@/stores/auth';
const auth = useAuthStore();
const stack = [
  {
    part: 'Frontend',
    tech: 'Vue 3, TypeScript, Vite, Element Plus, Vue Router, Pinia, Axios',
  },
  {
    part: 'Backend',
    tech: 'Go, Gin, GORM',
  },
  {
    part: 'Database',
    tech: 'MySQL 8 (utf8mb4)',
  },
]
</script>

<template>
  <section class="panel">
    <div class="panel__title">
      <span>About POS System</span>
    </div>

    <div class="panel__body">
      <p>
        This POS (Point of Sale) system is designed and developed
        by <strong>{{ auth.user }}</strong> to help businesses manage
        their daily operations efficiently.
      </p>

      <p>
        Built with modern web technologies, the system provides
        a reliable and maintainable platform for sales,
        product, and inventory management.
      </p>

      <h4>Technology Stack</h4>

      <el-table :data="stack" border size="small" style="width: 100%">
        <el-table-column prop="part" label="Part" width="120" />
        <el-table-column prop="tech" label="Technology" min-width="240" />
      </el-table>

      <div class="developer">
        Developed by <strong>{{ auth.user }}</strong>
      </div>
    </div>
  </section>
</template>

<style scoped>
p {
  margin: 0 0 12px;
  line-height: 1.6;
}

h4 {
  margin: 16px 0 10px;
}

.developer {
  margin-top: 16px;
  padding-top: 10px;
  border-top: 1px solid var(--el-border-color);
  text-align: right;
  font-size: 13px;
}
</style>
