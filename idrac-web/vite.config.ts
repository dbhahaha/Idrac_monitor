import { defineConfig, loadEnv } from 'vite'
import vue from '@vitejs/plugin-vue'
import AutoImport from 'unplugin-auto-import/vite'
import Components from 'unplugin-vue-components/vite'
import { ElementPlusResolver } from 'unplugin-vue-components/resolvers'
import { fileURLToPath, URL } from 'node:url'

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')
  const apiTarget = (env.VITE_API_BASE || 'http://localhost:8080').replace(/\/+$/, '')

  return {
    plugins: [
      vue(),
      AutoImport({
        resolvers: [ElementPlusResolver()],
        imports: ['vue', 'vue-router', 'pinia'],
        dts: 'auto-imports.d.ts'
      }),
      Components({
        resolvers: [ElementPlusResolver()],
        dts: 'components.d.ts'
      })
    ],
    resolve: {
      alias: {
        '@': fileURLToPath(new URL('./src', import.meta.url))
      }
    },
    server: {
      host: '0.0.0.0',
      port: 5173,
      proxy: {
        '/api': {
          target: apiTarget,
          changeOrigin: true,
          // 仅 proxyTimeout 会传给 node-http-proxy（见 Vite 依赖）；避免上游无响应时一直挂起
          proxyTimeout: 120000,
          configure: (proxy) => {
            proxy.on('error', (err) => {
              console.error('[vite-proxy /api]', err)
            })
            proxy.on('proxyReq', (proxyReq, req) => {
              if (req.method && req.method !== 'GET') {
                const u = req.url || ''
                console.info('[vite-proxy]', req.method, u, '->', apiTarget)
              }
            })
          }
        }
      }
    },
    build: {
      target: 'es2020',
      outDir: 'dist',
      sourcemap: false
    }
  }
})
