import { ref, onMounted } from 'vue'

/**
 * 状态栏高度 hook
 * 统一管理各页面/组件的状态栏高度获取逻辑，避免重复代码
 */
export function useStatusBar(defaultHeight = 44) {
  const statusBarHeight = ref(defaultHeight)

  onMounted(() => {
    try {
      const sys = uni.getSystemInfoSync()
      statusBarHeight.value = (sys.statusBarHeight || defaultHeight) + 6
    } catch {
      statusBarHeight.value = defaultHeight + 6
    }
  })

  return {
    statusBarHeight,
  }
}
