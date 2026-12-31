<script setup lang="ts">
import { computed } from 'vue'
import { useAppStore } from '@/stores/app'
import Branch from './Branch.vue'
import Setting from './Setting.vue'
interface Row {
  item: string
  value: string
  ok: boolean | null // true = good, false = bad, null = plain text
}

const app = useAppStore()

const rows = computed<Row[]>(() => {
  const h = app.health
  const missing = app.backendStatus === 'unknown' ? 'checking...' : 'unreachable'
  return [
    { item: 'API status', value: h ? h.status : missing, ok: h ? h.status === 'ok' : false },
    { item: 'Database status', value: h ? h.database : missing, ok: h ? h.database === 'up' : false },
    { item: 'Server time', value: h ? new Date(h.time).toLocaleString() : '-', ok: null },
  ]
})
</script>

<template>
  <section class="panel">
    <div class="panel__title">
      <span>System health</span>
      <el-button style="background-color: yellow;" size="small" :loading="app.loading" @click="app.checkHealth(false)">Refresh</el-button>
    </div>
    <div class="panel__body">
      <el-table :data="rows" border size="small" style="width: 100%">
        <el-table-column prop="item" label="Item" min-width="140" />
        <el-table-column label="Value" min-width="200">
          <template #default="{ row }">
            <el-tag v-if="row.ok !== null" size="small" :type="row.ok ? 'success' : 'danger'">
              {{ row.value }}
            </el-tag>
            <span v-else>{{ row.value }}</span>
          </template>
        </el-table-column>
      </el-table>
    </div>
  </section>
  <branch></branch>
  <setting></setting>
</template>
