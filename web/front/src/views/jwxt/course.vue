<template>
  <page-meta :page-style="themeStore.pageStyle" />
  <view
    class="page"
    :style="themeStore.rootStyle"
  >
    <!-- 状态栏占位 -->
    <view
      class="status-bar"
      :style="{ height: statusBarHeight + 'px' }"
    />

    <!-- 顶部标题栏 -->
    <view class="header-title">
      <text class="header-title-text">
        课程表
      </text>
    </view>

    <!-- 周导航 -->
    <view class="week-nav">
      <view
        class="nav-btn"
        @click="prevWeek"
      >
        <text class="nav-arrow">
          ‹
        </text>
        <text class="nav-label">
          上一周
        </text>
      </view>
      <view
        class="nav-info"
        @click="goToday"
      >
        <text class="nav-week">
          {{ weekLabel }}
        </text>
        <text class="nav-date">
          {{ dateRange }}
        </text>
      </view>
      <view
        class="nav-btn"
        @click="nextWeek"
      >
        <text class="nav-label">
          下一周
        </text>
        <text class="nav-arrow">
          ›
        </text>
      </view>
    </view>

    <!-- 课表网格 -->
    <view
      v-if="!loading"
      class="grid-wrapper"
    >
      <view
        class="schedule-grid"
        :style="{
          gridTemplateColumns: '120rpx repeat(' + daysCount + ', 1fr)',
        }"
      >
        <!-- 表头 -->
        <view class="grid-cell grid-time-header">
          <text class="header-text">
            节次
          </text>
        </view>
        <view
          v-for="(d, i) in dayNames"
          :key="i"
          class="grid-cell grid-day-header"
          :class="{ 'is-today': isToday(i + 1) }"
        >
          <text class="day-label">
            {{ d }}
          </text>
          <text class="day-date">
            {{ dayDates[i] }}
          </text>
        </view>

        <!-- 课表行 -->
        <view
          v-for="sg in sectionGroups"
          :key="sg.section"
          class="grid-row"
        >
          <view class="grid-cell grid-time-cell">
            <view class="time-wrap">
              <text class="time-label">
                {{ sg.section }}
              </text>
              <text class="time-range">
                {{ sg.time }}
              </text>
            </view>
          </view>
          <view
            v-for="day in daysCount"
            :key="day"
            class="grid-cell grid-course-cell"
            @click="onCellTap(day, sg.section)"
          >
            <view
              v-for="course in getCourses(day, sg.section)"
              :key="course.course_name"
              class="course-block"
              :class="'color-' + (getColorIdx(course.course_name) % 6)"
            >
              <view class="block-stitch" />
              <text class="block-name">
                {{ course.course_name }}
              </text>
              <text class="block-room">
                {{ course.class_room }}
              </text>
            </view>
          </view>
        </view>
      </view>

      <!-- 空状态 -->
      <view
        v-if="weekCourses.length === 0"
        class="empty-overlay"
      >
        <text class="empty-icon icon icon-calendar" />
        <text class="empty-text">
          本周没有课程安排
        </text>
      </view>
    </view>

    <!-- 骨架屏 -->
    <view
      v-else
      class="loading-state"
    >
      <Skeleton
        type="text"
        :rows="6"
        padding="32rpx"
      />
    </view>
  </view>
  <TabBar current="jwxt" />
</template>

<script setup lang="ts">
import { onLoad, onPullDownRefresh } from "@dcloudio/uni-app";
import { ref, computed } from "vue";

import { jwxtApi } from "@/api";
import Skeleton from "@/components/business/Skeleton.vue";
import TabBar from "@/components/business/TabBar.vue";
import { usePageRoute } from "@/composables/usePageRoute";
import { useStatusBar } from "@/composables/useStatusBar";
import { ROUTES, SECTION_TIME } from "@/constants";
import { useThemeStore } from "@/stores/theme";

import type { JwxtCourseItem } from "@/api/types";

const themeStore = useThemeStore();
usePageRoute(ROUTES.JWXT_COURSE);

const { statusBarHeight } = useStatusBar();

const loading = ref(false);
const weekCourses = ref<JwxtCourseItem[]>([]);
const weekOffset = ref(0);

/** 根据课程数据判断最大显示天数（5~7） */
const daysCount = computed(() => {
  const maxDay = weekCourses.value.reduce(
    (max, c) => Math.max(max, c.day_of_week),
    5,
  );
  return Math.max(5, Math.min(maxDay, 7));
});

const dayNames = computed(() => {
  return ["一", "二", "三", "四", "五", "六", "七"].slice(0, daysCount.value);
});

function getMonday(offset: number = 0): Date {
  const now = new Date();
  const day = now.getDay() || 7;
  const m = new Date(now);
  m.setDate(now.getDate() - (day - 1) + offset * 7);
  return m;
}

const monday = computed(() => getMonday(weekOffset.value));

