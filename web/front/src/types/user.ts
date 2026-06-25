// 用户模块类型定义

/** 应用版本信息 */
export interface AppVersion {
  version: string
  buildNumber?: number
}

/** 核心功能项 */
export interface FeatureItem {
  name: string
  icon: string
}
