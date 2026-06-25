import { useThemeStore } from '@/stores/theme'

export function useTheme() {
  const themeStore = useThemeStore()

  function handleSelect(name: string) {
    if (name === themeStore.current) return
    themeStore.setTheme(name)
    uni.showToast({
      title: `已切换为「${themeStore.theme.displayName}」`,
      icon: 'success',
    })
  }

  return { themeStore, handleSelect }
}