const dayDates = computed(() => {
  const m = monday.value;
  return Array.from({ length: daysCount.value }, (_, i) => {
    const d = new Date(m);
    d.setDate(m.getDate() + i);
    return `${d.getMonth() + 1}/${d.getDate()}`;
  });
});

const dateRange = computed(() => {
  const m = monday.value;
  const start = `${m.getMonth() + 1}月${m.getDate()}日`;
  const end = new Date(m);
  end.setDate(m.getDate() + daysCount.value - 1);
  return `${start} - ${end.getMonth() + 1}月${end.getDate()}日`;
});

const weekLabel = computed(() => {
  if (weekOffset.value === 0) {return "本周";}
  if (weekOffset.value === -1) {return "上周";}
  if (weekOffset.value === 1) {return "下周";}
  return `${Math.abs(weekOffset.value)}周${weekOffset.value > 0 ? "后" : "前"}`;
});

// 节次时间段映射，与 constants/index.ts 的 SECTION_TIME 同步
// SECTION_TIME 格式：{ "第1,2节": "8:00" }，需补充结束时间
const SECTION_TIME_RANGE: Record<string, string> = {
  "第1,2节": "08:00-09:35",
  "第3,4节": "10:00-11:35",
  "第5,6节": "14:30-16:05",
  "第7,8节": "16:30-18:05",
  "第9,10,11节": "19:00-21:30",
};

const sectionGroups = Object.entries(SECTION_TIME_RANGE).map(
  ([section, time]) => ({
    section,
    time,
  }),
);

function isToday(day: number): boolean {
  const today = new Date().getDay() || 7;
  return today === day && weekOffset.value === 0;
}

/** 取该天最大节次序号（用于计算 grid 行跨度） */
function daySectionCount(day: number): number {
  return new Set(
    weekCourses.value
      .filter((c) => c.day_of_week === day)
      .map((c) => c.section),
  ).size;
}

function getCourses(day: number, section: string): JwxtCourseItem[] {
  return weekCourses.value.filter(
    (c) => c.day_of_week === day && c.section === section,
  );
}

const colorMap = new Map<string, number>();
let colorIdx = 0;
function getColorIdx(name: string): number {
  if (!colorMap.has(name)) {
    colorMap.set(name, colorIdx++);
  }
  return colorMap.get(name) ?? 0;
}

function onCellTap(day: number, section: string) {}

function prevWeek() {
  weekOffset.value--;
  fetchWeek();
}

function nextWeek() {
  weekOffset.value++;
  fetchWeek();
}

function goToday() {
  weekOffset.value = 0;
  fetchWeek();
}

async function fetchWeek() {
  loading.value = true;
  try {
    const m = monday.value;
    const rq = `${m.getFullYear()}-${String(m.getMonth() + 1).padStart(2, "0")}-${String(m.getDate()).padStart(2, "0")}`;
    const res = await jwxtApi.getWeekly(rq);
    weekCourses.value = res ?? [];
  } catch {
    weekCourses.value = [];
  } finally {
    loading.value = false;
  }
}

onLoad(() => {
  fetchWeek();
});

// 下拉刷新
onPullDownRefresh(() => {
  fetchWeek().finally(() => {
    uni.stopPullDownRefresh();
  });
});
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";

.page {
  display: flex;
  flex-direction: column;
  height: 100vh;
  @include linen-texture($linen-cream);
}

/* 顶部标题 */
.status-bar {
  width: 100%;
  flex-shrink: 0;
}

.header-title {
  display: flex;
  align-items: center;
  height: 88rpx;
  padding: 0 32rpx;
  flex-shrink: 0;
  @include linen-texture($linen-cream);

  .header-title-text {
    font-size: $font-size-xl;
    font-weight: 700;
    color: $charcoal;
    letter-spacing: 2rpx;
  }
}

/* 周导航 */
.week-nav {
  display: flex;
  align-items: center;
  padding: 12rpx 24rpx 16rpx;
  gap: 12rpx;
  flex-shrink: 0;

  .nav-btn {
    display: flex;
    align-items: center;
    gap: 6rpx;
    padding: 12rpx 16rpx;
    border-radius: 100rpx;
    @include linen-texture($linen-white);
    border: 1rpx solid $linen-sand;
    box-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.04);
    cursor: pointer;
    transition: all $transition-fast;

    &:active {
      transform: scale(0.94);
    }

    .nav-arrow {
      font-size: 32rpx;
      color: $charcoal;
      font-weight: 600;
      line-height: 1;
    }

    .nav-label {
      font-size: 22rpx;
      color: $wool-dark;
      font-weight: 500;
    }
  }

  .nav-info {
    flex: 1;
    text-align: center;
    cursor: pointer;

    .nav-week {
      display: block;
      font-size: $font-size-md;
      font-weight: 700;
      color: $charcoal;
      margin-bottom: 2rpx;
    }

    .nav-date {
      display: block;
      font-size: 20rpx;
      color: $wool-medium;
    }
  }
}

