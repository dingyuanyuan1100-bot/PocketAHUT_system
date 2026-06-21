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
  top_ips: { ip: string; count: number }[]
}

export interface UserStatsRow {
  user_id: string
  username: string
  request_count: number
  paths: string[]
  last_request: string
}

export interface IPStatsRow {
  ip: string
  request_count: number
  paths: string[]
  user_ids: string[]
  last_request: string
}

export interface HotIPRow {
  ip: string
  requests: number
  threshold: number
  risk: string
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

// ---------- API ----------

export async function fetchSummary(): Promise<SummaryData> {
  const { data } = await api.get('/stats/summary')
  return data.data
}

export async function fetchUsers(page = 1, size = 20): Promise<Paginated<UserStatsRow>> {
  const { data } = await api.get('/stats/users', { params: { page, size } })
  return data.data
}

export async function fetchIPs(page = 1, size = 20): Promise<Paginated<IPStatsRow>> {
  const { data } = await api.get('/stats/ips', { params: { page, size } })
  return data.data
}

export async function fetchHotIPs(): Promise<HotIPRow[]> {
  const { data } = await api.get('/stats/hot-ips')
  return data.data
}

export async function fetchLoginLogs(params: Record<string, any>): Promise<Paginated<LoginLogRow>> {
  const { data } = await api.get('/stats/login-logs', { params })
  return data.data
}

export async function fetchOperationLogs(params: Record<string, any>): Promise<Paginated<OperationLogRow>> {
  const { data } = await api.get('/stats/operation-logs', { params })
  return data.data
}
