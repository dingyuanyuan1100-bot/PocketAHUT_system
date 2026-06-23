<template>
  <view class="tab-bar">
    <view class="tab-bar-texture"></view>
    <view class="tab-bar-content">
      <view
        class="tab-item"
        v-for="(tab, index) in tabs"
        :key="tab.key"
        :class="{ 'tab-item-active': activeTab === tab.key }"
        @click="switchTab(tab.key)">
        <view class="tab-icon-wrap">
          <text :class="'tab-icon icon icon-' + tab.icon"></text>
          <view class="tab-icon-active-indicator" v-if="activeTab === tab.key"></view>
        </view>
        <text class="tab-label" :class="{ 'tab-label-active': activeTab === tab.key }">
          {{ tab.label }}
        </text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref } from "vue";
import { onShow } from "@dcloudio/uni-app";
import { ROUTES } from "@/constants";

interface TabItem {
  key: string;
  label: string;
  icon: string;
  pagePath: string;
}

const tabs: TabItem[] = [
  { key: "home", label: "首页", icon: "home", pagePath: ROUTES.HOME },
  { key: "jwxt", label: "教务", icon: "book-open", pagePath: ROUTES.JWXT_COURSE },
  { key: "user", label: "我的", icon: "user", pagePath: ROUTES.USER_HOME },
];

const activeTab = ref("home");

function getRouteKey(route: string): string {
  if (route.includes("/views/index/index")) return "home";
  if (route.includes("/views/jwxt/course")) return "jwxt";
  if (route.includes("/views/user/index")) return "user";
  return "home";
}

onShow(() => {
  const pages = getCurrentPages();
  const page = pages[pages.length - 1];
  if (page?.route) {
    activeTab.value = getRouteKey(page.route);
  }
});

function switchTab(key: string) {
  const tab = tabs.find((t) => t.key === key);
  if (!tab) return;

  const pages = getCurrentPages();
  const page = pages[pages.length - 1];
  const currentRoute = page?.route || "";

  // 如果已经在目标页面，不跳转
  if (currentRoute.includes(tab.pagePath)) return;

  uni.reLaunch({ url: tab.pagePath });
}
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";

.tab-bar {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  z-index: 999;
  @include linen-texture($linen-white);
  border-top: 2rpx solid $wool-light;
  box-shadow: 0 -4rpx 20rpx rgba(0, 0, 0, 0.06);
  padding-bottom: 0;
  padding-bottom: env(safe-area-inset-bottom);

  .tab-bar-texture {
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background-image:
      repeating-linear-gradient(
        90deg,
        transparent,
        transparent 6rpx,
        rgba(0, 0, 0, 0.008) 6rpx,
        rgba(0, 0, 0, 0.008) 8rpx
      );
    pointer-events: none;
  }

  .tab-bar-content {
    position: relative;
    z-index: 1;
    display: flex;
    align-items: center;
    justify-content: space-around;
    height: 100rpx;
    padding: 0 $spacing-md;
  }

  .tab-item {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    flex: 1;
    height: 100%;
    position: relative;
    padding: 8rpx 0;

    .tab-icon-wrap {
      position: relative;
      width: 52rpx;
      height: 52rpx;
      display: flex;
      align-items: center;
      justify-content: center;
      margin-bottom: 4rpx;

      .tab-icon {
        font-size: 44rpx;
        transition: transform $transition-base;
      }

      .tab-icon-active-indicator {
        position: absolute;
        bottom: -2rpx;
        left: 50%;
        transform: translateX(-50%);
        width: 32rpx;
        height: 4rpx;
        background: $terracotta;
        border-radius: 2rpx;
      }
    }

    .tab-label {
      font-size: 20rpx;
      color: $wool-medium;
      font-weight: 400;
      transition: color $transition-base;
    }

    .tab-label-active {
      color: $terracotta;
      font-weight: 600;
    }

    &:active {
      .tab-icon {
        transform: scale(0.9);
      }
    }
  }
}
</style>
