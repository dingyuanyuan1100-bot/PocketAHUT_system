<template>
  <view class="page">
    <!-- 学期筛选 -->
    <view class="filter-bar" @click="showSemesterPicker = true">
      <view class="bar-texture"></view>
      <view class="bar-content">
        <text class="bar-icon">📅</text>
        <text class="bar-value">{{ currentSemester }}</text>
        <text class="bar-arrow">›</text>
      </view>
    </view>

    <!-- 成绩列表 -->
    <view class="grade-list" v-if="gradeList && gradeList.length">
      <view
        class="grade-card"
        v-for="item in gradeList"
        :key="item.serial_number">
        <!-- 左侧分数 -->
        <view
          class="score-section"
          :class="'level-' + getScoreLevel(item.score)">
          <text class="score-num">{{ item.score }}</text>
          <text class="score-label">{{ getScoreLabel(item.score) }}</text>
        </view>

        <!-- 右侧信息 -->
        <view class="info-section">
          <text class="course-name">{{ item.course_name }}</text>
          <view class="meta-row">
            <text class="meta-item">{{ item.course_nature }}</text>
            <text class="meta-dot">·</text>
            <text class="meta-item">学分 {{ item.credit }}</text>
            <text class="meta-dot">·</text>
            <text class="meta-item">绩点 {{ item.gpa }}</text>
          </view>
        </view>

        <!-- 缝线装饰 -->
        <view class="card-stitch"></view>
      </view>
    </view>

    <!-- 加载状态 -->
    <view class="loading-state" v-else-if="loading">
      <view class="loading-spinner"></view>
      <text class="loading-text">加载中...</text>
    </view>

    <!-- 空状态 -->
    <view class="empty-state" v-else>
      <view class="empty-icon">📋</view>
      <text class="empty-title">暂无成绩数据</text>
      <button class="empty-btn" @click="goBind">绑定账号</button>
    </view>

    <!-- 学期选择器 -->
    <view
      class="picker-modal"
      v-if="showSemesterPicker"
      @click="showSemesterPicker = false">
      <view class="picker-content" @click.stop>
        <view class="picker-header">
          <text class="picker-title">选择学期</text>
          <view class="picker-close" @click="showSemesterPicker = false"
            >✕</view
          >
        </view>
        <view class="picker-list">
          <view
            class="picker-item"
            :class="{ active: currentSemester === sem }"
            v-for="sem in semesterList"
            :key="sem"
            @click="selectSemester(sem)">
            {{ sem }}
          </view>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from "vue";
import { jwxtApi } from "@/api";
import type { JwxtGrade } from "@/api/types";
import { getCurrentSemester, getSemesterList } from "@/utils/semester";

const loading = ref(false);
const showSemesterPicker = ref(false);
const gradeList = ref<JwxtGrade[]>([]);

const currentSemester = ref(getCurrentSemester().current);
const semesterList = getSemesterList(8);

function getScoreLevel(score: string) {
  // 中文成绩等级
  const scoreStr = score.trim();
  if (scoreStr === "优" || scoreStr === "优秀") return "excellent";
  if (scoreStr === "良" || scoreStr === "良好") return "good";
  if (scoreStr === "中" || scoreStr === "中等") return "medium";
  if (scoreStr === "及格" || scoreStr === "合格") return "pass";
  if (scoreStr === "不及格" || scoreStr === "不合格") return "fail";

  // 数字成绩
  const num = parseFloat(score);
  if (isNaN(num)) return "unknown";
  if (num >= 90) return "excellent";
  if (num >= 80) return "good";
  if (num >= 70) return "medium";
  if (num >= 60) return "pass";
  return "fail";
}

function getScoreLabel(score: string) {
  // 中文成绩等级直接返回
  const scoreStr = score.trim();
  if (scoreStr === "优") return "优秀";
  if (scoreStr === "良") return "良好";
  if (scoreStr === "中") return "中等";
  if (scoreStr === "及格") return "及格";
  if (scoreStr === "合格") return "及格";
  if (scoreStr === "不及格" || scoreStr === "不合格") return "不及格";
  if (["优秀", "良好", "中等"].includes(scoreStr)) return scoreStr;

  // 数字成绩
  const num = parseFloat(score);
  if (isNaN(num)) return "";
  if (num >= 90) return "优秀";
  if (num >= 80) return "良好";
  if (num >= 70) return "中等";
  if (num >= 60) return "及格";
  return "不及格";
}

function selectSemester(sem: string) {
  currentSemester.value = sem;
  showSemesterPicker.value = false;
  fetchGrades();
}

function goBind() {
  uni.navigateTo({ url: "/pages/user/bind" });
}

async function fetchGrades() {
  loading.value = true;
  try {
    const res = await jwxtApi.getGrades({ semester: currentSemester.value });
    gradeList.value = res || [];
  } catch (error) {
    gradeList.value = [];
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  fetchGrades();
});
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";

.page {
  min-height: 100vh;
  @include linen-texture($linen-cream);
  padding: $spacing-sm;
  padding-bottom: 180rpx;
}

