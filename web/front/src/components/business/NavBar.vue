<template>
  <view class="nav-bar" :class="{ 'nav-bar-transparent': transparent }">
    <!-- 状态栏占位 -->
    <view class="status-bar" :style="{ height: statusBarHeight + 'px' }"></view>
    <!-- 导航栏内容 -->
    <view class="nav-content">
      <!-- 左侧返回按钮 -->
      <view class="nav-left" v-if="showBack" @click="handleBack">
        <view class="back-btn">
          <text class="back-icon">‹</text>
          <text class="back-text" v-if="backText">{{ backText }}</text>
        </view>
      </view>
      <view class="nav-left" v-else-if="$slots.left">
        <slot name="left"></slot>
      </view>
      <!-- 中间标题 -->
      <view class="nav-center">
        <text class="nav-title" v-if="title">{{ title }}</text>
        <slot name="center" v-else></slot>
      </view>
      <!-- 右侧插槽 -->
      <view class="nav-right">
        <slot name="right"></slot>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from "vue";

interface Props {
  title?: string;
  showBack?: boolean;
  backText?: string;
  transparent?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  title: "",
  showBack: true,
  backText: "",
  transparent: false,
});

const statusBarHeight = ref(20);

onMounted(() => {
  try {
    // #ifdef MP-WEIXIN
    // 微信小程序使用 getWindowInfo 替代已弃用的 getSystemInfoSync
    const windowInfo = wx.getWindowInfo();
    statusBarHeight.value = windowInfo.statusBarHeight || 20;
    // #endif
    // #ifndef MP-WEIXIN
    const sys = uni.getSystemInfoSync();
    statusBarHeight.value = sys.statusBarHeight || 20;
    // #endif
  } catch {
    statusBarHeight.value = 20;
  }
});

function handleBack() {
  uni.navigateBack();
}
</script>

<style lang="scss" scoped>
@import "@/uni.scss";

.nav-bar {
  position: relative;
  width: 100%;
  z-index: 100;

  &.nav-bar-transparent {
    background: transparent;

    .nav-title {
      color: $charcoal;
    }

    .back-btn {
      background: rgba(255, 255, 255, 0.85);
      backdrop-filter: blur(10px);
    }
  }

  &:not(.nav-bar-transparent) {
    background: $linen-white;
    border-bottom: 1rpx solid $wool-light;
  }

  .nav-content {
    display: flex;
    align-items: center;
    height: 88rpx;
    padding: 0 $spacing-sm;
    position: relative;
  }

  .nav-left,
  .nav-right {
    display: flex;
    align-items: center;
    min-width: 120rpx;
  }

  .nav-left {
    justify-content: flex-start;
  }

  .nav-right {
    justify-content: flex-end;
  }

  .nav-center {
    flex: 1;
    display: flex;
    align-items: center;
    justify-content: center;
    text-align: center;
  }

  .nav-title {
    font-size: $font-size-md;
    font-weight: 600;
    color: $charcoal;
    max-width: 60%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .back-btn {
    display: flex;
    align-items: center;
    padding: 12rpx 20rpx;
    border-radius: 100rpx;
    background: $linen-beige;
    transition: opacity $transition-fast;

    &:active {
      opacity: 0.7;
    }

    .back-icon {
      font-size: 44rpx;
      line-height: 1;
      color: $charcoal;
      margin-right: 4rpx;
    }

    .back-text {
      font-size: $font-size-sm;
      color: $charcoal;
    }
  }
}
</style>
