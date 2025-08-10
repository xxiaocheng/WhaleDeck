import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import AutoImport from 'unplugin-auto-import/vite'
import Components from 'unplugin-vue-components/vite'
import { ElementPlusResolver } from 'unplugin-vue-components/resolvers'

export default defineConfig({
  plugins: [
    vue(),
    AutoImport({
      resolvers: [ElementPlusResolver()],
      imports: ['vue', 'vue-router', 'pinia']
    }),
    Components({
      resolvers: [ElementPlusResolver()]
    })
  ],
  server: {
    proxy: {
      '/api': {
        target: 'http://localhost:8080', // 后端地址
        changeOrigin: true,
        ws: true,                        // ★ 开启 WebSocket 代理
        // 保留 /api 前缀，不做 rewrite；如果后端没有 /api 前缀再加 rewrite
        // rewrite: path => path.replace(/^\/api/, ''),
        proxyTimeout: 60 * 60 * 1000,    // 代理层超时（1h）
        timeout: 60 * 60 * 1000          // 请求超时（1h）
      }
    }
  },
  build: {
    outDir: 'dist'
  }
})
