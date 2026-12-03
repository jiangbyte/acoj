import { AntdvNextResolver } from '@antdv-next/auto-import-resolver'
import tailwindcss from '@tailwindcss/vite'
import vue from '@vitejs/plugin-vue'
import { fileURLToPath, URL } from 'node:url'
import AutoImport from 'unplugin-auto-import/vite'
import IconsResolver from 'unplugin-icons/resolver'
import Icons from 'unplugin-icons/vite'
import Components from 'unplugin-vue-components/vite'
import { defineConfig, loadEnv } from 'vite'

export default defineConfig(({ mode }) => {
  // 1. 读取 .env.[mode]（仅 VITE_ 前缀）
  const env = loadEnv(mode, process.cwd(), 'VITE_')
  const host = env.VITE_DEV_HOST || '0.0.0.0'
  const port = Number(env.VITE_DEV_PORT) || 8082
  const proxyPortal = env.VITE_PROXY_PORTAL || 'http://127.0.0.1:8890'

  return {
    plugins: [
      vue(),
      tailwindcss(),
      AutoImport({
        imports: ['vue', 'vue-router', 'pinia'],
        dts: 'src/auto-imports.d.ts',
        vueTemplate: true,
      }),
      Components({
        dts: 'src/components.d.ts',
        resolvers: [
          AntdvNextResolver(),
          IconsResolver({
            prefix: 'Icon',
            alias: {
              park: 'icon-park-outline',
              parkSolid: 'icon-park-solid',
              parkFilled: 'icon-park',
            },
            enabledCollections: ['icon-park-outline', 'icon-park-solid', 'icon-park'],
          }),
        ],
      }),
      Icons({
        compiler: 'vue3',
        autoInstall: false,
      }),
    ],
    resolve: {
      alias: {
        '@': fileURLToPath(new URL('./src', import.meta.url)),
      },
      // 与 @light/shared 共用同一份，避免重复打包
      dedupe: ['axios', 'sm-crypto', 'vue', 'md-editor-v3', 'dompurify'],
    },
    optimizeDeps: {
      exclude: ['@light/shared'],
      include: ['md-editor-v3', 'dompurify'],
    },
    server: {
      fs: {
        allow: ['..'],
      },
      host,
      port,
      proxy: {
        // /api/v1 直达 portal；/api/portal/v1（OJ）改写为 /api/v1
        '/api': {
          target: proxyPortal,
          changeOrigin: true,
          rewrite: (path) => path.replace(/^\/api\/portal/, '/api'),
        },
      },
    },
  }
})
