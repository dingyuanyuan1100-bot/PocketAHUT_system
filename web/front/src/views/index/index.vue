<template>
  <page-meta :page-style="themeStore.pageStyle" />
  <view
    class="page"
    :style="[themeStore.rootStyle, { paddingTop: statusBarHeight + 'px' }]">
    <!-- 顶部标题栏 -->
    <view class="header-title">
      <text class="header-title-text">校园服务</text>
    </view>

    <!-- 主功能卡片 -->
    <view class="feature-cards">
      <view
        class="feature-card card-blue"
        @click="handleNavigate('/views/jwxt/course')">
        <view class="card-icon-wrap">
          <view class="card-icon lucide-icon">
            {{ LUCIDE_UNICODE["icon-notebook-text"] }}
          </view>
        </view>
        <view class="card-info">
          <text class="card-title"> 课程表 </text>
          <text class="card-desc"> 查看每日课表 </text>
        </view>
      </view>
      <view
        class="feature-card card-orange"
        @click="handleNavigate('/views/electricity/index')">
        <view class="card-icon-wrap">
          <view class="card-icon lucide-icon">
            {{ LUCIDE_UNICODE["icon-zap"] }}
          </view>
        </view>
        <view class="card-info">
          <text class="card-title"> 电费查询 </text>
          <text class="card-desc"> 宿舍剩余电量 </text>
        </view>
      </view>
    </view>

    <!-- 功能网格 -->
    <MenuGrid
      :items="menuList"
      :icons="LUCIDE_UNICODE"
      @select="handleNavigate" />

    <!-- 课表/考试卡片 -->
    <ScheduleCard v-if="userStore.isLoggedIn" :refresh-tick="refreshTick" />

    <!-- 通知弹窗 -->
    <NotificationModal
      :visible="showNotification"
      :title="latestNotification?.title ?? ''"
      :content="latestNotification?.content ?? ''"
      @close="ignoreNotification"
      @read="readNotification" />

    <TabBar current="home" />
  </view>
</template>

<script setup lang="ts">
import { ref } from "vue";
import { onShow, onPullDownRefresh } from "@dcloudio/uni-app";

import { ROUTES, COLORS } from "@/constants";
import { useUserStore } from "@/stores/user";
import { useThemeStore } from "@/stores/theme";
import { useStatusBar } from "@/composables/useStatusBar";
import { usePageRoute } from "@/composables/usePageRoute";
import { useHome } from "@/composables/useHome";

import TabBar from "@/components/business/TabBar.vue";

import MenuGrid from "./components/MenuGrid.vue";
import ScheduleCard from "./components/ScheduleCard.vue";
import NotificationModal from "./components/NotificationModal.vue";

const userStore = useUserStore();
const themeStore = useThemeStore();
const { statusBarHeight } = useStatusBar();
usePageRoute(ROUTES.HOME);

const {
  showNotification,
  latestNotification,
  navigateTo,
  checkNotification,
  ignoreNotification,
  readNotification,
} = useHome();

const refreshTick = ref(0);

function handleNavigate(path: string) {
  navigateTo(path, userStore.isLoggedIn);
}

const LUCIDE_UNICODE: Record<string, string> = {
  "icon-notebook-text": "\ue598",
  "icon-zap": "\ue1b4",
  "icon-bell": "\ue05d",
  "icon-bar-chart-3": "\ue2a3",
  "icon-calendar-check": "\ue2b7",
  "icon-clipboard-check": "\ue219",
  "icon-washing-machine": "\ue590",
  "icon-school": "\ue3e3",
  "icon-newspaper": "\ue348",
  "icon-fork-knife-crossed": "\ue2f7",
};

