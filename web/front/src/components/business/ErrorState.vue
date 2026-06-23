<template>
  <view class="error-state" :style="{ padding }">
    <view class="error-icon-wrap">
      <text :class="'error-icon' + (icon.startsWith('icon-') ? ' icon ' + icon : '')">{{ icon.startsWith('icon-') ? '' : icon }}</text>
    </view>
    <text class="error-title">{{ title }}</text>
    <text class="error-desc" v-if="description">{{ description }}</text>
    <button class="retry-btn" v-if="showRetry" @click="$emit('retry')" :disabled="retrying">
      <text>{{ retrying ? retryText : retryLabel }}</text>
    </button>
  </view>
</template>

<script setup lang="ts">
interface Props {
  icon?: string
  title?: string
  description?: string
  showRetry?: boolean
  retryLabel?: string
  retrying?: boolean
  retryText?: string
  padding?: string
}

defineProps<Props>()

defineEmits<{
  retry: []
}>()
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";

.error-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  text-align: center;
  min-height: 360rpx;

  .error-icon-wrap {
    width: 120rpx;
    height: 120rpx;
    @include linen-texture($linen-beige);
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    margin-bottom: $spacing-md;
    border: 2rpx solid $wool-light;

    .error-icon {
      font-size: 56rpx;
    }
  }

  .error-title {
    font-size: $font-size-md;
    font-weight: 700;
    color: $charcoal;
    margin-bottom: $spacing-xs;
  }

  .error-desc {
    font-size: $font-size-sm;
    color: $wool-medium;
    margin-bottom: $spacing-lg;
    max-width: 80%;
    line-height: 1.6;
  }

  .retry-btn {
    @include stitched-button($terracotta, $linen-white);
    min-width: 240rpx;
    text-align: center;
  }
}
</style>
