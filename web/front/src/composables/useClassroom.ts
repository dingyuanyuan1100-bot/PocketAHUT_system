import { ref, reactive, computed } from 'vue'
import { classroomApi } from '@/api/classroom'
import type { ClassroomRow } from '@/api/classroom'

/** 校区楼栋配置 */
const campuses = [
  { name: '佳山校区', buildings: ['教一', '教二', '教三'] },
  {
    name: '秀山校区',
    buildings: ['东教一南', '东教一北', '东教一阶', '东教A', '东教C', '东教D'],
  },
]

/** 节次时段选项 */
const timeSlots = [
  { label: '上午 (1-4节)', value: '1-4' },
  { label: '下午 (5-8节)', value: '5-8' },
  { label: '晚上 (9-11节)', value: '9-11' },
  { label: '全天 (1-11节)', value: '1-11' },
  { label: '1-2节', value: '1-2' },
  { label: '3-4节', value: '3-4' },
  { label: '5-6节', value: '5-6' },
  { label: '7-8节', value: '7-8' },
]

/** 获取今日日期 YYYY-MM-DD */
function today(): string {
  const d = new Date()
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

/** 从教室名提取楼层号（取第一组数字的首位） */
function parseFloor(jsmc: string): number {
  const m = jsmc.match(/\d+/)
  if (!m) return 0
  return parseInt(m[0][0], 10) || 0
}

export interface FloorGroup {
  floor: number
  items: ClassroomRow[]
}

export function useClassroom() {
  const form = reactive({
    campus: '',
    building: '',
    date: today(),
    timeLabel: '',
    timeValue: '',
    zws: '',
  })

  const loading = ref(false)
  const queried = ref(false)
  const list = ref<ClassroomRow[]>([])
  const collapsedFloors = reactive(new Set<number>())

  // ===== 楼层分组 =====
  const floorGroups = computed<FloorGroup[]>(() => {
    const map = new Map<number, ClassroomRow[]>()
    for (const item of list.value) {
      const f = parseFloor(item.JSMC ?? '')
      if (!map.has(f)) map.set(f, [])
      map.get(f)!.push(item)
    }
    return [...map.entries()]
      .sort((a, b) => a[0] - b[0])
      .map(([floor, items]) => ({ floor, items }))
  })

  function toggleFloor(floor: number) {
    if (collapsedFloors.has(floor)) {
      collapsedFloors.delete(floor)
    } else {
      collapsedFloors.add(floor)
    }
  }

  function floorOpen(floor: number): boolean {
    return !collapsedFloors.has(floor)
  }

  // ===== 弹出选择 =====
  const popupType = ref('')
  const popupTitle = ref('')
  const popupItems = ref<string[]>([])

  function showPopup(type: string) {
    if (type === 'campus') {
      popupTitle.value = '选择校区'
      popupItems.value = campuses.map(c => c.name)
      popupType.value = 'campus'
    } else if (type === 'building') {
      if (!form.campus) {
        uni.showToast({ title: '请先选择校区', icon: 'none' })
        return
      }
      const c = campuses.find(c => c.name === form.campus)
      popupTitle.value = '选择楼栋'
      popupItems.value = c ? c.buildings : []
      popupType.value = 'building'
    } else if (type === 'time') {
      popupTitle.value = '选择节次'
      popupItems.value = timeSlots.map(t => t.label)
      popupType.value = 'time'
    }
  }

  function closePopup() {
    popupType.value = ''
  }

  function popupActive(item: string): boolean {
    if (popupType.value === 'campus') return form.campus === item
    if (popupType.value === 'building') return form.building === item
    if (popupType.value === 'time') return form.timeLabel === item
    return false
  }

  function pickItem(item: string) {
    if (popupType.value === 'campus') {
      form.campus = item
      form.building = ''
    } else if (popupType.value === 'building') {
      form.building = item
    } else if (popupType.value === 'time') {
      const t = timeSlots.find(t => t.label === item)
      if (t) {
        form.timeLabel = t.label
        form.timeValue = t.value
      }
    }
    popupType.value = ''
  }

  function onDate(e: { detail: { value: string } }) {
    form.date = e.detail.value
  }

  // ===== 查询 =====
  async function doQuery() {
    if (!form.campus) {
      uni.showToast({ title: '请选择校区', icon: 'none' })
      return
    }
    if (!form.building) {
      uni.showToast({ title: '请选择楼栋', icon: 'none' })
      return
    }
    if (!form.timeValue) {
      uni.showToast({ title: '请选择节次', icon: 'none' })
      return
    }

    loading.value = true
    queried.value = true
    try {
      list.value = (await classroomApi.getFree({
        XQMC: form.campus,
        LHMC: form.building,
        queryDate: form.date,
        timeSlot: form.timeValue,
        ...(form.zws ? { ZWS: parseInt(form.zws, 10) } : {}),
      })) || []

      // 折叠除最低楼层外的所有楼层
      collapsedFloors.clear()
      const floorNums = new Set<number>()
      for (const item of list.value) {
        floorNums.add(parseFloor(item.JSMC ?? ''))
      }
      const sortedFloors = [...floorNums].sort((a, b) => a - b)
      for (let i = 1; i < sortedFloors.length; i++) {
        collapsedFloors.add(sortedFloors[i])
      }
    } catch {
      list.value = []
    } finally {
      loading.value = false
    }
  }

  /** 下拉刷新（仅已查询过时有效） */
  function onPullRefresh() {
    if (queried.value) doQuery()
  }

  return {
    // 常量
    campuses,
    timeSlots,

    // 表单
    form,

    // 查询状态
    loading,
    queried,
    list,
    collapsedFloors,
    floorGroups,

    // 弹出选择
    popupType,
    popupTitle,
    popupItems,

    // 方法
    toggleFloor,
    floorOpen,
    showPopup,
    closePopup,
    popupActive,
    pickItem,
    onDate,
    doQuery,
    onPullRefresh,
  }
}