/* 筛选栏 */
.filter-bar {
  @include fabric-card;
  margin-bottom: $spacing-sm;
  overflow: hidden;

  .bar-texture {
    height: 6rpx;
    @include canvas-texture($indigo);
    opacity: 0.8;
  }

  .bar-content {
    display: flex;
    align-items: center;
    padding: $spacing-sm $spacing-md;

    .bar-icon {
      font-size: 24rpx;
      margin-right: $spacing-sm;
    }

    .bar-value {
      flex: 1;
      font-size: $font-size-base;
      font-weight: 600;
      color: $charcoal;
    }

    .bar-arrow {
      font-size: 20rpx;
      color: $wool-medium;
    }
  }
}

/* 成绩列表 */
.grade-list {
  .grade-card {
    @include fabric-card;
    display: flex;
    align-items: center;
    margin-bottom: $spacing-xs;
    padding: 0;
    position: relative;
    overflow: hidden;

    .score-section {
      width: 100rpx;
      padding: $spacing-sm;
      display: flex;
      flex-direction: column;
      align-items: center;
      justify-content: center;
      border-right: 2rpx dashed $linen-sand;

      .score-num {
        font-size: $font-size-lg;
        font-weight: 700;
      }

      .score-label {
        font-size: $font-size-xs;
        margin-top: 4rpx;
      }

      &.level-excellent {
        @include linen-texture(rgba($sage, 0.15));
        .score-num,
        .score-label {
          color: $sage;
        }
      }

      &.level-good {
        @include linen-texture(rgba($indigo, 0.12));
        .score-num,
        .score-label {
          color: $indigo;
        }
      }

      &.level-medium {
        @include linen-texture(rgba($warning, 0.12));
        .score-num,
        .score-label {
          color: $warning;
        }
      }

      &.level-pass {
        @include linen-texture(rgba($indigo-light, 0.15));
        .score-num,
        .score-label {
          color: $indigo;
        }
      }

      &.level-fail {
        @include linen-texture(rgba($error, 0.12));
        .score-num,
        .score-label {
          color: $error;
        }
      }
    }

    .info-section {
      flex: 1;
      padding: $spacing-sm $spacing-md;

      .course-name {
        display: block;
        font-size: $font-size-base;
        font-weight: 600;
        color: $charcoal;
        margin-bottom: 6rpx;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
      }

      .meta-row {
        display: flex;
        align-items: center;

        .meta-item {
          font-size: $font-size-xs;
          color: $wool-medium;
        }

        .meta-dot {
          margin: 0 6rpx;
          color: $wool-light;
        }
      }
    }

    .card-stitch {
      position: absolute;
      left: 16rpx;
      top: 16rpx;
      bottom: 16rpx;
      width: 2rpx;
      background: repeating-linear-gradient(
        180deg,
        transparent 0,
        transparent 8rpx,
        $wool-light 8rpx,
        $wool-light 16rpx
      );
      opacity: 0.3;
    }
  }
}

/* 加载状态 */
.loading-state {
  @include fabric-card;
  padding: $spacing-lg;
  text-align: center;

  .loading-spinner {
    width: 40rpx;
    height: 40rpx;
    border: 2rpx solid $linen-sand;
    border-top-color: $terracotta;
    border-radius: 50%;
    animation: spin 1s linear infinite;
    margin: 0 auto $spacing-sm;
  }

  .loading-text {
    font-size: $font-size-sm;
    color: $wool-medium;
  }
}

/* 空状态 */
.empty-state {
  @include fabric-card;
  padding: $spacing-lg;
  text-align: center;

  .empty-icon {
    font-size: 64rpx;
    margin-bottom: $spacing-sm;
    display: block;
  }

  .empty-title {
    font-size: $font-size-md;
    color: $wool-dark;
    margin-bottom: $spacing-md;
    display: block;
  }

  .empty-btn {
    @include stitched-button($terracotta, $linen-white);
    width: 50%;
  }
}

/* 选择器 */
.picker-modal {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.5);
  z-index: 1000;
  display: flex;
  align-items: flex-end;

  .picker-content {
    width: 100%;
    @include fabric-card;
    border-radius: 24rpx 24rpx 0 0;
    animation: slideUp 0.2s ease;

    .picker-header {
      display: flex;
      align-items: center;
      justify-content: space-between;
      padding: $spacing-md;
      border-bottom: 2rpx dashed $wool-light;

      .picker-title {
        font-size: $font-size-md;
        font-weight: 600;
        color: $charcoal;
      }

      .picker-close {
        color: $wool-medium;
        font-size: 24rpx;
      }
    }

    .picker-list {
      padding: $spacing-sm;

      .picker-item {
        padding: $spacing-sm $spacing-md;
        margin-bottom: 8rpx;
        @include linen-texture($linen-white);
        border-radius: 10rpx;
        border: 1rpx solid $linen-sand;
        font-size: $font-size-sm;
        color: $charcoal;

        &.active {
          @include linen-texture(rgba($terracotta, 0.1));
          border-color: $terracotta;
          color: $terracotta;
          font-weight: 600;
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
