<template>
  <view class="vote-popup">
    <view class="vp-header">
      <view class="vp-progress">
        <text class="vp-title">窗口打分</text>
        <text class="vp-step">{{ voteIdx + 1 }} / {{ total }}</text>
      </view>
      <text class="vp-close icon icon-x" @click="$emit('close')"></text>
    </view>
    <view class="vp-windows">
      <text class="vp-name left">{{ currentTask.left_name }}</text>
      <text class="vp-vs">VS</text>
      <text class="vp-name right">{{ currentTask.right_name }}</text>
    </view>
    <view class="vp-dots">
      <!-- 静态评分圆点列表，顺序固定，使用 index 作为 key -->
      <view
        v-for="(dot, di) in voteDots"
        :key="di"
        class="dot"
        :class="[dot.type, { active: voteSelected === di }]"
        :style="{ width: dot.size + 'px', height: dot.size + 'px' }"
        @click="$emit('submit', di)">
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import type { VoteTaskVO } from '@/api/cafeteria'
import type { DotConfig } from '@/types/cafeteria'

interface Props {
  /** 当前打分任务 */
  currentTask: VoteTaskVO
  /** 当前题目索引（从 0 开始） */
  voteIdx: number
  /** 题目总数 */
  total: number
  /** 评分圆点配置 */
  voteDots: DotConfig[]
  /** 当前选中的圆点索引（-1 表示未选中） */
  voteSelected: number
}

defineProps<Props>()

defineEmits<{
  /** 提交评分 */
  (e: 'submit', dotIdx: number): void
  /** 关闭弹窗 */
  (e: 'close'): void
}>()
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";

.vote-popup {
  background: $linen-white;
  border-radius: 24rpx;
  padding: 20rpx 24rpx 28rpx;
  box-shadow: 0 4rpx 24rpx rgba(0, 0, 0, 0.12);
  border: 1rpx solid #eee;
}

.vp-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16rpx;
}
.vp-progress {
  display: flex;
  align-items: baseline;
  gap: 10rpx;
}
.vp-title {
  font-size: 26rpx;
  font-weight: 700;
  color: #2c2c2c;
}
.vp-step {
  font-size: 22rpx;
  color: #999;
}
.vp-close {
  font-size: 32rpx;
  color: #bbb;
  padding: 4rpx;
  line-height: 1;
}
.vp-windows {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12rpx;
  margin-bottom: 20rpx;
}
.vp-name {
  font-size: 24rpx;
  font-weight: 600;
  max-width: 35%;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}
.vp-name.left {
  color: $terracotta;
}
.vp-name.right {
  color: #5b6b8c;
}
.vp-vs {
  font-size: 20rpx;
  font-weight: 700;
  color: #ccc;
  flex-shrink: 0;
}
.vp-dots {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 6rpx;
}
.dot {
  border-radius: 50%;
  flex-shrink: 0;
  transition: all 0.15s ease;
  background: transparent;
}
.dot.a { border: 3px solid $terracotta; }
.dot.mid { border: 3px solid #ccc; }
.dot.b { border: 3px solid #5b6b8c; }
.dot.a.active { background-color: $terracotta; }
.dot.mid.active { background-color: #ccc; }
.dot.b.active { background-color: #5b6b8c; }
</style>
