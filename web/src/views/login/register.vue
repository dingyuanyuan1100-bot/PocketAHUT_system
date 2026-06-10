<template>
  <view class="login-page">
    <view class="login-header">
      <text class="title">注册账号</text>
      <text class="subtitle">创建您的校园服务账号</text>
    </view>
    
    <view class="login-form">
      <view class="form-item">
        <input 
          v-model="form.username" 
          class="input" 
          type="text" 
          placeholder="用户名（3-20字符）"
          maxlength="20"
        />
      </view>
      
      <view class="form-item">
        <input 
          v-model="form.password" 
          class="input" 
          type="password" 
          placeholder="密码（6-20字符）"
          maxlength="20"
        />
      </view>
      
      <view class="form-item">
        <input 
          v-model="form.confirmPassword" 
          class="input" 
          type="password" 
          placeholder="确认密码"
          maxlength="20"
        />
      </view>
      
      <button class="btn-primary" :disabled="loading" @click="handleRegister">
        {{ loading ? '注册中...' : '注册' }}
      </button>
      
      <view class="register-link" @click="goLogin">
        <text>已有账号？去登录</text>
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
  password: '',
  confirmPassword: ''
})

async function handleRegister() {
  if (!form.username || !form.password || !form.confirmPassword) {
    uni.showToast({ title: '请填写完整信息', icon: 'none' })
    return
  }
  
  if (form.username.length < 3) {
    uni.showToast({ title: '用户名至少3个字符', icon: 'none' })
    return
  }
  
  if (form.password.length < 6) {
    uni.showToast({ title: '密码至少6个字符', icon: 'none' })
    return
  }
  
  if (form.password !== form.confirmPassword) {
    uni.showToast({ title: '两次密码不一致', icon: 'none' })
    return
  }
  
  loading.value = true
  try {
    await userStore.register(form.username, form.password)
    uni.showToast({ title: '注册成功', icon: 'success' })
    setTimeout(() => {
      uni.navigateBack()
    }, 1000)
  } catch (error) {
    // 错误已在 request 中处理
  } finally {
    loading.value = false
  }
}

function goLogin() {
  uni.navigateBack()
}
</script>

<style lang="scss" scoped>
.login-page {
  min-height: 100vh;
  padding: 100rpx 60rpx;
  background: linear-gradient(180deg, #007AFF 0%, #0055D7 100%);
}

.login-header {
  text-align: center;
  margin-bottom: 80rpx;
  
  .title {
    display: block;
    font-size: 48rpx;
    font-weight: bold;
    color: #fff;
    margin-bottom: 16rpx;
  }
  
  .subtitle {
    font-size: 28rpx;
    color: rgba(255, 255, 255, 0.8);
  }
}

.login-form {
  background: #fff;
  border-radius: 24rpx;
  padding: 60rpx 40rpx;
}

.form-item {
  margin-bottom: 32rpx;
  
  .input {
    width: 100%;
    height: 96rpx;
    padding: 0 32rpx;
    background: #f5f5f5;
    border-radius: 48rpx;
    font-size: 30rpx;
  }
}

.btn-primary {
  width: 100%;
  height: 96rpx;
  line-height: 96rpx;
  background: #007AFF;
  color: #fff;
  font-size: 32rpx;
  border-radius: 48rpx;
  border: none;
  margin-top: 40rpx;
  
  &[disabled] {
    background: #ccc;
  }
}

.register-link {
  text-align: center;
  margin-top: 40rpx;
  
  text {
    color: #007AFF;
    font-size: 28rpx;
  }
}
</style>