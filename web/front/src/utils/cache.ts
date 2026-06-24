/**
 * 前端缓存工具
 * 基于 uni-app 的 storage API，支持 TTL 和 stale-while-revalidate 模式
 */

const CACHE_PREFIX = 'cache:'

interface CacheEntry<T> {
  data: T
  timestamp: number
  ttl: number
}

/**
 * 写入缓存
 * @param key   缓存键（自动添加前缀）
 * @param data  缓存数据
 * @param ttl   过期时间（毫秒），默认 30 分钟
 */
export function setCache<T>(key: string, data: T, ttl = 30 * 60 * 1000): void {
  const entry: CacheEntry<T> = {
    data,
    timestamp: Date.now(),
    ttl,
  }
  try {
    uni.setStorageSync(CACHE_PREFIX + key, JSON.stringify(entry))
  } catch {
    // storage 已满或不可用，忽略
  }
}

/**
 * 读取缓存
 * @returns 未过期返回数据，过期或不存在返回 null
 */
export function getCache<T>(key: string): T | null {
  try {
    const raw = uni.getStorageSync(CACHE_PREFIX + key)
    if (!raw) return null

    const entry: CacheEntry<T> = JSON.parse(raw)
    const age = Date.now() - entry.timestamp

    if (age < entry.ttl) {
      return entry.data
    }

    // 过期但仍保留数据用于 stale-while-revalidate
    return null
  } catch {
    return null
  }
}

/**
 * 读取缓存（含过期数据）
 * 用于 stale-while-revalidate：即使过期也返回数据，让调用方在后台刷新
 */
export function getCacheStale<T>(key: string): { data: T; stale: boolean } | null {
  try {
    const raw = uni.getStorageSync(CACHE_PREFIX + key)
    if (!raw) return null

    const entry: CacheEntry<T> = JSON.parse(raw)
    const age = Date.now() - entry.timestamp
    const stale = age >= entry.ttl

    return { data: entry.data, stale }
  } catch {
    return null
  }
}

/**
 * 删除缓存
 */
export function removeCache(key: string): void {
  try {
    uni.removeStorageSync(CACHE_PREFIX + key)
  } catch {
    // 忽略
  }
}

/**
 * 清除所有带前缀的缓存
 */
export function clearCache(): void {
  try {
    const keys = uni.getStorageInfoSync().keys
    keys.forEach((k) => {
      if (k.startsWith(CACHE_PREFIX)) {
        uni.removeStorageSync(k)
      }
    })
  } catch {
    // 忽略
  }
}

// ==================== 内存缓存（食堂查询使用） ====================

/**
 * 简单前端内存缓存
 * key 为 URL + params 的 hash，缓存指定时间后自动失效
 */

interface MemCacheEntry {
  data: any
  expireAt: number
}

const memStore = new Map<string, MemCacheEntry>()

export const TTL = {
  DISHES: 60 * 1000,      // 1 分钟
  COMPARE: 60 * 1000,
  CATEGORIES: 5 * 60 * 1000, // 5 分钟
  WINDOWS: 5 * 60 * 1000,
  RANKINGS: 5 * 60 * 1000,
}

function makeKey(url: string, params?: Record<string, any>): string {
  if (!params) return url
  const sorted = Object.keys(params).sort().map(k => `${k}=${params[k]}`).join('&')
  return `${url}?${sorted}`
}

export function cacheGet<T>(url: string, params?: Record<string, any>): T | null {
  const key = makeKey(url, params)
  const entry = memStore.get(key)
  if (!entry) return null
  if (Date.now() > entry.expireAt) {
    memStore.delete(key)
    return null
  }
  return entry.data as T
}

export function cacheSet<T>(url: string, params: Record<string, any> | undefined, data: T, ttl: number) {
  const key = makeKey(url, params)
  memStore.set(key, { data, expireAt: Date.now() + ttl })
}

export function cacheInvalidate(prefix: string) {
  for (const key of memStore.keys()) {
    if (key.startsWith(prefix)) memStore.delete(key)
  }
}
