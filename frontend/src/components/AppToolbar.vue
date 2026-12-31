<script setup lang="ts">
import { computed } from 'vue'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { currencyLabel } from '@/composables/currency'
const app = useAppStore()
const auth = useAuthStore()
const label = computed(() => {
  if (app.backendStatus === 'online') return 'Online'
  if (app.backendStatus === 'offline') return 'Offline'
  return 'Checking'
})
</script>

<template>
  <header class="toolbar">
    <span class="toolbar__name">{{ auth.appName }}</span>
    <span class="toolbar__name" style="color: yellow;" >រូបិយប័ណ្ណដែលកំពុងប្រើៈ {{currencyLabel(auth.currencySymbol)}}</span>
    <span class="toolbar__status">
      <i class="led" :class="`led--${app.backendStatus}`"></i>
      Backend: {{ label }} | <span style="color: yellow;">{{ auth.user }}</span>
    </span>
  </header>
</template>

<style scoped>
.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 0 10px;
  height: 32px;
  background: var(--navy);
  color: #fff;
  border-bottom: 1px solid var(--navy-dark);
}
.toolbar__name { font-weight: bold; }
.toolbar__status { display: flex; align-items: center; gap: 6px; font-size: 12px; }
.led {
  width: 10px;
  height: 10px;
  border: 1px solid rgba(0, 0, 0, 0.5);
  background: #9aa3ad;
}
.led--online { background: #3fae49; }
.led--offline { background: #d23b3b; }
</style>
