import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { resolve } from 'path'

export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: {
      '@': resolve(__dirname, 'src'),
    },
  },
  cacheDir: '.vite-cache',
  server: {
    host: true,
    port: 5174,
    proxy: {
      '^/api/': {
        target: 'http://localhost:8080',
        changeOrigin: true,
        ws: true,
      },
      '^/uploads/': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
    },
  },
})
