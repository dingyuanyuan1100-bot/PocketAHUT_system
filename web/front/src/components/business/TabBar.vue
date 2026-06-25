<template>
  <view class="tab-bar" :class="{ 'tab-bar--inline': !fixed }">
    <view class="tab-bar-texture"></view>
    <view class="tab-bar-content">
      <view
        class="tab-item"
        v-for="tab in resolvedTabs"
        :key="tab.key"
        :class="{ 'tab-item-active': current === tab.key }"
        @click="onTabClick(tab.key)">
        <view class="tab-icon-wrap">
          <text :class="tabIconClass(tab.icon)"></text>
          <view class="tab-icon-active-indicator" v-if="current === tab.key"></view>
        </view>
        <text class="tab-label" :class="{ 'tab-label-active': current === tab.key }">
          {{ tab.label }}
        </text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { MAIN_TABS } from '@/router/navigation'
import type { MainTabKey } from '@/router/navigation'
import { useNavigationStore } from '@/stores/navigation'

export interface TabItem {
  key: string
  label: string
  icon: string
}

interface Props {
  /** 当前激活 Tab 的 key */
  current: string
  /**
   * 自定义 Tab 列表
   * 不传时使用全局导航 Tab（MAIN_TABS），点击触发页面跳转
   * 传入时使用自定义列表，点击触发 @change 事件
   */
  tabs?: TabItem[]
  /**
   * 是否固定定位到底部
   * 全局导航 = true，页面内子 Tab = false
   */
  fixed?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  fixed: true,
})

const emit = defineEmits<{
  (e: 'change', key: string): void
}>()

const navigationStore = useNavigationStore()

/** 实际渲染的 Tab 列表 */
const resolvedTabs = computed(() => props.tabs ?? MAIN_TABS)

/** 是否使用自定义 Tab */
const isCustom = computed(() => !!props.tabs)

/** 图标类名归一化 */
function tabIconClass(icon: string): string {
  if (icon.startsWith('icon ') || icon.startsWith('icon-')) return icon
  return 'icon icon-' + icon
}

function onTabClick(key: string) {
  if (isCustom.value) {
    emit('change', key)
  } else {
    navigationStore.goMainTab(key as MainTabKey)
  }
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
  padding-bottom: env(safe-area-inset-bottom);

  /* 内联模式（页面内子 Tab）覆盖固定定位 */
  &.tab-bar--inline {
    position: relative;
    bottom: auto;
    left: auto;
    right: auto;
    z-index: auto;
    border-top: 1rpx solid #eee;
    box-shadow: none;
  }

  .tab-bar-texture {
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background-image: repeating-linear-gradient(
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
