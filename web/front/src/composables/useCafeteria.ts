import { ref, computed } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { cafeteriaApi, voteApi } from '@/api/cafeteria'
import { http } from '@/api/request'
import type { DishVO, RankingVO, VoteTaskVO } from '@/api/cafeteria'
import type { WindowVO, CompareStats, SelectOption, DishesTab, DotConfig } from '@/types/cafeteria'

// ============ 常量 ============

const COMPARE_PAGE_SIZE = 20

/** 食堂名称映射 */
const cafeNameMap: Record<number, string> = {
  1: '一食堂', 2: '二食堂', 3: '三食堂', 4: '四食堂',
  6: '六食堂', 7: '七食堂',
  81: '八食堂一楼', 82: '八食堂二楼',
  91: '九食堂一楼', 92: '九食堂二楼',
  10: '东苑',
  111: '西苑一楼', 112: '西苑二楼',
  12: '风味食堂',
}

/** 校区 → 食堂列表 */
const campusCafeterias: Record<number, SelectOption[]> = {
  1: [
    { value: 1, label: '一食堂' }, { value: 2, label: '二食堂' },
    { value: 3, label: '三食堂' }, { value: 4, label: '四食堂' },
  ],
  2: [
    { value: 6, label: '六食堂' }, { value: 7, label: '七食堂' },
    { value: 81, label: '八食堂一楼' }, { value: 82, label: '八食堂二楼' },
    { value: 91, label: '九食堂一楼' }, { value: 92, label: '九食堂二楼' },
    { value: 10, label: '东苑' },
    { value: 111, label: '西苑一楼' }, { value: 112, label: '西苑二楼' },
    { value: 12, label: '风味食堂' },
  ],
}

const campusOptions: SelectOption[] = [
  { value: 0, label: '全部校区' },
  { value: 1, label: '本部' },
  { value: 2, label: '东区' },
]

/** 排序选项（常量，可直接在模板使用） */
const sortOptions: SelectOption<string>[] = [
  { value: 'asc', label: '价格↑' },
  { value: 'desc', label: '价格↓' },
]

/**
 * 评分圆点配置
 * 索引 0-8 → score_left（从小到大排列，适配手机屏幕）
 */
const voteDots: DotConfig[] = [
  { size: 36, type: 'a' },   // score_left: 10
  { size: 32, type: 'a' },   // score_left: 9
  { size: 28, type: 'a' },   // score_left: 8
  { size: 24, type: 'a' },   // score_left: 7
  { size: 18, type: 'mid' }, // score_left: 5
  { size: 24, type: 'b' },   // score_left: 3
  { size: 28, type: 'b' },   // score_left: 2
  { size: 32, type: 'b' },   // score_left: 1
  { size: 36, type: 'b' },   // score_left: 0
]

/** 评分圆点对应的 left 分数 */
const voteDotScores = [10, 9, 8, 7, 5, 3, 2, 1, 0]

// ============ 组合式函数 ============

