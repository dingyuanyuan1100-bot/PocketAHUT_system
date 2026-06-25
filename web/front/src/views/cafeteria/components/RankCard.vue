<template>
  <view class="rank-card">
    <view class="rank-no" :class="rankBadgeClass">
      <text>{{ item.rank }}</text>
    </view>
    <view class="rank-info">
      <text class="rank-name">{{ item.window_name }}</text>
      <text class="rank-meta">{{ item.cafeteria_name }}</text>
    </view>
    <view class="rank-score-box">
      <text class="rank-score">{{ item.bayesian_score.toFixed(1) }}</text>
      <text class="rank-label">分</text>
    </view>
    <view class="rank-votes">
      <text class="rank-vote-num">{{ item.total_votes }}</text>
      <text class="rank-label">次</text>
    </view>
  </view>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { RankingVO } from '@/api/cafeteria'

interface Props {
  /** 排行数据 */
  item: RankingVO
}

const props = defineProps<Props>()

/** 排行序号样式：前三名特殊配色 */
const rankBadgeClass = computed(() => {
  const rank = props.item.rank
  if (rank === 1) return 'gold'
  if (rank === 2) return 'silver'
  if (rank === 3) return 'bronze'
  return 'normal'
})
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";

.rank-card {
  @include linen-texture($linen-white);
  border-radius: 16rpx;
  padding: 20rpx 24rpx;
  margin-bottom: 12rpx;
  display: flex;
  align-items: center;
  gap: 16rpx;
  box-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.04);
}
.rank-no {
  width: 48rpx;
  height: 48rpx;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 26rpx;
  font-weight: 700;
  flex-shrink: 0;
}
.rank-no.gold {
  background: linear-gradient(135deg, #f7d875, #e8b830);
  color: #fff;
}
.rank-no.silver {
  background: linear-gradient(135deg, #e0e0e0, #b8b8b8);
  color: #fff;
}
.rank-no.bronze {
  background: linear-gradient(135deg, #e8c8a0, #d4a070);
  color: #fff;
}
.rank-no.normal {
  background: $linen-sand;
  color: #8a7a6a;
}
.rank-info {
  flex: 1;
}
.rank-name {
  display: block;
  font-size: 28rpx;
  font-weight: 600;
  color: #2c2c2c;
}
.rank-meta {
  display: block;
  font-size: 22rpx;
  color: #999;
  margin-top: 4rpx;
}
.rank-score-box {
  text-align: center;
  min-width: 70rpx;
}
.rank-score {
  display: block;
  font-size: 36rpx;
  font-weight: 700;
  color: $terracotta;
}
.rank-votes {
  text-align: center;
  min-width: 50rpx;
}
.rank-vote-num {
  display: block;
  font-size: 24rpx;
  font-weight: 600;
  color: #5a4a3a;
}
.rank-label {
  font-size: 20rpx;
  color: #999;
}
</style>
