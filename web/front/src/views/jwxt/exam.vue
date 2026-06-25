<template>
  <page-meta :page-style="themeStore.pageStyle"></page-meta>
  <view class="page" :style="themeStore.rootStyle">
    <NavBar title="考试安排" />

    <!-- 考试列表 -->
    <view
      v-if="examItems.length > 0"
      class="exam-list"
    >
      <view
        v-for="item in examItems"
        :key="item.serial_num"
        class="exam-item"
        :style="{ animationDelay: item.animDelay }"
      >
        <view class="exam-card">
          <!-- 课程名称 + 日期 + 倒计时 -->
          <view class="exam-header">
            <text class="course-name">
              {{ item.course_name }}
            </text>
            <text
              v-if="formatDate(item.exam_time)"
              class="exam-date"
            >
              {{ formatDate(item.exam_time) }}
            </text>
            <view
              v-if="getCountdown(item.exam_time)"
              class="countdown-tag"
            >
              <text>
                {{ getCountdown(item.exam_time) }}
              </text>
            </view>
          </view>

          <!-- 信息标签行 -->
          <view class="exam-tags">
            <view
              v-if="extractTimeRange(item.exam_time)"
              class="tag tag-time"
            >
              <text class="tag-icon icon icon-clock"></text>
              <text class="tag-text">
                {{ extractTimeRange(item.exam_time) }}
              </text>
            </view>
            <view
              v-if="item.exam_room"
              class="tag tag-room"
            >
              <text class="tag-icon icon icon-map-pin"></text>
              <text class="tag-text">
                {{ item.exam_room }}
              </text>
            </view>
            <view
              v-if="item.seat_num"
              class="tag tag-seat"
            >
              <text class="tag-icon icon icon-armchair"></text>
              <text class="tag-text">
                {{ item.seat_num }}号
              </text>
            </view>
          </view>
        </view>

        <!-- 缝线装饰 -->
        <view class="exam-stitch"></view>
      </view>
    </view>

    <!-- 骨架屏 -->
    <view
      v-else-if="loading"
      class="skeleton-wrap"
    >
      <Skeleton
        type="list"
        :rows="4"
        padding="32rpx"
      />
    </view>

    <!-- 空状态 -->
    <EmptyState
      v-else
      icon="icon icon-file-text"
      title="暂无考试安排"
      description="本学期暂无考试安排或请先绑定教务系统"
    >
      <template #action>
        <button
          class="empty-btn"
          @click="bindAccount"
        >
          <text>
            去绑定
          </text>
        </button>
      </template>
    </EmptyState>
  </view>
</template>

<script setup lang="ts">
import EmptyState from "@/components/common/EmptyState.vue";
import NavBar from "@/components/business/NavBar.vue";
import Skeleton from "@/components/business/Skeleton.vue";
import { useExam } from "@/composables/useExam";
import { usePageRoute } from "@/composables/usePageRoute";
import { ROUTES } from "@/constants";
import { useThemeStore } from "@/stores/theme";

const themeStore = useThemeStore();
usePageRoute(ROUTES.JWXT_EXAM);

const {
  loading,
  examItems,
  formatDate,
  extractTimeRange,
  getCountdown,
  fetchExams,
  bindAccount,
} = useExam();

// 页面初始化
fetchExams();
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

/* 空状态按钮 */
.empty-btn {
  @include stitched-button($terracotta, $linen-white);
  min-width: 240rpx;
  text-align: center;
}
</style>
