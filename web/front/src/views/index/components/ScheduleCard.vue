<template>
  <view class="section schedule-tab-section">
    <!-- 标签栏 -->
    <view class="section-tabs">
      <view
        v-for="tab in tabList"
        :key="tab.key"
        class="tab-item"
        :class="{ active: activeTab === tab.key }"
        @click="switchTab(tab.key)">
        <text class="tab-text">
          {{ tab.label }}
        </text>
      </view>
      <view class="tab-stitch" />
    </view>

    <!-- 课表内容 -->
    <view v-if="activeTab !== 'exam'">
      <!-- loading -->
      <view v-if="scheduleLoading" class="schedule-loading">
        <text>加载中...</text>
      </view>

      <EmptyState
        v-else-if="todayCourses.length === 0"
        icon="icon icon-party-popper"
        :title="courseEmptyText"
        size="sm" />

      <!-- 课程列表 -->
      <view v-else class="schedule-list">
        <view
          v-for="(course, index) in courseItems"
          :key="course.key"
          class="schedule-item fade-in-item"
          :style="{ animationDelay: course.animDelay }">
          <view class="time-axis">
            <text class="time-label">
              {{ course.timeLabel }}
            </text>
            <view class="time-dot" />
            <view v-if="index < courseItems.length - 1" class="time-line" />
          </view>
          <view class="course-card">
            <view class="card-stitch-left" />
            <view class="card-stitch-right" />
            <text class="course-name">
              {{ course.course_name }}
            </text>
            <text class="course-room">
              {{ course.class_room }}
            </text>
          </view>
        </view>
      </view>
    </view>

    <!-- 考试内容 -->
    <view v-else>
      <!-- loading -->
      <view v-if="examLoading" class="schedule-loading">
        <text>加载中...</text>
      </view>

      <EmptyState
        v-else-if="examList.length === 0"
        icon="icon icon-check-circle"
        title="暂无考试安排"
        size="sm" />

      <!-- 考试列表 -->
      <view v-else class="schedule-list">
        <view
          v-for="(exam, index) in examItems"
          :key="exam.key"
          class="schedule-item fade-in-item"
          :style="{ animationDelay: exam.animDelay }">
          <view class="time-axis">
            <text class="time-label exam-day">
              {{ exam.dayLabel }}
            </text>
            <view class="time-dot" />
            <view v-if="index < examItems.length - 1" class="time-line" />
          </view>
          <view class="course-card">
            <view class="card-stitch-left" />
            <view class="card-stitch-right" />
            <text class="course-name">
              {{ exam.course_name }}
              <text class="course-date"> · {{ exam.dateStr }} </text>
            </text>
            <text class="course-room">
              {{ exam.timeRange }} · {{ exam.exam_room }} · 座位{{
                exam.seat_num
              }}
            </text>
          </view>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from "vue";

import EmptyState from "@/components/common/EmptyState.vue";
import { useSchedule } from "@/composables/useSchedule";
import { SECTION_TIME } from "@/constants";
import { getCurrentSemester } from "@/utils/semester";

const tabList = [
  { key: "today", label: "今日课表" },
  { key: "tomorrow", label: "明日课表" },
  { key: "exam", label: "最近考试" },
] as const;

type TabKey = "today" | "tomorrow" | "exam";

const activeTab = ref<TabKey>("today");

const {
  courses: todayCourses,
  loading: scheduleLoading,
  exams: examList,
  examLoading,
  fetchByDate,
  fetchExams,
} = useSchedule();

// 预计算课程列表项（含动画延迟、时间标签）
const courseItems = computed(() =>
  todayCourses.value.map((course, index) => ({
    ...course,
    key: `${course.course_name}-${course.section}-${index}`,
    timeLabel: SECTION_TIME[course.section] || `${course.section}`,
    animDelay: `${(index % 8) * 0.06}s`,
  })),
);

const courseEmptyText = computed(() =>
  activeTab.value === "today" ? "今天没课，享受自由时光吧！" : "明天没课～",
);

