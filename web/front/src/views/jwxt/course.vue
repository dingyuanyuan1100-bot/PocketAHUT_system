<template>
  <page-meta :page-style="themeStore.pageStyle" />
  <view class="page" :style="themeStore.rootStyle">
    <!-- 状态栏占位 -->
    <view class="status-bar" :style="{ height: statusBarHeight + 'px' }" />

    <!-- 顶部标题栏 -->
    <view class="header-title">
      <text class="header-title-text">课程表</text>
    </view>

    <!-- 周导航 -->
    <view class="week-nav">
      <view class="nav-btn" @click="prevWeek">
        <text class="nav-arrow">‹</text>
        <text class="nav-label">上一周</text>
      </view>
      <view class="nav-info" @click="goToday">
        <text class="nav-week">{{ weekLabel }}</text>
        <text class="nav-date">{{ dateRange }}</text>
      </view>
      <view class="nav-btn" @click="nextWeek">
        <text class="nav-label">下一周</text>
        <text class="nav-arrow">›</text>
      </view>
    </view>

    <!-- 课表网格 -->
    <view v-if="!loading" class="grid-wrapper">
      <view
        class="schedule-grid"
        :style="{
          gridTemplateColumns: '120rpx repeat(' + daysCount + ', 1fr)',
        }">
        <!-- 表头 -->
        <view class="grid-cell grid-time-header">
          <text class="header-text">节次</text>
        </view>
        <!-- 静态星期列表，顺序固定，使用 index 作为 key -->
        <view
          v-for="(d, i) in dayNames"
          :key="i"
          class="grid-cell grid-day-header"
          :class="{ 'is-today': isToday(i + 1) }">
          <text class="day-label">{{ d }}</text>
          <text class="day-date">{{ dayDates[i] }}</text>
        </view>

        <!-- 课表行 -->
        <view
          v-for="sg in sectionGroups"
          :key="sg.section"
          class="grid-row">
          <view class="grid-cell grid-time-cell">
            <view class="time-wrap">
              <text class="time-label">{{ sg.section }}</text>
              <text class="time-range">{{ sg.time }}</text>
            </view>
          </view>
          <!-- 星期列，day 为 1-7 的稳定数字，直接用作 key -->
          <view
            v-for="day in daysCount"
            :key="day"
            class="grid-cell grid-course-cell"
            @click="onCellTap(day, sg.section)">
            <!-- 同一单元格内课程名唯一，作为 key 足够 -->
            <view
              v-for="course in getCourses(day, sg.section)"
              :key="course.course_name"
              class="course-block"
              :class="'color-' + (getColorIdx(course.course_name ?? '') % 6)">
              <view class="block-stitch" />
              <text class="block-name">{{ course.course_name }}</text>
              <text class="block-room">{{ course.class_room }}</text>
            </view>
          </view>
        </view>
      </view>

      <!-- 空状态 -->
      <EmptyState
        v-if="weekCourses.length === 0"
        icon="icon-calendar"
        title="本周没有课程安排" />
    </view>

    <!-- 骨架屏 -->
    <view v-else class="loading-state">
      <Skeleton type="text" :rows="6" padding="32rpx" />
    </view>
  </view>
  <TabBar current="jwxt" />
</template>

<script setup lang="ts">
import { onLoad, onPullDownRefresh } from '@dcloudio/uni-app'
import Skeleton from '@/components/business/Skeleton.vue'
import TabBar from '@/components/business/TabBar.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import { usePageRoute } from '@/composables/usePageRoute'
import { useStatusBar } from '@/composables/useStatusBar'
import { useCourseSchedule } from '@/composables/useCourseSchedule'
import { ROUTES } from '@/constants'
import { useThemeStore } from '@/stores/theme'

const themeStore = useThemeStore()
usePageRoute(ROUTES.JWXT_COURSE)

const { statusBarHeight } = useStatusBar()

const {
  loading,
  weekCourses,
  daysCount,
  dayNames,
  dayDates,
  dateRange,
  weekLabel,
  sectionGroups,
  isToday,
  getCourses,
  getColorIdx,
  prevWeek,
  nextWeek,
  goToday,
  fetchWeek,
} = useCourseSchedule()

// 空回调，保留以备将来使用
function onCellTap(_day: number, _section: string) {
  // 预留：点击课程格子可查看详情
}

onLoad(() => {
  fetchWeek()
})

onPullDownRefresh(() => {
  fetchWeek().finally(() => {
    uni.stopPullDownRefresh()
  })
})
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

/* 顶部 */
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
}
.header-title-text {
  font-size: $font-size-xl;
  font-weight: 700;
  color: $charcoal;
  letter-spacing: 2rpx;
}

/* 周导航 */
.week-nav {
  display: flex;
  align-items: center;
  padding: 12rpx 24rpx 16rpx;
  gap: 12rpx;
  flex-shrink: 0;
}
.nav-btn {
  display: flex;
  align-items: center;
  gap: 6rpx;
  padding: 12rpx 16rpx;
  border-radius: 100rpx;
  @include linen-texture($linen-white);
  border: 1rpx solid $linen-sand;
  box-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.04);
  transition: all $transition-fast;
}
.nav-btn:active {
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
.nav-info {
  flex: 1;
  text-align: center;
}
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

/* 网格容器 */
.grid-wrapper {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  position: relative;
  padding: 0 16rpx 32rpx;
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
}
.grid-day-header {
  flex-direction: column;
}
.grid-time-cell {
  grid-column: 1;
  align-self: stretch;
  padding: 0 8rpx 0 0;
}
.grid-course-cell {
  flex-direction: column;
  justify-content: stretch;
  align-items: stretch;
  padding: 3rpx;
  gap: 3rpx;
  min-height: 0;
}

/* 表头 */
.header-text {
  font-size: $font-size-sm;
  font-weight: 700;
  color: $charcoal;
}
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
.is-today .day-label {
  color: $terracotta;
}
.is-today .day-date {
  color: $terracotta-light;
}

/* 时间格子 */
.time-wrap {
  display: flex;
  flex-direction: column;
  align-items: center;
}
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
  transition: all $transition-fast;
  min-height: 0;
}
.course-block:active {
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

/* 课程配色 */
.color-0 {
  background: #f0f4fa;
  .block-name { color: $indigo; }
  .block-room { color: $indigo-light; }
}
.color-1 {
  background: #f9f0ea;
  .block-name { color: $terracotta-dark; }
  .block-room { color: $terracotta-light; }
}
.color-2 {
  background: #eff4ec;
  .block-name { color: $sage; }
  .block-room { color: $sage-light; }
}
.color-3 {
  background: #f5edf0;
  .block-name { color: darken(#c4725a, 10%); }
  .block-room { color: lighten(#c4725a, 10%); }
}
.color-4 {
  background: #f5f0e8;
  .block-name { color: darken(#d4a55a, 15%); }
  .block-room { color: lighten(#d4a55a, 5%); }
}
.color-5 {
  background: #eef0f5;
  .block-name { color: darken(#7d8da8, 15%); }
  .block-room { color: #7d8da8; }
}

/* 骨架屏 */
.loading-state {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
}
</style>
