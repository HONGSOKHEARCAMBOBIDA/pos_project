
<script setup lang="ts">
import { computed } from 'vue'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'

const app = useAppStore();
const auth = useAuthStore();
const apiBase = import.meta.env.VITE_API_BASE_URL || '/api/v1'

const lastChecked = computed(() =>
  app.lastChecked ? app.lastChecked.toLocaleTimeString() : 'never',
)

const currentYear = new Date().getFullYear()
</script>

<template>
  <footer class="statusbar">
    <span>API: {{ apiBase }}</span>

    <span>Last check: {{ lastChecked }}</span>

    <span>
      © {{ currentYear }} {{ auth.user }}. All Rights Reserved.
    </span>
  </footer>
</template>

<style scoped>
.statusbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  padding: 3px 10px;
  font-size: 12px;
  background: var(--panel);
  border-top: 1px solid var(--border);
  color: #fff;
  background: var(--navy);
}
</style>
