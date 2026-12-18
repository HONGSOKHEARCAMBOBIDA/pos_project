<script setup lang="ts">
const stack = [
  { part: 'Frontend', tech: 'Vue 3, TypeScript, Vite, Element Plus, Vue Router, Pinia, Axios' },
  { part: 'Backend', tech: 'Go, Gin, GORM' },
  { part: 'Database', tech: 'MySQL 8 (utf8mb4)' },
]
</script>

<template>
  <section class="panel">
    <div class="panel__title"><span>About</span></div>
    <div class="panel__body">
      <p>This is an empty project scaffold. Add your own models, endpoints and views on top of it.</p>
      <el-table :data="stack" border size="small" style="width: 100%">
        <el-table-column prop="part" label="Part" width="120" />
        <el-table-column prop="tech" label="Technology" min-width="240" />
      </el-table>
    </div>
  </section>
</template>

<style scoped>
p { margin: 0 0 10px; }
</style>
