import type { ApiResponse } from "./types";
import { API_BASE_URL } from "@/config";

// API 基础配置
const BASE_URL = API_BASE_URL;

// 导出基础 URL 供其他模块使用
export function getBaseURL() {
  return BASE_URL
}

// 请求配置
export interface RequestConfig {
  url: string;
  method?: "GET" | "POST" | "PUT" | "DELETE";
  data?: Record<string, any>;
  params?: Record<string, any>;
  header?: Record<string, string>;
  showLoading?: boolean;
  showError?: boolean;
}

// Token 管理
const TOKEN_KEY = "campus_token";

export const tokenManager = {
  get: (): string | null => {
    return uni.getStorageSync(TOKEN_KEY) || null;
  },
  set: (token: string) => {
    uni.setStorageSync(TOKEN_KEY, token);
  },
  remove: () => {
    uni.removeStorageSync(TOKEN_KEY);
  },
};

// 请求拦截器
function requestInterceptor(config: RequestConfig): RequestConfig {
  const token = tokenManager.get();
  if (token) {
    config.header = {
      ...config.header,
      Authorization: `Bearer ${token}`,
    };
  }
  return config;
}

// 响应拦截器
function responseInterceptor<T>(
  response: UniApp.RequestSuccessCallbackResult,
): ApiResponse<T> {
  const data = response.data as ApiResponse<T>;

  // 业务状态码判断
  if (data.code !== 200) {
    throw new Error(data.message || "请求失败");
  }

  return data;
}

// 错误处理
function handleError(error: unknown, showError: boolean = true) {
  const message = error instanceof Error ? error.message : "网络错误";

  if (showError) {
    uni.showToast({
      title: message,
      icon: "none",
      duration: 2000,
    });
  }

  // Token 过期，清除 token（不自动跳转，由 App.vue 处理）
  if (
    message.includes("token") ||
    message.includes("未登录") ||
    message.includes("认证")
  ) {
    tokenManager.remove();
  }

  throw error;
}

// 核心请求方法
export function request<T>(config: RequestConfig): Promise<T> {
  const {
    url,
    method = "GET",
    data,
    params,
    header,
    showLoading = false,
    showError = true,
  } = config;

  // 请求拦截
  const processedConfig = requestInterceptor(config);

  // 处理 GET 参数
  let requestUrl = BASE_URL + url;
  if (method === "GET" && params) {
    const queryString = Object.entries(params)
      .filter(([, value]) => value !== undefined && value !== null)
      .map(
        ([key, value]) =>
          `${encodeURIComponent(key)}=${encodeURIComponent(String(value))}`,
      )
      .join("&");
    if (queryString) {
      requestUrl += `?${queryString}`;
    }
  }

  // 显示加载
  if (showLoading) {
    uni.showLoading({ title: "加载中...", mask: true });
  }

  return new Promise((resolve, reject) => {
    uni.request({
      url: requestUrl,
      method,
      data: method === "GET" ? undefined : data,
      header: {
        "Content-Type": "application/json",
        ...processedConfig.header,
      },
      timeout: 10000, // 10秒超时
      success: (res) => {
        try {
          const result = responseInterceptor<T>(res);
          resolve(result.data);
        } catch (error) {
          if (showError) {
            const message = error instanceof Error ? error.message : "请求失败";
            uni.showToast({ title: message, icon: "none", duration: 2000 });
          }
          reject(error);
        }
      },
      fail: (error) => {
        if (showError) {
          uni.showToast({ title: "网络错误", icon: "none", duration: 2000 });
        }
        reject(error);
      },
      complete: () => {
        if (showLoading) {
          uni.hideLoading();
        }
      },
    });
  });
}

// 便捷方法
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
};
