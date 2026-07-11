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

export interface DailyCount {
  date: string
  count: number
}

export interface SummaryData {
  today_requests: number
  today_users: number
  today_ips: number
  hourly: number[]
  weekly_requests: DailyCount[]
  top_paths: { path: string; count: number }[]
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

export async function fetchSummary(): Promise<SummaryData> {
  const { data } = await api.get('/stats/summary')
  return data.data
}

export async function fetchLoginLogs(params: LoginLogQuery): Promise<Paginated<LoginLogRow>> {
  const { data } = await api.get('/stats/login-logs', { params })
  return data.data
}

export async function fetchOperationLogs(params: OperationLogQuery): Promise<Paginated<OperationLogRow>> {
  const { data } = await api.get('/stats/operation-logs', { params })
  return data.data
}

// ---------- 食堂管理 ----------

export interface WindowRow {
  id: number
  cafeteria_id: number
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
  cafeteria_name?: string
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

export interface SynonymRow {
  id: number
  word: string
  synonym: string
  created_at: string
}

export interface WindowQuery {
  campus_id?: number
  cafeteria_id?: number
  keyword?: string
}

export interface WindowPayload {
  campus_id: number
  cafeteria_id: number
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
  cafeteria_id?: number
  keyword?: string
}

export interface DishPayload {
  campus_id: number
  cafeteria_id: number
  window_id: number
  category_id: number
  name: string
  price: number
  origin_price: number
  status: number
  tags: string
}

export interface SynonymPayload {
  word: string
  synonym: string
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

// 同义词

export async function fetchSynonyms(page = 1, size = 20, keyword?: string): Promise<Paginated<SynonymRow>> {
  const { data } = await api.get('/synonym', { params: { page, size, keyword } })
  return data.data
}

export async function createSynonym(body: SynonymPayload): Promise<void> {
  await api.post('/synonym', body)
}

export async function updateSynonym(id: number, body: SynonymPayload): Promise<void> {
  await api.put(`/synonym/${id}`, body)
}

export async function deleteSynonym(id: number): Promise<void> {
  await api.delete(`/synonym/${id}`)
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
  const params: Record<string, any> = { page, size }
  if (status !== undefined) {params.status = status}
  const { data } = await api.get('/comments', { params })
  return data.data
}

export async function approveComment(commentId: number, status: number): Promise<void> {
  await api.post(`/window/0/comments/${commentId}/approve`, { status })
}

export async function deleteComment(commentId: number): Promise<void> {
  await api.delete(`/window/0/comments/${commentId}`)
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

export async function createNotification(body: Record<string, any>): Promise<void> {
  await api.post('/notification', body)
}

export async function updateNotification(id: number, body: Record<string, any>): Promise<void> {
  await api.put(`/notification/${id}`, body)
}

export async function deleteNotification(id: number): Promise<void> {
  await api.delete(`/notification/${id}`)
}

// ---------- 校园地图 ----------

export interface GeoPoint { latitude: number; longitude: number }
export interface GeoBounds { southwest: GeoPoint; northeast: GeoPoint }
export type PublishStatus = 'draft' | 'published'

export interface MapCampus {
  id: number
  code: string
  name: string
  center_latitude: number
  center_longitude: number
  boundary: GeoPoint[]
  overlay_url: string
  overlay_bounds: GeoBounds
  overlay_opacity: number
  sort_order: number
  status: PublishStatus
}

export interface MapCategory {
  id: number
  name: string
  icon: string
  color: string
  sort_order: number
  status: PublishStatus
}

export interface MapEntrance {
  id?: number
  place_id?: number
  name: string
  latitude: number
  longitude: number
  is_primary: boolean
  graph_node_id?: number | null
  sort_order: number
}

export interface MapPlaceImage { id?: number; url: string; caption: string; sort_order: number }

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
  entrances: MapEntrance[]
  images: MapPlaceImage[]
}

export interface MapPlaceSummary extends Omit<MapPlace, 'images'> {
  category_name: string
  category_icon: string
  category_color: string
  cover_url?: string
}

export interface GraphVersion { id: number; campus_id: number; name: string; status: PublishStatus; published_at?: string }
export interface RouteNode { id: number; graph_id: number; name: string; kind: string; latitude: number; longitude: number; enabled: boolean }
export interface RouteEdge { id: number; graph_id: number; from_node_id: number; to_node_id: number; geometry: GeoPoint[]; length_meters: number; bidirectional: boolean; enabled: boolean }
export interface RouteBenchmark { id: number; campus_id: number; name: string; from_point: GeoPoint; to_point: GeoPoint; expected_path: GeoPoint[]; result_path: GeoPoint[]; distance_meters: number; duration_seconds: number; verdict: 'pending' | 'passed' | 'detour' | 'impassable'; notes: string; last_run_at?: string }
export interface BenchmarkReport { total: number; passed: number; detours: number; impassable: number; pending: number; pass_target: number; detour_limit: number; accepted: boolean }

export async function fetchMapCampuses(): Promise<MapCampus[]> { const { data } = await api.get('/campus-map/campuses'); return data.data }
export async function saveMapCampus(body: Partial<MapCampus>): Promise<MapCampus> { const { data } = body.id ? await api.put(`/campus-map/campuses/${body.id}`, body) : await api.post('/campus-map/campuses', body); return data.data }
export async function deleteMapCampus(id: number): Promise<void> { await api.delete(`/campus-map/campuses/${id}`) }
export async function fetchMapCategories(): Promise<MapCategory[]> { const { data } = await api.get('/campus-map/categories'); return data.data }
export async function saveMapCategory(body: Partial<MapCategory>): Promise<MapCategory> { const { data } = body.id ? await api.put(`/campus-map/categories/${body.id}`, body) : await api.post('/campus-map/categories', body); return data.data }
export async function deleteMapCategory(id: number): Promise<void> { await api.delete(`/campus-map/categories/${id}`) }
export async function fetchMapPlaces(page = 1, size = 50, params: Record<string, unknown> = {}): Promise<Paginated<MapPlaceSummary>> { const { data } = await api.get('/campus-map/places', { params: { page, size, ...params } }); return data.data }
export async function fetchMapPlace(id: number): Promise<MapPlace> { const { data } = await api.get(`/campus-map/places/${id}`); return data.data }
export async function saveMapPlace(body: Partial<MapPlace>): Promise<MapPlace> { const { data } = body.id ? await api.put(`/campus-map/places/${body.id}`, body) : await api.post('/campus-map/places', body); return data.data }
export async function deleteMapPlace(id: number): Promise<void> { await api.delete(`/campus-map/places/${id}`) }
export async function importMapPlaces(rows: Partial<MapPlace>[]): Promise<number> { const { data } = await api.post('/campus-map/places/import', { rows }); return data.data.imported }
export async function uploadMapImage(file: File, kind: 'place' | 'overlay'): Promise<string> { const form = new FormData(); form.append('file', file); const { data } = await api.post('/campus-map/uploads', form, { params: { kind } }); return data.data.url }

export async function fetchGraphs(campus_id?: number): Promise<GraphVersion[]> { const { data } = await api.get('/campus-map/graphs', { params: { campus_id } }); return data.data }
export async function saveGraph(body: Partial<GraphVersion>): Promise<GraphVersion> { const { data } = body.id ? await api.put(`/campus-map/graphs/${body.id}`, body) : await api.post('/campus-map/graphs', body); return data.data }
export async function deleteGraph(id: number): Promise<void> { await api.delete(`/campus-map/graphs/${id}`) }
export async function fetchRouteNodes(graph_id: number): Promise<RouteNode[]> { const { data } = await api.get('/campus-map/nodes', { params: { graph_id } }); return data.data }
export async function saveRouteNode(body: Partial<RouteNode>): Promise<RouteNode> { const { data } = body.id ? await api.put(`/campus-map/nodes/${body.id}`, body) : await api.post('/campus-map/nodes', body); return data.data }
export async function deleteRouteNode(id: number): Promise<void> { await api.delete(`/campus-map/nodes/${id}`) }
export async function fetchRouteEdges(graph_id: number): Promise<RouteEdge[]> { const { data } = await api.get('/campus-map/edges', { params: { graph_id } }); return data.data }
export async function saveRouteEdge(body: Partial<RouteEdge>): Promise<RouteEdge> { const { data } = body.id ? await api.put(`/campus-map/edges/${body.id}`, body) : await api.post('/campus-map/edges', body); return data.data }
export async function deleteRouteEdge(id: number): Promise<void> { await api.delete(`/campus-map/edges/${id}`) }
export async function validateGraph(id: number): Promise<{ valid: boolean; issues: string[] }> { const { data } = await api.post(`/campus-map/graphs/${id}/validate`); return data.data }
export async function publishGraph(id: number): Promise<void> { await api.post(`/campus-map/graphs/${id}/publish`) }

export async function fetchBenchmarks(campus_id?: number): Promise<RouteBenchmark[]> { const { data } = await api.get('/campus-map/benchmarks', { params: { campus_id } }); return data.data }
export async function saveBenchmark(body: Partial<RouteBenchmark>): Promise<RouteBenchmark> { const { data } = body.id ? await api.put(`/campus-map/benchmarks/${body.id}`, body) : await api.post('/campus-map/benchmarks', body); return data.data }
export async function deleteBenchmark(id: number): Promise<void> { await api.delete(`/campus-map/benchmarks/${id}`) }
export async function runBenchmark(id: number): Promise<RouteBenchmark> { const { data } = await api.post(`/campus-map/benchmarks/${id}/run`); return data.data }
export async function fetchBenchmarkReport(campus_id: number): Promise<BenchmarkReport> { const { data } = await api.get('/campus-map/benchmarks/report', { params: { campus_id } }); return data.data }
