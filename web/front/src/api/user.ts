import { http } from "./request";
import type {
  LoginRequest,
  LoginResponse,
  RegisterRequest,
  UserVO,
  BindRequest,
  UnbindRequest,
  DormBindResponse,
  SysBindItem,
  WeChatLoginRequest,
  WeChatLoginResponse,
} from "./types";

export const userApi = {
  /** 用户登录 */
  login: (data: LoginRequest) => http.post<LoginResponse>("/user/login", data),

  /** 向邮箱发送注册验证码 */
  sendRegisterVerificationCode: (data: { email: string }) =>
    http.post<string>("/auth/email-verification-codes", data),

  /** 微信登录 */
  wechatLogin: (data: WeChatLoginRequest) =>
    http.post<WeChatLoginResponse>("/user/wechat/login", data),

  /** 绑定微信 */
  wechatBind: (data: WeChatLoginRequest) =>
    http.post<string>("/user/wechat/bind", data),

  /** 用户注册 */
  register: (data: RegisterRequest) =>
    http.post<UserVO>("/user/register", data),

  /** 用户登出 */
  logout: () => http.post<string>("/user/logout"),

  /** 获取用户信息 */
  getInfo: () => http.get<UserVO>("/user/info"),

  /** 绑定系统 */
  bindSystem: (data: BindRequest) =>
    http.post<DormBindResponse>("/user/sys/bind", data),

  /** 解绑系统 */
  unbindSystem: (data: UnbindRequest) =>
    http.post<string>("/user/sys/unbind", data),

  /** 获取系统列表 */
  getSystemList: () => http.get<SysBindItem[]>("/user/sys/list"),

  /** 获取系统状态 */
  getSystemStatus: (sysCode: string) =>
    http.get<string>("/user/sys/status", { sys_code: sysCode }),

  /** 更新用户资料（QQ号、用户名） */
  updateProfile: (data: { qq_number?: string; username?: string }) =>
    http.put<UserVO>("/user/profile", data),

  /** 修改密码 */
  changePassword: (data: { old_password?: string; new_password: string }) =>
    http.put<string>("/user/password", data),
};
