import { http } from './request'

export interface LatestNotification {
  id: number
  title: string
  content: string
  created_at: string
}

export const notificationApi = {
  /** 获取最新一条已发布通知，since 为 ISO 时间戳，仅返回更新的通知 */
  getLatest: (since?: string) =>
    http.get<LatestNotification | null>('/notification/latest', since ? { since } : undefined),
}
