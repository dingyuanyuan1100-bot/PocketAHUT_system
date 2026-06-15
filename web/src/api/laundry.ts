import { http, type RequestConfig } from './request'

export interface LaundryDeviceVO {
  name: string
  state: number
  finishTime: string | null
}

export interface LaundryDeviceResult {
  total: number
  items: LaundryDeviceVO[]
}

export const laundryApi = {
  /** 查询洗衣机状态 */
  getStatus: (config?: Partial<RequestConfig>) =>
    http.get<LaundryDeviceResult>('/laundry', undefined, config),
}
