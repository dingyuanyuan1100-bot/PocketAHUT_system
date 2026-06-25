<template>
  <view v-if="visible" class="notification-overlay" @click="$emit('close')">
    <view class="notification-modal" @click.stop>
      <!-- 标题 -->
      <view class="notification-title-wrap">
        <text class="notification-title">
          {{ title }}
        </text>
      </view>

      <!-- 正文 -->
      <view class="notification-body">
        <text class="notification-content">
          {{ content }}
        </text>
      </view>

      <!-- 操作栏 -->
      <view class="notification-actions">
        <view
          class="notification-btn notification-btn-ghost"
          @click="$emit('close')">
          <text>忽略</text>
        </view>
        <view
          class="notification-btn notification-btn-primary"
          @click="$emit('read')">
          <text>已阅</text>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
interface Props {
  visible: boolean;
  title: string;
  content: string;
}

defineProps<Props>();

defineEmits<{
  close: [];
  read: [];
}>();
</script>

<style lang="scss" scoped>
@import "@/uni.scss";

.notification-overlay {
  position: fixed;
  inset: 0;
  z-index: 999;
  background: rgba(0, 0, 0, 0.3);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 56rpx;
  animation: notiFadeIn 0.2s ease;
}

.notification-modal {
  width: 100%;
  max-width: 580rpx;
  background: var(--card-bg);
  border-radius: 24rpx;
  box-shadow: 0 12rpx 40rpx rgba(0, 0, 0, 0.1);
  animation: notiScaleIn 0.25s ease;
  overflow: hidden;
}

.notification-title-wrap {
  padding: 36rpx 36rpx 0;
  text-align: center;

  .notification-title {
    display: inline;
    font-size: 36rpx;
    font-weight: 700;
    color: $charcoal;
    line-height: 1.4;
    padding-bottom: 24rpx;
    border-bottom: 4rpx solid var(--terracotta);
  }
}

.notification-body {
  padding: 28rpx 36rpx;
  max-height: 60vh;
  overflow-y: scroll;
  -webkit-overflow-scrolling: touch;

  .notification-content {
    display: block;
    font-size: 28rpx;
    color: $wool-dark;
    line-height: 1.8;
    white-space: pre-wrap;
    word-break: break-word;
  }
}

.notification-actions {
  display: flex;
  border-top: 2rpx solid var(--border-bg);

  .notification-btn {
    flex: 1;
    display: flex;
    align-items: center;
    justify-content: center;
    height: 96rpx;
    font-size: 30rpx;
    cursor: pointer;
    transition: opacity 0.15s;

    &:active {
      opacity: 0.5;
    }
  }

  .notification-btn-ghost {
    color: var(--terracotta);
    border-right: 2rpx solid var(--border-bg);
  }

  .notification-btn-primary {
    color: var(--terracotta);
    font-weight: 600;
  }
}

@keyframes notiFadeIn {
  from {
    opacity: 0;
  }
  to {
    opacity: 1;
  }
}

@keyframes notiScaleIn {
  from {
    opacity: 0;
    transform: scale(0.9);
  }
  to {
    opacity: 1;
    transform: scale(1);
  }
}
</style>