export function useCafeteria() {
  // ===== 筛选状态 =====
  const activeTab = ref<DishesTab>('dishes')
  const activeCampus = ref(0)
  const campusLabel = ref('全部校区')
  const activeCafe = ref(0)
  const cafeLabel = ref('全部食堂')
  const cafeterias = ref<SelectOption[]>([{ value: 0, label: '全部食堂' }])

  // ===== 菜谱 Tab 状态 =====
  const windows = ref<WindowVO[]>([])
  const activeWindow = ref(0)
  const dishes = ref<DishVO[]>([])
  const loading = ref(false)
  const dishPage = ref(1)
  const dishTotal = ref(0)
  const dishLoadingMore = ref(false)

  // ===== 比价 Tab 状态 =====
  const catList = ref<SelectOption[]>([{ value: 0, label: '选择分类' }])
  const catLabel = ref('选择分类')
  const compareKeyword = ref('')
  const sortValue = ref('asc')
  const compareList = ref<DishVO[]>([])
  const compareStats = ref<CompareStats | null>(null)
  const compareLoading = ref(false)
  const compareLoadingMore = ref(false)
  const comparePage = ref(1)
  const compareTotal = ref(0)

  // ===== 排行 Tab 状态 =====
  const rankings = ref<RankingVO[]>([])
  const rankLoading = ref(false)

  // ===== 打分状态 =====
  const voteTaskList = ref<VoteTaskVO[]>([])
  const voteIdx = ref(0)
  const voteSelected = ref(-1)
  const submitting = ref(false)
  const voteDone = ref(false)
  const showFeedback = ref(false)

  // ===== 计算属性 =====
  const sortDisplayLabel = computed(
    () => sortOptions.find(s => s.value === sortValue.value)?.label || '价格↑',
  )
  const currentTask = computed(() => voteTaskList.value[voteIdx.value])
  const isLast = computed(() => voteIdx.value >= voteTaskList.value.length - 1)

  // ===== 校区/食堂筛选 =====

  /** 根据当前校区更新食堂列表 */
  function updateCafeterias() {
    const list: SelectOption[] = [{ value: 0, label: '全部食堂' }]
    if (activeCampus.value === 0) {
      ;[...(campusCafeterias[1] || []), ...(campusCafeterias[2] || [])].forEach(c => list.push(c))
    } else {
      ;(campusCafeterias[activeCampus.value] || []).forEach(c => list.push(c))
    }
    cafeterias.value = list
  }

  /**
   * 显示窗口名（当选择全部食堂时，窗口名含食堂前缀，需要截取显示）
   */
  function displayName(w: WindowVO): string {
    if (activeCafe.value === 0) return w.name
    const prefix = cafeNameMap[activeCafe.value]
    if (prefix && w.name.startsWith(prefix + '·')) {
      return w.name.slice(prefix.length + 1)
    }
    return w.name
  }

  function onCampus(e: { detail: { value: number } }) {
    const idx = e.detail.value
    campusLabel.value = campusOptions[idx].label
    activeCampus.value = campusOptions[idx].value
    activeCafe.value = 0
    cafeLabel.value = '全部食堂'
    activeWindow.value = 0
    updateCafeterias()
    refreshCurrent()
    if (activeTab.value === 'compare') doCompare()
  }

  function onCafe(e: { detail: { value: number } }) {
    const idx = e.detail.value
    const item = cafeterias.value[idx] || cafeterias.value[0]
    cafeLabel.value = item.label
    activeCafe.value = item.value
    activeWindow.value = 0
    refreshCurrent()
    if (activeTab.value === 'compare') doCompare()
  }

  // ===== Tab 切换 =====

  function switchTab(tab: DishesTab) {
    activeTab.value = tab
    if (tab === 'rank') loadVoteTasks()
    if (tab === 'compare') {
      loadCompareCategories()
      doCompare()
    }
    refreshCurrent()
  }

  function switchWindow(id: number) {
    activeWindow.value = id
    loadDishes()
  }

  // ===== 菜谱 =====

  async function loadWindows() {
    if (activeCafe.value === 0) {
      windows.value = []
      return
    }
    try {
      const params: Record<string, number> = {}
      if (activeCampus.value > 0) params.campus_id = activeCampus.value
      if (activeCafe.value > 0) params.cafeteria_id = activeCafe.value
      const res = await cafeteriaApi.getWindows(Object.keys(params).length > 0 ? params : undefined)
      windows.value = (res.rows || []).map((w: { id: number; cafeteria_id?: number; name: string }) => ({
        id: w.id,
        cafeteria_id: w.cafeteria_id ?? activeCafe.value,
        name: w.name,
      }))
    } catch {
      // 静默失败，保持上次数据
    }
  }

  async function loadDishes() {
    if (activeCafe.value === 0) {
      dishes.value = []
      loading.value = false
      return
    }
    loading.value = true
    dishPage.value = 1
    try {
      const params: Record<string, number> = { page: 1, size: 20 }
      if (activeCampus.value > 0) params.campus_id = activeCampus.value
      if (activeCafe.value > 0) params.cafeteria_id = activeCafe.value
      if (activeWindow.value > 0) params.window_id = activeWindow.value
      const res = await cafeteriaApi.getDishes(params)
      dishes.value = res.rows
      dishTotal.value = res.total
    } finally {
      loading.value = false
    }
  }

  async function onDishScrollBottom() {
    if (dishLoadingMore.value || dishes.value.length >= dishTotal.value) return
    dishLoadingMore.value = true
    const nextPage = dishPage.value + 1
    try {
      const params: Record<string, number> = { page: nextPage, size: 20 }
      if (activeCampus.value > 0) params.campus_id = activeCampus.value
      if (activeCafe.value > 0) params.cafeteria_id = activeCafe.value
      if (activeWindow.value > 0) params.window_id = activeWindow.value
      const res = await cafeteriaApi.getDishes(params)
      dishes.value.push(...res.rows)
      dishPage.value = nextPage
      dishTotal.value = res.total
    } catch {
      dishPage.value--
    } finally {
      dishLoadingMore.value = false
    }
  }

  /** 根据当前 Tab 刷新数据 */
  async function refreshCurrent() {
    if (activeTab.value === 'dishes') {
      await loadWindows()
      if (windows.value.length > 0) {
        activeWindow.value = windows.value[0].id
      } else {
        activeWindow.value = 0
      }
      await loadDishes()
    } else if (activeTab.value === 'compare') {
      // 分类已由 switchTab 加载
    } else {
      await loadRankings()
    }
  }

  // ===== 比价 =====

  async function loadCompareCategories() {
    try {
      const cats = await cafeteriaApi.getCategories()
      catList.value = [
        { value: 0, label: '选择分类' },
        ...cats.map(c => ({ value: c.id, label: c.name })),
      ]
    } catch {
      // 静默失败
    }
  }

  function onCompareCat(e: { detail: { value: number } }) {
    const idx = e.detail.value
    catLabel.value = catList.value[idx].label
    doCompare()
  }

  function onCompareSort(e: { detail: { value: number } }) {
    const idx = e.detail.value
    sortValue.value = sortOptions[idx].value
    if (catLabel.value !== '选择分类') doCompare()
  }

  async function doCompare() {
    compareLoading.value = true
    comparePage.value = 1
    compareList.value = []
    compareStats.value = null
    try {
      const params: Record<string, number | string> = {
        page: 1,
        size: COMPARE_PAGE_SIZE,
        category_id: catList.value.find(c => c.label === catLabel.value)?.value || 0,
        sort: sortValue.value,
      }
      if (activeCampus.value > 0) params.campus_id = activeCampus.value
      if (activeCafe.value > 0) params.cafeteria_id = activeCafe.value
      if (compareKeyword.value) params.keyword = compareKeyword.value
      const res = await cafeteriaApi.compare(params)
      compareList.value = res.items
      compareTotal.value = res.total
      compareStats.value = res.stats
    } finally {
      compareLoading.value = false
    }
  }

  async function loadMoreCompare() {
    if (compareLoadingMore.value || compareList.value.length >= compareTotal.value) return
    compareLoadingMore.value = true
    const nextPage = comparePage.value + 1
    try {
      const params: Record<string, number | string> = {
        page: nextPage,
        size: COMPARE_PAGE_SIZE,
        category_id: catList.value.find(c => c.label === catLabel.value)?.value || 0,
        sort: sortValue.value,
      }
      if (activeCampus.value > 0) params.campus_id = activeCampus.value
      if (activeCafe.value > 0) params.cafeteria_id = activeCafe.value
      if (compareKeyword.value) params.keyword = compareKeyword.value
      const res = await cafeteriaApi.compare(params)
      compareList.value.push(...res.items)
      comparePage.value = nextPage
      compareTotal.value = res.total
    } finally {
      compareLoadingMore.value = false
    }
  }

  // ===== 排行 =====

  async function loadRankings() {
    rankLoading.value = true
    try {
      const params: Record<string, number> = { page: 1, size: 50 }
      if (activeCampus.value > 0) params.campus_id = activeCampus.value
      if (activeCafe.value > 0) params.cafeteria_id = activeCafe.value
      rankings.value = (await voteApi.getRankings(params)).rows
    } finally {
      rankLoading.value = false
    }
  }

  /**
   * 排行序号样式类
   */
  function rankClass(rank: number): string {
    if (rank === 1) return 'gold'
    if (rank === 2) return 'silver'
    if (rank === 3) return 'bronze'
    return 'normal'
  }

  // ===== 打分 =====

  async function loadVoteTasks() {
    try {
      const tasks = await voteApi.getTasks()
      const pending = tasks.filter(t => t.status !== 1)
      if (pending.length === 0) {
        voteDone.value = true
        return
      }
      voteDone.value = false
      voteTaskList.value = pending
      voteIdx.value = 0
      voteSelected.value = -1
    } catch {
      // 静默失败
    }
  }

  async function submitOne(dotIdx: number) {
    if (submitting.value || !currentTask.value) return
    submitting.value = true
    try {
      const task = currentTask.value
      const scoreLeft = voteDotScores[dotIdx]
      await voteApi.submit({
        tasks: [{ task_id: task.id, score_left: scoreLeft, score_right: 10 - scoreLeft }],
      })
      if (isLast.value) {
        voteDone.value = true
        await loadRankings()
      } else {
        voteIdx.value++
      }
    } catch (e: any) {
      uni.showToast({ title: e.message || '提交失败', icon: 'none' })
    } finally {
      submitting.value = false
    }
  }

  function openFeedback() {
    showFeedback.value = true
  }

  // ===== 初始化 =====

  /**
   * 页面初始化（在 onShow 中调用）
   * 自动获取宿舍绑定信息以确定校区，然后加载对应数据
   */
  async function init() {
    try {
      const binding = await http.get<{ xiaoqu?: string }>('/dorm/binding', undefined, { showError: false })
      if (binding?.xiaoqu) {
        const v = binding.xiaoqu === 'OldS' ? 1 : binding.xiaoqu === 'NewS' ? 2 : 0
        if (v > 0) {
          activeCampus.value = v
          campusLabel.value = campusOptions.find(o => o.value === v)?.label || '全部校区'
        }
      }
    } catch {
      // 静默失败，使用默认值
    }
    updateCafeterias()
    if (activeTab.value === 'dishes') {
      await Promise.all([loadWindows(), loadDishes()])
    } else if (activeTab.value === 'compare') {
      await loadCompareCategories()
    } else {
      await Promise.all([loadRankings(), loadVoteTasks()])
    }
  }

  return {
    // 常量（模板中直接使用）
    campusOptions,
    sortOptions,
    voteDots,
    voteDotScores,

    // 筛选状态
    activeTab,
    activeCampus,
    campusLabel,
    activeCafe,
    cafeLabel,
    cafeterias,

    // 菜谱状态
    windows,
    activeWindow,
    dishes,
    loading,
    dishTotal,
    dishLoadingMore,

    // 比价状态
    catList,
    catLabel,
    compareKeyword,
    sortValue,
    sortDisplayLabel,
    compareList,
    compareStats,
    compareLoading,
    compareLoadingMore,
    compareTotal,

    // 排行状态
    rankings,
    rankLoading,

    // 打分状态
    voteTaskList,
    voteIdx,
    voteSelected,
    submitting,
    voteDone,
    showFeedback,
    currentTask,
    isLast,

    // 方法
    displayName,
    onCampus,
    onCafe,
    switchTab,
    switchWindow,
    onDishScrollBottom,
    loadWindows,
    loadDishes,
    loadCompareCategories,
    onCompareCat,
    onCompareSort,
    doCompare,
    loadMoreCompare,
    loadRankings,
    rankClass,
    loadVoteTasks,
    submitOne,
    openFeedback,
    init,
  }
}
