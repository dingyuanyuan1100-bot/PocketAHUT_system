<template>
  <view
    class="dish-card"
    :class="{ lowest: dish.is_lowest && variant === 'compare' }">
    <view class="dish-info">
      <text class="dish-name">{{ dish.name }}</text>
      <text class="dish-cat">
        <template v-if="variant === 'compare'">
          {{ dish.cafeteria_name }} · {{ dish.window_name }}
        </template>
        <template v-else>
          {{ dish.category_name }}
        </template>
      </text>
      <text class="dish-tags" v-if="dish.tags && variant === 'normal'">
        {{ dish.tags }}
      </text>
    </view>
    <view class="dish-price">
      <text
        class="price-sale"
        :class="{ 'is-lowest': dish.is_lowest && variant === 'compare' }">
        ¥{{ dish.price.toFixed(2) }}
      </text>
      <text class="price-ori" v-if="dish.origin_price > dish.price">
        ¥{{ dish.origin_price.toFixed(2) }}
      </text>
      <text class="lowest-badge" v-if="dish.is_lowest && variant === 'compare'">
        最低价
      </text>
    </view>
  </view>
</template>

<script setup lang="ts">
import type { DishVO } from '@/api/cafeteria'

interface Props {
  /** 菜品数据 */
  dish: DishVO
  /** 展示模式：normal=菜谱, compare=比价 */
  variant?: 'normal' | 'compare'
}

withDefaults(defineProps<Props>(), {
  variant: 'normal',
})
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";

.dish-card {
  @include linen-texture($linen-white);
  border-radius: 14rpx;
  padding: 20rpx;
  margin-bottom: 12rpx;
  display: flex;
  justify-content: space-between;
  align-items: center;
  box-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.04);
}
.dish-card.lowest {
  border: 2rpx solid $terracotta;
}
.dish-info {
  flex: 1;
  min-width: 0;
}
.dish-name {
  display: block;
  font-size: 28rpx;
  font-weight: 600;
  color: #2c2c2c;
  margin-bottom: 4rpx;
}
.dish-cat {
  display: block;
  font-size: 22rpx;
  color: #999;
}
.dish-tags {
  display: inline-block;
  margin-top: 6rpx;
  background: $linen-sand;
  padding: 2rpx 12rpx;
  border-radius: 6rpx;
  font-size: 20rpx;
  color: #8a7a6a;
}
.dish-price {
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  align-items: flex-end;
}
.price-sale {
  font-size: 32rpx;
  font-weight: 700;
  color: $terracotta;
}
.price-sale.is-lowest {
  font-size: 34rpx;
}
.price-ori {
  font-size: 22rpx;
  color: #ccc;
  text-decoration: line-through;
}
.lowest-badge {
  display: block;
  background: $terracotta;
  color: #fff;
  padding: 2rpx 12rpx;
  border-radius: 8rpx;
  font-size: 20rpx;
  margin-top: 4rpx;
}
</style>
