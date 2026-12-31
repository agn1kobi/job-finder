import { fileURLToPath } from 'node:url'

import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  base: '/app/',
  plugins: [vue()],
  resolve: { alias: { '@': fileURLToPath(new URL('src', import.meta.url)) } },
  build: { assetsInlineLimit: 0 }, // the security policy refuses files inside the page
  server: {
    proxy: { '/api': { target: 'http://localhost:8080', changeOrigin: true } },
  },
  test: {
    environment: 'happy-dom',
    setupFiles: 'src/test-setup.ts',
    restoreMocks: true,
    unstubGlobals: true,
    coverage: {
      include: ['src/**/*.{ts,vue}'],
      exclude: ['src/main.ts', 'src/test-setup.ts', 'src/**/*.test.ts'],
      thresholds: { lines: 90, branches: 85 },
    },
  },
})
