<template>
  <page-meta :page-style="themeStore.pageStyle"></page-meta>
  <view class="page" :style="themeStore.rootStyle">
    <NavBar title="洗衣机查询" />

    <!-- 骨架屏 -->
    <view class="skeleton-wrap" v-if="loading">
      <Skeleton type="list" :rows="5" padding="32rpx" />
    </view>

    <!-- 空状态 -->
    <view class="empty-section" v-else-if="items.length === 0">
      <text class="empty-icon icon icon-washing-machine"></text>
      <text class="empty-text">当前楼层暂无洗衣机</text>
    </view>

    <!-- 设备列表 -->
    <view class="device-list" v-else>
      <view class="section-header">
        <text class="section-title">可用设备</text>
        <text class="section-count">共 {{ total }} 台</text>
      </view>

      <view
        class="device-item fade-in-item"
        v-for="(item, index) in items"
        :key="index"
        :style="{ animationDelay: (index % 10) * 0.06 + 's' }">
        <view class="device-indicator" :class="statusClass(item.state)"></view>
        <view class="device-info">
          <text class="device-name">{{ item.name }}</text>
          <text class="device-status" :class="statusClass(item.state)">
            {{ statusText(item) }}
          </text>
        </view>
        <view class="device-extra" v-if="item.state === 2 && item.finishTime">
          <text class="finish-label">剩余</text>
          <text class="finish-time"
            >{{ minutesUntil(item.finishTime) }}分钟</text
          >
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from "vue";
import { onPullDownRefresh, onUnload } from "@dcloudio/uni-app";
import NavBar from "@/components/business/NavBar.vue";
import Skeleton from "@/components/business/Skeleton.vue";
import { laundryApi } from "@/api";
import { ROUTES } from "@/constants";
import type { LaundryDeviceVO } from "@/api";
import { useThemeStore } from "@/stores/theme";

const themeStore = useThemeStore();

// 定时器句柄，页面卸载时清理
let navigateTimer: ReturnType<typeof setTimeout> | null = null;
onUnload(() => {
  if (navigateTimer) clearTimeout(navigateTimer);
});

const items = ref<LaundryDeviceVO[]>([]);
const total = ref(0);
const loading = ref(true);

async function fetchLaundry() {
  loading.value = true;
  try {
    const res = await laundryApi.getStatus({ showError: false });
    items.value = res?.items ?? [];
    total.value = res?.total ?? 0;
  } catch (error: any) {
    const message = error?.message || "";
    if (message.includes("请先绑定宿舍")) {
      uni.showToast({ title: "请先绑定宿舍", icon: "none" });
      navigateTimer = setTimeout(() => {
        uni.navigateTo({ url: ROUTES.ELECTRICITY_BIND });
      }, 1000);
    }
    items.value = [];
    total.value = 0;
  } finally {
    loading.value = false;
  }
}

function statusClass(state: number): string {
  if (state === 1) return "status-free";
  if (state === 2) return "status-busy";
  if (state === 3) return "status-done";
  return "";
}

function statusText(item: LaundryDeviceVO): string {
  if (item.state === 1) return "空闲";
  if (item.state === 2) return "使用中";
  if (item.state === 3) return "可取衣";
  return "未知";
}

function minutesUntil(t: string): number {
  const m = t.match(/(\d{4})-(\d{2})-(\d{2}) (\d{2}):(\d{2}):(\d{2})/);
  if (!m) return 0;
  const end = new Date(+m[1], +m[2] - 1, +m[3], +m[4], +m[5], +m[6]);
  const diff = Math.ceil((end.getTime() - Date.now()) / 60000);
  return Math.max(0, diff);
}

onMounted(() => {
  fetchLaundry();
});

// 下拉刷新
onPullDownRefresh(() => {
  fetchLaundry().finally(() => {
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
}

.empty-section {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 120rpx 0;

  .empty-icon {
    font-size: 80rpx;
    margin-bottom: $spacing-md;
  }

  .empty-text {
    font-size: $font-size-md;
    color: $wool-medium;
  }
}

.section-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: $spacing-md $spacing-md $spacing-sm;

  .section-title {
    font-size: $font-size-md;
    font-weight: 700;
    color: $charcoal;
  }

  .section-count {
    font-size: $font-size-sm;
    color: $wool-medium;
  }
}

.device-list {
  padding: 0 $spacing-md;
  padding-bottom: 32rpx;
  padding-bottom: calc(32rpx + env(safe-area-inset-bottom));
}

.device-item {
  @include fabric-card;
  display: flex;
  align-items: center;
  padding: $spacing-md;
  margin-bottom: $spacing-sm;
  gap: $spacing-sm;
}

.device-indicator {
  width: 16rpx;
  height: 16rpx;
  border-radius: 50%;
  flex-shrink: 0;

  &.status-free {
    background: $success;
    box-shadow: 0 0 8rpx rgba($success, 0.4);
  }

  &.status-busy {
    background: $warning;
    box-shadow: 0 0 8rpx rgba($warning, 0.4);
  }

  &.status-done {
    background: $terracotta;
    box-shadow: 0 0 8rpx rgba($terracotta, 0.4);
  }
}

.device-info {
  flex: 1;
  min-width: 0;

  .device-name {
    display: block;
    font-size: $font-size-base;
    font-weight: 600;
    color: $charcoal;
    margin-bottom: 4rpx;
  }

  .device-status {
    display: block;
    font-size: $font-size-xs;

    &.status-free {
      color: $success;
    }

    &.status-busy {
      color: $warning;
    }

    &.status-done {
      color: $terracotta;
    }
  }
}

.device-extra {
  flex-shrink: 0;
  text-align: right;

  .finish-label {
    display: block;
    font-size: 18rpx;
    color: $wool-medium;
    margin-bottom: 2rpx;
  }

  .finish-time {
    display: block;
    font-size: 22rpx;
    font-weight: 700;
    color: $terracotta;
  }
}
</style>
