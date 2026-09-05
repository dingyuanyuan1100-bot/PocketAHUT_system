import axios from 'axios'

const STORAGE_KEY = 'campus_admin_token'

const api = axios.create({
  baseURL: '/admin',
})

api.interceptors.request.use((config) => {
  const token = localStorage.getItem(STORAGE_KEY) || sessionStorage.getItem(STORAGE_KEY)
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

api.interceptors.response.use(
  (res) => res,
  (err) => {
    if (err.response?.status === 401) {
      localStorage.removeItem(STORAGE_KEY)
      sessionStorage.removeItem(STORAGE_KEY)
      window.location.reload()
    }
    return Promise.reject(err)
  },
)

export function setToken(token: string, remember = false) {
  if (remember) {
    localStorage.setItem(STORAGE_KEY, token)
  } else {
    sessionStorage.setItem(STORAGE_KEY, token)
  }
}

export function getToken(): string | null {
  return localStorage.getItem(STORAGE_KEY) || sessionStorage.getItem(STORAGE_KEY)
}

export function clearToken() {
  localStorage.removeItem(STORAGE_KEY)
  sessionStorage.removeItem(STORAGE_KEY)
}

// ---------- 类型 ----------

export interface PathSummary {
  name: string
  module: string
  request_count: number
  success_rate: number
  avg_latency_ms: number
}

export interface PerfSummaryData {
  total_requests: number
  total_success: number
  total_errors: number
  success_rate: number
  error_rate: number
  avg_latency_ms: number
  paths: PathSummary[]
  modules: { name: string; request_count: number; success_rate: number; avg_latency_ms: number }[]
}

export interface LoginLogRow {
  id: number
  user_id: string
  username: string
  ip: string
  user_agent: string
  type: number
  success: number
  fail_reason: string
  created_at: string
}

export interface OperationLogRow {
  id: number
  user_id: string
  username: string
  ip: string
  type: number
  action: string
  detail: string
  success: number
  error_message: string
  created_at: string
}

export interface Paginated<T> {
  total: number
  rows: T[]
}

export interface LoginLogQuery {
  page?: number
  size?: number
  user_id?: string
  success?: number
  type?: number
}

export interface OperationLogQuery {
  page?: number
  size?: number
  user_id?: string
  action?: string
  success?: number
  type?: number
}

// ---------- API ----------

export async function fetchPerfSummary(): Promise<PerfSummaryData> {
  const { data } = await axios.get('/api/perf-metrics/summary')
  return data.data
}

export async function fetchLoginLogs(params: LoginLogQuery): Promise<Paginated<LoginLogRow>> {
  const { data } = await api.get('/status/login-logs', { params })
  return data.data
}

export async function fetchOperationLogs(params: OperationLogQuery): Promise<Paginated<OperationLogRow>> {
  const { data } = await api.get('/status/operation-logs', { params })
  return data.data
}

// ---------- 食堂管理 ----------

export interface WindowRow {
  id: number
  canteen_id: number
  campus_id: number
  name: string
  desc: string
  status: number
  created_at: string
}

export interface DishRow {
  id: number
  window_id: number
  category_id: number
  name: string
  price: number
  origin_price: number
  status: number
  tags: string
  canteen_name?: string
  window_name?: string
  category_name?: string
  created_at: string
}

export interface DishCategoryRow {
  id: number
  name: string
  sort_order: number
  created_at: string
}

export interface WindowQuery {
  campus_id?: number
  canteen_id?: number
  keyword?: string
}

export interface WindowPayload {
  campus_id: number
  canteen_id: number
  name: string
  desc: string
  status: number
}

export interface DishCategoryPayload {
  name: string
  sort_order: number
}

export interface DishQuery {
  category_id?: number
  campus_id?: number
  canteen_id?: number
  keyword?: string
}

export interface DishPayload {
  campus_id: number
  canteen_id: number
  window_id: number
  category_id: number
  name: string
  price: number
  origin_price: number
  status: number
  tags: string
}

// 窗口

export async function fetchWindows(page = 1, size = 20, params?: WindowQuery): Promise<Paginated<WindowRow>> {
  const { data } = await api.get('/window', { params: { page, size, ...params } })
  return data.data
}

export async function createWindow(body: WindowPayload): Promise<void> {
  await api.post('/window', body)
}

export async function updateWindow(id: number, body: WindowPayload): Promise<void> {
  await api.put(`/window/${id}`, body)
}

export async function deleteWindow(id: number): Promise<void> {
  await api.delete(`/window/${id}`)
}

// 菜品分类

export async function fetchDishCategories(): Promise<DishCategoryRow[]> {
  const { data } = await api.get('/dish-category')
  return data.data
}

export async function createDishCategory(body: DishCategoryPayload): Promise<void> {
  await api.post('/dish-category', body)
}

export async function updateDishCategory(id: number, body: DishCategoryPayload): Promise<void> {
  await api.put(`/dish-category/${id}`, body)
}

export async function deleteDishCategory(id: number): Promise<void> {
  await api.delete(`/dish-category/${id}`)
}

// 菜品

export async function fetchDishes(page = 1, size = 20, params?: DishQuery): Promise<Paginated<DishRow>> {
  const { data } = await api.get('/dish', { params: { page, size, ...params } })
  return data.data
}

export async function createDish(body: DishPayload): Promise<void> {
  await api.post('/dish', body)
}

export async function updateDish(id: number, body: DishPayload): Promise<void> {
  await api.put(`/dish/${id}`, body)
}

export async function deleteDish(id: number): Promise<void> {
  await api.delete(`/dish/${id}`)
}

export interface BatchDishItem {
  category_id: number
  name: string
  price: number
  origin_price: number
  tags: string
}

export async function batchCreateDishes(window_id: number, dishes: BatchDishItem[]): Promise<{ imported: number }> {
  const { data } = await api.post('/dish/batch', { window_id, dishes })
  return data.data
}

// ---------- 评论管理 ----------

export interface CommentRow {
  id: number
  user_id: number
  username: string
  content: string
  status: number
  created_at: string
  window_id: number
  window_name?: string
  canteen_name?: string
  campus_name?: string
}

export async function fetchComments(page = 1, size = 20, status?: number): Promise<Paginated<CommentRow>> {
  const params: Record<string, unknown> = { page, size }
  if (status !== undefined) {params.status = status}
  const { data } = await api.get('/comments', { params })
  return data.data
}

export async function approveComment(windowId: number, commentId: number, status: number): Promise<void> {
  await api.post(`/window/${windowId}/comments/${commentId}/approve`, { status })
}

export async function deleteComment(windowId: number, commentId: number): Promise<void> {
  await api.delete(`/window/${windowId}/comments/${commentId}`)
}

// ---------- 通知管理 ----------

export interface NotificationRow {
  id: number
  title: string
  content: string
  status: string
  created_at: string
  updated_at: string
}

export async function fetchNotifications(page = 1, size = 20, status?: string): Promise<Paginated<NotificationRow>> {
  const { data } = await api.get('/notification', { params: { page, size, status } })
  return data.data
}

export interface NotificationPayload {
  title: string
  content: string
  status: string
}

export async function createNotification(body: NotificationPayload): Promise<void> {
  await api.post('/notification', body)
}

export async function updateNotification(id: number, body: NotificationPayload): Promise<void> {
  await api.put(`/notification/${id}`, body)
}

export async function deleteNotification(id: number): Promise<void> {
  await api.delete(`/notification/${id}`)
}

// ---------- 校园地图 ----------

export interface GeoPoint { latitude: number; longitude: number }
export interface GeoBounds { southwest: GeoPoint; northeast: GeoPoint }
export type PublishStatus = 'draft' | 'published'

export interface MapCategory {
  id: number
  name: string
  icon: string
  color: string
  sort_order: number
  status: PublishStatus
}

export interface MapPlace {
  id: number
  campus_id: number
  category_id: number
  name: string
  aliases: string[]
  description: string
  latitude: number
  longitude: number
  view_count: number
  sort_order: number
  status: PublishStatus
  category?: MapCategory
  image_url?: string
}

export interface MapPlaceSummary extends Omit<MapPlace, 'category'> {
  category_name: string
  category_icon: string
  category_color: string
  cover_url?: string
}

export async function fetchMapCategories(): Promise<MapCategory[]> { const { data } = await api.get('/campus-map/categories'); return data.data }
export async function saveMapCategory(body: Partial<MapCategory>): Promise<MapCategory> { const { data } = body.id ? await api.put(`/campus-map/categories/${body.id}`, body) : await api.post('/campus-map/categories', body); return data.data }
export async function deleteMapCategory(id: number): Promise<void> { await api.delete(`/campus-map/categories/${id}`) }

// ---------- 性能监控路径管理 ----------

export interface MonitoredPathItem {
  id: number
  path: string
  enabled: boolean
  visible: boolean
  note: string
}

export interface MonitoredPathInput {
  path: string
  enabled?: boolean
  visible?: boolean
  note?: string
}

export async function fetchMonitoredPaths(): Promise<MonitoredPathItem[]> {
  const { data } = await api.get('/perf-metrics/paths')
  return data.data ?? []
}

export async function createMonitoredPath(body: MonitoredPathInput): Promise<MonitoredPathItem> {
  const { data } = await api.post('/perf-metrics/paths', body)
  return data.data
}

export async function updateMonitoredPath(id: number, body: Partial<MonitoredPathInput> & { path: string }): Promise<MonitoredPathItem> {
  const { data } = await api.put(`/perf-metrics/paths/${id}`, body)
  return data.data
}

export async function deleteMonitoredPath(id: number): Promise<void> {
  await api.delete(`/perf-metrics/paths/${id}`)
}
export async function fetchMapPlaces(page = 1, size = 50, params: Record<string, unknown> = {}): Promise<Paginated<MapPlaceSummary>> { const { data } = await api.get('/campus-map/places', { params: { page, size, ...params } }); return data.data }
export async function fetchMapPlace(id: number): Promise<MapPlace> { const { data } = await api.get(`/campus-map/places/${id}`); return data.data }
export async function saveMapPlace(body: Partial<MapPlace>): Promise<MapPlace> { const { data } = body.id ? await api.put(`/campus-map/places/${body.id}`, body) : await api.post('/campus-map/places', body); return data.data }
export async function deleteMapPlace(id: number): Promise<void> { await api.delete(`/campus-map/places/${id}`) }




// ---------- 校历管理 ----------

export interface CalendarRow {
  id: number
  title: string
  start_date: string
  end_date: string
  status: string
  created_at: string
  updated_at: string
}

export async function fetchCalendars(): Promise<CalendarRow[]> {
  const { data } = await api.get('/calendar')
  return data.data
}

export async function saveCalendar(body: Partial<CalendarRow>): Promise<CalendarRow> {
  const { data } = body.id
    ? await api.put(`/calendar/${body.id}`, body)
    : await api.post('/calendar', body)
  return data.data
}

export async function deleteCalendar(id: number): Promise<void> {
  await api.delete(`/calendar/${id}`)
}
