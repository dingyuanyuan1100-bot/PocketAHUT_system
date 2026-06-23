import type { ApiResponse } from "./types";
import { API_BASE_URL, REQUEST_TIMEOUT } from "@/config";

// ==================== 请求去重（仅限 GET） ====================
const pendingRequests = new Map<string, Promise<any>>()

function dedupKey(method: string, url: string, params?: Record<string, any>): string {
  return `${method}:${url}:${JSON.stringify(params ?? {})}`
}

// ==================== Loading 计数器（防竞态） ====================
let loadingCount = 0

function showGlobalLoading() {
  if (loadingCount === 0) {
    uni.showLoading({ title: "加载中...", mask: true })
  }
  loadingCount++
}

function hideGlobalLoading() {
  loadingCount--
  if (loadingCount <= 0) {
    loadingCount = 0
    uni.hideLoading()
  }
}

// ==================== Token 管理 ====================

const TOKEN_KEY = "campus_token"

export const tokenManager = {
  get: (): string | null => {
    return uni.getStorageSync(TOKEN_KEY) || null
  },
  set: (token: string) => {
    uni.setStorageSync(TOKEN_KEY, token)
  },
  remove: () => {
    uni.removeStorageSync(TOKEN_KEY)
  },
}

// ==================== 请求配置 ====================

export interface RequestConfig {
  url: string
  method?: "GET" | "POST" | "PUT" | "DELETE"
  data?: Record<string, any>
  params?: Record<string, any>
  header?: Record<string, string>
  showLoading?: boolean
  showError?: boolean
  /** 重试次数，默认 0 不重试 */
  retry?: number
}

// ==================== 请求拦截器 ====================

function requestInterceptor(config: RequestConfig): RequestConfig {
  const token = tokenManager.get()
  if (token) {
    config.header = {
      ...config.header,
      Authorization: `Bearer ${token}`,
    }
  }
  return config
}

// ==================== 响应拦截器 ====================

function responseInterceptor<T>(
  response: UniApp.RequestSuccessCallbackResult,
): ApiResponse<T> {
  const data = response.data as ApiResponse<T>

  if (data.code !== 200) {
    throw new Error(data.message || "请求失败")
  }

  return data
}

// ==================== URL 构建 ====================

function buildURL(baseURL: string, url: string, method: string, params?: Record<string, any>): string {
  let requestUrl = baseURL + url
  if (method === "GET" && params) {
    const parts: string[] = []
    for (const [key, value] of Object.entries(params)) {
      if (value !== undefined && value !== null) {
        parts.push(`${encodeURIComponent(key)}=${encodeURIComponent(String(value))}`)
      }
    }
    if (parts.length > 0) {
      requestUrl += `?${parts.join("&")}`
    }
  }
  return requestUrl
}

// ==================== 核心请求方法 ====================

export function request<T>(config: RequestConfig): Promise<T> {
  const {
    url,
    method = "GET",
    data,
    params,
    header,
    showLoading = false,
    showError = true,
    retry = 0,
  } = config

  // 请求拦截
  const processedConfig = requestInterceptor(config)

  // 构建 URL
  const requestUrl = buildURL(API_BASE_URL, url, method, params)

  // 显示 loading（带计数器）
  if (showLoading) {
    showGlobalLoading()
  }

  // GET 请求去重：相同 URL+参数 仅发起一次
  if (method === 'GET') {
    const key = dedupKey(method, requestUrl, params)
    const existing = pendingRequests.get(key)
    if (existing) {
      return existing as Promise<T>
    }
  }

  // 带重试的请求
  const promise = doRequest<T>(
    requestUrl,
    method,
    method === "GET" ? undefined : data,
    { "Content-Type": "application/json", ...processedConfig.header },
    showError,
    retry,
  ).finally(() => {
    if (showLoading) {
      hideGlobalLoading()
    }
    // 请求完成（成功/失败）后从去重 Map 中移除
    if (method === 'GET') {
      const key = dedupKey(method, requestUrl, params)
      pendingRequests.delete(key)
    }
  })

  // 记录去重映射
  if (method === 'GET') {
    const key = dedupKey(method, requestUrl, params)
    pendingRequests.set(key, promise)
  }

  return promise
}

