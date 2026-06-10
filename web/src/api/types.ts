/**
 * API 类型定义
 *
 * 后端定义的类型自动从 Swagger 生成，位于 ./generated/data-contracts.ts
 * 此文件只保留前端独有的辅助类型（如查询参数）。
 */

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
  TypesRegisterRequest as RegisterRequest,
  TypesUnbindRequest as UnbindRequest,
  TypesUserVO as UserVO,
  TypesWeChatLoginRequest as WeChatLoginRequest,
  TypesWeChatLoginResponse as WeChatLoginResponse,
} from "./generated/data-contracts";

// ==================== 请求/响应辅助类型 ====================

/** 统一响应结构（request.ts 响应拦截器使用） */
export interface ApiResponse<T = unknown> {
  code: number;
  message: string;
  data: T;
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
