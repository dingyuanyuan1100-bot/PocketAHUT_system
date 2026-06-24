/**
 * API 类型定义
 *
 * 后端定义的类型自动从 Swagger 生成,位于 ./generated/data-contracts.ts
 * 此文件只保留前端独有的辅助类型(如查询参数)。
 */

import type { TypesUserVO } from "./generated/data-contracts";

// ==================== 重新导出后端生成的类型 ====================
export type {
  CommonResponse,
  TypesBindRequest as BindRequest,
  TypesCheckBindStatusRequest as CheckBindStatusRequest,
  TypesDormBindResponse as DormBindResponse,
  TypesDormBindingRequest as DormBindingRequest,
  TypesDormBindingResponse as DormBindingResponse,
  TypesDormBuildingItem as DormBuildingItem,
  TypesDormTaskInfo as DormTaskInfo,
  TypesElectricityBalanceResult as ElectricityBalanceResult,
  TypesJwxtClassScheduleResponse as JwxtClassSchedule,
  TypesJwxtExamScheduleResponse as JwxtExamSchedule,
  TypesJwxtCourseItem as JwxtCourseItem,
  TypesJwxtGradeResponse as JwxtGrade,
  TypesLoginRequest as LoginRequest,
  TypesLoginResponse as LoginResponse,
  TypesUnbindRequest as UnbindRequest,
  TypesUserVO,
  TypesWeChatLoginRequest as WeChatLoginRequest,
  TypesWeChatLoginResponse as WeChatLoginResponse,
} from "./generated/data-contracts";

// ==================== 请求/响应辅助类型 ====================

/** 统一响应结构(request.ts 响应拦截器使用) */
export interface ApiResponse<T = unknown> {
  code: number;
  message: string;
  data: T;
}

/** 修改密码响应 */
export interface ChangeVO {
  message: string;
}

/** 注册请求（后端已增加邮箱与验证码字段，覆盖生成类型） */
export interface RegisterRequest {
  username: string;
  password: string;
  email: string;
  verify_code: string;
}

/** 用户视图对象（扩展后端生成的类型，增加前端独有字段） */
export interface UserVO extends TypesUserVO {
  has_password?: boolean;
  avatar?: string;
}

// ==================== 前端独有的模型类型 ====================

/** 已绑定的系统账号（对应 /user/sys/list 返回结构） */
export interface SysBindItem {
  user_id: string
  sys_code: string
  username: string
  created_at: number
  last_login_at: number
}

// ==================== 前端独有的查询参数类型 ==================== 

export interface JwxtCourseParams {
  semester?: string;
}

export interface JwxtExamParams {
  semester?: string;
}

export interface JwxtGradesParams {
  semester?: string;
  course?: string;
  type?: string;
}

/** 成绩明细查询参数 */
export interface JwxtGradeDetailParams {
  jx0404id: string;
  cj0708id: string;
  zcj: string;
}

/** 成绩明细响应 */
export interface JwxtGradeDetail {
  final_exam_score: string;
  final_exam_ratio: string;
  lab_score: string;
  lab_ratio: string;
  regular_score: string;
  regular_ratio: string;
  total_score: string;
}
