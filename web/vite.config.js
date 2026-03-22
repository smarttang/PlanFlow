import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// Docker 内 Vite 需把 /api 代理到 backend:8080；本地开发代理到 localhost:8080
const apiProxyTarget = process.env.VITE_API_PROXY_TARGET || 'http://localhost:8080'

export default defineConfig({
  plugins: [vue()],
  server: {
    port: 5174,
    open: !process.env.VITE_API_PROXY_TARGET,
    proxy: {
      '/api': {
        target: apiProxyTarget,
        changeOrigin: true,
      },
      '/v1': {
        target: 'http://localhost:8888',
        changeOrigin: true,
      },
    },
  },
})
