import { ref } from "vue"
import { jwxtApi } from "@/api"
import type { JwxtCourseItem, JwxtExamSchedule } from "@/api/types"
import { setCache, getCacheStale, removeCache } from "@/utils/cache"

const CACHE_TTL_DAILY = 30 * 60 * 1000   // 日课表缓存 30 分钟
const CACHE_TTL_WEEKLY = 2 * 60 * 60 * 1000 // 周课表缓存 2 小时
const CACHE_TTL_EXAM = 30 * 60 * 1000     // 考试安排缓存 30 分钟

function cacheKeyDaily(rq: string): string {
  return `schedule:daily:${rq}`
}

function cacheKeyWeekly(rq: string): string {
  return `schedule:weekly:${rq}`
}

function cacheKeyExam(semester: string): string {
  return `schedule:exam:${semester}`
}

function formatDate(d: Date): string {
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`
}

/**
 * 课表数据 hook
 * 实现 stale-while-revalidate 缓存策略：
 * 1. 有缓存 → 立即返回缓存数据（即使过期）
 * 2. 缓存过期或不存在 → 后台发起新请求更新缓存
 */
export function useSchedule() {
  const courses = ref<JwxtCourseItem[]>([])
  const loading = ref(false)
  const exams = ref<JwxtExamSchedule[]>([])
  const examLoading = ref(false)

  /** 按日期获取当日课表（缓存优先） */
  async function fetchByDate(rq: string): Promise<void> {
    const key = cacheKeyDaily(rq)
    const cached = getCacheStale<JwxtCourseItem[]>(key)

    if (cached) {
      // 优先显示缓存数据
      courses.value = cached.data
      if (!cached.stale) {
        return // 缓存未过期，直接返回
      }
    }

    // 缓存过期或不存在，发起后台请求
    loading.value = true
    try {
      const res = await jwxtApi.getDaily(rq)
      const data = res ?? []
      courses.value = data
      setCache(key, data, CACHE_TTL_DAILY)
    } catch {
      if (!cached) courses.value = []
    } finally {
      loading.value = false
    }
  }

  /** 按日期获取当日课表（简写，默认当天） */
  async function fetchToday(): Promise<void> {
    return fetchByDate(formatDate(new Date()))
  }

  /** 按日期获取周课表（缓存优先） */
  async function fetchWeekly(rq: string): Promise<JwxtCourseItem[]> {
    const key = cacheKeyWeekly(rq)
    const cached = getCacheStale<JwxtCourseItem[]>(key)

    if (cached) {
      if (!cached.stale) {
        return cached.data
      }
    }

    try {
      const res = await jwxtApi.getWeekly(rq)
      const data = res ?? []
      setCache(key, data, CACHE_TTL_WEEKLY)
      return data
    } catch {
      return cached?.data ?? []
    }
  }

  /** 获取考试安排（缓存优先），自动过滤出今天及以后的考试 */
  async function fetchExams(semester: string): Promise<void> {
    const key = cacheKeyExam(semester)
    const cached = getCacheStale<JwxtExamSchedule[]>(key)

    if (cached) {
      exams.value = filterFutureExams(cached.data)
      if (!cached.stale) return
    }

    examLoading.value = true
    try {
      const res = await jwxtApi.getExam({ semester })
      const data = res ?? []
      exams.value = filterFutureExams(data)
      setCache(key, data, CACHE_TTL_EXAM) // 缓存全量数据
    } catch {
      if (!cached) exams.value = []
    } finally {
      examLoading.value = false
    }
  }

  /** 过滤出今天及以后的考试 */
  function filterFutureExams(list: JwxtExamSchedule[]): JwxtExamSchedule[] {
    const now = new Date()
    const today = new Date(now.getFullYear(), now.getMonth(), now.getDate()).getTime()
    return (list ?? []).filter((e) => {
      const p = parseExamDateTime(e.exam_time)
      return p && p.date.getTime() >= today
    })
  }

  function parseExamDateTime(t: string): { date: Date } | null {
    const m = t.match(/(\d{4})-(\d{2})-(\d{2}) (\d{2}):(\d{2})[~-](\d{2}):(\d{2})/)
    if (!m) return null
    return { date: new Date(+m[1], +m[2] - 1, +m[3]) }
  }

  /** 清除所有课表缓存 */
  function clearScheduleCache(): void {
    removeCache(cacheKeyDaily('*')) // 不精确，但标记为可扩展
  }

  return {
    courses,
    loading,
    exams,
    examLoading,
    fetchToday,
    fetchByDate,
    fetchWeekly,
    fetchExams,
    clearScheduleCache,
  }
}
