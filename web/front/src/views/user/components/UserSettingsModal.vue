<template>
  <view v-if="visible" class="modal-overlay" @click="$emit('close')">
    <view class="modal-card" @click.stop>
      <view class="modal-header">
        <text class="modal-title"> 个人设置 </text>
        <view class="modal-stitch" />
      </view>
      <view class="modal-body">
        <view class="form-item">
          <text class="form-label"> 用户名 </text>
          <input
            v-model="username"
            class="form-input"
            placeholder="输入新的用户名"
            type="text"
            maxlength="20" />
        </view>
        <view class="form-item">
          <text class="form-label"> QQ号 </text>
          <input
            v-model="qq"
            class="form-input"
            placeholder="输入QQ号设置头像"
            type="number"
            maxlength="20" />
          <text class="form-desc"> 保存后将自动使用QQ头像 </text>
        </view>
        <view class="section-divider" />
        <view v-if="hasPassword" class="form-item">
          <text class="form-label"> 当前密码 </text>
          <input
            v-model="oldPwd"
            class="form-input"
            placeholder="输入当前密码"
            type="password" />
        </view>
        <view class="form-item">
          <text class="form-label">
            {{ hasPassword ? "新密码" : "设置密码" }}
          </text>
          <input
            v-model="newPwd"
            class="form-input"
            :placeholder="hasPassword ? '输入新密码' : '设置密码（至少6位）'"
            type="password" />
        </view>
        <view class="form-item">
          <text class="form-label"> 确认密码 </text>
          <input
            v-model="confirmPwd"
            class="form-input"
            placeholder="再次输入密码"
            type="password" />
        </view>
        <view v-if="!hasPassword" class="form-tip">
          <text class="tip-text"> 设置密码后可使用用户名+密码登录 </text>
        </view>
      </view>
      <view class="modal-footer">
        <button class="btn-cancel" :disabled="saving" @click="$emit('close')">
          取消
        </button>
        <button class="btn-save" :disabled="saving" @click="$emit('save')">
          {{ saving ? "保存中..." : "保存" }}
        </button>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
interface Props {
  visible: boolean;
  username: string;
  qq: string;
  oldPwd: string;
  newPwd: string;
  confirmPwd: string;
  hasPassword: boolean;
  saving: boolean;
}
defineProps<Props>();
defineEmits<{ close: []; save: [] }>();
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";

.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.4);
  z-index: 1000;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: $spacing-md;
}

.modal-card {
  width: 100%;
  max-width: 560rpx;
  @include fabric-card;
  padding: $spacing-lg;
  animation: fadeIn 0.2s ease;

  .modal-header {
    display: flex;
    align-items: center;
    gap: $spacing-sm;
    margin-bottom: $spacing-lg;
    .modal-title {
      font-size: $font-size-lg;
      font-weight: 700;
      color: $charcoal;
    }
    .modal-stitch {
      flex: 1;
      height: 2rpx;
      background: linear-gradient(90deg, $wool-light 0%, transparent 100%);
    }
  }

  .modal-body {
    .form-item {
      margin-bottom: $spacing-lg;
    }
    .form-label {
      display: block;
      font-size: $font-size-sm;
      font-weight: 600;
      color: $charcoal;
      margin-bottom: $spacing-xs;
    }
    .form-input {
      width: 100%;
      height: 80rpx;
      line-height: 80rpx;
      background: $linen-white;
      border: 2rpx solid $wool-light;
      border-radius: 12rpx;
      padding: 0 20rpx;
      font-size: $font-size-base;
      color: $charcoal;
      box-sizing: border-box;
    }
    .form-desc {
      display: block;
      font-size: 20rpx;
      color: $wool-medium;
      margin-top: $spacing-xs;
    }
    .form-tip {
      background: rgba($sage, 0.08);
      border-radius: 8rpx;
      padding: 12rpx 16rpx;
      margin-top: $spacing-md;
    }
    .tip-text {
      font-size: 22rpx;
      color: $sage;
      line-height: 1.5;
    }
    .section-divider {
      height: 2rpx;
      background: $wool-light;
      margin: $spacing-md 0 $spacing-lg;
      opacity: 0.5;
    }
  }

  .modal-footer {
    display: flex;
    gap: $spacing-md;
    margin-top: $spacing-lg;
    .btn-cancel {
      flex: 1;
      @include stitched-button($wool-light, $charcoal);
    }
    .btn-save {
      flex: 1;
      @include stitched-button($terracotta, $linen-white);
    }
  }
}

@keyframes fadeIn {
  from {
    opacity: 0;
  }
  to {
    opacity: 1;
  }
}
</style>
