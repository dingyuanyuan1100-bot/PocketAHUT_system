<template>
  <page-meta :page-style="themeStore.pageStyle"></page-meta>
  <view class="register-page" :style="themeStore.rootStyle">
    <NavBar title="注册账号" showBack />

    <!-- Logo 区域 -->
    <view class="logo-section">
      <view class="logo-wrapper">
        <text class="logo-icon icon icon-graduation-cap"></text>
      </view>
      <text class="title">创建账号</text>
      <text class="subtitle">注册后即可使用校园服务</text>
    </view>

    <!-- 表单 -->
    <view class="form-section">
      <view class="form-body">
        <view class="input-group">
          <view class="input-label">
            <text class="label-icon icon icon-user"></text>
            <text class="label-text">用户名</text>
          </view>
          <input
            v-model="form.username"
            class="fabric-input"
            type="text"
            placeholder="3-20个字符"
            placeholder-class="input-placeholder"
            :maxlength="20" />
        </view>

        <view class="input-group">
          <view class="input-label">
            <text class="label-icon icon icon-user"></text>
            <text class="label-text">邮箱</text>
          </view>
          <input
            v-model="form.email"
            class="fabric-input"
            type="text"
            placeholder="请输入常用邮箱"
            placeholder-class="input-placeholder" />
        </view>

        <view class="input-group">
          <view class="input-label">
            <text class="label-icon icon icon-lock"></text>
            <text class="label-text">验证码</text>
          </view>
          <view class="verification-row">
            <input
              v-model="form.verifyCode"
              class="fabric-input verification-input"
              type="text"
              placeholder="请输入邮箱验证码"
              placeholder-class="input-placeholder"
              :maxlength="6" />
            <button
              class="code-btn"
              :disabled="sendingCode || countdown > 0"
              @click="handleSendCode">
              <text v-if="sendingCode">发送中...</text>
              <text v-else-if="countdown > 0">{{ countdown }}s后重发</text>
              <text v-else>发送验证码</text>
            </button>
          </view>
        </view>

        <view class="input-group">
          <view class="input-label">
            <text class="label-icon icon icon-lock"></text>
            <text class="label-text">密码</text>
          </view>
          <input
            v-model="form.password"
            class="fabric-input"
            type="password"
            placeholder="6-20个字符"
            placeholder-class="input-placeholder"
            :maxlength="20" />
        </view>

        <view class="input-group">
          <view class="input-label">
            <text class="label-icon icon icon-lock"></text>
            <text class="label-text">确认密码</text>
          </view>
          <input
            v-model="form.confirmPassword"
            class="fabric-input"
            type="password"
            placeholder="再次输入密码"
            placeholder-class="input-placeholder"
            :maxlength="20" />
        </view>

        <button
          class="register-btn"
          :disabled="loading"
          @click="handleRegister">
          <text v-if="!loading">注册</text>
          <text v-else>注册中...</text>
        </button>
      </view>

      <view class="form-footer">
        <text class="footer-text" @click="goLogin"
          >已有账号？<text class="link">去登录</text></text
        >
      </view>
    </view>

    <!-- 底部装饰 -->
    <view class="bottom-decoration">
      <view class="fabric-tag tag-1">
        <text>学习</text>
      </view>
      <view class="fabric-tag tag-2">
        <text>生活</text>
      </view>
      <view class="fabric-tag tag-3">
        <text>服务</text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, reactive } from "vue";
import { onUnload } from "@dcloudio/uni-app";
import NavBar from "@/components/business/NavBar.vue";
import { useUserStore } from "@/stores/user";
import { useThemeStore } from "@/stores/theme";

const userStore = useUserStore();
const themeStore = useThemeStore();
const loading = ref(false);
const sendingCode = ref(false);
const countdown = ref(0);

const EMAIL_REGEX = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
const CODE_RESEND_SECONDS = 60;

const form = reactive({
  username: "",
  email: "",
  verifyCode: "",
  password: "",
  confirmPassword: "",
});

// 存储定时器句柄，页面卸载时清理
let navigateTimer: ReturnType<typeof setTimeout> | null = null;
let countdownTimer: ReturnType<typeof setInterval> | null = null;
onUnload(() => {
  if (navigateTimer) clearTimeout(navigateTimer);
  if (countdownTimer) clearInterval(countdownTimer);
});

function isValidEmail(email: string) {
  return EMAIL_REGEX.test(email);
}

function startCountdown() {
  if (countdownTimer) clearInterval(countdownTimer);
  countdown.value = CODE_RESEND_SECONDS;
  countdownTimer = setInterval(() => {
    if (countdown.value <= 1) {
      countdown.value = 0;
      if (countdownTimer) {
        clearInterval(countdownTimer);
        countdownTimer = null;
      }
      return;
    }
    countdown.value -= 1;
  }, 1000);
}

async function handleSendCode() {
  if (!form.email) {
    uni.showToast({ title: "请先输入邮箱", icon: "none" });
    return;
  }

  if (!isValidEmail(form.email)) {
    uni.showToast({ title: "邮箱格式不正确", icon: "none" });
    return;
  }

  if (sendingCode.value || countdown.value > 0) {
    return;
  }

  sendingCode.value = true;
  try {
    await userStore.sendRegisterVerificationCode(form.email);
    uni.showToast({ title: "验证码已发送", icon: "success" });
    startCountdown();
  } catch (error) {
    // 错误已在 request 中处理
  } finally {
    sendingCode.value = false;
  }
}

