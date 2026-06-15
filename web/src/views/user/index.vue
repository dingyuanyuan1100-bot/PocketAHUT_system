<template>
  <view class="page">
    <!-- 用户信息卡片 -->
    <view class="user-header">
      <view class="header-texture"></view>
      <view class="header-content">
        <view class="avatar-section">
          <view class="avatar-wrapper">
            <image 
              v-if="userStore.userInfo?.avatar"
              class="avatar" 
              :src="userStore.userInfo?.avatar" 
              mode="aspectFill" 
            />
            <view v-else class="avatar avatar-placeholder">
              <text class="placeholder-text">{{ (userStore.userInfo?.username || '?').charAt(0).toUpperCase() }}</text>
            </view>
            <view class="avatar-stitch"></view>
          </view>
          <view class="user-info">
            <text class="name">{{ userStore.userInfo?.username || '未登录' }}</text>
            <view class="user-tags">
              <view class="tag">
                <text>学号：{{ userStore.userInfo?.student_id || '未绑定' }}</text>
              </view>
            </view>
          </view>
        </view>
      </view>
    </view>
    
    <!-- 功能菜单 -->
    <view class="section">
      <view class="section-header">
        <text class="section-title">账号管理</text>
        <view class="stitch-line"></view>
      </view>
      
      <view class="menu-list">
        <view class="menu-item" @click="navigateTo('/views/user/bind')">
          <view class="menu-icon-wrap menu-icon-terracotta">
            <text class="menu-icon">🔗</text>
          </view>
          <view class="menu-content">
            <text class="menu-label">绑定账号</text>
            <text class="menu-desc">绑定教务系统、宿舍系统账号</text>
          </view>
          <view class="menu-arrow">
            <text>›</text>
          </view>
        </view>
        <view class="menu-item" @click="navigateTo('/views/electricity/bind')">
          <view class="menu-icon-wrap menu-icon-sage">
            <text class="menu-icon">🏠</text>
          </view>
          <view class="menu-content">
            <text class="menu-label">宿舍绑定</text>
            <text class="menu-desc">绑定宿舍后可查询电费、洗衣机</text>
          </view>
          <view class="menu-arrow">
            <text>›</text>
          </view>
        </view>
      </view>
    </view>
    
    <view class="section">
      <view class="section-header">
        <text class="section-title">其他</text>
        <view class="stitch-line"></view>
      </view>
      
      <view class="menu-list">
        <view class="menu-item" @click="showAbout">
          <view class="menu-icon-wrap menu-icon-sage">
            <text class="menu-icon">ℹ️</text>
          </view>
          <view class="menu-content">
            <text class="menu-label">关于我们</text>
            <text class="menu-desc">版本信息与使用说明</text>
          </view>
          <view class="menu-arrow">
            <text>›</text>
          </view>
        </view>
        
        <view class="menu-item" @click="showFeedback">
          <view class="menu-icon-wrap menu-icon-indigo">
            <text class="menu-icon">💬</text>
          </view>
          <view class="menu-content">
            <text class="menu-label">意见反馈</text>
            <text class="menu-desc">帮助我们做得更好</text>
          </view>
          <view class="menu-arrow">
            <text>›</text>
          </view>
        </view>
      </view>
    </view>
    
    <!-- 退出登录 -->
    <view class="logout-section" v-if="userStore.isLoggedIn">
      <button class="logout-btn" @click="handleLogout">
        <text>退出登录</text>
      </button>
    </view>
    
    <!-- 底部版本信息 -->
    <view class="footer">
      <view class="footer-stitch"></view>
      <text class="footer-text">校园服务 v1.0.0</text>
      <text class="footer-text">Made with 🧶</text>
    </view>
  </view>
  <TabBar />
</template>

<script setup lang="ts">
import { onShow } from '@dcloudio/uni-app'
import { useUserStore } from '@/stores/user'
import TabBar from "@/components/business/TabBar.vue";

const userStore = useUserStore()

onShow(() => {
  if (!userStore.isLoggedIn) {
    uni.reLaunch({ url: '/views/login/index' })
  }
})

function navigateTo(path: string) {
  uni.navigateTo({ url: path })
}

function showAbout() {
  uni.showModal({
    title: '关于校园服务',
    content: '校园服务小程序 v1.0.0\n\n提供课表查询、成绩查询、宿舍签到、电费查询等功能。\n\n让校园生活更便捷 🎓',
    showCancel: false,
    confirmText: '知道了',
    confirmColor: '#C4785A'
  })
}

function showFeedback() {
  uni.showToast({ title: '功能开发中', icon: 'none' })
}

async function handleLogout() {
  uni.showModal({
    title: '退出登录',
    content: '确定要退出登录吗？',
    confirmText: '确定',
    confirmColor: '#C4785A',
    success: async (res) => {
      if (res.confirm) {
        await userStore.logout()
        uni.showToast({ title: '已退出登录', icon: 'success' })
      }
    }
  })
}
</script>

<style lang="scss" scoped>
@import '@/uni.scss';
@import '@/styles/mixins.scss';
.page {
  min-height: 100vh;
  @include linen-texture($linen-cream);
  padding-top: calc(env(safe-area-inset-top) + 20px);
  padding-bottom: calc(180rpx + env(safe-area-inset-bottom));
}

