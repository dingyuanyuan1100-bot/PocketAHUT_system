/** 校区选项 */
export const campusOptions = [
  { value: 1, label: '本部' },
  { value: 2, label: '东区' },
] as const

/** 食堂选项（含所属校区） */
export const cafeteriaOptions = [
  { value: 1, label: '一食堂', campus: 1 },
  { value: 2, label: '二食堂', campus: 1 },
  { value: 3, label: '三食堂', campus: 1 },
  { value: 4, label: '四食堂', campus: 1 },
  { value: 6, label: '六食堂', campus: 2 },
  { value: 7, label: '七食堂', campus: 2 },
  { value: 81, label: '八食堂一楼', campus: 2 },
  { value: 82, label: '八食堂二楼', campus: 2 },
  { value: 91, label: '九食堂一楼', campus: 2 },
  { value: 92, label: '九食堂二楼', campus: 2 },
  { value: 10, label: '东苑', campus: 2 },
  { value: 111, label: '西苑一楼', campus: 2 },
  { value: 112, label: '西苑二楼', campus: 2 },
  { value: 12, label: '风味食堂', campus: 2 },
] as const

/** 通过校区 ID 过滤食堂 */
export function cafeteriasByCampus(campusId: number) {
  return cafeteriaOptions.filter((c) => c.campus === campusId)
}

/** 校区 ID → 名称 */
export function campusLabel(id: number): string {
  return campusOptions.find((o) => o.value === id)?.label ?? '-'
}

/** 食堂 ID → 名称 */
export function cafeLabel(id: number): string {
  return cafeteriaOptions.find((o) => o.value === id)?.label ?? '-'
}
