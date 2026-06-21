import { http } from './request'

/** 空教室查询结果 */
export interface ClassroomRow {
  ZWS: string
  JSMC: string
}

export const classroomApi = {
  /** 查询空教室 */
  getFree: (params: {
    XQMC: string
    LHMC: string
    queryDate: string
    timeSlot?: string
    session?: string
    ZWS?: number
  }) => http.get<ClassroomRow[]>('/classroom/free', params, { showLoading: true }),
}
