/** 窗口信息 */
export interface WindowVO {
  id: number
  cafeteria_id: number
  name: string
}

/** 比价统计 */
export interface CompareStats {
  min_price: number
  max_price: number
  count: number
}

/** 通用选项 */
export interface SelectOption<T = number> {
  value: T
  label: string
}

/** 食堂 Tab 类型 */
export type DishesTab = 'dishes' | 'compare' | 'rank'

/** 评分圆点配置 */
export interface DotConfig {
  size: number
  type: 'a' | 'mid' | 'b'
}
