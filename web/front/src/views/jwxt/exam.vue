<template>
  <page-meta :page-style="themeStore.pageStyle"></page-meta>
  <view class="page" :style="themeStore.rootStyle">
    <NavBar title="考试安排" />
    <!-- 考试列表 -->
    <view class="exam-list" v-if="examList && examList.length">
      <view
        class="exam-item"
        v-for="(item, index) in examList"
        :key="item.serial_num"
        :style="{ animationDelay: index * 0.05 + 's' }">
        <view class="exam-card">
          <!-- 课程名称 + 日期 + 倒计时（一行） -->
          <view class="exam-header">
            <text class="course-name">{{ item.course_name }}</text>
            <text class="exam-date" v-if="parseExamDate(item.exam_time)">
              {{ formatDate(item.exam_time) }}
            </text>
            <view class="countdown-tag" v-if="getCountdown(item.exam_time)">
              <text>{{ getCountdown(item.exam_time) }}</text>
            </view>
          </view>

          <!-- 信息标签行 -->
          <view class="exam-tags">
            <view class="tag tag-time" v-if="extractTimeRange(item.exam_time)">
              <text class="tag-icon icon icon-clock"></text>
              <text class="tag-text">{{
                extractTimeRange(item.exam_time)
              }}</text>
            </view>
            <view class="tag tag-room" v-if="item.exam_room">
              <text class="tag-icon icon icon-map-pin"></text>
              <text class="tag-text">{{ item.exam_room }}</text>
            </view>
            <view class="tag tag-seat" v-if="item.seat_num">
              <text class="tag-icon icon icon-armchair"></text>
              <text class="tag-text">{{ item.seat_num }}号</text>
            </view>
          </view>
        </view>

        <!-- 缝线装饰 -->
        <view class="exam-stitch"></view>
      </view>
    </view>

    <!-- 骨架屏 -->
    <view class="skeleton-wrap" v-else-if="loading">
      <Skeleton type="list" :rows="4" padding="32rpx" />
    </view>

    <!-- 空状态 -->
    <view class="empty-state" v-else>
      <view class="empty-icon-wrap">
        <text class="empty-icon icon icon-file-text"></text>
      </view>
      <text class="empty-title">暂无考试安排</text>
      <text class="empty-desc">本学期暂无考试安排或请先绑定教务系统</text>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from "vue";
import { onPullDownRefresh } from "@dcloudio/uni-app";
import NavBar from "@/components/business/NavBar.vue";
import Skeleton from "@/components/business/Skeleton.vue";
import { usePageRoute } from "@/composables/usePageRoute";
import { jwxtApi } from "@/api";
import { ROUTES } from "@/constants";
import type { JwxtExamSchedule } from "@/api/types";
import { getCurrentSemester } from "@/utils/semester";
import { useThemeStore } from "@/stores/theme";

const themeStore = useThemeStore();
usePageRoute(ROUTES.JWXT_EXAM);

const loading = ref(false);
const rawExamList = ref<JwxtExamSchedule[]>([]);

// 解析考试时间的日期对象
function parseExamDate(examTime: string): Date | null {
  if (!examTime) return null;
  const match = examTime.match(/(\d{4})[年-](\d{1,2})[月-](\d{1,2})/);
  if (!match) return null;
  return new Date(
    parseInt(match[1]),
    parseInt(match[2]) - 1,
    parseInt(match[3]),
  );
}

// 过滤已结束的考试并按时间排序
const examList = computed(() => {
  const now = new Date();
  now.setHours(0, 0, 0, 0);

  return rawExamList.value
    .filter((item) => {
      const examDate = parseExamDate(item.exam_time);
      if (!examDate) return true; // 无法解析的保留
      examDate.setHours(0, 0, 0, 0);
      return examDate >= now;
    })
    .sort((a, b) => {
      const dateA = parseExamDate(a.exam_time);
      const dateB = parseExamDate(b.exam_time);
      if (!dateA && !dateB) return 0;
      if (!dateA) return 1;
      if (!dateB) return -1;
      return dateA.getTime() - dateB.getTime();
    });
});

