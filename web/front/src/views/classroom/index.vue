<template>
  <page-meta :page-style="themeStore.pageStyle"></page-meta>
  <view class="page" :style="themeStore.rootStyle">
    <NavBar title="空教室查询" />

    <view class="query-bar">
      <view class="query-row">
        <view class="qf-item" @click="showPopup('campus')">
          <text class="qf-lbl">校区</text>
          <text class="qf-val" :class="form.campus ? '' : 'muted'">{{
            form.campus || "请选"
          }}</text>
          <text class="qf-arr">›</text>
        </view>
        <view class="qf-split"></view>
        <view class="qf-item" @click="showPopup('building')">
          <text class="qf-lbl">楼栋</text>
          <text class="qf-val" :class="form.building ? '' : 'muted'">{{
            form.building || "请选"
          }}</text>
          <text class="qf-arr">›</text>
        </view>
        <view class="qf-split"></view>
        <picker
          mode="date"
          :value="form.date"
          @change="onDate"
          class="qf-picker">
          <view class="qf-item">
            <text class="qf-lbl">日期</text>
            <text class="qf-val">{{ form.date.slice(5) }}</text>
            <text class="qf-arr">›</text>
          </view>
        </picker>
      </view>
      <view class="query-row">
        <view class="qf-item" @click="showPopup('time')">
          <text class="qf-lbl">节次</text>
          <text class="qf-val" :class="form.timeLabel ? '' : 'muted'">{{
            form.timeLabel || "请选"
          }}</text>
          <text class="qf-arr">›</text>
        </view>
        <view class="qf-split"></view>
        <view class="qf-item">
          <text class="qf-lbl">人数</text>
          <input
            v-model="form.zws"
            class="qf-inp"
            type="number"
            placeholder="不限"
            placeholder-class="qf-ph" />
        </view>
        <view class="qf-split"></view>
        <button class="qf-btn" :disabled="loading" @click="doQuery">
          <text>{{ loading ? "..." : "查询" }}</text>
        </button>
      </view>
    </view>

    <view class="result-wrap" v-if="queried">
      <view class="result-hd">
        <text class="result-tt">空闲教室</text>
        <text class="result-cnt" v-if="list.length > 0"
          >共 {{ list.length }} 间</text
        >
      </view>

      <view class="empty-box" v-if="list.length === 0 && !loading">
        <text class="empty-ico icon icon-school"></text>
        <text class="empty-txt">没有符合条件的空闲教室</text>
      </view>

      <view
        class="floor-group"
        v-for="group in floorGroups"
        :key="group.floor"
        v-if="list.length > 0">
        <view class="floor-hd" @click="toggleFloor(group.floor)">
          <view class="floor-hd-left">
            <text class="floor-num">{{ group.floor }}楼</text>
            <text class="floor-cnt">{{ group.items.length }}间</text>
          </view>
          <text class="floor-arrow" :class="{ open: floorOpen(group.floor) }"
            >›</text
          >
        </view>
        <view class="tag-box" v-if="floorOpen(group.floor)">
          <view
            class="tag"
            v-for="(item, i) in group.items"
            :key="i"
            :style="{ animationDelay: (i % 20) * 0.03 + 's' }">
            <text class="tag-nm">{{ item.JSMC }}</text>
            <text class="tag-zw">{{ item.ZWS }}座</text>
          </view>
        </view>
      </view>
    </view>

    <!-- popup -->
    <view class="popup" v-if="popupType" @click="closePopup">
      <view class="popup-bd" @click.stop>
        <view class="popup-hd">
          <text class="popup-tt">{{ popupTitle }}</text>
          <text class="popup-x icon icon-x" @click="closePopup"></text>
        </view>
        <scroll-view class="popup-list" scroll-y>
          <view
            class="popup-item"
            :class="popupActive(item) ? 'active' : ''"
            v-for="item in popupItems"
            :key="item"
            @click="pickItem(item)">
            <text>{{ item }}</text>
            <text
              class="popup-ck icon icon-check"
              v-if="popupActive(item)"></text>
          </view>
        </scroll-view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, reactive, computed } from "vue";
import { onPullDownRefresh } from "@dcloudio/uni-app";
import NavBar from "@/components/business/NavBar.vue";
import { classroomApi, type ClassroomRow } from "@/api";
import { useThemeStore } from "@/stores/theme";

const themeStore = useThemeStore();

const campuses = [
  { name: "佳山校区", buildings: ["教一", "教二", "教三"] },
  {
    name: "秀山校区",
    buildings: ["东教一南", "东教一北", "东教一阶", "东教A", "东教C", "东教D"],
  },
];
const timeSlots = [
  { label: "上午 (1-4节)", value: "1-4" },
  { label: "下午 (5-8节)", value: "5-8" },
  { label: "晚上 (9-11节)", value: "9-11" },
  { label: "全天 (1-11节)", value: "1-11" },
  { label: "1-2节", value: "1-2" },
  { label: "3-4节", value: "3-4" },
  { label: "5-6节", value: "5-6" },
  { label: "7-8节", value: "7-8" },
];

