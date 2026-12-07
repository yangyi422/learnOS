import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { vendorChunks } from './vite.chunks'

// The Go API target is overridable so a local API can run on a port other than
// 8080 (on this workstation WSL2 forwards the deployed app onto 8080).
const apiTarget = process.env.VITE_API_TARGET || 'http://127.0.0.1:8080'

export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  build: {
    outDir: '../internal/webassets/dist',
    emptyOutDir: true,
    // element-plus 目前在 main.ts 里全量注册（app.use(ElementPlus)），必然是一个 ~887 kB 的
    // 独立 chunk，会长期触发默认的 500 kB 警告。这里按已知上限放宽，避免每次构建都刷一条
    // 已经被明确接受的告警；真正的优化（Element Plus 按需引入）尚未做，见 ROADMAP。
    chunkSizeWarningLimit: 1000,
    rollupOptions: {
      output: {
        codeSplitting: vendorChunks,
      },
    },
  },
  server: {
    host: '127.0.0.1',
    port: 5173,
    watch: {
      // Atomic file writes from editor/agent tooling leave short-lived temp dirs
      // inside the project; chokidar can hit EBUSY on them on Windows.
      ignored: ['**/.*.tmpdir/**', '**/.tmp/**', '**/test-results/**', '**/playwright-report/**'],
    },
    proxy: {
      '/api': apiTarget,
      '/healthz': apiTarget,
    },
  },
  preview: {
    host: '127.0.0.1',
    port: 4173,
  },
})
