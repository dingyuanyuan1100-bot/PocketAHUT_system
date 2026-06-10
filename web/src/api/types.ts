// 基础响应结构
export interface ApiResponse<T = unknown> {
  code: number
  message: string
  data: T
}

// ==================== 用户相关 ====================

export interface LoginRequest {
  username: string
  password: string
}

export interface RegisterRequest {
  username: string
  password: string
}

export interface UserVO {
  id: number
  username: string
  student_id: string
  wechat_id: string
  created_at: number
  last_login_at: number
}

export interface LoginResponse {
  token: string
  user_info: UserVO
}

export interface WeChatLoginRequest {
  code: string
}

export interface WeChatLoginResponse {
  token: string
  user_info: UserVO
  is_new: boolean
}

export interface BindRequest {
  sys_code: string
  account: string
  password: string
}

export interface UnbindRequest {
  sys_code: string
}

export interface CheckBindStatusRequest {
  sys_code: string
}

export interface DormBindResponse {
  sys_code: string
  username: string
  nick_name: string
  bind_time: number
}

// ==================== 宿舍相关 ====================

export interface DormTaskInfo {
  userId: string
  dormId: string
  dormNo: string
  dormName: string
  roomId: string
  roomNo: string
  bedId: string
  locationLat: string
  locationLng: string
}

// ==================== 电费相关 ====================

export interface ElectricityBalanceResult {
  air_remain_amp: number
  room_remain_amp: number
}

export interface ElectricityBalanceParams {
  xiaoqu: string
  ld_Name: string
  ld_Id: string
  Room_No: string
}

// ==================== 教务相关 ====================

export interface JwxtClassSchedule {
  course_name: string
  teacher: string
  class_room: string
  week_range: string
  weekday: string
  section: string
}

export interface JwxtExamSchedule {
  serial_num: string
  course_code: string
  course_name: string
  teacher: string
  campus: string
  exam_time: string
  exam_session: string
  exam_campus: string
  exam_room: string
  seat_num: string
}

export interface JwxtGrade {
  serial_number: string
  term: string
  course_code: string
  course_name: string
  course_nature: string
  course_attr: string
  credit: string
  total_hours: string
  exam_method: string
  exam_type: string
  score: string
  gpa: string
  score_tag: string
  elective_type: string
  group_name: string
  retake_term: string
}

export interface JwxtCourseParams {
  semester?: string
}

export interface JwxtExamParams {
  semester?: string
}

export interface JwxtGradesParams {
  semester?: string
  course?: string
  type?: string
}