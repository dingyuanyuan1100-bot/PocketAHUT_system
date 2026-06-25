<template>
  <view v-if="visible" class="detail-modal" @click="$emit('close')">
    <view class="detail-content" @click.stop>
      <view class="detail-header">
        <text class="detail-title">
          {{ courseName }}
        </text>
        <view class="detail-close" @click="$emit('close')">
          <text class="icon icon-x" />
        </view>
      </view>

      <view v-if="loading" class="detail-loading">
        <view class="loading-spinner" />
        <text class="detail-loading-text"> 加载中... </text>
      </view>

      <template v-else-if="data">
        <view class="detail-top">
          <view
            class="score-card total-card"
            :class="'level-' + scoreLevel(data.total_score)">
            <text class="score-card-label"> 总成绩 </text>
            <text class="score-card-num">
              {{ data.total_score }}
            </text>
          </view>
          <view v-if="data.final_exam_score !== ''" class="score-card">
            <text class="score-card-label"> 期末成绩 </text>
            <text class="score-card-num exam-color">
              {{ data.final_exam_score }}
            </text>
          </view>
          <view v-if="data.lab_score !== ''" class="score-card">
            <text class="score-card-label"> 实验成绩 </text>
            <text class="score-card-num lab-color">
              {{ data.lab_score }}
            </text>
          </view>
          <view v-if="data.regular_score !== ''" class="score-card">
            <text class="score-card-label"> 平时成绩 </text>
            <text class="score-card-num regular-color">
              {{ data.regular_score }}
            </text>
          </view>
        </view>

        <view class="detail-bottom">
          <text class="ratio-title"> 成绩构成占比 </text>

          <view v-if="data.final_exam_ratio" class="bar-row">
            <view class="bar-label">
              <text>期末考核 {{ data.final_exam_ratio }}</text>
              <text
                >得分{{ data.final_exam_score }}，加权{{
                  weighted(data.final_exam_score, data.final_exam_ratio)
                }}分</text
              >
            </view>
            <view class="bar-wrap">
              <view
                class="bar-fill exam-bar"
                :style="{ width: percent(data.final_exam_ratio) }" />
            </view>
          </view>

          <view
            v-if="data.lab_ratio && data.lab_ratio !== '0%'"
            class="bar-row">
            <view class="bar-label">
              <text>实验实训 {{ data.lab_ratio }}</text>
              <text
                >得分{{ data.lab_score }}，加权{{
                  weighted(data.lab_score, data.lab_ratio)
                }}分</text
              >
            </view>
            <view class="bar-wrap">
              <view
                class="bar-fill lab-bar"
                :style="{ width: percent(data.lab_ratio) }" />
            </view>
          </view>

          <view v-if="data.regular_ratio" class="bar-row">
            <view class="bar-label">
              <text>平时分 {{ data.regular_ratio }}</text>
              <text
                >得分{{ data.regular_score }}，加权{{
                  weighted(data.regular_score, data.regular_ratio)
                }}分</text
              >
            </view>
            <view class="bar-wrap">
              <view
                class="bar-fill regular-bar"
                :style="{ width: percent(data.regular_ratio) }" />
            </view>
          </view>

          <view class="bar-total">
            <text>
              总分 = {{ weighted(data.final_exam_score, data.final_exam_ratio)
              }}<text v-if="data.lab_ratio && data.lab_ratio !== '0%'">
                + {{ weighted(data.lab_score, data.lab_ratio) }}
              </text>
              + {{ weighted(data.regular_score, data.regular_ratio) }} =
              {{ data.total_score }}
            </text>
          </view>
        </view>
      </template>

      <view v-else-if="error" class="detail-error">
        <text>{{ error }}</text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import type { JwxtGradeDetail } from "@/api/types";

interface Props {
  visible: boolean;
  courseName: string;
  loading: boolean;
  data: JwxtGradeDetail | null;
  error: string;
}

defineProps<Props>();
defineEmits<{ close: [] }>();

function scoreLevel(score: string): string {
  const s = score.trim();
  if (
    s.startsWith("优") ||
    s.startsWith("良") ||
    s.startsWith("中") ||
    s.startsWith("及格") ||
    s.startsWith("不及格")
  ) {
    if (s.startsWith("优")) {
      return "excellent";
    }
    if (s.startsWith("良")) {
      return "good";
    }
    if (s.startsWith("中")) {
      return "medium";
    }
    if (s.startsWith("及格")) {
      return "pass";
    }
    return "fail";
  }
  const num = parseFloat(score);
  if (isNaN(num)) {
    return "unknown";
  }
  if (num >= 90) {
    return "excellent";
  }
  if (num >= 80) {
    return "good";
  }
  if (num >= 70) {
    return "medium";
  }
  if (num >= 60) {
    return "pass";
  }
  return "fail";
}