function today() {
  const d = new Date();
  return (
    d.getFullYear() +
    "-" +
    String(d.getMonth() + 1).padStart(2, "0") +
    "-" +
    String(d.getDate()).padStart(2, "0")
  );
}

const form = reactive({
  campus: "",
  building: "",
  date: today(),
  timeLabel: "",
  timeValue: "",
  zws: "",
});

const loading = ref(false);
const queried = ref(false);
const list = ref<ClassroomRow[]>([]);

// 从教室名中提取楼层号（取第一个数字的首位）
function parseFloor(jsmc: string): number {
  const m = jsmc.match(/\d+/);
  if (!m) return 0;
  return parseInt(m[0][0], 10) || 0;
}

// 已折叠的楼层集合（默认全部展开）
const collapsedFloors = reactive(new Set<number>());

function toggleFloor(floor: number) {
  if (collapsedFloors.has(floor)) {
    collapsedFloors.delete(floor);
  } else {
    collapsedFloors.add(floor);
  }
}

function floorOpen(floor: number): boolean {
  return !collapsedFloors.has(floor);
}

// 按楼层分组
interface FloorGroup {
  floor: number;
  items: ClassroomRow[];
}
const floorGroups = computed<FloorGroup[]>(() => {
  const map = new Map<number, ClassroomRow[]>();
  for (const item of list.value) {
    const f = parseFloor(item.JSMC);
    if (!map.has(f)) map.set(f, []);
    map.get(f)!.push(item);
  }
  return [...map.entries()]
    .sort((a, b) => a[0] - b[0])
    .map(([floor, items]) => ({ floor, items }));
});

// popup
const popupType = ref("");
const popupTitle = ref("");
const popupItems = ref<string[]>([]);

function showPopup(type: string) {
  if (type === "campus") {
    popupTitle.value = "选择校区";
    popupItems.value = campuses.map((c) => c.name);
    popupType.value = "campus";
  } else if (type === "building") {
    if (!form.campus) {
      uni.showToast({ title: "请先选择校区", icon: "none" });
      return;
    }
    const c = campuses.find((c) => c.name === form.campus);
    popupTitle.value = "选择楼栋";
    popupItems.value = c ? c.buildings : [];
    popupType.value = "building";
  } else if (type === "time") {
    popupTitle.value = "选择节次";
    popupItems.value = timeSlots.map((t) => t.label);
    popupType.value = "time";
  }
}

function closePopup() {
  popupType.value = "";
}

function popupActive(item: string) {
  if (popupType.value === "campus") return form.campus === item;
  if (popupType.value === "building") return form.building === item;
  if (popupType.value === "time") return form.timeLabel === item;
  return false;
}

function pickItem(item: string) {
  if (popupType.value === "campus") {
    form.campus = item;
    form.building = "";
  } else if (popupType.value === "building") {
    form.building = item;
  } else if (popupType.value === "time") {
    const t = timeSlots.find((t) => t.label === item);
    if (t) {
      form.timeLabel = t.label;
      form.timeValue = t.value;
    }
  }
  popupType.value = "";
}

function onDate(e: any) {
  form.date = e.detail.value;
}

async function doQuery() {
  if (!form.campus) {
    uni.showToast({ title: "请选择校区", icon: "none" });
    return;
  }
  if (!form.building) {
    uni.showToast({ title: "请选择楼栋", icon: "none" });
    return;
  }
  if (!form.timeValue) {
    uni.showToast({ title: "请选择节次", icon: "none" });
    return;
  }

  loading.value = true;
  queried.value = true;
  try {
    const p: Record<string, any> = {
      XQMC: form.campus,
      LHMC: form.building,
      queryDate: form.date,
      timeSlot: form.timeValue,
    };
    if (form.zws) p.ZWS = parseInt(form.zws, 10);
    list.value = (await classroomApi.getFree(p)) || [];
    // 全部折叠，仅展开第一个（最低）楼层
    collapsedFloors.clear();
    const floorNums = new Set<number>();
    for (const item of list.value) {
      floorNums.add(parseFloor(item.JSMC));
    }
    const sortedFloors = [...floorNums].sort((a, b) => a - b);
    for (let i = 1; i < sortedFloors.length; i++) {
      collapsedFloors.add(sortedFloors[i]);
    }
  } catch {
    list.value = [];
  } finally {
    loading.value = false;
  }
}

onPullDownRefresh(() => {
  if (queried.value) doQuery();
  uni.stopPullDownRefresh();
});
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";

.page {
  min-height: 100vh;
  padding-bottom: $spacing-xl;
  @include linen-texture($linen-cream);
}

