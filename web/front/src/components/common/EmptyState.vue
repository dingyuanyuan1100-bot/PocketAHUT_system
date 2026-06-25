<template>
  <view class="empty-state">
    <view
      v-if="icon"
      class="empty-icon-wrap"
      :class="iconSizeClass"
    >
      <text
        class="empty-icon"
        :class="[icon, iconSizeClass]"
      ></text>
    </view>
    <text
      class="empty-title"
      :class="titleSizeClass"
    >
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
import { computed } from 'vue'

type EmptySize = 'sm' | 'md'

interface Props {
  /** 空状态图标类名 */
  icon?: string
  /** 标题 */
  title: string
  /** 描述文字 */
  description?: string
  /** 尺寸 */
  size?: EmptySize
}

const props = withDefaults(defineProps<Props>(), {
  size: 'md',
})

const iconSizeClass = computed(() => `icon-${props.size}`)
const titleSizeClass = computed(() => `title-${props.size}`)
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
    @include linen-texture($linen-beige);
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    margin-bottom: $spacing-md;
    border: 2rpx solid $wool-light;

    &.icon-sm {
      width: 80rpx;
      height: 80rpx;

      .empty-icon {
        font-size: 40rpx;
      }
    }

    &.icon-md {
      width: 120rpx;
      height: 120rpx;

      .empty-icon {
        font-size: 56rpx;
      }
    }
  }

  .empty-icon {
    text-align: center;
  }

  .empty-title {
    font-weight: 700;
    color: $charcoal;
    margin-bottom: $spacing-xs;

    &.title-sm {
      font-size: $font-size-base;
    }

    &.title-md {
      font-size: $font-size-md;
    }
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
