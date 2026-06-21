import { http, type RequestConfig } from "./request";
import type { ElectricityBalanceResult, DormBuildingItem } from "./types";

export const electricityApi = {
  /** 获取楼栋列表 */
  getBuildings: (xiaoqu: string) =>
    http.get<DormBuildingItem[]>("/electricity/buildings", { xiaoqu }),

  /** 查询电费余额（根据用户绑定的宿舍） */
  getBalance: (config?: Partial<RequestConfig>) =>
    http.get<ElectricityBalanceResult>("/electricity/balance", undefined, config),
};