// 考试时间解析
function parseExamDateTime(t: string | undefined) {
  if (!t) {
    return null;
  }
  const m = t.match(
    /(\d{4})-(\d{2})-(\d{2}) (\d{2}):(\d{2})[~-](\d{2}):(\d{2})/,
  );
  if (!m) {
    return null;
  }
  const date = new Date(+m[1], +m[2] - 1, +m[3]);
  return {
    date,
    dateStr: `${m[2]}-${m[3]}`,
    startTime: `${m[4]}:${m[5]}`,
    endTime: `${m[6]}:${m[7]}`,
  };
}

function formatDate(d: Date): string {
  const y = d.getFullYear();
  const m = String(d.getMonth() + 1).padStart(2, "0");
  const day = String(d.getDate()).padStart(2, "0");
  return `${y}-${m}-${day}`;
}

function currentSemester(): string {
  return getCurrentSemester().current;
}

// 预计算考试列表项
const examItems = computed(() =>
  examList.value.map((exam, index) => {
    const p = parseExamDateTime(exam.exam_time);
    const now = new Date();
    const today = new Date(now.getFullYear(), now.getMonth(), now.getDate());
    let dayLabel = exam.exam_time || "";
    if (p) {
      const diff = Math.ceil((p.date.getTime() - today.getTime()) / 86400000);
      if (diff === 0) {
        dayLabel = "今天";
      } else if (diff === 1) {
        dayLabel = "明天";
      } else if (diff === -1) {
        dayLabel = "昨天";
      } else if (diff > 0) {
        dayLabel = `${diff}天后`;
      } else {
        dayLabel = `${Math.abs(diff)}天前`;
      }
    }
    return {
      ...exam,
      key: `${exam.exam_time}-${index}`,
      dayLabel,
      dateStr: p ? p.dateStr : "",
      timeRange: p ? `${p.startTime}-${p.endTime}` : "",
      animDelay: `${(index % 8) * 0.06}s`,
    };
  }),
);

const props = defineProps<{
  refreshTick?: number;
}>();

// 首次加载 + 监听刷新信号
onMounted(() => {
  switchTab(activeTab.value);
});

watch(
  () => props.refreshTick,
  () => {
    switchTab(activeTab.value);
  },
);

function switchTab(tab: TabKey) {
  activeTab.value = tab;
  if (tab === "today") {
    fetchByDate(formatDate(new Date()));
  } else if (tab === "tomorrow") {
    const d = new Date();
    d.setDate(d.getDate() + 1);
    fetchByDate(formatDate(d));
  } else {
    fetchExams(currentSemester());
  }
}
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";

.section {
  margin-bottom: $spacing-lg;
}

/* 标签栏 */
.section-tabs {
  display: flex;
  gap: 0;
  position: relative;
  margin-bottom: $spacing-md;
  border-bottom: 2rpx solid $wool-light;

  .tab-item {
    flex: 1;
    text-align: center;
    padding: 20rpx 0 16rpx;
    position: relative;
    cursor: pointer;
    transition: all $transition-fast;

    .tab-text {
      font-size: $font-size-sm;
      font-weight: 500;
      color: $wool-medium;
      transition: all $transition-fast;
      letter-spacing: 1rpx;
    }

    &.active {
      .tab-text {
        font-weight: 700;
        color: $charcoal;
      }

      &::after {
        content: "";
        position: absolute;
        bottom: -2rpx;
        left: 20%;
        right: 20%;
        height: 4rpx;
        background: $terracotta;
        border-radius: 2rpx;
      }
    }
  }

  .tab-stitch {
    display: none;
  }
}

.schedule-loading {
  @include fabric-card;
  padding: $spacing-lg 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 180rpx;
}

.schedule-list {
  padding-left: 0;
}

.schedule-item {
  display: flex;
  align-items: stretch;
  margin-bottom: $spacing-md;
  position: relative;

  &:last-child {
    margin-bottom: 0;
  }
}

