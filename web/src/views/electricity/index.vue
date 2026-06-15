<template>
  <view class="page">
    <NavBar title="电费查询" />
    <!-- 电量卡片 -->
    <view class="card">
      <view class="card-header">
        <view class="header-texture"></view>
        <view class="header-content">
          <text class="header-icon">⚡</text>
          <view class="header-text">
            <text class="header-title">电费查询</text>
            <text class="header-desc">宿舍剩余电量</text>
          </view>
        </view>
      </view>

      <view class="card-body">
        <!-- 加载状态 -->
        <view class="loading-section" v-if="loading && !result">
          <text class="loading-text">正在查询...</text>
        </view>

        <!-- 电量结果 -->
        <view class="balance-section" v-if="result">
          <view class="balance-item">
            <view class="balance-icon-wrap">
              <text class="balance-icon">💡</text>
            </view>
            <view class="balance-content">
              <text class="balance-label">房间电量</text>
              <view class="balance-value">
                <text class="balance-num">{{ result.room_remain_amp }}</text>
                <text class="balance-unit">度</text>
              </view>
            </view>
          </view>

          <view class="divider-line"></view>

          <view class="balance-item">
            <view class="balance-icon-wrap">
              <text class="balance-icon">❄️</text>
            </view>
            <view class="balance-content">
              <text class="balance-label">空调电量</text>
              <view class="balance-value">
                <text class="balance-num">{{ result.air_remain_amp }}</text>
                <text class="balance-unit">度</text>
              </view>
            </view>
          </view>
        </view>

        <!-- 刷新按钮 -->
        <button
          class="refresh-btn"
          :disabled="loading"
          @click="queryBalance"
          v-if="result">
          <text v-if="!loading">刷新查询</text>
          <text v-else>查询中...</text>
        </button>
      </view>

      <view class="card-stitch-left"></view>
      <view class="card-stitch-right"></view>
    </view>

    <!-- 修改绑定入口 -->
    <view class="action-card" v-if="result">
      <view class="action-item" @click="goBindDorm">
        <text class="action-icon">🏠</text>
        <text class="action-text">修改宿舍绑定</text>
        <text class="action-arrow">›</text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from "vue";
import NavBar from "@/components/business/NavBar.vue";
import { electricityApi } from "@/api";
import type { ElectricityBalanceResult } from "@/api/types";

const loading = ref(false);
const result = ref<ElectricityBalanceResult | null>(null);

async function queryBalance() {
  loading.value = true;
  try {
    const res = await electricityApi.getBalance();
    result.value = res;
  } catch (error: any) {
    const message = error?.message || "";
    if (message.includes("请先绑定")) {
      uni.showToast({ title: "请先绑定宿舍", icon: "none" });
      setTimeout(() => {
        uni.navigateTo({ url: "/views/electricity/bind" });
      }, 1000);
    }
  } finally {
    loading.value = false;
  }
}

function goBindDorm() {
  uni.navigateTo({ url: "/views/electricity/bind" });
}

onMounted(() => {
  queryBalance();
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
</style>