async function handleRegister() {
  if (
    !form.username ||
    !form.email ||
    !form.verifyCode ||
    !form.password ||
    !form.confirmPassword
  ) {
    uni.showToast({ title: "请填写完整信息", icon: "none" });
    return;
  }

  if (form.username.length < 3) {
    uni.showToast({ title: "用户名至少3个字符", icon: "none" });
    return;
  }

  if (!isValidEmail(form.email)) {
    uni.showToast({ title: "邮箱格式不正确", icon: "none" });
    return;
  }

  if (form.verifyCode.length < 4) {
    uni.showToast({ title: "请输入有效验证码", icon: "none" });
    return;
  }

  if (form.password.length < 6) {
    uni.showToast({ title: "密码至少6个字符", icon: "none" });
    return;
  }

  if (form.password !== form.confirmPassword) {
    uni.showToast({ title: "两次密码不一致", icon: "none" });
    return;
  }

  loading.value = true;
  try {
    await userStore.register(
      form.username,
      form.password,
      form.email,
      form.verifyCode,
    );
    uni.showToast({ title: "注册成功", icon: "success" });
    navigateTimer = setTimeout(() => {
      uni.navigateBack();
    }, 1000);
  } catch (error) {
    // 错误已在 request 中处理
  } finally {
    loading.value = false;
  }
}

function goLogin() {
  uni.navigateBack();
}
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";

.register-page {
  min-height: 100vh;
  @include linen-texture($linen-cream);
  padding: 0;
  padding-bottom: $spacing-xl;
  position: relative;
  overflow: hidden;
  box-sizing: border-box;
}

/* Logo 区域 */
.logo-section {
  text-align: center;
  padding: 0 $spacing-lg;
  margin-top: 40rpx;
  margin-bottom: $spacing-lg;

  .logo-wrapper {
    width: 120rpx;
    height: 120rpx;
    margin: 0 auto $spacing-md;
    @include linen-texture($linen-white);
    border-radius: 50%;
    @include soft-shadow(8rpx, 24rpx, 0.12);
    display: flex;
    align-items: center;
    justify-content: center;
    border: 3rpx solid $linen-sand;
  }

  .logo-icon {
    font-size: 56rpx;
  }

  .title {
    display: block;
    font-size: $font-size-lg;
    font-weight: 700;
    color: $charcoal;
    margin-bottom: $spacing-xs;
  }

  .subtitle {
    font-size: $font-size-sm;
    color: $wool-medium;
  }
}

/* 表单区域 */
.form-section {
  @include fabric-card;
  margin: 0 $spacing-lg;
  padding: $spacing-lg;

  .form-body {
    .input-group {
      margin-bottom: $spacing-md;

      .input-label {
        display: flex;
        align-items: center;
        margin-bottom: $spacing-xs;

        .label-icon {
          font-size: 28rpx;
          margin-right: $spacing-xs;
        }

        .label-text {
          font-size: $font-size-sm;
          color: $wool-dark;
          font-weight: 500;
        }
      }
    }

    .fabric-input {
      @include embroidered-input;
      width: 100%;
      box-sizing: border-box;
      height: 80rpx;
      line-height: normal;
    }

    .verification-row {
      display: flex;
      align-items: stretch;
      gap: $spacing-sm;
    }

    .verification-input {
      flex: 1;
    }

    .code-btn {
      flex-shrink: 0;
      min-width: 220rpx;
      @include stitched-button($indigo, $linen-white);
      display: flex;
      align-items: center;
      justify-content: center;
      padding: 0 $spacing-sm;
      font-size: $font-size-xs;

      &:disabled {
        opacity: 0.6;
      }
    }

    :deep(.input-placeholder) {
      color: $wool-medium;
    }

    .register-btn {
      @include stitched-button($terracotta, $linen-white);
      width: 100%;
      margin-top: $spacing-md;

      &:disabled {
        opacity: 0.6;
      }
    }
  }

  .form-footer {
    text-align: center;
    margin-top: $spacing-md;
    padding-top: $spacing-sm;
    border-top: 2rpx dashed $wool-light;

    .footer-text {
      font-size: $font-size-sm;
      color: $wool-medium;

      .link {
        color: $terracotta;
        font-weight: 500;
      }
    }
  }
}

/* 底部装饰 */
.bottom-decoration {
  display: flex;
  justify-content: center;
  gap: $spacing-md;
  margin-top: $spacing-lg;
  padding: 0 $spacing-lg;

  .fabric-tag {
    @include fabric-tag($linen-beige, $charcoal);
    padding: 12rpx 32rpx;

    &.tag-1 {
      @include fabric-tag($terracotta, $linen-white);
    }

    &.tag-2 {
      @include fabric-tag($sage, $linen-white);
    }

    &.tag-3 {
      @include fabric-tag($indigo, $linen-white);
    }

    text {
      font-size: $font-size-xs;
    }
  }
}
</style>