const menuList = [
  {
    id: 1,
    label: "成绩查询",
    icon: "icon-bar-chart-3",
    color: COLORS.SAGE,
    path: ROUTES.JWXT_GRADES,
  },
  {
    id: 2,
    label: "考试安排",
    icon: "icon-calendar-check",
    color: COLORS.INDIGO_LIGHT,
    path: ROUTES.JWXT_EXAM,
  },
  {
    id: 3,
    label: "宿舍签到",
    icon: "icon-clipboard-check",
    color: COLORS.TERRACOTTA,
    path: ROUTES.DORM_HOME,
  },
  {
    id: 4,
    label: "洗衣机查询",
    icon: "icon-washing-machine",
    color: COLORS.INDIGO_LIGHT,
    path: ROUTES.LAUNDRY_HOME,
  },
  {
    id: 5,
    label: "空教室查询",
    icon: "icon-school",
    color: COLORS.SAGE,
    path: ROUTES.CLASSROOM_HOME,
  },
  {
    id: 6,
    label: "校园新闻",
    icon: "icon-newspaper",
    color: COLORS.INDIGO,
    path: ROUTES.NEWS_HOME,
  },
  {
    id: 8,
    label: "食堂查询",
    icon: "icon-fork-knife-crossed",
    color: COLORS.SAGE,
    path: ROUTES.CAFETERIA_DISHES,
  },
];

onShow(() => {
  refreshTick.value++;
  checkNotification();
});

onPullDownRefresh(() => {
  refreshTick.value++;
  uni.stopPullDownRefresh();
});
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";

.page {
  min-height: 100vh;
  @include linen-texture($linen-cream);
  padding: 0 32rpx;
  padding-bottom: 180rpx;
  padding-bottom: calc(180rpx + env(safe-area-inset-bottom));
}

/* 顶部标题 */
.header-title {
  position: sticky;
  top: 0;
  z-index: 50;
  display: flex;
  align-items: center;
  height: 88rpx;
  padding: 0 32rpx;
  margin-bottom: $spacing-sm;
  @include linen-texture($linen-cream);

  .header-title-text {
    font-size: $font-size-xl;
    font-weight: 700;
    color: $charcoal;
    letter-spacing: 2rpx;
  }
}

/* 主功能卡片 */
.feature-cards {
  display: flex;
  gap: 20rpx;
  margin-bottom: 36rpx;

  .feature-card {
    flex: 1;
    display: flex;
    align-items: center;
    padding: 22rpx 24rpx;
    border-radius: 18rpx;
    cursor: pointer;
    transition:
      transform 0.25s ease,
      box-shadow 0.25s ease;
    @include soft-shadow(6rpx, 18rpx, 0.06);
    border: 1rpx solid $linen-sand;
    position: relative;

    &::before {
      content: "";
      position: absolute;
      top: 8rpx;
      left: 10rpx;
      right: 10rpx;
      bottom: 8rpx;
      border: 1rpx dashed rgba(0, 0, 0, 0.04);
      border-radius: 12rpx;
      pointer-events: none;
    }

    &:active {
      transform: translateY(3rpx);
      box-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.06);
    }

    .card-icon-wrap {
      width: 64rpx;
      height: 64rpx;
      border-radius: 14rpx;
      display: flex;
      align-items: center;
      justify-content: center;
      margin-right: 16rpx;
      flex-shrink: 0;
      border: 1rpx solid rgba(0, 0, 0, 0.04);

      .card-icon {
        font-size: 38rpx;
      }
    }

    .card-info {
      flex: 1;
      min-width: 0;
    }

    .card-title {
      display: block;
      font-size: $font-size-base;
      font-weight: 700;
      margin-bottom: 4rpx;
    }

    .card-desc {
      display: block;
      font-size: 20rpx;
    }
  }

  .card-blue {
    @include linen-texture($linen-beige);
    background-color: #{"rgba(var(--indigo-rgb, 91, 107, 140), 0.05)"};

    .card-icon-wrap {
      background: #{"rgba(var(--indigo-rgb, 91, 107, 140), 0.1)"};
    }
    .card-title {
      color: $indigo;
    }
    .card-desc {
      color: $indigo-light;
    }
  }

  .card-orange {
    @include linen-texture($linen-beige);
    background-color: #{"rgba(var(--terracotta-rgb, 196, 120, 90), 0.08)"};

    .card-icon-wrap {
      background: #{"rgba(var(--terracotta-rgb, 196, 120, 90), 0.12)"};
    }
    .card-title {
      color: $terracotta-dark;
    }
    .card-desc {
      color: $terracotta-light;
    }
  }
}
</style>
