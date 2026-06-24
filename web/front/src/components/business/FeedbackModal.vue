<template>
  <view
    class="feedback-modal"
    v-if="visible"
    @click="emit('close')">
    <view class="feedback-content" @click.stop>
      <view class="feedback-header">
        <text class="feedback-title">意见反馈</text>
        <view class="feedback-close" @click="emit('close')"
          ><text class="icon icon-x"></text></view
        >
      </view>
      <view class="feedback-body">
        <image
          class="qrcode-img"
          src="https://s3.bmp.ovh/2026/06/17/yhMDUv09.webp"
          mode="aspectFit"
          lazy-load />
        <text class="feedback-hint">扫码加入 QQ 群反馈问题或提出建议</text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
defineProps<{ visible: boolean }>()
const emit = defineEmits<{ close: [] }>()
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";

.feedback-modal {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba($charcoal, 0.4);
  z-index: 1000;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: $spacing-md;
}
.feedback-content {
  width: 520rpx;
  @include linen-texture($linen-white);
  border-radius: 24rpx;
  overflow: hidden;
}
.feedback-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: $spacing-md $spacing-lg;
  border-bottom: 2rpx solid $linen-sand;
}
.feedback-title {
  font-size: $font-size-md;
  font-weight: 600;
  color: $charcoal;
}
.feedback-close {
  width: 48rpx;
  height: 48rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: $font-size-base;
  color: $wool-medium;
}
.feedback-body {
  padding: $spacing-lg;
  text-align: center;
}
.qrcode-img {
  width: 360rpx;
  height: 360rpx;
  border-radius: 16rpx;
  @include linen-texture($linen-beige);
  margin-bottom: $spacing-md;
}
.feedback-hint {
  display: block;
  font-size: $font-size-sm;
  color: $wool-medium;
}
</style>
