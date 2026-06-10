<template>
  <view class="page">
    <!-- 学期选择 -->
    <view class="semester-bar" @click="showSemesterPicker = true">
      <view class="bar-texture"></view>
      <view class="bar-content">
        <view class="bar-left">
          <text class="bar-icon">📅</text>
          <view class="bar-text">
            <text class="bar-label">当前学期</text>
            <text class="bar-value">{{ currentSemester }}</text>
          </view>
        </view>
        <view class="bar-arrow">
          <text>›</text>
        </view>
      </view>
    </view>

    <!-- 课程表网格 -->
    <view class="schedule-wrapper" v-if="courseList && courseList.length">
      <view class="schedule-header">
        <view class="time-column">
          <text class="header-text">时间</text>
        </view>
        <view class="day-columns">
          <view class="day-column" v-for="day in weekDays" :key="day">
            <text class="day-text">{{ day }}</text>
          </view>
        </view>
      </view>

      <view class="schedule-body">
        <view
          class="schedule-row"
          v-for="(sectionGroup, idx) in sectionGroups"
          :key="idx">
          <view class="time-cell">
            <view class="time-wrap">
              <text class="time-label">第{{ sectionGroup.label }}节</text>
              <text class="time-range">{{ sectionGroup.time }}</text>
            </view>
          </view>
          <view class="day-cells">
            <view class="day-cell" v-for="day in 7" :key="day">
              <view
                class="course-block"
                v-for="course in getCoursesByDaySection(
                  day,
                  sectionGroup.sections,
                )"
                :key="course.course_name + course.week_range"
                :class="
                  'course-color-' + getCourseColorIndex(course.course_name)
                ">
                <view class="course-stitch"></view>
                <text class="course-name">{{ course.course_name }}</text>
                <text class="course-location">{{ course.class_room }}</text>
                <text class="course-week">{{ course.week_range }}</text>
              </view>
            </view>
          </view>
        </view>
      </view>
    </view>

    <!-- 加载状态 -->
    <view class="loading-state" v-else-if="loading">
      <view class="loading-spinner"></view>
      <text class="loading-text">正在加载课程表...</text>
    </view>

    <!-- 空状态 -->
    <view class="empty-state" v-else>
      <view class="empty-icon-wrap">
        <text class="empty-icon">📚</text>
      </view>
      <text class="empty-title">暂无课程数据</text>
      <text class="empty-desc">请先绑定教务系统账号</text>
      <button class="empty-btn" @click="goBind">去绑定</button>
    </view>

    <!-- 学期选择器 -->
    <view
      class="picker-modal"
      v-if="showSemesterPicker"
      @click="showSemesterPicker = false">
      <view class="picker-content" @click.stop>
        <view class="picker-header">
          <text class="picker-title">选择学期</text>
          <view class="picker-close" @click="showSemesterPicker = false">
            <text>✕</text>
          </view>
        </view>
        <scroll-view scroll-y class="picker-list">
          <view
            class="picker-item"
            :class="{ 'picker-item-active': currentSemester === sem }"
            v-for="sem in semesterList"
            :key="sem"
            @click="selectSemester(sem)">
            <text>{{ sem }}</text>
            <view class="item-stitch" v-if="currentSemester === sem"></view>
          </view>
        </scroll-view>
      </view>
    </view>
  </view>
  <TabBar />
</template>

<script setup lang="ts">
import { ref, onMounted } from "vue";
import TabBar from "@/components/business/TabBar.vue";
import { jwxtApi } from "@/api";
import type { JwxtClassSchedule } from "@/api/types";
import { getCurrentSemester, getSemesterList } from "@/utils/semester";

const loading = ref(false);
const showSemesterPicker = ref(false);
const courseList = ref<JwxtClassSchedule[]>([]);

const currentSemester = ref(getCurrentSemester().current);
const semesterList = getSemesterList(8);

const weekDays = ["周一", "周二", "周三", "周四", "周五", "周六", "周日"];

const sectionGroups = [
  { label: "1-2", sections: [1, 2], time: "08:00-09:40" },
  { label: "3-4", sections: [3, 4], time: "10:00-11:40" },
  { label: "5-6", sections: [5, 6], time: "14:00-15:40" },
  { label: "7-8", sections: [7, 8], time: "16:00-17:40" },
  { label: "9-10", sections: [9, 10], time: "19:00-20:40" },
];

// 课程颜色索引
const colorIndexMap = new Map<string, number>();
let colorCounter = 0;

function getCourseColorIndex(name: string) {
  if (!colorIndexMap.has(name)) {
    colorIndexMap.set(name, colorCounter % 8);
    colorCounter++;
  }
  return colorIndexMap.get(name) || 0;
}

