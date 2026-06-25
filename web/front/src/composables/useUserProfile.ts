import { ref, computed } from 'vue'

import { userApi } from '@/api'
import { ROUTES } from '@/constants'
import { useUserStore } from '@/stores/user'

export function useUserProfile() {
  const userStore = useUserStore()

  const qqNumber = ref(userStore.userInfo?.qq_number || '')
  const usernameLocal = ref(userStore.userInfo?.username || '')
  const oldPassword = ref('')
  const newPassword = ref('')
  const confirmPassword = ref('')

  const showSettings = ref(false)
  const saving = ref(false)

  const avatarSrc = computed(() => {
    const qq = qqNumber.value
    if (qq) { return `https://q1.qlogo.cn/g?b=qq&nk=${qq}&s=100` }
    return (userStore.userInfo as any)?.avatar || ''
  })

  const displayName = computed(() =>
    userStore.userInfo?.username || '未登录',
  )

  async function saveSettings() {
    saving.value = true
    try {
      if (usernameLocal.value && usernameLocal.value !== userStore.userInfo?.username) {
        const user = await userApi.updateProfile({ username: usernameLocal.value })
        if (userStore.userInfo) {
          (userStore.userInfo as any).username = user.username || usernameLocal.value
        }
      }

      if (qqNumber.value !== (userStore.userInfo?.qq_number || '')) {
        await userApi.updateProfile({ qq_number: qqNumber.value })
        if (userStore.userInfo) {
          (userStore.userInfo as any).qq_number = qqNumber.value
        }
      }

      if (newPassword.value) {
        if (newPassword.value.length < 6) {
          uni.showToast({ title: '密码至少6位', icon: 'none' })
          saving.value = false; return
        }
        if (newPassword.value !== confirmPassword.value) {
          uni.showToast({ title: '两次密码不一致', icon: 'none' })
          saving.value = false; return
        }
        if (userStore.userInfo?.has_password && !oldPassword.value) {
          uni.showToast({ title: '请输入当前密码', icon: 'none' })
          saving.value = false; return
        }
        await userApi.changePassword({
          old_password: oldPassword.value || undefined,
          new_password: newPassword.value,
        })
      }

      oldPassword.value = ''; newPassword.value = ''; confirmPassword.value = ''
      showSettings.value = false
      uni.showToast({ title: '已保存', icon: 'success' })
    } catch (e: any) {
      uni.showToast({ title: e?.message || '保存失败', icon: 'none' })
    } finally { saving.value = false }
  }

  function syncFromStore() {
    qqNumber.value = userStore.userInfo?.qq_number || ''
    usernameLocal.value = userStore.userInfo?.username || ''
  }

  function handleLogout() {
    uni.showModal({
      title: '退出登录',
      content: '确定要退出登录吗？',
      confirmText: '确定',
      confirmColor: '#C4785A',
      success: async (res) => {
        if (res.confirm) {
          await userStore.logout()
          qqNumber.value = ''; usernameLocal.value = ''
          uni.reLaunch({ url: ROUTES.LOGIN })
        }
      },
    })
  }

  return {
    userStore,
    qqNumber, usernameLocal, oldPassword, newPassword, confirmPassword,
    showSettings, saving,
    avatarSrc, displayName,
    saveSettings, syncFromStore, handleLogout,
  }
}