function parseRatio(ratio: string): number {
  return parseFloat(ratio.replace("%", "")) || 0;
}

function weighted(score: string, ratio: string): string {
  const s = parseFloat(score);
  const r = parseRatio(ratio);
  if (isNaN(s) || !r) {
    return "0";
  }
  return ((s * r) / 100).toFixed(1);
}

function percent(ratio: string): string {
  return ratio || "0%";
}
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";

.detail-modal {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba($charcoal, 0.4);
  z-index: 200;
  display: flex;
  align-items: center;
  justify-content: center;

  .detail-content {
    width: 620rpx;
    @include linen-texture($linen-white);
    border-radius: 24rpx;
    overflow: hidden;

    .detail-header {
      display: flex;
      align-items: center;
      justify-content: space-between;
      padding: $spacing-md $spacing-lg;
      border-bottom: 2rpx solid $linen-sand;

      .detail-title {
        flex: 1;
        font-size: $font-size-md;
        font-weight: 600;
        color: $charcoal;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
        margin-right: $spacing-sm;
      }
      .detail-close {
        width: 48rpx;
        height: 48rpx;
        display: flex;
        align-items: center;
        justify-content: center;
        font-size: $font-size-base;
        color: $wool-medium;
      }
    }

    .detail-loading {
      padding: $spacing-xl;
      text-align: center;
      .loading-spinner {
        width: 48rpx;
        height: 48rpx;
        margin: 0 auto $spacing-sm;
        border: 4rpx solid $linen-sand;
        border-top-color: $terracotta;
        border-radius: 50%;
        animation: spin 0.8s linear infinite;
      }
      .detail-loading-text {
        font-size: $font-size-sm;
        color: $wool-medium;
      }
    }

    .detail-top {
      padding: $spacing-lg;
      display: flex;
      flex-wrap: wrap;
      justify-content: center;
      gap: $spacing-sm;
      .score-card {
        flex: 0 0 auto;
        min-width: 120rpx;
        padding: $spacing-md $spacing-sm;
        @include linen-texture(rgba($charcoal, 0.03));
        border-radius: 12rpx;
        text-align: center;
        .score-card-label {
          display: block;
          font-size: $font-size-xs;
          color: $wool-medium;
          margin-bottom: $spacing-xs;
        }
        .score-card-num {
          display: block;
          font-size: 40rpx;
          font-weight: 700;
          color: $charcoal;
        }
        .score-card-num.exam-color {
          color: #2563eb;
        }
        .score-card-num.lab-color {
          color: #10b981;
        }
        .score-card-num.regular-color {
          color: #d97706;
        }

        &.total-card {
          @include linen-texture(rgba($indigo-light, 0.2));
          .score-card-num.level-excellent {
            color: $sage;
          }
          .score-card-num.level-good {
            color: $indigo;
          }
          .score-card-num.level-medium {
            color: $warning;
          }
          .score-card-num.level-pass {
            color: $indigo;
          }
          .score-card-num.level-fail {
            color: $error;
          }
        }
      }
    }

    .detail-bottom {
      padding: 0 $spacing-lg $spacing-lg;
      .ratio-title {
        display: block;
        font-size: $font-size-sm;
        font-weight: 600;
        color: $charcoal;
        margin-bottom: $spacing-md;
      }
      .bar-row {
        margin-bottom: $spacing-md;
      }
      .bar-label {
        display: flex;
        justify-content: space-between;
        margin-bottom: 6rpx;
        text {
          font-size: $font-size-xs;
          color: $wool-medium;
        }
      }
      .bar-wrap {
        width: 100%;
        height: 20rpx;
        background: $linen-sand;
        border-radius: 10rpx;
        overflow: hidden;
      }
      .bar-fill {
        height: 100%;
        border-radius: 10rpx;
        transition: width 0.3s ease;
      }
      .bar-fill.exam-bar {
        background: #2563eb;
      }
      .bar-fill.lab-bar {
        background: #10b981;
      }
      .bar-fill.regular-bar {
        background: #d97706;
      }
      .bar-total {
        margin-top: $spacing-md;
        padding-top: $spacing-md;
        border-top: 2rpx dashed $linen-sand;
        text {
          font-size: $font-size-xs;
          color: $wool-medium;
          line-height: 1.6;
        }
      }
    }

    .detail-error {
      padding: $spacing-xl;
      text-align: center;
      font-size: $font-size-sm;
      color: $error;
    }
  }
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}
</style>
