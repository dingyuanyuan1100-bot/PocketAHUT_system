import { http } from './request'
import { cacheGet, cacheSet, TTL } from '@/utils/cache'

export interface DishVO {
  id: number
  window_id: number
  category_id: number
  name: string
  price: number
  origin_price: number
  status: number
  tags: string
  cafeteria_name: string
  window_name: string
  category_name: string
  is_lowest?: boolean
}

export interface CompareResult {
  items: DishVO[]
  stats: { avg_price: number; min_price: number; max_price: number; count: number }
}

export interface VoteTaskVO {
  id: number
  left_window_id: number
  right_window_id: number
  left_name: string
  right_name: string
  score_left: number
  score_right: number
  status: number
}

export interface RankingVO {
  rank: number
  window_id: number
  window_name: string
  cafeteria_name: string
  avg_score: number
  bayesian_score: number
  total_votes: number
}

export interface DishCategory {
  id: number
  name: string
  sort_order: number
}

export interface Paginated<T> {
  total: number
  rows: T[]
}

async function withCache<T>(
  url: string,
  params: Record<string, any> | undefined,
  ttl: number,
  fetcher: () => Promise<T>,
): Promise<T> {
  const cached = cacheGet<T>(url, params)
  if (cached !== null) return cached
  const data = await fetcher()
  cacheSet(url, params, data, ttl)
  return data
}

export const cafeteriaApi = {
  /** 菜品查询 */
  getDishes: (params?: Record<string, any>) =>
    withCache('/cafeteria/dishes', params, TTL.DISHES,
      () => http.get<Paginated<DishVO>>('/cafeteria/dishes', params)),

  /** 比价 */
  compare: (params: Record<string, any>) =>
    withCache('/cafeteria/compare', params, TTL.COMPARE,
      () => http.get<CompareResult>('/cafeteria/compare', params)),

  /** 菜品分类列表 */
  getCategories: () =>
    withCache('/cafeteria/categories', undefined, TTL.CATEGORIES,
      () => http.get<DishCategory[]>('/cafeteria/categories')),

  /** 窗口列表 */
  getWindows: (params?: Record<string, any>) =>
    withCache('/cafeteria/windows', params, TTL.WINDOWS,
      () => http.get<Paginated<{ id: number; name: string }>>('/cafeteria/windows', params)),
}

export const voteApi = {
  /** 获取当日打分任务 */
  getTasks: () =>
    http.get<VoteTaskVO[]>('/vote/tasks'),

  /** 提交打分 */
  submit: (data: { tasks: { task_id: number; score_left: number; score_right: number }[] }) =>
    http.post<string>('/vote/submit', data),

  /** 排行榜 */
  getRankings: (params?: Record<string, any>) =>
    http.get<Paginated<RankingVO>>('/vote/rankings', params),
}
