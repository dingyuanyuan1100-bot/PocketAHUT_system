import { http } from './request'
import type { 
  JwxtClassSchedule, 
  JwxtExamSchedule, 
  JwxtGrade,
  JwxtCourseItem,
  JwxtCourseParams,
  JwxtExamParams,
  JwxtGradesParams
} from './types'

export const jwxtApi = {
  /** 查询课程表（整学期） */
  getCourse: (params?: JwxtCourseParams) => 
    http.get<JwxtClassSchedule[]>('/jwxt/course', params),

  /** 按日期查询周课表 */
  getWeekly: (rq?: string) =>
    http.get<JwxtCourseItem[]>('/jwxt/weekly', rq ? { rq } : {}),
  
  /** 按日期查询当日课表 */
  getDaily: (rq: string) =>
    http.get<JwxtCourseItem[]>('/jwxt/daily', { rq }),
  
  /** 查询考试安排 */
  getExam: (params?: JwxtExamParams) => 
    http.get<JwxtExamSchedule[]>('/jwxt/exam', params),
  
  /** 查询成绩 */
  getGrades: (params?: JwxtGradesParams) => 
    http.get<JwxtGrade[]>('/jwxt/grades', params)
}
