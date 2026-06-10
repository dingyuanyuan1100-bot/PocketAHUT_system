import { http } from "./request";
import type {
  DormTaskInfo,
  DormBindingRequest,
  DormBindingResponse,
} from "./types";

export const dormApi = {
  /** 获取宿舍任务信息 */
  getTask: () => http.get<DormTaskInfo>("/dorm/task"),

  /** 执行宿舍签到 */
  sign: () => http.post<string>("/dorm/sign"),

  // ========== 宿舍绑定（电费查询） ==========

  /** 绑定宿舍 */
  bindDorm: (data: DormBindingRequest) =>
    http.post<DormBindingResponse>("/dorm/bind", data),

  /** 获取宿舍绑定 */
  getBinding: () => http.get<DormBindingResponse>("/dorm/binding"),

  /** 删除宿舍绑定 */
  deleteBinding: () => http.delete<void>("/dorm/binding"),
};
