<template>
  <view class="page">
    <!-- 顶部用户卡片 -->
    <view class="user-card" @click="goUserPage">
      <view class="card-texture"></view>
      <view class="card-content">
        <view class="avatar-wrapper">
          <image
            class="avatar"
            :src="userStore.userInfo?.avatar || '/static/default-avatar.png'"
            mode="aspectFill" />
          <view class="avatar-border"></view>
        </view>
        <view class="user-info">
          <text class="name">{{
            userStore.isLoggedIn
              ? userStore.userInfo?.username || "用户"
              : "未登录"
          }}</text>
          <text class="student-id">{{
            userStore.isLoggedIn
              ? userStore.userInfo?.student_id || "未绑定学号"
              : "点击登录账号"
          }}</text>
        </view>
        <view class="arrow-icon">
          <text>›</text>
        </view>
      </view>
    </view>

    <!-- 功能网格 -->
    <view class="section">
      <view class="section-header">
        <text class="section-title">校园服务</text>
        <view class="stitch-decoration"></view>
      </view>

      <view class="menu-grid">
        <view
          class="menu-item"
          v-for="(item, index) in menuList"
          :key="item.id"
          :style="{ animationDelay: index * 0.1 + 's' }"
          @click="navigateTo(item.path)">
          <view
            class="menu-icon-wrap"
            :style="{ backgroundColor: item.bgColor }">
            <text class="menu-icon">{{ item.icon }}</text>
            <view class="icon-stitch"></view>
          </view>
          <text class="menu-label">{{ item.label }}</text>
        </view>
      </view>
    </view>

    <!-- 快捷操作 -->
    <view class="section">
      <view class="section-header">
        <text class="section-title">快捷操作</text>
        <view class="stitch-decoration"></view>
      </view>

      <view class="quick-actions">
        <view class="action-card" @click="doDormSign">
          <view class="action-texture"></view>
          <view class="action-content">
            <view class="action-icon-wrap">
              <text class="action-icon">📍</text>
            </view>
            <view class="action-text">
              <text class="action-title">宿舍签到</text>
              <text class="action-desc">一键完成签到</text>
            </view>
          </view>
          <view class="action-tag">
            <text>GO</text>
          </view>
        </view>

        <view
          class="action-card"
          @click="navigateTo('/pages/electricity/index')">
          <view class="action-texture"></view>
          <view class="action-content">
            <view class="action-icon-wrap">
              <text class="action-icon">⚡</text>
            </view>
            <view class="action-text">
              <text class="action-title">电费查询</text>
              <text class="action-desc">查看剩余电量</text>
            </view>
          </view>
          <view class="action-tag action-tag-indigo">
            <text>查询</text>
          </view>
        </view>
      </view>
    </view>

    <!-- 公告区域 -->
    <view class="notice-section">
      <view class="notice-content">
        <text class="notice-icon">📢</text>
        <text class="notice-text">欢迎使用校园服务小程序，祝您学习愉快！</text>
      </view>
    </view>
  </view>
  <TabBar />
</template>

<script setup lang="ts">
import { onShow } from "@dcloudio/uni-app";
import { useUserStore } from "@/stores/user";
import { dormApi } from "@/api";
import TabBar from "@/components/TabBar.vue";

const userStore = useUserStore();

const menuList = [
  {
    id: 1,
    label: "课程表",
    icon: "📚",
    bgColor: "#FDF2E9",
    path: "/pages/jwxt/course",
  },
  {
    id: 2,
    label: "成绩查询",
    icon: "📋",
    bgColor: "#EDF4E5",
    path: "/pages/jwxt/grades",
  },
  {
    id: 3,
    label: "考试安排",
    icon: "📝",
    bgColor: "#EBF0F5",
    path: "/pages/jwxt/exam",
  },
  {
    id: 4,
    label: "宿舍签到",
    icon: "🏠",
    bgColor: "#F5EBEB",
    path: "/pages/dorm/index",
  },
];

onShow(() => {
  userStore.init();
});

function navigateTo(path: string) {
  if (!userStore.isLoggedIn) {
    uni.showToast({ title: "请先登录", icon: "none" });
    setTimeout(() => {
      uni.navigateTo({ url: "/pages/login/index" });
    }, 1000);
    return;
  }
  uni.navigateTo({ url: path });
}

function goUserPage() {
  if (userStore.isLoggedIn) {
    uni.reLaunch({ url: "/pages/user/index" });
  } else {
    uni.navigateTo({ url: "/pages/login/index" });
  }
}

async function doDormSign() {
  if (!userStore.isLoggedIn) {
    uni.showToast({ title: "请先登录", icon: "none" });
    return;
  }

  uni.showLoading({ title: "签到中..." });
  try {
    await dormApi.sign();
    uni.showToast({ title: "签到成功", icon: "success" });
  } catch (error) {
    // 错误已处理
  } finally {
    uni.hideLoading();
  }
}
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";
.page {
  min-height: 100vh;
  @include linen-texture($linen-cream);
  padding: $spacing-md;
  padding-top: calc(env(safe-area-inset-top) + 20px);
  padding-bottom: calc(180rpx + env(safe-area-inset-bottom));
}

