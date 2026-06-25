<template>
  <view class="grid-items">
    <view
      v-for="item in items"
      :key="item.id"
      class="grid-item"
      @click="$emit('select', item.path)"
    >
      <view class="grid-icon-wrap">
        <view
          class="grid-icon lucide-icon"
          :style="{ color: item.color }"
        >
          {{ icons[item.icon] }}
        </view>
      </view>
      <text class="grid-label">
        {{ item.label }}
      </text>
    </view>
  </view>
</template>

<script setup lang="ts">
export interface MenuItem {
  id: number;
  label: string;
  icon: string;
  color: string;
  path: string;
}

interface Props {
  items: MenuItem[];
  icons: Record<string, string>;
}

defineProps<Props>();

defineEmits<{
  select: [path: string];
}>();
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";

.grid-items {
  @include fabric-card;
  display: flex;
  flex-wrap: wrap;
  padding: 24rpx 8rpx;
  margin-bottom: $spacing-lg;
  position: relative;

  &::before {
    content: "";
    position: absolute;
    top: 12rpx;
    left: 14rpx;
    right: 14rpx;
    bottom: 12rpx;
    border: 1rpx dashed rgba(0, 0, 0, 0.04);
    border-radius: 14rpx;
    pointer-events: none;
  }

  .grid-item {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 12rpx;
    padding: 16rpx 0;
    cursor: pointer;
    transition:
      transform 0.2s ease,
      opacity 0.2s ease;
    position: relative;
    z-index: 1;
    width: 25%;
    box-sizing: border-box;

    &:active {
      opacity: 0.7;
    }

    .grid-icon-wrap {
      width: 80rpx;
      height: 80rpx;
      border-radius: 50%;
      display: flex;
      align-items: center;
      justify-content: center;
      background: $linen-beige;
      transition: transform 0.2s ease;
      border: 2rpx solid $linen-sand;
      overflow: hidden;
      flex-shrink: 0;

      .grid-icon {
        font-size: 38rpx;
        line-height: 1;
        text-align: center;
        display: flex;
        align-items: center;
        justify-content: center;
      }
    }

    &:active .grid-icon-wrap {
      background: $linen-sand;
      transform: scale(0.92);
    }

    .grid-label {
      font-size: $font-size-xs;
      color: $wool-dark;
      font-weight: 500;
      letter-spacing: 1rpx;
    }
  }
}
</style>
