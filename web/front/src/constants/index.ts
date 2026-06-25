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

/** 应用信息 */
export const APP_META = {
  NAME: "口袋安工大",
  VERSION: "2.0.0",
} as const

/** 校区映射 */
export const CAMPUS_MAP: Record<string, string> = {
  OldS: "本部",
  NewS: "东区",
}

/** 主题色（JS 值，与 uni.scss 中的 SCSS 变量同步） */
export const COLORS = {
  SAGE: '#8B9A7D',
  INDIGO: '#5B6B8C',
  INDIGO_LIGHT: '#7D8DA8',
  TERRACOTTA: '#C4785A',
} as const

/** 路由路径 */
export const ROUTES = {
  HOME: '/views/index/index',
  LOGIN: '/views/login/index',
  REGISTER: '/views/login/register',
  USER_HOME: '/views/user/index',
  USER_BIND: '/views/user/bind',
  ELECTRICITY_HOME: '/views/electricity/index',
  ELECTRICITY_BIND: '/views/electricity/bind',
  DORM_HOME: '/views/dorm/index',
  LAUNDRY_HOME: '/views/laundry/index',
  JWXT_COURSE: '/views/jwxt/course',
  JWXT_GRADES: '/views/jwxt/grades',
  JWXT_EXAM: '/views/jwxt/exam',
  CLASSROOM_HOME: '/views/classroom/index',
  NEWS_HOME: '/views/news/index',
  USER_ABOUT: '/views/user/about',
  CAFETERIA_DISHES: '/views/cafeteria/dishes',
  CAFETERIA_COMPARE: '/views/cafeteria/compare',
  CAFETERIA_VOTE: '/views/cafeteria/vote',
  USER_THEME: '/views/user/theme',
} as const
