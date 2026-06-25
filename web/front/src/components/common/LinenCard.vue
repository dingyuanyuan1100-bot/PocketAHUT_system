<template>
  <view class="linen-card">
    <view class="card-stitch-left"></view>
    <view class="card-stitch-right"></view>
    <slot></slot>
  </view>
</template>

<script setup lang="ts">
// 纯样式容器组件，无 props
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";

.linen-card {
  @include linen-texture($linen-white);
  border-radius: 20rpx;
  @include soft-shadow;
  border: 1rpx solid $linen-sand;
  padding: $spacing-md;
  position: relative;
  overflow: hidden;

  .card-stitch-left,
  .card-stitch-right {
    position: absolute;
    width: 2rpx;
    top: 20rpx;
    bottom: 20rpx;
    background: repeating-linear-gradient(
      180deg,
      transparent 0,
      transparent 10rpx,
      $wool-light 10rpx,
      $wool-light 18rpx
    );
    opacity: 0.35;
    pointer-events: none;
  }

  .card-stitch-left {
    left: 14rpx;
  }

  .card-stitch-right {
    right: 14rpx;
  }
}
</style>
