<template>
  <page-meta :page-style="themeStore.pageStyle"></page-meta>
  <view class="login-page" :style="themeStore.rootStyle">
    <!-- 状态栏占位 -->
    <view
      class="status-bar-placeholder"
      :style="{ height: statusBarHeight + 'px' }"></view>
    <!-- 顶部装饰 -->
    <view class="header-decoration">
      <view class="fabric-strip strip-1"></view>
      <view class="fabric-strip strip-2"></view>
      <view class="fabric-strip strip-3"></view>
    </view>

    <!-- 返回按钮 -->
    <view
      class="back-home"
      :style="{ top: statusBarHeight + 12 + 'px' }"
      @click="goHome">
      <text class="back-icon"><text class="back-icon icon icon-x"></text></text>
    </view>

    <!-- Logo 区域 -->
    <view class="logo-section">
      <view class="logo-wrapper">
        <text class="logo-icon icon icon-graduation-cap"></text>
      </view>
      <text class="title">口袋安工大</text>
      <text class="subtitle">Campus Service</text>
    </view>

    <!-- #ifdef MP-WEIXIN || APP-PLUS -->
    <!-- 微信登录（仅小程序/App 环境） -->
    <view class="wechat-section">
      <button
        class="wechat-btn"
        :disabled="wechatLoading"
        @click="handleWechatLogin">
        <text class="wechat-icon icon icon-smartphone"></text>
        <text v-if="!wechatLoading">微信一键登录</text>
        <text v-else>登录中...</text>
      </button>

      <view class="divider-line">
        <text class="divider-text">或使用账号登录</text>
      </view>
    </view>
    <!-- #endif -->

    <!-- 账号密码登录（通用备选） -->
    <view class="form-section">
      <view class="form-body">
        <view class="input-group">
          <view class="input-label">
            <text class="label-icon icon icon-user"></text>
            <text class="label-text">账号</text>
          </view>
          <input
            v-model="form.username"
            class="fabric-input"
            type="text"
            placeholder="请输入账号"
            placeholder-class="input-placeholder"
            :maxlength="20" />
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
            placeholder="请输入密码"
            placeholder-class="input-placeholder"
            :maxlength="20" />
        </view>

        <button class="login-btn" :disabled="pwdLoading" @click="handleLogin">
          <text v-if="!pwdLoading">账号登录</text>
          <text v-else>登录中...</text>
        </button>
      </view>

      <view class="form-footer">
        <text class="footer-text" @click="goRegister"
          >没有账号？<text class="link">去注册</text></text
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
import { ref, reactive, onMounted } from "vue";
import { onUnload } from "@dcloudio/uni-app";
import { useUserStore } from "@/stores/user";
import { ROUTES } from "@/constants";
import { useThemeStore } from "@/stores/theme";

const userStore = useUserStore();
const themeStore = useThemeStore();
const statusBarHeight = ref(20);
const wechatLoading = ref(false);
const pwdLoading = ref(false);

const form = reactive({
  username: "",
  password: "",
});

// 微信登录
async function handleWechatLogin() {
  wechatLoading.value = true;
  try {
    const loginRes = await uni.login({ provider: "weixin" });
    if (loginRes.code) {
      const res = await userStore.wechatLogin(loginRes.code);
      uni.showToast({ title: "登录成功", icon: "success" });

      // 清除可能残留的定时器
      const timer = setTimeout(() => {
        if (res.is_new) {
          uni.navigateTo({ url: ROUTES.USER_BIND });
        } else {
          uni.reLaunch({ url: ROUTES.HOME });
        }
      }, 1000);

      // 页面卸载时清除定时器
      onUnload(() => clearTimeout(timer));
    } else {
      uni.showToast({ title: "获取授权失败", icon: "none" });
    }
  } catch (error) {
    console.log("微信登录失败", error);
    uni.showToast({ title: "登录失败，请尝试账号登录", icon: "none" });
  } finally {
    wechatLoading.value = false;
  }
}

// 账号密码登录
async function handleLogin() {
  if (!form.username || !form.password) {
    uni.showToast({ title: "请填写完整信息", icon: "none" });
    return;
  }

  pwdLoading.value = true;
  try {
    await userStore.login(form.username, form.password);
    uni.showToast({ title: "登录成功", icon: "success" });

    const timer = setTimeout(() => {
      uni.reLaunch({ url: ROUTES.HOME });
    }, 1000);

    onUnload(() => clearTimeout(timer));
  } catch (error) {
    // 错误已在 request 中处理
  } finally {
    pwdLoading.value = false;
  }
}

