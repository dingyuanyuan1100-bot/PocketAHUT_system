import { ref, reactive, onMounted } from 'vue'
import { onUnload } from '@dcloudio/uni-app'
import { useUserStore } from '@/stores/user'
import { ROUTES } from '@/constants'

export function useLogin() {
  const userStore = useUserStore()
  const statusBarHeight = ref(20)
  const wechatLoading = ref(false)
  const pwdLoading = ref(false)

  const form = reactive({ username: '', password: '' })

  async function handleWechatLogin() {
    wechatLoading.value = true
    try {
      const loginRes = await uni.login({ provider: 'weixin' })
      if (loginRes.code) {
        const res = await userStore.wechatLogin(loginRes.code)
        uni.showToast({ title: '登录成功', icon: 'success' })
        const timer = setTimeout(() => {
          res.is_new
            ? uni.navigateTo({ url: ROUTES.USER_BIND })
            : uni.reLaunch({ url: ROUTES.HOME })
        }, 1000)
        onUnload(() => clearTimeout(timer))
      } else {
        uni.showToast({ title: '获取授权失败', icon: 'none' })
      }
    } catch {
      uni.showToast({ title: '登录失败，请尝试账号登录', icon: 'none' })
    } finally {
      wechatLoading.value = false
    }
  }

  async function handleLogin() {
    if (!form.username || !form.password) {
      uni.showToast({ title: '请填写完整信息', icon: 'none' })
      return
    }
    pwdLoading.value = true
    try {
      await userStore.login(form.username, form.password)
      uni.showToast({ title: '登录成功', icon: 'success' })
      const timer = setTimeout(() => { uni.reLaunch({ url: ROUTES.HOME }) }, 1000)
      onUnload(() => clearTimeout(timer))
    } finally {
      pwdLoading.value = false
    }
  }

  function goRegister() { uni.navigateTo({ url: ROUTES.REGISTER }) }
  function goHome() { uni.reLaunch({ url: ROUTES.HOME }) }

  onMounted(() => {
    try {
      const sys = uni.getSystemInfoSync()
      statusBarHeight.value = sys.statusBarHeight || 20
    } catch { statusBarHeight.value = 20 }
  })

  return {
    form, statusBarHeight, wechatLoading, pwdLoading,
    handleWechatLogin, handleLogin, goRegister, goHome,
  }
}
