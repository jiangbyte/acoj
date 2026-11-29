import { AntdvNextResolver } from '@antdv-next/auto-import-resolver'
import tailwindcss from '@tailwindcss/vite'
import vue from '@vitejs/plugin-vue'
import { fileURLToPath, URL } from 'node:url'
import AutoImport from 'unplugin-auto-import/vite'
import IconsResolver from 'unplugin-icons/resolver'
import Icons from 'unplugin-icons/vite'
import Components from 'unplugin-vue-components/vite'
import { defineConfig } from 'vite'

export default defineConfig({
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
    dedupe: ['axios', 'sm-crypto'],
  },
  optimizeDeps: {
    exclude: ['@light/shared'],
  },
  server: {
    fs: {
      allow: ['..'],
    },
    host: '0.0.0.0',
    port: 8082,
    proxy: {
      '/api/portal': {
        target: 'http://127.0.0.1:8890',
        changeOrigin: true,
        rewrite: (path) => path.replace(/^\/api\/portal/, '/api'),
      },
    },
  },
})
