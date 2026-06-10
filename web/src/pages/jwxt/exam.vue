<template>
  <view class="page">
    <!-- 考试列表 -->
    <view class="exam-list" v-if="examList && examList.length">
      <view
        class="exam-item"
        v-for="(item, index) in examList"
        :key="item.serial_num"
        :style="{ animationDelay: index * 0.05 + 's' }">
        <view class="exam-header">
          <view class="header-texture"></view>
          <view class="header-content">
            <view class="course-wrap">
              <text class="course-name">{{ item.course_name }}</text>
            </view>
            <view class="countdown-tag" v-if="getCountdown(item.exam_time)">
              <text>{{ getCountdown(item.exam_time) }}</text>
            </view>
          </view>
        </view>

        <view class="exam-body">
          <view class="info-grid">
            <view class="info-item">
              <view class="info-icon-wrap">
                <text class="info-icon">🕐</text>
              </view>
              <view class="info-content">
                <text class="info-label">考试时间</text>
                <text class="info-value">{{
                  formatExamTime(item.exam_time)
                }}</text>
              </view>
            </view>

            <view class="info-item">
              <view class="info-icon-wrap">
                <text class="info-icon">📍</text>
              </view>
              <view class="info-content">
                <text class="info-label">考场</text>
                <text class="info-value">{{ item.exam_room }}</text>
              </view>
            </view>

            <view class="info-item highlight">
              <view class="info-icon-wrap highlight-icon">
                <text class="info-icon">💺</text>
              </view>
              <view class="info-content">
                <text class="info-label">座位号</text>
                <text class="info-value highlight-value">{{
                  item.seat_num
                }}</text>
              </view>
            </view>

            <view class="info-item">
              <view class="info-icon-wrap">
                <text class="info-icon">🏫</text>
              </view>
              <view class="info-content">
                <text class="info-label">校区</text>
                <text class="info-value">{{
                  item.exam_campus || item.campus
                }}</text>
              </view>
            </view>
          </view>
        </view>

        <!-- 缝线装饰 -->
        <view class="exam-stitch"></view>
      </view>
    </view>

    <!-- 加载状态 -->
    <view class="loading-state" v-else-if="loading">
      <view class="loading-spinner"></view>
      <text class="loading-text">正在加载考试安排...</text>
    </view>

    <!-- 空状态 -->
    <view class="empty-state" v-else>
      <view class="empty-icon-wrap">
        <text class="empty-icon">📝</text>
      </view>
      <text class="empty-title">暂无考试安排</text>
      <text class="empty-desc">本学期暂无考试安排或请先绑定教务系统</text>
      <button class="empty-btn" @click="goBind">去绑定</button>
    </view>

  </view>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from "vue";
import { jwxtApi } from "@/api";
import type { JwxtExamSchedule } from "@/api/types";
import { getCurrentSemester } from "@/utils/semester";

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
    parseInt(match[3])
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

function formatExamTime(time: string) {
  if (!time) return "";
  return time.replace(/\s+/g, " ");
}

function getCountdown(examTime: string) {
  if (!examTime) return "";

  const examDate = parseExamDate(examTime);
  if (!examDate) return "";

  const now = new Date();
  const diff = examDate.getTime() - now.getTime();
  const days = Math.floor(diff / (1000 * 60 * 60 * 24));

  if (days < 0) return "已结束";
  if (days === 0) return "今天";
  if (days === 1) return "明天";
  return `${days}天后`;
}

function goBind() {
  uni.navigateTo({ url: "/pages/user/bind" });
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
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";
.page {
  min-height: 100vh;
  @include linen-texture($linen-cream);
  padding: $spacing-md;
  padding-bottom: 180rpx;
}

/* 考试列表 */
.exam-list {
  .exam-item {
    @include fabric-card;
    overflow: hidden;
    position: relative;
    margin-bottom: $spacing-md;
    animation: fadeIn 0.3s ease forwards;
    opacity: 0;

    .exam-header {
      position: relative;

      .header-texture {
        height: 100rpx;
        @include canvas-texture($terracotta);
        opacity: 0.85;
      }

      .header-content {
        position: relative;
        display: flex;
        align-items: center;
        justify-content: space-between;
        padding: $spacing-md;
        padding-top: 28rpx;

        .course-wrap {
          flex: 1;

          .course-name {
            font-size: $font-size-lg;
            font-weight: 700;
            color: $charcoal;
          }
        }

        .countdown-tag {
          @include fabric-tag($warning, $linen-white);
          padding: 8rpx 20rpx;

          text {
            font-size: $font-size-xs;
            font-weight: 600;
          }
        }
      }
    }

    .exam-body {
      padding: $spacing-md;

      .info-grid {
        display: grid;
        grid-template-columns: repeat(2, 1fr);
        gap: $spacing-md;

        .info-item {
          display: flex;
          align-items: center;
          padding: $spacing-sm;
          @include linen-texture($linen-white);
          border-radius: 12rpx;
          border: 1rpx solid $linen-sand;

          .info-icon-wrap {
            width: 48rpx;
            height: 48rpx;
            @include linen-texture($linen-beige);
            border-radius: 12rpx;
            display: flex;
            align-items: center;
            justify-content: center;
            margin-right: $spacing-sm;

            .info-icon {
              font-size: 24rpx;
            }

            &.highlight-icon {
              @include linen-texture(rgba($terracotta, 0.15));
              border: 2rpx solid $terracotta;
            }
          }

          .info-content {
            .info-label {
              display: block;
              font-size: $font-size-xs;
              color: $wool-medium;
              margin-bottom: 4rpx;
            }

            .info-value {
              font-size: $font-size-base;
              font-weight: 600;
              color: $charcoal;

              &.highlight-value {
                color: $terracotta;
              }
            }
          }

          &.highlight {
            @include linen-texture(rgba($terracotta, 0.05));
            border: 2rpx solid rgba($terracotta, 0.3);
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

    .exam-tip {
      margin: $spacing-sm $spacing-md $spacing-md;
      @include canvas-texture(rgba($warning, 0.1));
      border-radius: 12rpx;
      padding: $spacing-sm;
      display: flex;
      align-items: center;

      .tip-icon {
        font-size: 20rpx;
        margin-right: $spacing-sm;
      }

      .tip-text {
        font-size: $font-size-xs;
        color: $wool-dark;
        line-height: 1.6;
      }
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