function goRegister() {
  uni.navigateTo({ url: ROUTES.REGISTER });
}

function goHome() {
  uni.reLaunch({ url: ROUTES.HOME });
}

onMounted(() => {
  try {
    const sys = uni.getSystemInfoSync();
    statusBarHeight.value = sys.statusBarHeight || 20;
  } catch {
    statusBarHeight.value = 20;
  }
});
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";
.login-page {
  min-height: 100vh;
  @include linen-texture($linen-cream);
  padding: 0 $spacing-lg;
  padding-top: 40rpx;
  position: relative;
  overflow: hidden;
  box-sizing: border-box;
}

/* 返回主页 */
.back-home {
  position: absolute;
  left: 20rpx;
  width: 64rpx;
  height: 64rpx;
  @include linen-texture(rgba($linen-white, 0.9));
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 10;
  border: 1rpx solid rgba($wool-light, 0.5);
  @include soft-shadow(4rpx, 12rpx, 0.08);

  .back-icon {
    font-size: 32rpx;
    color: $charcoal;
    font-weight: 300;
  }

  &:active {
    opacity: 0.7;
    transform: scale(0.92);
  }
}

/* 顶部装饰 */
.header-decoration {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 200rpx;
  overflow: hidden;

  .fabric-strip {
    position: absolute;
    left: -50rpx;
    right: -50rpx;
    height: 50rpx;
    transform: rotate(-3deg);
    @include canvas-texture($linen-beige);

    &.strip-1 {
      top: -10rpx;
      background-color: $terracotta;
      opacity: 0.9;
    }

    &.strip-2 {
      top: 50rpx;
      background-color: $sage;
      opacity: 0.7;
    }

    &.strip-3 {
      top: 110rpx;
      background-color: $indigo;
      opacity: 0.5;
    }
  }
}

/* Logo 区域 */
.logo-section {
  text-align: center;
  margin-top: 100rpx;
  margin-bottom: $spacing-lg;
  position: relative;
  z-index: 1;

  .logo-wrapper {
    width: 160rpx;
    height: 160rpx;
    margin: 0 auto $spacing-md;
    @include linen-texture($linen-white);
    border-radius: 50%;
    @include soft-shadow(12rpx, 32rpx, 0.15);
    display: flex;
    align-items: center;
    justify-content: center;
    border: 4rpx solid $linen-sand;
    position: relative;

    &::before {
      content: "";
      position: absolute;
      top: 8rpx;
      left: 8rpx;
      right: 8rpx;
      bottom: 8rpx;
      border: 2rpx dashed $wool-light;
      border-radius: 50%;
    }
  }

  .logo-icon {
    font-size: 72rpx;
  }

  .title {
    display: block;
    font-size: $font-size-xl;
    font-weight: 700;
    color: $charcoal;
    letter-spacing: 8rpx;
    margin-bottom: $spacing-xs;
  }

  .subtitle {
    font-size: $font-size-sm;
    color: $wool-medium;
    letter-spacing: 4rpx;
    text-transform: uppercase;
  }
}

/* 微信登录区域 */
.wechat-section {
  margin-bottom: $spacing-md;
  position: relative;
  z-index: 1;

  .wechat-btn {
    @include stitched-button($sage, $linen-white);
    width: 100%;
    display: flex;
    align-items: center;
    justify-content: center;

    .wechat-icon {
      font-size: 36rpx;
      margin-right: 12rpx;
    }

    &:disabled {
      opacity: 0.6;
    }
  }

  .divider-line {
    display: flex;
    align-items: center;
    margin-top: $spacing-md;
    margin-bottom: $spacing-sm;

    &::before,
    &::after {
      content: "";
      flex: 1;
      height: 2rpx;
      background: $wool-light;
    }

    .divider-text {
      padding: 0 $spacing-sm;
      font-size: $font-size-xs;
      color: $wool-medium;
    }
  }
}

/* 表单区域 */
.form-section {
  @include fabric-card;
  padding: $spacing-lg;
  position: relative;
  z-index: 1;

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

    :deep(.input-placeholder) {
      color: $wool-medium;
    }

    .login-btn {
      @include stitched-button($indigo, $linen-white);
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
