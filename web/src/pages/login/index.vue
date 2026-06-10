<template>
  <view class="login-page">
    <!-- 顶部装饰 -->
    <view class="header-decoration">
      <view class="fabric-strip strip-1"></view>
      <view class="fabric-strip strip-2"></view>
      <view class="fabric-strip strip-3"></view>
    </view>
    
    <!-- Logo 区域 -->
    <view class="logo-section">
      <view class="logo-wrapper">
        <text class="logo-icon">🎓</text>
      </view>
      <text class="title">校园服务</text>
      <text class="subtitle">Campus Service</text>
    </view>
    
    <!-- 登录表单 -->
    <view class="form-section">
      <view class="form-header">
        <text class="form-title">登录账号</text>
        <view class="stitch-line"></view>
      </view>
      
      <view class="form-body">
        <view class="input-group">
          <view class="input-label">
            <text class="label-icon">👤</text>
            <text class="label-text">学号</text>
          </view>
          <input 
            v-model="form.username" 
            class="fabric-input" 
            type="text" 
            placeholder="请输入学号"
            placeholder-class="input-placeholder"
            :maxlength="20"
          />
        </view>
        
        <view class="input-group">
          <view class="input-label">
            <text class="label-icon">🔒</text>
            <text class="label-text">密码</text>
          </view>
          <input 
            v-model="form.password" 
            class="fabric-input" 
            type="password" 
            placeholder="请输入密码"
            placeholder-class="input-placeholder"
            :maxlength="20"
          />
        </view>
        
        <button class="login-btn" :disabled="loading" @click="handleLogin">
          <text v-if="!loading">登 录</text>
          <text v-else>登录中...</text>
        </button>
      </view>
      
      <view class="form-footer">
        <text class="footer-text" @click="goRegister">没有账号？<text class="link">去注册</text></text>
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
import { ref, reactive } from 'vue'
import { useUserStore } from '@/stores/user'

const userStore = useUserStore()
const loading = ref(false)

const form = reactive({
  username: '',
  password: ''
})

async function handleLogin() {
  if (!form.username || !form.password) {
    uni.showToast({ title: '请填写完整信息', icon: 'none' })
    return
  }
  
  loading.value = true
  try {
    await userStore.login(form.username, form.password)
    uni.showToast({ title: '登录成功', icon: 'success' })
    setTimeout(() => {
      uni.switchTab({ url: '/pages/index/index' })
    }, 1000)
  } catch (error) {
    // 错误已在 request 中处理
  } finally {
    loading.value = false
  }
}

function goRegister() {
  uni.navigateTo({ url: '/pages/login/register' })
}
</script>

<style lang="scss" scoped>
@import '@/uni.scss';
@import '@/styles/mixins.scss';
.login-page {
  min-height: 100vh;
  @include linen-texture($linen-cream);
  padding: 0 $spacing-lg;
  padding-top: 40rpx;
  position: relative;
  overflow: hidden;
  box-sizing: border-box;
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
    @include canvas-texture;
    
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
      content: '';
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

/* 表单区域 */
.form-section {
  @include fabric-card;
  padding: $spacing-lg;
  position: relative;
  z-index: 1;
  
  .form-header {
    text-align: center;
    margin-bottom: $spacing-lg;
    
    .form-title {
      font-size: $font-size-md;
      font-weight: 600;
      color: $charcoal;
      letter-spacing: 2rpx;
    }
    
    .stitch-line {
      width: 120rpx;
      height: 4rpx;
      background: $terracotta;
      margin: $spacing-sm auto 0;
      border-radius: 2rpx;
      position: relative;
      
      &::before,
      &::after {
        content: '';
        position: absolute;
        top: 50%;
        transform: translateY(-50%);
        width: 12rpx;
        height: 12rpx;
        background: $terracotta;
        border-radius: 50%;
      }
      
      &::before {
        left: -6rpx;
      }
      
      &::after {
        right: -6rpx;
      }
    }
  }
  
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
      @include stitched-button($terracotta, $linen-white);
      width: 100%;
      margin-top: $spacing-lg;
      
      &:disabled {
        opacity: 0.6;
      }
    }
  }
  
  .form-footer {
    text-align: center;
    margin-top: $spacing-lg;
    padding-top: $spacing-md;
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
    @include fabric-tag;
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