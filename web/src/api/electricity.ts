import { http } from './request'
import type { ElectricityBalanceResult, ElectricityBalanceParams } from './types'

export const electricityApi = {
  /** 查询电费余额 */
  getBalance: (params: ElectricityBalanceParams) => 
    http.get<ElectricityBalanceResult>('/electricity/balance', params)
}