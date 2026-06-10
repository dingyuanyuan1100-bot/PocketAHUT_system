/**
 * 学期计算工具
 * 规则：每年8月-次年2月为第1学期，3月-7月为第2学期
 */

interface SemesterInfo {
  current: string       // 当前学期，如 "2025-2026-2"
  year: number           // 学年起始年
  semester: number       // 学期号 1 或 2
}

/**
 * 根据日期计算当前学期
 * @param date 日期对象，默认为当前日期
 */
export function getCurrentSemester(date: Date = new Date()): SemesterInfo {
  const year = date.getFullYear()
  const month = date.getMonth() + 1  // 月份从1开始
  
  let semesterYear: number
  let semester: number
  
  if (month >= 8) {
    // 8月及之后：新学年开始，第1学期
    semesterYear = year
    semester = 1
  } else if (month >= 3) {
    // 3-7月：第2学期
    semesterYear = year - 1
    semester = 2
  } else {
    // 1-2月：第1学期末尾
    semesterYear = year - 1
    semester = 1
  }
  
  return {
    current: `${semesterYear}-${semesterYear + 1}-${semester}`,
    year: semesterYear,
    semester
  }
}

/**
 * 生成学期列表（从当前学期往前推若干学期）
 * @param count 往前推的学期数量，默认为6
 */
export function getSemesterList(count: number = 6): string[] {
  const { year, semester } = getCurrentSemester()
  const list: string[] = []
  
  let currentYear = year
  let currentSemester = semester
  
  for (let i = 0; i < count; i++) {
    list.push(`${currentYear}-${currentYear + 1}-${currentSemester}`)
    
    // 往前推一个学期
    if (currentSemester === 1) {
      currentSemester = 2
      currentYear -= 1
    } else {
      currentSemester = 1
    }
  }
  
  return list
}

/**
 * 格式化学期显示
 * @param semester 学期字符串，如 "2025-2026-2"
 */
export function formatSemester(semester: string): string {
  // 保持原格式显示
  return semester
}