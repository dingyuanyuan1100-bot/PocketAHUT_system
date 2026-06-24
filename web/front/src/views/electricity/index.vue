<template>
  <page-meta :page-style="themeStore.pageStyle"></page-meta>
  <view class="page" :style="themeStore.rootStyle">
    <NavBar title="电费查询" />

    <!-- 骨架屏 -->
    <view class="card" v-if="!result && !queryFailed">
      <view class="card-header">
        <view class="header-texture"></view>
        <view class="header-content">
          <text class="header-icon icon icon-zap"></text>
          <view class="header-text">
            <text class="header-title">电费查询</text>
            <text class="header-desc">宿舍剩余电量</text>
          </view>
        </view>
      </view>
      <view class="card-body">
        <Skeleton type="card" />
      </view>
      <view class="card-stitch-left"></view>
      <view class="card-stitch-right"></view>
    </view>

    <!-- 电量卡片 -->
    <view class="card fade-in-item" v-if="result">
      <view class="card-header">
        <view class="header-texture"></view>
        <view class="header-content">
          <text class="header-icon icon icon-zap"></text>
          <view class="header-text">
            <text class="header-title">电费查询</text>
            <text class="header-desc">宿舍剩余电量</text>
          </view>
        </view>
      </view>

      <view class="card-body">
        <!-- 电量结果 -->
        <view
          class="balance-section"
          v-if="
            result.room_remain_amp !== undefined ||
            result.air_remain_amp !== undefined
          ">
          <view
            class="balance-item fade-in-item"
            :style="{ animationDelay: '0.1s' }">
            <view class="balance-icon-wrap">
              <text class="balance-icon icon icon-lightbulb"></text
              ><text class="balance-icon" style="display: none"></text>
            </view>
            <view class="balance-content">
              <text class="balance-label">房间电量</text>
              <view class="balance-value">
                <text class="balance-num">{{
                  result.room_remain_amp ?? 0
                }}</text>
                <text class="balance-unit">度</text>
              </view>
            </view>
          </view>

          <view class="divider-line"></view>

          <view
            class="balance-item fade-in-item"
            :style="{ animationDelay: '0.2s' }">
            <view class="balance-icon-wrap">
              <text class="balance-icon"
                ><text class="balance-icon icon icon-snowflake"></text
              ></text>
            </view>
            <view class="balance-content">
              <text class="balance-label">空调电量</text>
              <view class="balance-value">
                <text class="balance-num">{{
                  result.air_remain_amp ?? 0
                }}</text>
                <text class="balance-unit">度</text>
              </view>
            </view>
          </view>
        </view>

        <!-- 空结果提示 -->
        <view
          class="empty-section"
          v-if="
            result.room_remain_amp === undefined &&
            result.air_remain_amp === undefined
          ">
          <view class="empty-icon"
            ><text class="empty-icon icon icon-plug"></text
          ></view>
          <text class="empty-text">当前宿舍暂无电费数据</text>
          <text class="empty-desc">可能是宿舍未接入电费系统，请联系宿管</text>
        </view>

        <!-- 刷新按钮 -->
        <button class="refresh-btn" :disabled="loading" @click="queryBalance">
          <text v-if="!loading">刷新查询</text>
          <text v-else>查询中...</text>
        </button>
      </view>

      <view class="card-stitch-left"></view>
      <view class="card-stitch-right"></view>
    </view>

    <!-- 查询失败 -->
    <ErrorState
      v-if="queryFailed"
      icon="icon-alert-triangle"
      title="查询失败"
      :description="errorMessage"
      :showRetry="true"
      :retrying="loading"
      retryLabel="重新查询"
      retryText="查询中..."
      @retry="queryBalance" />

    <!-- 修改绑定入口 -->
    <view
      class="action-card fade-in-item"
      :style="{ animationDelay: '0.3s' }"
      v-if="result">
      <view class="action-item" @click="goBindDorm">
        <text class="action-icon"
          ><text class="action-icon icon icon-home"></text
        ></text>
        <text class="action-text">修改宿舍绑定</text>
        <text class="action-arrow">›</text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from "vue";
import { onPullDownRefresh, onUnload } from "@dcloudio/uni-app";
import NavBar from "@/components/business/NavBar.vue";
import { ROUTES } from "@/constants";
import Skeleton from "@/components/business/Skeleton.vue";
import ErrorState from "@/components/business/ErrorState.vue";
import { electricityApi } from "@/api";
import type { ElectricityBalanceResult } from "@/api/types";
import { useThemeStore } from "@/stores/theme";

const themeStore = useThemeStore();

const loading = ref(false);
const result = ref<ElectricityBalanceResult | null>(null);
const queryFailed = ref(false);
const errorMessage = ref("");

// 定时器句柄，页面卸载时清理
let navigateTimer: ReturnType<typeof setTimeout> | null = null;
onUnload(() => {
  if (navigateTimer) clearTimeout(navigateTimer);
});

