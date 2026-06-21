<template>
  <view class="skeleton" :style="wrapperStyle">
    <!-- 卡片骨架 -->
    <view v-if="type === 'card'" class="skeleton-card">
      <view class="sk-header">
        <view class="sk-block sk-circle" :style="{ width: size, height: size }"></view>
        <view class="sk-header-lines">
          <view class="sk-block sk-line" :style="{ width: '60%', height: lineHeight }"></view>
          <view class="sk-block sk-line" :style="{ width: '40%', height: lineHeight }"></view>
        </view>
      </view>
    </view>

    <!-- 列表骨架 -->
    <view v-else-if="type === 'list'" class="skeleton-list">
      <view
        class="sk-row"
        v-for="i in rows"
        :key="i"
        :style="{ animationDelay: (i - 1) * 0.06 + 's' }">
        <view v-if="showAvatar" class="sk-block sk-circle" :style="{ width: size, height: size }"></view>
        <view class="sk-row-lines">
          <view class="sk-block sk-line" :style="{ width: '85%', height: lineHeight }"></view>
          <view class="sk-block sk-line" :style="{ width: '55%', height: lineHeight }"></view>
        </view>
      </view>
    </view>

    <!-- 文本骨架（最通用） -->
    <view v-else class="skeleton-text">
      <view
        class="sk-row"
        v-for="i in rows"
        :key="i"
        :style="{ animationDelay: (i - 1) * 0.04 + 's' }">
        <view class="sk-block sk-line" :style="{ width: randomWidth(i), height: lineHeight }"></view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { computed } from 'vue'

interface Props {
  type?: 'text' | 'card' | 'list'
  rows?: number
  lineHeight?: string
  size?: string       // 头像/圆圈的尺寸
  showAvatar?: boolean
  padding?: string
}

const props = withDefaults(defineProps<Props>(), {
  type: 'text',
  rows: 4,
  lineHeight: '28rpx',
  size: '80rpx',
  showAvatar: false,
  padding: '32rpx',
})

const wrapperStyle = computed(() => ({
  padding: props.padding,
}))

function randomWidth(i: number): string {
  const widths = ['100%', '92%', '78%', '88%', '65%', '95%', '72%', '82%']
  return widths[(i - 1) % widths.length]
}
</script>

<style lang="scss" scoped>
@import "@/uni.scss";

.skeleton {
  width: 100%;
  box-sizing: border-box;
}

/* 闪烁动画 */
@keyframes sk-shimmer {
  0% { opacity: 0.4; }
  50% { opacity: 0.15; }
  100% { opacity: 0.4; }
}

.sk-block {
  background: $wool-light;
  border-radius: 8rpx;
  animation: sk-shimmer 1.5s ease-in-out infinite;
}

.sk-circle {
  border-radius: 50%;
  flex-shrink: 0;
}

.sk-line {
  width: 100%;
  margin-bottom: 12rpx;

  &:last-child {
    margin-bottom: 0;
  }
}

/* 卡片骨架 */
.skeleton-card {
  .sk-header {
    display: flex;
    align-items: center;
    gap: $spacing-md;

    .sk-header-lines {
      flex: 1;
      display: flex;
      flex-direction: column;
      gap: 12rpx;
    }
  }
}

/* 列表骨架 */
.skeleton-list {
  display: flex;
  flex-direction: column;
  gap: $spacing-lg;

  .sk-row {
    display: flex;
    align-items: center;
    gap: $spacing-md;
    animation: sk-fadeIn 0.3s ease forwards;
    opacity: 0;

    .sk-row-lines {
      flex: 1;
      display: flex;
      flex-direction: column;
      gap: 12rpx;
    }
  }
}

/* 文本骨架 */
.skeleton-text {
  display: flex;
  flex-direction: column;
  gap: 24rpx;

  .sk-row {
    animation: sk-fadeIn 0.3s ease forwards;
    opacity: 0;
  }
}

@keyframes sk-fadeIn {
  from { opacity: 0; transform: translateY(8rpx); }
  to { opacity: 1; transform: translateY(0); }
}
</style>
