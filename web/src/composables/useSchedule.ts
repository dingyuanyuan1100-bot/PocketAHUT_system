import { ref } from "vue"
import { jwxtApi } from "@/api"
import type { JwxtCourseItem } from "@/api/types"

export function useSchedule() {
  const courses = ref<JwxtCourseItem[]>([])
  const loading = ref(false)

  function formatDate(d: Date): string {
    return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`
  }

  async function fetchToday() {
    loading.value = true
    try {
      const res = await jwxtApi.getDaily(formatDate(new Date()))
      courses.value = res ?? []
    } catch {
      courses.value = []
    } finally {
      loading.value = false
    }
  }

  async function fetchByDate(rq: string) {
    loading.value = true
    try {
      const res = await jwxtApi.getDaily(rq)
      courses.value = res ?? []
    } catch {
      courses.value = []
    } finally {
      loading.value = false
    }
  }

  return { courses, loading, fetchToday, fetchByDate }
}
