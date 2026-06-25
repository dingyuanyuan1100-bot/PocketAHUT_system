import { ref, reactive, computed, onMounted } from 'vue'
import { userApi } from '@/api'
import type { SysBindItem } from '@/api/types'

/** 可选系统配置 */
const BIND_SYSTEMS = [
  { label: '教务系统', value: 'jwxt', icon: 'book-open' },
  { label: '宿舍系统', value: 'dorm', icon: 'home' },
]

export function useUserBind() {
  const loading = ref(false)
  const sysIndex = ref(0)
  const bindList = ref<SysBindItem[]>([])

  const form = reactive({
    account: '',
    password: '',
  })

  /** 当前选中系统的密码提示 */
  const passwordHint = computed(() =>
    BIND_SYSTEMS[sysIndex.value].value === 'jwxt'
      ? '默认密码：8位生日'
      : '默认密码：Ahgydx@920',
  )

  function getSysLabel(sysCode: string): string {
    return BIND_SYSTEMS.find(s => s.value === sysCode)?.label || sysCode
  }

  function getSysIcon(sysCode: string): string {
    return BIND_SYSTEMS.find(s => s.value === sysCode)?.icon || 'link'
  }

  async function handleBind() {
    if (!form.account || !form.password) {
      uni.showToast({ title: '请填写完整信息', icon: 'none' })
      return
    }
    loading.value = true
    try {
      await userApi.bindSystem({
        sys_code: BIND_SYSTEMS[sysIndex.value].value,
        account: form.account,
        password: form.password,
      })
      uni.showToast({ title: '绑定成功', icon: 'success' })
      await fetchBindList()
      form.account = ''
      form.password = ''
    } finally {
      loading.value = false
    }
  }

  async function handleUnbind(sysCode: string) {
    uni.showModal({
      title: '解绑确认',
      content: '确定要解绑该系统账号吗？',
      confirmText: '解绑',
      confirmColor: '#C4725A',
      success: async (res) => {
        if (res.confirm) {
          try {
            await userApi.unbindSystem({ sys_code: sysCode })
            uni.showToast({ title: '解绑成功', icon: 'success' })
            bindList.value = bindList.value.filter(item => item.sys_code !== sysCode)
          } catch {
            /* 错误已由拦截器处理 */
          }
        }
      },
    })
  }

  async function fetchBindList() {
    try {
      bindList.value = await userApi.getSystemList()
    } catch {
      /* 静默失败 */
    }
  }

  onMounted(() => { fetchBindList() })

  return {
    loading,
    sysIndex,
    bindList,
    form,
    passwordHint,
    sysOptions: BIND_SYSTEMS,
    getSysLabel,
    getSysIcon,
    handleBind,
    handleUnbind,
    fetchBindList,
  }
}
