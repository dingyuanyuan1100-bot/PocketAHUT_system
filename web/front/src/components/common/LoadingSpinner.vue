<template>
  <view
    class="loading-spinner"
    :class="sizeClass"
  >
    <view class="spinner-dot" />
    <text
      v-if="text"
      class="spinner-text"
    >
      {{ text }}
    </text>
  </view>
</template>

<script setup lang="ts">
import { computed } from 'vue'

type SpinnerSize = 'sm' | 'md' | 'lg'

interface Props {
  /** 尺寸 */
  size?: SpinnerSize
  /** 加载文案 */
  text?: string
}

const props = withDefaults(defineProps<Props>(), {
  size: 'md',
  text: '',
})

const sizeClass = computed(() => `spinner-${props.size}`)
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";

.loading-spinner {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: $spacing-sm;
}

.spinner-dot {
  border-radius: 50%;
  background: $terracotta;
  animation: pulse 1.2s ease-in-out infinite;
}

.spinner-text {
  color: $wool-medium;
  letter-spacing: 1rpx;
}

.spinner-sm {
  .spinner-dot {
    width: 24rpx;
    height: 24rpx;
  }
  .spinner-text {
    font-size: 20rpx;
  }
}

.spinner-md {
  .spinner-dot {
    width: 36rpx;
    height: 36rpx;
  }
  .spinner-text {
    font-size: 24rpx;
  }
}

.spinner-lg {
  .spinner-dot {
    width: 48rpx;
    height: 48rpx;
  }
  .spinner-text {
    font-size: 28rpx;
  }
}

@keyframes pulse {
  0%, 100% {
    opacity: 0.6;
    transform: scale(0.8);
  }
  50% {
    opacity: 1;
    transform: scale(1);
  }
}
</style>
