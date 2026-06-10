import { http } from './request'
import type { 
  JwxtClassSchedule, 
  JwxtExamSchedule, 
  JwxtGrade,
  JwxtCourseParams,
  JwxtExamParams,
  JwxtGradesParams
} from './types'

export const jwxtApi = {
  /** 查询课程表 */
  getCourse: (params?: JwxtCourseParams) => 
    http.get<JwxtClassSchedule[]>('/jwxt/course', params),
  
  /** 查询考试安排 */
  getExam: (params?: JwxtExamParams) => 
    http.get<JwxtExamSchedule[]>('/jwxt/exam', params),
  
  /** 查询成绩 */
  getGrades: (params?: JwxtGradesParams) => 
    http.get<JwxtGrade[]>('/jwxt/grades', params)
}