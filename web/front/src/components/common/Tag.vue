<template>
  <view
    class="tag"
    :class="[tagClass, sizeClass]"
  >
    <text
      v-if="icon"
      class="tag-icon"
      :class="icon"
    />
    <slot>
      <text class="tag-text">
        {{ text }}
      </text>
    </slot>
  </view>
</template>

<script setup lang="ts">
import { computed } from 'vue'

type TagType = 'info' | 'success' | 'warning' | 'error'
type TagSize = 'sm' | 'md'

interface Props {
  /** 标签文字（也可通过 default slot 传入） */
  text?: string
  /** 标签类型 */
  type?: TagType
  /** 图标类名 */
  icon?: string
  /** 尺寸 */
  size?: TagSize
}

const props = withDefaults(defineProps<Props>(), {
  text: '',
  type: 'info',
  icon: '',
  size: 'md',
})

const tagClass = computed(() => `tag-${props.type}`)
const sizeClass = computed(() => `tag-${props.size}`)
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";

.tag {
  display: inline-flex;
  align-items: center;
  border-radius: 8rpx;
  letter-spacing: 1rpx;
  gap: 8rpx;

  .tag-icon {
    font-size: 0.9em;
  }

  .tag-text {
    font-size: inherit;
  }
}

.tag-sm {
  padding: 6rpx 16rpx;
  font-size: 20rpx;
}

.tag-md {
  padding: 10rpx 24rpx;
  font-size: 24rpx;
}

.tag-info {
  @include fabric-tag($indigo, $linen-white);
}

.tag-success {
  @include fabric-tag($sage, $linen-white);
}

.tag-warning {
  @include fabric-tag($warning, $linen-white);
}

.tag-error {
  @include fabric-tag($error, $linen-white);
}
</style>