// 格式化日期（月日）
function formatDate(examTime: string) {
  if (!examTime) return "";
  const match = examTime.match(/(\d{4})[年-](\d{1,2})[月-](\d{1,2})/);
  if (!match) return "";
  const month = match[2].padStart(2, "0");
  const day = match[3].padStart(2, "0");
  return `${month}月${day}日`;
}

// 提取时间范围（如 09:00-11:00）
function extractTimeRange(examTime: string) {
  if (!examTime) return "";
  const match = examTime.match(/(\d{1,2}:\d{2})\s*[-~]\s*(\d{1,2}:\d{2})/);
  if (!match) return "";
  return `${match[1]}-${match[2]}`;
}

function getCountdown(examTime: string) {
  if (!examTime) return "";

  const examDate = parseExamDate(examTime);
  if (!examDate) return "";

  const now = new Date();
  const today = new Date(now.getFullYear(), now.getMonth(), now.getDate());
  const diff = Math.ceil((examDate.getTime() - today.getTime()) / 86400000);

  if (diff < 0) return "已结束";
  if (diff === 0) return "今天";
  if (diff === 1) return "明天";
  return `${diff}天后`;
}

function goBind() {
  uni.navigateTo({ url: ROUTES.USER_BIND });
}

async function fetchExams() {
  loading.value = true;
  try {
    const currentSemester = getCurrentSemester().current;
    const res = await jwxtApi.getExam({ semester: currentSemester });
    rawExamList.value = res;
  } catch (error) {
    // 错误已处理
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  fetchExams();
});

// 下拉刷新
onPullDownRefresh(() => {
  fetchExams().finally(() => {
    uni.stopPullDownRefresh();
  });
});
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";
.page {
  min-height: 100vh;
  @include linen-texture($linen-cream);
  padding: 0;
  padding-bottom: 180rpx;
}

/* 考试列表 */
.exam-list {
  padding: 0 $spacing-md;
  margin-top: $spacing-md;

  .exam-item {
    @include fabric-card;
    overflow: hidden;
    position: relative;
    margin-bottom: $spacing-md;
    animation: fadeIn 0.3s ease forwards;
    opacity: 0;

    .exam-card {
      padding: $spacing-md;
      padding-left: 40rpx;
    }

    .exam-header {
      display: flex;
      align-items: center;
      flex-wrap: wrap;
      gap: 12rpx;
      margin-bottom: 12rpx;

      .course-name {
        font-size: $font-size-lg;
        font-weight: 700;
        color: $charcoal;
        line-height: 1.4;
      }

      .exam-date {
        font-size: $font-size-sm;
        color: $wool-medium;
        font-weight: 500;
      }

      .countdown-tag {
        margin-left: auto;
        @include fabric-tag($warning, $linen-white);
        padding: 4rpx 12rpx;

        text {
          font-size: $font-size-xs;
          font-weight: 600;
        }
      }
    }

    .exam-tags {
      display: flex;
      flex-wrap: wrap;
      gap: 12rpx;

      .tag {
        display: inline-flex;
        align-items: center;
        padding: 8rpx 16rpx;
        @include linen-texture($linen-white);
        border-radius: 8rpx;
        border: 1rpx solid $linen-sand;

        .tag-icon {
          font-size: 20rpx;
          margin-right: 6rpx;
        }

        .tag-text {
          font-size: $font-size-sm;
          color: $charcoal;
          font-weight: 500;
        }

        &.tag-seat {
          background: rgba($terracotta, 0.08);
          border-color: rgba($terracotta, 0.3);

          .tag-text {
            color: $terracotta;
            font-weight: 600;
          }
        }
      }
    }

    .exam-stitch {
      position: absolute;
      left: 24rpx;
      top: 24rpx;
      bottom: 24rpx;
      width: 2rpx;
      background: repeating-linear-gradient(
        180deg,
        transparent 0,
        transparent 12rpx,
        $wool-light 12rpx,
        $wool-light 24rpx
      );
      opacity: 0.4;
    }
  }
}

@keyframes fadeIn {
  from {
    opacity: 0;
    transform: translateY(10rpx);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

/* 加载状态 */
.loading-state,
.empty-state {
  @include fabric-card;
  margin: 0 $spacing-md;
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

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}
</style>