/* 用户头部 */
.user-header {
  position: relative;
  margin-bottom: $spacing-md;
  
  .header-texture {
    height: 240rpx;
    @include canvas-texture($terracotta);
    opacity: 0.9;
  }
  
  .header-content {
    position: relative;
    margin: -120rpx $spacing-md 0;
    @include fabric-card;
    padding: $spacing-lg;
  }
  
  .avatar-section {
    display: flex;
    align-items: center;
    
    .avatar-wrapper {
      position: relative;
      margin-right: $spacing-md;
      
      .avatar {
        width: 120rpx;
        height: 120rpx;
        border-radius: 50%;
        background: $linen-beige;
        border: 4rpx solid $linen-white;
        box-shadow: 0 8rpx 24rpx rgba(0, 0, 0, 0.12);
      }

      .avatar-placeholder {
        display: flex;
        align-items: center;
        justify-content: center;
        background: linear-gradient(135deg, $terracotta-light, $terracotta);

        .placeholder-text {
          font-size: 48rpx;
          font-weight: 700;
          color: $linen-white;
        }
      }
      
      .avatar-stitch {
        position: absolute;
        top: -8rpx;
        left: -8rpx;
        right: -8rpx;
        bottom: -8rpx;
        border: 2rpx dashed $wool-light;
        border-radius: 50%;
      }
    }
    
    .user-info {
      flex: 1;
      
      .name {
        display: block;
        font-size: $font-size-lg;
        font-weight: 700;
        color: $charcoal;
        margin-bottom: $spacing-xs;
      }
      
      .user-tags {
        display: flex;
        flex-wrap: wrap;
        gap: $spacing-xs;
        
        .tag {
          @include fabric-tag($sage, $linen-white);
          padding: 6rpx 16rpx;
          
          text {
            font-size: $font-size-xs;
          }
        }
      }
    }
  }
}

/* 区块 */
.section {
  margin: 0 $spacing-md $spacing-md;
  
  .section-header {
    display: flex;
    align-items: center;
    gap: $spacing-sm;
    margin-bottom: $spacing-sm;
    
    .section-title {
      font-size: $font-size-base;
      font-weight: 700;
      color: $charcoal;
      padding-left: 0;
      
      &::before {
        display: none;
      }
    }
    
    .stitch-line {
      flex: 1;
      height: 2rpx;
      background: linear-gradient(90deg, $wool-light 0%, transparent 100%);
    }
  }
}

/* 菜单列表 */
.menu-list {
  @include fabric-card;
  overflow: hidden;
  
  .menu-item {
    display: flex;
    align-items: center;
    padding: $spacing-md;
    border-bottom: 1rpx solid $linen-sand;
    transition: all $transition-fast;
    
    &:last-child {
      border-bottom: none;
    }
    
    &:active {
      background: rgba(0, 0, 0, 0.02);
    }
    
    .menu-icon-wrap {
      width: 72rpx;
      height: 72rpx;
      border-radius: 16rpx;
      display: flex;
      align-items: center;
      justify-content: center;
      margin-right: $spacing-md;
      position: relative;
      
      .menu-icon {
        font-size: 32rpx;
      }
      
      &.menu-icon-terracotta {
        @include linen-texture(rgba($terracotta, 0.15));
        border: 1rpx solid rgba($terracotta, 0.2);
      }
      
      &.menu-icon-sage {
        @include linen-texture(rgba($sage, 0.15));
        border: 1rpx solid rgba($sage, 0.2);
      }
      
      &.menu-icon-indigo {
        @include linen-texture(rgba($indigo, 0.15));
        border: 1rpx solid rgba($indigo, 0.2);
      }
    }
    
    .menu-content {
      flex: 1;
      
      .menu-label {
        display: block;
        font-size: $font-size-base;
        font-weight: 600;
        color: $charcoal;
        margin-bottom: 4rpx;
      }
      
      .menu-desc {
        font-size: $font-size-xs;
        color: $wool-medium;
      }
    }
    
    .menu-arrow {
      width: 40rpx;
      height: 40rpx;
      @include linen-texture($linen-beige);
      border-radius: 50%;
      display: flex;
      align-items: center;
      justify-content: center;
      
      text {
        font-size: 28rpx;
        color: $wool-medium;
      }
    }
  }
}

/* 退出登录 */
.logout-section {
  margin: $spacing-xl $spacing-md;
  
  .logout-btn {
    @include stitched-button($error, $linen-white);
    width: 100%;
  }
}

/* 底部 */
.footer {
  text-align: center;
  padding: $spacing-lg 0;
  
  .footer-stitch {
    width: 120rpx;
    height: 4rpx;
    background: $wool-light;
    margin: 0 auto $spacing-md;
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
      background: $wool-light;
      border-radius: 50%;
    }
    
    &::before {
      left: -6rpx;
    }
    
    &::after {
      right: -6rpx;
    }
  }
  
  .footer-text {
    display: block;
    font-size: $font-size-xs;
    color: $wool-medium;
    line-height: 2;
  }
}
</style>