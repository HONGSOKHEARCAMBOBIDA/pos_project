import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) },
  },
  server: {
    port: 5173,
    // Browser calls /api/... and Vite forwards them to the Go backend.
    proxy: {
      '/api': { target: 'http://localhost:8080', changeOrigin: true },
      "/files": { target: "http://localhost:8080", changeOrigin: true },
    },
    headers: {
      'Content-Security-Policy': "frame-ancestors 'none'",
      'X-Frame-Options': 'DENY',
    },
  },
})
