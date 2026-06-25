<template>
  <view
    v-if="visible"
    class="picker-modal"
    @click="$emit('close')"
  >
    <view
      class="picker-content"
      @click.stop
    >
      <view class="picker-header">
        <text class="picker-title">
          {{ title }}
        </text>
        <view
          class="picker-close"
          @click="$emit('close')"
        >
          <text class="icon icon-x" />
        </view>
      </view>
      <scroll-view
        scroll-y
        class="picker-list scrollable"
      >
        <view
          v-for="item in items"
          :key="item.value"
          class="picker-item"
          :class="{ active: item.value === selectedValue }"
          @click="$emit('select', item)"
        >
          {{ item.label }}
        </view>
      </scroll-view>
    </view>
  </view>
</template>

<script setup lang="ts">
interface PickerItem {
  value: string
  label: string
}

interface Props {
  visible: boolean
  title: string
  items: PickerItem[]
  selectedValue: string
}

defineProps<Props>()
defineEmits<{ close: []; select: [item: PickerItem] }>()
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";

.picker-modal {
  position: fixed;
  top: 0; left: 0; right: 0; bottom: 0;
  background: rgba($charcoal, 0.4);
  z-index: 100;
  display: flex;
  align-items: flex-end;

  .picker-content {
    width: 100%;
    max-height: 70vh;
    @include linen-texture($linen-white);
    border-radius: 24rpx 24rpx 0 0;
    overflow: hidden;

    .picker-header {
      display: flex;
      align-items: center;
      justify-content: space-between;
      padding: $spacing-md;
      border-bottom: 2rpx solid $linen-sand;
      .picker-title { font-size: $font-size-md; font-weight: 600; color: $charcoal; }
      .picker-close { width: 48rpx; height: 48rpx; display: flex; align-items: center; justify-content: center; font-size: $font-size-base; color: $wool-medium; }
    }

    .picker-list {
      padding: $spacing-sm;
      &.scrollable { max-height: 50vh; }
      .picker-item {
        padding: $spacing-md; font-size: $font-size-base; color: $charcoal;
        border-radius: 12rpx; margin-bottom: $spacing-xs;
        &.active { @include linen-texture(rgba($terracotta, 0.1)); color: $terracotta; font-weight: 600; }
      }
    }
  }
}
</style>
