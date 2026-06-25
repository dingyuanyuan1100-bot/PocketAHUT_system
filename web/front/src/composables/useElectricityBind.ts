import { ref, onMounted } from 'vue'
import { onUnload } from '@dcloudio/uni-app'
import { dormApi, electricityApi } from '@/api'
import type { DormBuildingItem } from '@/api/types'

/** 校区列表 */
const CAMPUS_LIST = [
  { name: '本部', code: 'OldS' },
  { name: '东区', code: 'NewS' },
]

export function useElectricityBind() {
  let navigateTimer: ReturnType<typeof setTimeout> | null = null

  onUnload(() => {
    if (navigateTimer) clearTimeout(navigateTimer)
  })

  const loading = ref(false)
  const showCampusPicker = ref(false)
  const showBuildingPicker = ref(false)
  const loadingBuildings = ref(false)

  const roomNo = ref('')
  const selectedCampus = ref<{ name: string; code: string } | null>(null)
  const selectedBuilding = ref<DormBuildingItem | null>(null)
  const buildingList = ref<DormBuildingItem[]>([])

  function selectCampus(item: { name: string; code: string }) {
    selectedCampus.value = item
    selectedBuilding.value = null
    buildingList.value = []
    showCampusPicker.value = false
  }

  async function openBuildingPicker() {
    if (!selectedCampus.value) {
      uni.showToast({ title: '请先选择校区', icon: 'none' })
      return
    }
    showBuildingPicker.value = true
    if (buildingList.value.length === 0) {
      await loadBuildings(selectedCampus.value.code)
    }
  }

  async function loadBuildings(xiaoqu: string) {
    loadingBuildings.value = true
    try {
      buildingList.value = await electricityApi.getBuildings(xiaoqu)
    } catch {
      uni.showToast({ title: '获取楼栋列表失败', icon: 'none' })
    } finally {
      loadingBuildings.value = false
    }
  }

  function selectBuilding(item: DormBuildingItem) {
    selectedBuilding.value = item
    showBuildingPicker.value = false
  }

  async function handleBind() {
    if (!selectedCampus.value) {
      uni.showToast({ title: '请选择校区', icon: 'none' })
      return
    }
    if (!selectedBuilding.value) {
      uni.showToast({ title: '请选择楼栋', icon: 'none' })
      return
    }
    if (!roomNo.value) {
      uni.showToast({ title: '请输入房间号', icon: 'none' })
      return
    }
    if (roomNo.value.length !== 3) {
      uni.showToast({ title: '房间号需为3位数字', icon: 'none' })
      return
    }

    loading.value = true
    try {
      await dormApi.bindDorm({
        xiaoqu: selectedCampus.value.code,
        ld_id: selectedBuilding.value.id!,
        room_no: roomNo.value,
      })
      uni.showToast({ title: '绑定成功', icon: 'success' })
      navigateTimer = setTimeout(() => { uni.navigateBack() }, 1000)
    } finally {
      loading.value = false
    }
  }

  /** 加载已有绑定信息并回填表单 */
  async function loadBinding() {
    try {
      const res = await dormApi.getBinding()
      if (!res.xiaoqu) return
      const campus = CAMPUS_LIST.find(c => c.code === res.xiaoqu)
      if (campus) {
        selectedCampus.value = campus
        await loadBuildings(res.xiaoqu)
        if (res.ld_id) {
          const building = buildingList.value.find(b => b.id === res.ld_id)
          if (building) selectedBuilding.value = building
        }
      }
      roomNo.value = res.room_no ?? ''
    } catch {
      /* 未绑定，忽略 */
    }
  }

  onMounted(() => { loadBinding() })

  return {
    loading,
    showCampusPicker,
    showBuildingPicker,
    loadingBuildings,
    roomNo,
    selectedCampus,
    selectedBuilding,
    buildingList,
    campusList: CAMPUS_LIST,
    selectCampus,
    openBuildingPicker,
    selectBuilding,
    handleBind,
    loadBinding,
  }
}