/* 网格容器 - 填满剩余高度 */
.grid-wrapper {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  position: relative;
  padding: 0 16rpx;
  padding-bottom: 32rpx;
  padding-bottom: calc(32rpx + env(safe-area-inset-bottom));
}

.schedule-grid {
  flex: 1;
  display: grid;
  grid-template-rows: auto repeat(5, 1fr);
  gap: 4rpx;
  min-width: 650rpx;
  overflow-x: auto;
}

.grid-row {
  display: contents;
}

.grid-cell {
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 10rpx;
  overflow: hidden;

  &.grid-time-header {
    grid-column: 1;
  }

  &.grid-day-header {
    flex-direction: column;
  }

  &.grid-time-cell {
    grid-column: 1;
  }

  &.grid-course-cell {
    flex-direction: column;
    justify-content: stretch;
    align-items: stretch;
    padding: 3rpx;
    gap: 3rpx;
    min-height: 0;
  }
}

/* 表头 */
.grid-header {
  .grid-cell {
    padding: 12rpx 4rpx;
    text-align: center;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    border-radius: 12rpx;

    &.is-today {
      background: rgba($terracotta, 0.06);
    }
  }
}

.grid-day-header {
  flex: 1;
  min-width: 100rpx;

  .day-label {
    display: block;
    font-size: $font-size-sm;
    font-weight: 700;
    color: $charcoal;
    margin-bottom: 2rpx;
  }

  .day-date {
    font-size: 18rpx;
    color: $wool-medium;
  }

  &.is-today .day-label {
    color: $terracotta;
  }

  &.is-today .day-date {
    color: $terracotta-light;
  }
}

.header-text {
  font-size: $font-size-sm;
  font-weight: 700;
  color: $charcoal;
}

/* 时间格子 */
.grid-time-cell {
  padding: 0 8rpx 0 0;
  align-self: stretch;

  .time-wrap {
    display: flex;
    flex-direction: column;
    align-items: center;

    .time-label {
      font-size: 20rpx;
      font-weight: 600;
      color: $charcoal;
      margin-bottom: 4rpx;
    }

    .time-range {
      font-size: 16rpx;
      color: $wool-medium;
    }
  }
}

/* 课程格子 */
.grid-course-cell {
  flex: 1;
  min-width: 100rpx;
  padding: 4rpx;
  display: flex;
  flex-direction: column;
  justify-content: center;
  gap: 4rpx;
}

.course-block {
  flex: 1;
  display: flex;
  flex-direction: column;
  justify-content: center;
  position: relative;
  padding: 6rpx 8rpx;
  border-radius: 8rpx;
  overflow: hidden;
  cursor: pointer;
  transition: all $transition-fast;
  min-height: 0;

  &:active {
    transform: scale(0.95);
  }

  .block-stitch {
    position: absolute;
    top: 4rpx;
    left: 6rpx;
    right: 6rpx;
    bottom: 4rpx;
    border: 1rpx dashed rgba(0, 0, 0, 0.04);
    border-radius: 4rpx;
    pointer-events: none;
  }

  .block-name {
    display: block;
    font-size: 20rpx;
    font-weight: 700;
    line-height: 1.3;
    position: relative;
    z-index: 1;
    word-break: break-all;
  }

  .block-room {
    display: block;
    font-size: 16rpx;
    line-height: 1.2;
    position: relative;
    z-index: 1;
    word-break: break-all;
    margin-top: 2rpx;
  }
}

/* 课程配色 */
.color-0 {
  background: #f0f4fa;
  .block-name {
    color: $indigo;
  }
  .block-room {
    color: $indigo-light;
  }
}
.color-1 {
  background: #f9f0ea;
  .block-name {
    color: $terracotta-dark;
  }
  .block-room {
    color: $terracotta-light;
  }
}
.color-2 {
  background: #eff4ec;
  .block-name {
    color: $sage;
  }
  .block-room {
    color: $sage-light;
  }
}
.color-3 {
  background: #f5edf0;
  .block-name {
    color: darken(#c4725a, 10%);
  }
  .block-room {
    color: lighten(#c4725a, 10%);
  }
}
.color-4 {
  background: #f5f0e8;
  .block-name {
    color: darken(#d4a55a, 15%);
  }
  .block-room {
    color: lighten(#d4a55a, 5%);
  }
}
.color-5 {
  background: #eef0f5;
  .block-name {
    color: darken(#7d8da8, 15%);
  }
  .block-room {
    color: #7d8da8;
  }
}

/* 空状态叠加层 */
.empty-overlay {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;

  .empty-icon {
    font-size: 64rpx;
    margin-bottom: 16rpx;
  }

  .empty-text {
    font-size: $font-size-sm;
    color: $wool-medium;
  }
}

/* 加载状态 */
.loading-state {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;

  .loading-text {
    font-size: $font-size-sm;
    color: $wool-medium;
    margin-top: 16rpx;
  }
}
</style>
