/* eslint-disable */
/* tslint:disable */
// @ts-nocheck
/*
 * ---------------------------------------------------------------
 * ## THIS FILE WAS GENERATED VIA SWAGGER-TYPESCRIPT-API        ##
 * ##                                                           ##
 * ## AUTHOR: acacode                                           ##
 * ## SOURCE: https://github.com/acacode/swagger-typescript-api ##
 * ---------------------------------------------------------------
 */

export interface CommonResponse {
  /** 业务状态码 */
  code?: number;
  /** 返回数据 */
  data?: any;
  /** 提示信息 */
  message?: string;
}

export interface TypesBindRequest {
  account: string;
  password: string;
  sys_code: string;
}

export interface TypesCheckBindStatusRequest {
  sys_code: string;
}

export interface TypesClassroomRow {
  JSMC?: string;
  ZWS?: string;
}

export interface TypesDormBindResponse {
  bind_time?: number;
  nick_name?: string;
  sys_code?: string;
  username?: string;
}

export interface TypesDormBindingRequest {
  /** 楼栋ID */
  ld_id: string;
  /** 房间号（3位数字） */
  room_no: string;
  /** 校区代码 */
  xiaoqu: string;
}

export interface TypesDormBindingResponse {
  /** 楼栋ID */
  ld_id?: string;
  /** 房间号 */
  room_no?: string;
  /** 校区代码 */
  xiaoqu?: string;
}

export interface TypesDormBuildingItem {
  /** 楼栋ID */
  id?: string;
  /** 楼栋名称 */
  name?: string;
}

export interface TypesDormTaskInfo {
  /** 床位ID */
  bedId?: string;
  /** 楼栋ID */
  dormId?: string;
  /** 楼栋名称 */
  dormName?: string;
  /** 楼栋编号 */
  dormNo?: string;
  /** 纬度 */
  locationLat?: string;
  /** 经度 */
  locationLng?: string;
  /** 房间ID */
  roomId?: string;
  /** 房间号 */
  roomNo?: string;
  /** 用户ID */
  userId?: string;
}

export interface TypesElectricityBalanceResult {
  /** 空调剩余电量（度） */
  air_remain_amp?: number;
  /** 房间剩余电量（度） */
  room_remain_amp?: number;
}

export interface TypesJwxtClassScheduleResponse {
  /** 教室 */
  class_room?: string;
  /** 课程名称 */
  course_name?: string;
  /** 节次（第1,2节 / 第3,4节...） */
  section?: string;
  /** 教师 */
  teacher?: string;
  /** 周次 */
  week_range?: string;
  /** 星期 */
  weekday?: string;
}

export interface TypesJwxtCourseItem {
  /** 上课地点 */
  class_room?: string;
  /** 课程名称 */
  course_name?: string;
  /** 星期（1=星期一 ... 7=星期日） */
  day_of_week?: number;
  /** 节次（第1,2节 / 第3,4节...） */
  section?: string;
}

export interface TypesJwxtExamScheduleResponse {
  /** 课程名称 */
  course_name?: string;
  /** 考场 */
  exam_room?: string;
  /** 考试时间 */
  exam_time?: string;
  /** 座位号 */
  seat_num?: string;
  /** 授课教师 */
  teacher?: string;
}

export interface TypesJwxtGradeDetailResponse {
  /** 期末成绩比例 */
  final_exam_ratio?: string;
  /** 期末成绩 */
  final_exam_score?: string;
  /** 实验成绩比例 */
  lab_ratio?: string;
  /** 实验成绩 */
  lab_score?: string;
  /** 平时成绩比例 */
  regular_ratio?: string;
  /** 平时成绩 */
  regular_score?: string;
  /** 总成绩 */
  total_score?: string;
}

export interface TypesJwxtGradeResponse {
  /** 成绩记录ID */
  cj0708id?: string;
  /** 成绩明细链接参数（从成绩列的 <a> 链接中提取） */
  jx0404id?: string;
  /** 课程属性 */
  course_attr?: string;
  /** 课程名称 */
  course_name?: string;
  /** 课程性质 */
  course_nature?: string;
  /** 学分 */
  credit?: string;
  /** 绩点 */
  gpa?: string;
  /** 成绩 */
  score?: string;
  /** 成绩标识 */
  score_tag?: string;
  /** 序号 */
  serial_number?: string;
  /** 总学时 */
  total_hours?: string;
  /** 总成绩（与 score 相同） */
  zcj?: string;
}

export interface TypesLaundryDeviceResult {
  items?: TypesLaundryDeviceVO[];
  total?: number;
}

export interface TypesLaundryDeviceVO {
  finishTime?: any;
  name?: string;
  state?: number;
}

export interface TypesLoginRequest {
  password: string;
  username: string;
}

export interface TypesLoginResponse {
  token?: string;
  user_info?: TypesUserVO;
}

export interface TypesRegisterRequest {
  /**
   * @minLength 6
   * @maxLength 20
   */
  password: string;
  /**
   * @minLength 3
   * @maxLength 20
   */
  username: string;
}

export interface TypesUnbindRequest {
  sys_code: string;
}

export interface TypesUpdateProfileRequest {
  qq_number?: string;
}

export interface TypesUserVO {
  created_at?: number;
  id?: number;
  last_login_at?: number;
  qq_number?: string;
  student_id?: string;
  username?: string;
  wechat_id?: string;
}

export interface TypesWeChatLoginRequest {
  code: string;
}

export interface TypesWeChatLoginResponse {
  is_new?: boolean;
  token?: string;
  user_info?: TypesUserVO;
}
