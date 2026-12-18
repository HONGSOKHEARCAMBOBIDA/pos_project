import { ref } from 'vue'
import { defineStore } from 'pinia'
import { fetchHealth } from '@/api/health'
import type { HealthData } from '@/types/api'

export type BackendStatus = 'unknown' | 'online' | 'offline'

// Holds the backend connection status shared by the toolbar, status bar and dashboard.
export const useAppStore = defineStore('app', () => {
  const backendStatus = ref<BackendStatus>('unknown')
  const health = ref<HealthData | null>(null)
  const loading = ref(false)
  const lastChecked = ref<Date | null>(null)

  async function checkHealth(silent = true) {
    loading.value = true
    try {
      health.value = await fetchHealth(silent)
      backendStatus.value = 'online'
    } catch {
      health.value = null
      backendStatus.value = 'offline'
    } finally {
      loading.value = false
      lastChecked.value = new Date()
    }
  }

  return { backendStatus, health, loading, lastChecked, checkHealth }
})