.query-bar {
  @include fabric-card;
  padding: 12rpx 20rpx;
  margin: $spacing-md 32rpx;

  .query-row {
    display: flex;
    align-items: center;
    min-height: 72rpx;
    gap: 0;
    & + .query-row {
      border-top: 1rpx solid $wool-light;
    }
  }

  .qf-item {
    flex: 1;
    display: flex;
    align-items: center;
    gap: 6rpx;
    padding: 8rpx 0;
    min-width: 0;
  }

  .qf-lbl {
    font-size: 22rpx;
    color: $wool-medium;
    flex-shrink: 0;
  }
  .qf-val {
    font-size: 26rpx;
    color: $charcoal;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .qf-val.muted {
    color: #aaa;
  }
  .qf-arr {
    font-size: 28rpx;
    color: #bbb;
    flex-shrink: 0;
    line-height: 1;
  }
  .qf-split {
    width: 1rpx;
    height: 32rpx;
    background: $wool-light;
    margin: 0 16rpx;
    flex-shrink: 0;
  }

  .qf-picker {
    flex: 1;
    display: flex;
  }
  .qf-picker .qf-item {
    flex: none;
  }

  .qf-inp {
    flex: 1;
    height: 48rpx;
    font-size: 26rpx;
    color: $charcoal;
    text-align: right;
    min-width: 0;
  }
  :deep(.qf-ph) {
    color: #aaa;
    font-size: 26rpx;
  }

  .qf-btn {
    flex-shrink: 0;
    height: 52rpx;
    padding: 0 28rpx;
    border-radius: 26rpx;
    @include canvas-texture($sage);
    color: $linen-white;
    font-size: 24rpx;
    font-weight: 700;
    display: flex;
    align-items: center;
    justify-content: center;
    border: none;
    &[disabled] {
      opacity: 0.6;
    }
    &:active {
      opacity: 0.8;
    }
  }
}

.result-wrap {
  margin-bottom: $spacing-lg;
  padding: 0 32rpx;
}

.result-hd {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: $spacing-sm;
  .result-tt {
    font-size: 30rpx;
    font-weight: 700;
    color: $charcoal;
  }
  .result-cnt {
    font-size: 22rpx;
    color: $wool-medium;
    background: $linen-beige;
    padding: 4rpx 16rpx;
    border-radius: 16rpx;
  }
}

.floor-group {
  margin-bottom: $spacing-md;
}

.floor-hd {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 20rpx 0 16rpx;
  border-bottom: 1rpx solid $wool-light;

  .floor-hd-left {
    display: flex;
    align-items: center;
    gap: 12rpx;
  }

  .floor-num {
    font-size: $font-size-sm;
    font-weight: 700;
    color: $charcoal;
  }

  .floor-cnt {
    font-size: 20rpx;
    color: $wool-medium;
    background: $linen-beige;
    padding: 2rpx 12rpx;
    border-radius: 12rpx;
  }

  .floor-arrow {
    font-size: 36rpx;
    color: $wool-medium;
    transition: transform 0.25s ease;
    &.open {
      transform: rotate(90deg);
    }
  }
}

.tag-box {
  display: flex;
  flex-wrap: wrap;
  gap: 14rpx;
  padding-top: 14rpx;
}

.tag {
  @include fabric-card;
  flex: 1;
  min-width: 200rpx;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6rpx;
  padding: 16rpx 22rpx;
  border-radius: 16rpx;
  border: 1rpx solid #e8e0d6;
  &:active {
    transform: translateY(2rpx);
  }
  .tag-nm {
    font-size: 24rpx;
    font-weight: 600;
    color: $charcoal;
  }
  .tag-zw {
    font-size: 20rpx;
    color: #8b9a7d;
    background: rgba(139, 154, 125, 0.1);
    padding: 2rpx 10rpx;
    border-radius: 10rpx;
    white-space: nowrap;
  }
}

.empty-box {
  @include fabric-card;
  padding: 40rpx 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 180rpx;
  .empty-ico {
    font-size: 48rpx;
    margin-bottom: 12rpx;
  }
  .empty-txt {
    font-size: 26rpx;
    color: $wool-medium;
  }
}

// popup
.popup {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.4);
  z-index: 9999;
  display: flex;
  align-items: flex-end;
  justify-content: center;
}

.popup-bd {
  width: 100%;
  max-height: 60vh;
  background: #fff;
  border-radius: 28rpx 28rpx 0 0;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.popup-hd {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 30rpx 32rpx;
  border-bottom: 1rpx solid #eee;
  .popup-tt {
    font-size: 30rpx;
    font-weight: 700;
    color: $charcoal;
  }
  .popup-x {
    font-size: 32rpx;
    color: #999;
    padding: 8rpx;
  }
}

.popup-list {
  overflow-y: auto;
}

.popup-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 28rpx 32rpx;
  font-size: 28rpx;
  color: $charcoal;
  border-bottom: 1rpx solid $linen-sand;
  &:active {
    background: $linen-beige;
  }
  &.active {
    background: #{"rgba(var(--sage-rgb, 139, 154, 125), 0.08)"};
    color: $sage;
    font-weight: 600;
  }
  .popup-ck {
    color: $sage;
    font-weight: 700;
    font-size: 28rpx;
  }
}
</style>