function getCoursesByDaySection(day: number, sections: number[]) {
  const weekDay = weekDays[day - 1];
  const sectionMap: Record<number, string> = {
    1: "第1,2节",
    2: "第1,2节",
    3: "第3,4节",
    4: "第3,4节",
    5: "第5,6节",
    6: "第5,6节",
    7: "第7,8节",
    8: "第7,8节",
    9: "第9,10节",
    10: "第9,10节",
  };

  return courseList.value.filter((course) => {
    const targetSections = sections.map((s) => sectionMap[s]);
    return (
      course.weekday === weekDay && targetSections.includes(course.section)
    );
  });
}

function selectSemester(sem: string) {
  currentSemester.value = sem;
  showSemesterPicker.value = false;
  fetchCourses();
}

function goBind() {
  uni.navigateTo({ url: "/views/user/bind" });
}

async function fetchCourses() {
  loading.value = true;
  try {
    const res = await jwxtApi.getCourse({ semester: currentSemester.value });
    courseList.value = res;
  } catch (error) {
    // 错误已处理
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  fetchCourses();
});
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";
.page {
  min-height: 100vh;
  @include linen-texture($linen-cream);
  padding-top: calc(env(safe-area-inset-top) + 20px);
  padding-bottom: calc(180rpx + env(safe-area-inset-bottom));
}

/* 学期选择栏 */
.semester-bar {
  @include fabric-card;
  margin: $spacing-md;
  margin-bottom: $spacing-sm;
  overflow: hidden;

  .bar-texture {
    height: 8rpx;
    @include canvas-texture($terracotta);
    opacity: 0.8;
  }

  .bar-content {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: $spacing-md;

    .bar-left {
      display: flex;
      align-items: center;

      .bar-icon {
        font-size: 32rpx;
        margin-right: $spacing-sm;
      }

      .bar-text {
        .bar-label {
          display: block;
          font-size: $font-size-xs;
          color: $wool-medium;
        }

        .bar-value {
          font-size: $font-size-base;
          font-weight: 600;
          color: $charcoal;
        }
      }
    }

    .bar-arrow {
      width: 40rpx;
      height: 40rpx;
      @include linen-texture($linen-beige);
      border-radius: 50%;
      display: flex;
      align-items: center;
      justify-content: center;

      text {
        font-size: 24rpx;
        color: $wool-medium;
      }
    }
  }
}

