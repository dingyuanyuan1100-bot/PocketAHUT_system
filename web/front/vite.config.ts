import { defineConfig } from 'vite'
import uni from '@dcloudio/vite-plugin-uni'
import { resolve } from 'path'

export default defineConfig(() => {
  const platform = process.env.UNI_PLATFORM
  const isH5 = platform === 'h5'
  const isAndroidAssetsBuild = process.env.VITE_OUTPUT === 'android-assets'

  return {
    plugins: [uni()],
    base: isAndroidAssetsBuild ? './' : '/',
    resolve: {
      alias: {
        '@': resolve(__dirname, 'src')
      }
    },
    build: {
      // 仅 H5 平台启用手动分包；App/小程序平台中 vue 可能由 uni 构建链外置处理
      rollupOptions: isH5
        ? {
            output: {
              manualChunks: {
                'vue-vendor': ['vue', 'pinia'],
              }
            }
          }
        : undefined
    },
    // 生产环境禁用 sourcemap 缩小包体积
    sourcemap: false
  }
})