async function doRequest<T>(
  url: string,
  method: string,
  data: any,
  header: Record<string, string>,
  showError: boolean,
  retry: number,
): Promise<T> {
  let lastError: any

  for (let attempt = 0; attempt <= retry + 1; attempt++) {
    try {
      const res = await uniRequest<T>(url, method, data, header, showError)
      return res
    } catch (error) {
      lastError = error
      // 不是最后一次尝试且非业务错误（网络错误）才重试
      if (attempt < retry && !(error instanceof Error && error.message.includes("token"))) {
        // 指数退避：0ms, 500ms, 1000ms
        await delay(attempt * 500)
        continue
      }
      throw error
    }
  }

  // 不会执行到这里
  throw lastError
}

function uniRequest<T>(
  url: string,
  method: string,
  data: any,
  header: Record<string, string>,
  showError: boolean,
): Promise<T> {
  return new Promise((resolve, reject) => {
    uni.request({
      url,
      method: method as UniApp.RequestMethod,
      data,
      header,
      timeout: REQUEST_TIMEOUT,
      success: (res) => {
        try {
          const result = responseInterceptor<T>(res)
          resolve(result.data)
        } catch (error) {
          handleError(error, showError)
          reject(error)
        }
      },
      fail: (error) => {
        const errMsg = (error as any)?.errMsg || "网络错误"
        if (showError) {
          uni.showToast({ title: "网络错误，请稍后重试", icon: "none", duration: 2000 })
        }
        reject(new Error(errMsg))
      },
    })
  })
}

// ==================== 错误处理 ====================

/** 后端错误消息 -> 用户友好提示映射 */
const ERROR_MESSAGES: Record<string, string> = {
  "duplicate key": "该用户名已被注册",
  "unique constraint": "数据已存在，请勿重复操作",
  "violates foreign key": "关联数据不存在",
  "null value in column": "缺少必要参数",
}

/** 将后端原始错误消息转为用户友好提示 */
function sanitizeErrorMessage(message: string): string {
  for (const [pattern, friendly] of Object.entries(ERROR_MESSAGES)) {
    if (message.includes(pattern)) {
      return friendly
    }
  }
  // 保留原始消息，但过滤掉 SQL 详情（括号内的 SQLSTATE）
  return message.replace(/\(SQLSTATE [A-Z0-9]+\)/g, "").trim()
}

function handleError(error: unknown, showError: boolean = true) {
  const message = error instanceof Error ? error.message : "网络错误"
  const friendlyMessage = sanitizeErrorMessage(message)

  if (showError) {
    uni.showToast({
      title: friendlyMessage,
      icon: "none",
      duration: 2000,
    })
  }

  // Token 过期，清除 token（不自动跳转，由 App.vue 处理）
  if (
    message.includes("token") ||
    message.includes("未登录") ||
    message.includes("认证")
  ) {
    tokenManager.remove()
  }
}

// ==================== 工具函数 ====================

function delay(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms))
}

// ==================== 便捷方法 ====================

export const http = {
  get: <T>(
    url: string,
    params?: Record<string, any>,
    config?: Partial<RequestConfig>,
  ) => request<T>({ url, method: "GET", params, ...config }),

  post: <T>(
    url: string,
    data?: Record<string, any>,
    config?: Partial<RequestConfig>,
  ) => request<T>({ url, method: "POST", data, ...config }),

  put: <T>(
    url: string,
    data?: Record<string, any>,
    config?: Partial<RequestConfig>,
  ) => request<T>({ url, method: "PUT", data, ...config }),

  delete: <T>(
    url: string,
    data?: Record<string, any>,
    config?: Partial<RequestConfig>,
  ) => request<T>({ url, method: "DELETE", data, ...config }),
}
