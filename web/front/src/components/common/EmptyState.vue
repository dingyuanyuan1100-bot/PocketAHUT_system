<template>
  <view class="empty-state">
    <view
      v-if="icon"
      class="empty-icon-wrap"
    >
      <text
        class="empty-icon"
        :class="icon"
      ></text>
    </view>
    <text class="empty-title">
      {{ title }}
    </text>
    <text
      v-if="description"
      class="empty-desc"
    >
      {{ description }}
    </text>
    <slot name="action"></slot>
  </view>
</template>

<script setup lang="ts">
interface Props {
  /** 空状态图标类名 */
  icon?: string
  /** 标题 */
  title: string
  /** 描述文字 */
  description?: string
}

defineProps<Props>()
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";

.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 360rpx;
  padding: $spacing-lg 0;

  .empty-icon-wrap {
    width: 120rpx;
    height: 120rpx;
    @include linen-texture($linen-beige);
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    margin-bottom: $spacing-md;
    border: 2rpx solid $wool-light;
  }

  .empty-icon {
    font-size: 56rpx;
  }

  .empty-title {
    font-size: $font-size-md;
    font-weight: 700;
    color: $charcoal;
    margin-bottom: $spacing-xs;
  }

  .empty-desc {
    font-size: $font-size-sm;
    color: $wool-medium;
    max-width: 60%;
    line-height: 1.6;
    text-align: center;
  }
}
</style>