/* 用户卡片 */
.user-card {
  @include fabric-card;
  padding: 0;
  overflow: hidden;
  position: relative;
  margin-bottom: $spacing-lg;

  .card-texture {
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    height: 180rpx;
    @include canvas-texture($terracotta);
    opacity: 0.9;
  }

  .card-content {
    position: relative;
    z-index: 1;
    display: flex;
    align-items: center;
    padding: $spacing-lg;
    padding-top: 80rpx;
  }

  .avatar-wrapper {
    position: relative;
    margin-right: $spacing-md;

    .avatar {
      width: 120rpx;
      height: 120rpx;
      border-radius: 50%;
      background: $linen-beige;
      border: 4rpx solid $linen-white;
      box-shadow: 0 8rpx 24rpx rgba(0, 0, 0, 0.15);
    }

    .avatar-border {
      position: absolute;
      top: -6rpx;
      left: -6rpx;
      right: -6rpx;
      bottom: -6rpx;
      border: 2rpx dashed rgba(255, 255, 255, 0.5);
      border-radius: 50%;
    }
  }

  .user-info {
    flex: 1;

    .name {
      display: block;
      font-size: $font-size-lg;
      font-weight: 700;
      color: $charcoal;
      margin-bottom: $spacing-xs;
    }

    .student-id {
      font-size: $font-size-sm;
      color: $wool-medium;
    }
  }

  .arrow-icon {
    width: 48rpx;
    height: 48rpx;
    @include linen-texture($linen-beige);
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;

    text {
      font-size: 32rpx;
      color: $wool-medium;
    }
  }
}

/* 区块 */
.section {
  margin-bottom: $spacing-lg;

  .section-header {
    margin-bottom: $spacing-md;
    display: flex;
    align-items: center;
    gap: $spacing-sm;

    .section-title {
      font-size: $font-size-md;
      font-weight: 700;
      color: $charcoal;
      padding-left: 0;

      &::before {
        display: none;
      }
    }

    .stitch-decoration {
      flex: 1;
      height: 2rpx;
      background: linear-gradient(90deg, $wool-light 0%, transparent 100%);
    }
  }
}

/* 功能网格 */
.menu-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: $spacing-sm;

  .menu-item {
    display: flex;
    flex-direction: column;
    align-items: center;
    padding: $spacing-md 0;
    @include fabric-card;
    cursor: pointer;
    transition: all $transition-base;

    &:active {
      transform: scale(0.96);
      box-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.08);
    }

    .menu-icon-wrap {
      width: 96rpx;
      height: 96rpx;
      border-radius: 24rpx;
      display: flex;
      align-items: center;
      justify-content: center;
      margin-bottom: $spacing-sm;
      position: relative;

      .menu-icon {
        font-size: 44rpx;
      }

      .icon-stitch {
        position: absolute;
        top: 8rpx;
        left: 8rpx;
        right: 8rpx;
        bottom: 8rpx;
        border: 2rpx dashed rgba(0, 0, 0, 0.06);
        border-radius: 18rpx;
      }
    }

    .menu-label {
      font-size: $font-size-sm;
      color: $charcoal;
      font-weight: 500;
    }
  }
}

/* 快捷操作 */
.quick-actions {
  display: flex;
  gap: $spacing-md;

  .action-card {
    flex: 1;
    @include fabric-card;
    padding: $spacing-md;
    position: relative;
    overflow: hidden;
    cursor: pointer;
    transition: all $transition-base;

    &:active {
      transform: translateY(4rpx);
    }

    .action-texture {
      position: absolute;
      top: 0;
      left: 0;
      right: 0;
      height: 8rpx;
      @include canvas-texture($terracotta);
      opacity: 0.8;
    }

    &:nth-child(2) .action-texture {
      @include canvas-texture($indigo);
    }

    .action-content {
      display: flex;
      align-items: center;

      .action-icon-wrap {
        width: 72rpx;
        height: 72rpx;
        @include linen-texture($linen-beige);
        border-radius: 50%;
        display: flex;
        align-items: center;
        justify-content: center;
        margin-right: $spacing-sm;
        border: 2rpx solid $linen-sand;

        .action-icon {
          font-size: 36rpx;
        }
      }

      .action-text {
        flex: 1;

        .action-title {
          display: block;
          font-size: $font-size-base;
          font-weight: 600;
          color: $charcoal;
          margin-bottom: 4rpx;
        }

        .action-desc {
          font-size: $font-size-xs;
          color: $wool-medium;
        }
      }
    }

    .action-tag {
      position: absolute;
      top: $spacing-md;
      right: $spacing-md;
      @include fabric-tag($terracotta, $linen-white);
      padding: 4rpx 16rpx;
      font-size: $font-size-xs;

      &.action-tag-indigo {
        @include fabric-tag($indigo, $linen-white);
      }

      text {
        font-size: $font-size-xs;
      }
    }
  }
}

/* 公告区域 */
.notice-section {
  @include canvas-texture($linen-beige);
  border-radius: 16rpx;
  padding: $spacing-md;
  @include soft-shadow(4rpx, 16rpx, 0.06);
  border: 1rpx solid $linen-sand;

  .notice-content {
    display: flex;
    align-items: center;

    .notice-icon {
      font-size: 32rpx;
      margin-right: $spacing-sm;
    }

    .notice-text {
      flex: 1;
      font-size: $font-size-sm;
      color: $wool-dark;
      line-height: 1.6;
    }
  }
}
</style>
