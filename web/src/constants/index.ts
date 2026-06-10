/** 节次 -> 起始时间映射 */
export const SECTION_TIME: Record<string, string> = {
  "第1,2节": "8:00",
  "第3,4节": "10:00",
  "第5,6节": "14:30",
  "第7,8节": "16:30",
  "第9,10,11节": "19:00",
}

/** 存储键名 */
export const STORAGE_KEYS = {
  TOKEN: "campus_token",
} as const

/** 校区映射 */
export const CAMPUS_MAP: Record<string, string> = {
  OldS: "本部",
  NewS: "东区",
}