async function queryBalance() {
  loading.value = true;
  queryFailed.value = false;
  errorMessage.value = "";
  try {
    const res = await electricityApi.getBalance({ showError: false });
    result.value = res;
  } catch (error: any) {
    const message = error?.message || "";
    queryFailed.value = true;
    if (message.includes("请先绑定")) {
      errorMessage.value = "请先绑定宿舍后查询";
      uni.showToast({ title: "请先绑定宿舍", icon: "none" });
      navigateTimer = setTimeout(() => {
        uni.navigateTo({ url: ROUTES.ELECTRICITY_BIND });
      }, 1000);
    } else {
      errorMessage.value = message || "请求失败，请稍后重试";
    }
  } finally {
    loading.value = false;
  }
}

function goBindDorm() {
  uni.navigateTo({ url: ROUTES.ELECTRICITY_BIND });
}

onMounted(() => {
  queryBalance();
});

// 下拉刷新
onPullDownRefresh(() => {
  queryBalance().finally(() => {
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
}

/* 电量卡片 */
.card {
  @include fabric-card;
  margin: 0 $spacing-md;
  overflow: hidden;
  position: relative;

  .card-header {
    position: relative;

    .header-texture {
      height: 120rpx;
      @include canvas-texture($indigo);
      opacity: 0.85;
    }

    .header-content {
      position: relative;
      display: flex;
      align-items: center;
      padding: $spacing-sm $spacing-lg;

      .header-icon {
        font-size: 48rpx;
        margin-right: $spacing-sm;
      }

      .header-text {
        .header-title {
          display: block;
          font-size: $font-size-md;
          font-weight: 700;
          color: $charcoal;
          margin-top: 8rpx;
          margin-bottom: 4rpx;
        }

        .header-desc {
          font-size: $font-size-xs;
          color: $wool-medium;
        }
      }
    }
  }

  .card-body {
    padding: $spacing-sm $spacing-lg;

    .loading-section {
      text-align: center;
      padding: $spacing-xl 0;

      .loading-text {
        font-size: $font-size-md;
        color: $wool-medium;
      }
    }

    .balance-section {
      .balance-item {
        display: flex;
        align-items: center;
        padding: $spacing-md 0;

        .balance-icon-wrap {
          width: 80rpx;
          height: 80rpx;
          @include linen-texture($linen-white);
          border-radius: 50%;
          display: flex;
          align-items: center;
          justify-content: center;
          border: 2rpx solid $wool-light;
          margin-right: $spacing-md;

          .balance-icon {
            font-size: 36rpx;
          }
        }

        .balance-content {
          flex: 1;

          .balance-label {
            display: block;
            font-size: $font-size-sm;
            color: $wool-medium;
            margin-bottom: $spacing-xs;
          }

          .balance-value {
            display: flex;
            align-items: baseline;

            .balance-num {
              font-size: $font-size-xl;
              font-weight: 700;
              color: $charcoal;
            }

            .balance-unit {
              font-size: $font-size-sm;
              color: $wool-medium;
              margin-left: $spacing-xs;
            }
          }
        }
      }

      .divider-line {
        height: 2rpx;
        background: linear-gradient(
          90deg,
          transparent,
          $wool-light 20%,
          $wool-light 80%,
          transparent
        );
        margin: $spacing-sm 0;
      }
    }

    .refresh-btn {
      @include stitched-button($sage, $linen-white);
      width: 100%;
      margin-top: $spacing-lg;

      &:disabled {
        opacity: 0.6;
      }
    }
  }

  .card-stitch-left,
  .card-stitch-right {
    position: absolute;
    width: 2rpx;
    top: 24rpx;
    bottom: 24rpx;
    background: repeating-linear-gradient(
      180deg,
      transparent 0,
      transparent 12rpx,
      $wool-light 12rpx,
      $wool-light 24rpx
    );
    opacity: 0.4;
  }

  .card-stitch-left {
    left: 24rpx;
  }

  .card-stitch-right {
    right: 24rpx;
  }
}

/* 操作卡片 */
.action-card {
  @include fabric-card;
  margin: $spacing-md $spacing-md 0;

  .action-item {
    display: flex;
    align-items: center;
    padding: $spacing-md $spacing-lg;

    .action-icon {
      font-size: 32rpx;
      margin-right: $spacing-sm;
    }

    .action-text {
      flex: 1;
      font-size: $font-size-md;
      color: $charcoal;
    }

    .action-arrow {
      font-size: 32rpx;
      color: $wool-medium;
    }
  }
}

/* 空结果 / 失败提示 */
.empty-section {
  text-align: center;
  padding: $spacing-xl 0;

  .empty-icon {
    font-size: 64rpx;
    margin-bottom: $spacing-md;
  }

  .empty-text {
    display: block;
    font-size: $font-size-base;
    font-weight: 600;
    color: $charcoal;
    margin-bottom: $spacing-xs;
  }

  .empty-desc {
    display: block;
    font-size: $font-size-sm;
    color: $wool-medium;
    line-height: 1.6;
  }

  .retry-btn {
    @include stitched-button($indigo, $linen-white);
    width: 60%;
    margin-top: $spacing-lg;
  }
}
</style>