/* 时间轴 */
.time-axis {
  display: flex;
  flex-direction: column;
  align-items: center;
  width: 90rpx;
  flex-shrink: 0;
  padding-top: 12rpx;
  position: relative;

  .time-label {
    font-size: $font-size-xs;
    font-weight: 700;
    color: $charcoal;
    letter-spacing: 0.5rpx;
    margin-bottom: 10rpx;
    background: $linen-cream;
    padding: 0 4rpx;
    z-index: 1;
  }

  .time-dot {
    width: 18rpx;
    height: 18rpx;
    border-radius: 50%;
    flex-shrink: 0;
    z-index: 1;
    border: 3rpx solid $linen-white;
    box-shadow: 0 2rpx 6rpx rgba(0, 0, 0, 0.1);
    position: relative;

    &::after {
      content: "";
      position: absolute;
      top: 2rpx;
      left: 2rpx;
      right: 2rpx;
      bottom: 2rpx;
      border-radius: 50%;
      border: 1rpx dashed rgba(255, 255, 255, 0.4);
    }
  }

  .time-line {
    position: absolute;
    top: 72rpx;
    bottom: -$spacing-md;
    width: 2rpx;
    background: repeating-linear-gradient(
      to bottom,
      $wool-light 0rpx,
      $wool-light 6rpx,
      transparent 6rpx,
      transparent 12rpx
    );
    left: 50%;
    transform: translateX(-50%);
  }
}

/* 课程卡片 */
.course-card {
  flex: 1;
  margin-left: $spacing-md;
  border-radius: 20rpx;
  padding: $spacing-md $spacing-lg;
  position: relative;
  overflow: hidden;
  border: 1rpx solid rgba(0, 0, 0, 0.04);
  box-shadow:
    0 4rpx 20rpx rgba(0, 0, 0, 0.05),
    inset 0 1rpx 0 rgba(255, 255, 255, 0.8);
  display: flex;
  flex-direction: column;
  transition: all $transition-base;

  &:active {
    transform: translateY(2rpx);
    box-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.05);
  }

  .card-stitch-left,
  .card-stitch-right {
    position: absolute;
    width: 2rpx;
    top: 20rpx;
    bottom: 20rpx;
    background: repeating-linear-gradient(
      180deg,
      transparent 0,
      transparent 10rpx,
      $wool-light 10rpx,
      $wool-light 18rpx
    );
    opacity: 0.35;
    pointer-events: none;
  }

  .card-stitch-left {
    left: 14rpx;
  }
  .card-stitch-right {
    right: 14rpx;
  }

  .course-name {
    font-size: $font-size-base;
    font-weight: 700;
    margin-bottom: 8rpx;
    position: relative;
    z-index: 1;
  }

  .course-room {
    font-size: $font-size-xs;
    line-height: 1.4;
    position: relative;
    z-index: 1;
  }
}

/* 配色轮换 */
.schedule-item:nth-child(6n + 1) .time-dot {
  background: $terracotta-light;
}
.schedule-item:nth-child(6n + 1) .course-card {
  @include linen-texture($linen-white);
  .course-name {
    color: $terracotta-dark;
  }
  .course-room {
    color: $terracotta-light;
  }
}

.schedule-item:nth-child(6n + 2) .time-dot {
  background: $indigo-light;
}
.schedule-item:nth-child(6n + 2) .course-card {
  @include linen-texture($linen-white);
  .course-name {
    color: $indigo;
  }
  .course-room {
    color: $indigo-light;
  }
}

.schedule-item:nth-child(6n + 3) .time-dot {
  background: $sage;
}
.schedule-item:nth-child(6n + 3) .course-card {
  @include linen-texture($linen-white);
  .course-name {
    color: $sage;
  }
  .course-room {
    color: $sage-light;
  }
}

.schedule-item:nth-child(6n + 4) .time-dot {
  background: $error;
}
.schedule-item:nth-child(6n + 4) .course-card {
  @include linen-texture($linen-white);
  .course-name {
    color: $error;
  }
  .course-room {
    color: $error;
  }
}

.schedule-item:nth-child(6n + 5) .time-dot {
  background: $warning;
}
.schedule-item:nth-child(6n + 5) .course-card {
  @include linen-texture($linen-white);
  .course-name {
    color: $warning;
  }
  .course-room {
    color: $warning;
  }
}

.schedule-item:nth-child(6n + 6) .time-dot {
  background: $indigo-light;
}
.schedule-item:nth-child(6n + 6) .course-card {
  @include linen-texture($linen-white);
  .course-name {
    color: $indigo;
  }
  .course-room {
    color: $indigo-light;
  }
}
</style>
