<template>
  <view class="section-header">
    <text class="section-title">
      {{ title }}
    </text>
    <view class="stitch-line" />
  </view>
</template>

<script setup lang="ts">
interface Props {
  /** 区块标题 */
  title: string
}

defineProps<Props>()
</script>

<style lang="scss" scoped>
@import "@/uni.scss";

.section-header {
  display: flex;
  align-items: center;
  gap: $spacing-sm;
  margin-bottom: $spacing-sm;

  .section-title {
    font-size: $font-size-base;
    font-weight: 700;
    color: $charcoal;
  }

  .stitch-line {
    flex: 1;
    height: 2rpx;
    background: linear-gradient(90deg, $wool-light 0%, transparent 100%);
  }
}
</style>