/* 课程表 */
.schedule-wrapper {
  margin: $spacing-md;
  @include fabric-card;
  overflow: hidden;

  .schedule-header {
    display: flex;
    @include canvas-texture($linen-beige);
    border-bottom: 2rpx dashed $wool-light;

    .time-column {
      width: 140rpx;
      padding: $spacing-sm;
      display: flex;
      align-items: center;
      justify-content: center;

      .header-text {
        font-size: $font-size-sm;
        font-weight: 600;
        color: $wool-dark;
      }
    }

    .day-columns {
      flex: 1;
      display: flex;

      .day-column {
        flex: 1;
        padding: $spacing-sm;
        text-align: center;

        .day-text {
          font-size: $font-size-sm;
          font-weight: 600;
          color: $wool-dark;
        }
      }
    }
  }

  .schedule-body {
    .schedule-row {
      display: flex;
      border-bottom: 1rpx solid $linen-sand;

      &:last-child {
        border-bottom: none;
      }

      .time-cell {
        width: 140rpx;
        padding: $spacing-sm;
        @include linen-texture($linen-white);

        .time-wrap {
          display: flex;
          flex-direction: column;
          align-items: center;

          .time-label {
            font-size: $font-size-xs;
            font-weight: 600;
            color: $charcoal;
            margin-bottom: 4rpx;
          }

          .time-range {
            font-size: 20rpx;
            color: $wool-medium;
          }
        }
      }

      .day-cells {
        flex: 1;
        display: flex;

        .day-cell {
          flex: 1;
          padding: 8rpx;
          min-height: 120rpx;
          border-right: 1rpx solid $linen-sand;

          &:last-child {
            border-right: none;
          }

          .course-block {
            @include linen-texture;
            border-radius: 8rpx;
            padding: 8rpx;
            margin-bottom: 6rpx;
            position: relative;
            overflow: hidden;

            .course-stitch {
              position: absolute;
              top: 0;
              left: 0;
              width: 4rpx;
              height: 100%;
              border-radius: 2rpx;
            }

            .course-name {
              display: block;
              font-size: $font-size-xs;
              font-weight: 600;
              color: $charcoal;
              margin-bottom: 4rpx;
              overflow: hidden;
              text-overflow: ellipsis;
              white-space: nowrap;
            }

            .course-location,
            .course-week {
              display: block;
              font-size: 20rpx;
              color: $wool-medium;
              overflow: hidden;
              text-overflow: ellipsis;
              white-space: nowrap;
            }

            // 课程颜色
            &.course-color-0 {
              @include linen-texture(#fdf2e9);
              .course-stitch {
                background: $terracotta;
              }
            }
            &.course-color-1 {
              @include linen-texture(#edf4e5);
              .course-stitch {
                background: $sage;
              }
            }
            &.course-color-2 {
              @include linen-texture(#ebf0f5);
              .course-stitch {
                background: $indigo;
              }
            }
            &.course-color-3 {
              @include linen-texture(#f5ebeb);
              .course-stitch {
                background: $error;
              }
            }
            &.course-color-4 {
              @include linen-texture(#fdf6e9);
              .course-stitch {
                background: $warning;
              }
            }
            &.course-color-5 {
              @include linen-texture(#e8f4fd);
              .course-stitch {
                background: $info;
              }
            }
            &.course-color-6 {
              @include linen-texture(#f3e5f5);
              .course-stitch {
                background: $wool-medium;
              }
            }
            &.course-color-7 {
              @include linen-texture(#e0f7fa);
              .course-stitch {
                background: $wool-dark;
              }
            }
          }
        }
      }
    }
  }
}

/* 加载状态 */
.loading-state {
  @include fabric-card;
  margin: $spacing-md;
  padding: $spacing-xl;
  text-align: center;

  .loading-spinner {
    width: 48rpx;
    height: 48rpx;
    border: 3rpx solid $linen-sand;
    border-top-color: $terracotta;
    border-radius: 50%;
    animation: spin 1s linear infinite;
    margin: 0 auto $spacing-md;
  }

  .loading-text {
    font-size: $font-size-base;
    color: $wool-medium;
  }
}

/* 空状态 */
.empty-state {
  @include fabric-card;
  margin: $spacing-md;
  padding: $spacing-xl;
  text-align: center;

  .empty-icon-wrap {
    width: 120rpx;
    height: 120rpx;
    @include linen-texture($linen-beige);
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    margin: 0 auto $spacing-lg;
    border: 2rpx dashed $wool-light;

    .empty-icon {
      font-size: 56rpx;
    }
  }

  .empty-title {
    display: block;
    font-size: $font-size-md;
    font-weight: 600;
    color: $charcoal;
    margin-bottom: $spacing-xs;
  }

  .empty-desc {
    display: block;
    font-size: $font-size-sm;
    color: $wool-medium;
    margin-bottom: $spacing-lg;
  }

  .empty-btn {
    @include stitched-button($terracotta, $linen-white);
    width: 60%;
  }
}

/* 选择器 */
.picker-modal {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  z-index: 1000;
  display: flex;
  align-items: flex-end;

  .picker-content {
    width: 100%;
    @include fabric-card;
    border-radius: 24rpx 24rpx 0 0;
    padding-bottom: constant(safe-area-inset-bottom);
    padding-bottom: env(safe-area-inset-bottom);
    animation: slideUp 0.2s ease;

    .picker-header {
      display: flex;
      align-items: center;
      justify-content: space-between;
      padding: $spacing-lg;
      border-bottom: 2rpx dashed $wool-light;

      .picker-title {
        font-size: $font-size-md;
        font-weight: 700;
        color: $charcoal;
      }

      .picker-close {
        width: 48rpx;
        height: 48rpx;
        @include linen-texture($linen-beige);
        border-radius: 50%;
        display: flex;
        align-items: center;
        justify-content: center;

        text {
          font-size: 24rpx;
          color: $wool-medium;
        }
      }
    }

    .picker-list {
      max-height: 400rpx;
      padding: $spacing-md;

      .picker-item {
        padding: $spacing-md;
        margin-bottom: $spacing-xs;
        @include linen-texture($linen-white);
        border-radius: 12rpx;
        border: 2rpx solid $linen-sand;
        display: flex;
        align-items: center;
        position: relative;

        text {
          flex: 1;
          font-size: $font-size-base;
          color: $charcoal;
        }

        &.picker-item-active {
          @include linen-texture(rgba($terracotta, 0.1));
          border-color: $terracotta;

          text {
            color: $terracotta;
            font-weight: 600;
          }

          .item-stitch {
            position: absolute;
            right: $spacing-md;
            top: 50%;
            transform: translateY(-50%);
            width: 32rpx;
            height: 4rpx;
            background: $terracotta;
            border-radius: 2rpx;
          }
        }
      }
    }
  }
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

@keyframes slideUp {
  from {
    transform: translateY(100%);
  }
  to {
    transform: translateY(0);
  }
}
</style>
