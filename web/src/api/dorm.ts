import { http } from './request'
import type { DormTaskInfo } from './types'

export const dormApi = {
  /** 获取宿舍任务信息 */
  getTask: () => 
    http.get<DormTaskInfo>('/dorm/task'),
  
  /** 执行宿舍签到 */
  sign: () => 
    http.post<string>('/dorm/sign')
}