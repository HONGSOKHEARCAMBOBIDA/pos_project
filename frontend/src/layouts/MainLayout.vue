<script setup lang="ts">
import { onBeforeUnmount, onMounted } from 'vue'
import AppToolbar from '@/components/AppToolbar.vue'
import SideMenu from '@/components/SideMenu.vue'
import StatusBar from '@/components/StatusBar.vue'
import { useAppStore } from '@/stores/app'

const app = useAppStore()
let timer: number | undefined

// Check the backend now, then every 30 seconds (silently, no popups).
onMounted(() => {
  app.checkHealth()
  timer = window.setInterval(() => app.checkHealth(), 30_000)
})
onBeforeUnmount(() => window.clearInterval(timer))
</script>

<template>
  <div class="layout">
    <AppToolbar class="layout__toolbar" />
    <SideMenu class="layout__side" />
    <main class="layout__content">
      <RouterView />
    </main>
    <StatusBar class="layout__status" />
  </div>
</template>

<style scoped>
.layout {
  display: grid;
  grid-template-columns: 170px 1fr;
  grid-template-rows: auto 1fr auto;
  grid-template-areas:
    'toolbar toolbar'
    'side content'
    'status status';
  height: 100vh;
}
.layout__toolbar { grid-area: toolbar; }
.layout__side { grid-area: side; }
.layout__status { grid-area: status; }
.layout__content {
  grid-area: content;
  overflow: auto;
  padding: 10px;
  min-width: 0;
}

/* Tablet and phone: the side panel becomes a strip under the toolbar. */
@media (max-width: 768px) {
  .layout {
    grid-template-columns: 1fr;
    grid-template-rows: auto auto 1fr auto;
    grid-template-areas:
      'toolbar'
      'side'
      'content'
      'status';
  }
  .layout__content { padding: 6px; }
}
</style>
