import { ref, computed } from 'vue'
import { jwxtApi } from '@/api'
import { ROUTES } from '@/constants'
import type { JwxtExamSchedule } from '@/api/types'
import { getCurrentSemester } from '@/utils/semester'

export function useExam() {
  const loading = ref(false)
  const rawExamList = ref<JwxtExamSchedule[]>([])

  // ============ 日期解析与格式化 ============

  function parseExamDate(examTime: string | undefined): Date | null {
    if (!examTime) { return null }
    const match = examTime.match(/(\d{4})[年-](\d{1,2})[月-](\d{1,2})/)
    if (!match) { return null }
    return new Date(parseInt(match[1]), parseInt(match[2]) - 1, parseInt(match[3]))
  }

  function formatDate(examTime: string | undefined): string {
    if (!examTime) { return '' }
    const match = examTime.match(/(\d{4})[年-](\d{1,2})[月-](\d{1,2})/)
    if (!match) { return '' }
    const month = match[2].padStart(2, '0')
    const day = match[3].padStart(2, '0')
    return `${month}月${day}日`
  }

  function extractTimeRange(examTime: string | undefined): string {
    if (!examTime) { return '' }
    const match = examTime.match(/(\d{1,2}:\d{2})\s*[-~]\s*(\d{1,2}:\d{2})/)
    if (!match) { return '' }
    return `${match[1]}-${match[2]}`
  }

  function getCountdown(examTime: string | undefined): string {
    if (!examTime) { return '' }
    const examDate = parseExamDate(examTime)
    if (!examDate) { return '' }
    const now = new Date()
    const today = new Date(now.getFullYear(), now.getMonth(), now.getDate())
    const diff = Math.ceil((examDate.getTime() - today.getTime()) / 86400000)
    if (diff < 0) { return '已结束' }
    if (diff === 0) { return '今天' }
    if (diff === 1) { return '明天' }
    return `${diff}天后`
  }

  // ============ 过滤与排序 ============

  const examList = computed(() => {
    const now = new Date()
    now.setHours(0, 0, 0, 0)
    return rawExamList.value
      .filter((item) => {
        const examDate = parseExamDate(item.exam_time)
        if (!examDate) { return true }
        examDate.setHours(0, 0, 0, 0)
        return examDate >= now
      })
      .sort((a, b) => {
        const dateA = parseExamDate(a.exam_time)
        const dateB = parseExamDate(b.exam_time)
        if (!dateA && !dateB) { return 0 }
        if (!dateA) { return 1 }
        if (!dateB) { return -1 }
        return dateA.getTime() - dateB.getTime()
      })
  })

  // 预计算动画延迟，避免模板内计算
  const examItems = computed(() =>
    examList.value.map((item, index) => ({
      ...item,
      animDelay: `${index * 0.05}s`,
    }))
  )

  // ============ 数据请求 ============

  async function fetchExams() {
    loading.value = true
    try {
      const currentSemester = getCurrentSemester().current
      const res = await jwxtApi.getExam({ semester: currentSemester })
      rawExamList.value = res
    } catch {
      // 错误已由 request.ts 全局处理
    } finally {
      loading.value = false
    }
  }

  function bindAccount() {
    uni.navigateTo({ url: ROUTES.USER_BIND })
  }

  // ============ 生命周期 ============

  function onRefresh() {
    fetchExams().finally(() => {
      uni.stopPullDownRefresh()
    })
  }

  return {
    loading,
    examItems,
    formatDate,
    extractTimeRange,
    getCountdown,
    fetchExams,
    bindAccount,
    onRefresh,
  }
}
