import { ref, computed } from 'vue'
import { jwxtApi } from '@/api'
import type { JwxtCourseItem } from '@/api/types'

/**
 * 节次时间段映射（与 constants/index.ts 的 SECTION_TIME 同步，但包含完整时间范围）
 */
const SECTION_TIME_RANGE: Record<string, string> = {
  '第1,2节': '08:00-09:35',
  '第3,4节': '10:00-11:35',
  '第5,6节': '14:30-16:05',
  '第7,8节': '16:30-18:05',
  '第9,10,11节': '19:00-21:30',
}

/**
 * 获取指定偏移周的周一日期
 */
function getMonday(offset: number): Date {
  const now = new Date()
  const day = now.getDay() || 7 // 周日 → 7
  const m = new Date(now)
  m.setDate(now.getDate() - (day - 1) + offset * 7)
  return m
}

/**
 * 格式化日期为 YYYY-MM-DD
 */
function formatDate(d: Date): string {
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

/**
 * 课表页面组合式函数
 *
 * 管理周导航状态、课表数据加载、日期计算、课程颜色分配等逻辑。
 * 页面组件仅负责渲染视图，所有业务逻辑由此函数提供。
 */
export function useCourseSchedule() {
  const loading = ref(false)
  const weekCourses = ref<JwxtCourseItem[]>([])
  const weekOffset = ref(0)

  // 课程颜色分配状态（按课程名缓存色索引），每个页面实例独立
  const colorMap = new Map<string, number>()
  let colorIdx = 0

  // ===== 计算属性 =====

  /** 当前周一日期 */
  const monday = computed(() => getMonday(weekOffset.value))

  /**
   * 最大显示天数（根据课程数据自动缩减 5~7）
   * - 周末有课 → 7 天
   * - 仅工作日有课 → 5 天
   */
  const daysCount = computed(() => {
    const maxDay = weekCourses.value.reduce(
      (max, c) => Math.max(max, c.day_of_week ?? 0),
      5,
    )
    return Math.max(5, Math.min(maxDay, 7))
  })

  /** 表头星期标签（一~日） */
  const dayNames = computed(() =>
    ['一', '二', '三', '四', '五', '六', '七'].slice(0, daysCount.value),
  )

  /** 各天的日期显示（M/d）
   *  例如：["6/25", "6/26", ...] */
  const dayDates = computed(() => {
    const m = monday.value
    return Array.from({ length: daysCount.value }, (_, i) => {
      const d = new Date(m)
      d.setDate(m.getDate() + i)
      return `${d.getMonth() + 1}/${d.getDate()}`
    })
  })

  /** 日期范围描述，如 "6月25日 - 7月1日" */
  const dateRange = computed(() => {
    const m = monday.value
    const start = `${m.getMonth() + 1}月${m.getDate()}日`
    const end = new Date(m)
    end.setDate(m.getDate() + daysCount.value - 1)
    return `${start} - ${end.getMonth() + 1}月${end.getDate()}日`
  })

  /** 周标签，如 "本周" / "上周" / "下周" / "3周后" */
  const weekLabel = computed(() => {
    const offset = weekOffset.value
    if (offset === 0) return '本周'
    if (offset === -1) return '上周'
    if (offset === 1) return '下周'
    return `${Math.abs(offset)}周${offset > 0 ? '后' : '前'}`
  })

  /** 节次时间段列表 */
  const sectionGroups = Object.entries(SECTION_TIME_RANGE).map(
    ([section, time]) => ({ section, time }),
  )

  // ===== 方法 =====

  /** 判断指定星期几是否为今天 */
  function isToday(day: number): boolean {
    const today = new Date().getDay() || 7
    return today === day && weekOffset.value === 0
  }

  /** 获取某天某节次的课程列表 */
  function getCourses(day: number, section: string): JwxtCourseItem[] {
    return weekCourses.value.filter(
      c => c.day_of_week === day && c.section === section,
    )
  }

  /** 获取课程颜色索引（相同课程名颜色一致） */
  function getColorIdx(name: string): number {
    if (!colorMap.has(name)) {
      colorMap.set(name, colorIdx++)
    }
    return colorMap.get(name) ?? 0
  }

  /** 切换到上一周 */
  function prevWeek() {
    weekOffset.value--
    fetchWeek()
  }

  /** 切换到下一周 */
  function nextWeek() {
    weekOffset.value++
    fetchWeek()
  }

  /** 回到本周 */
  function goToday() {
    weekOffset.value = 0
    fetchWeek()
  }

  /** 根据当前 weekOffset 加载周课表 */
  async function fetchWeek() {
    loading.value = true
    try {
      const rq = formatDate(monday.value)
      const res = await jwxtApi.getWeekly(rq)
      weekCourses.value = res ?? []
    } catch {
      weekCourses.value = []
    } finally {
      loading.value = false
    }
  }

  return {
    // 状态
    loading,
    weekCourses,
    weekOffset,

    // 计算属性
    daysCount,
    dayNames,
    dayDates,
    dateRange,
    weekLabel,
    sectionGroups,

    // 方法
    isToday,
    getCourses,
    getColorIdx,
    prevWeek,
    nextWeek,
    goToday,
    fetchWeek,
  }
}
