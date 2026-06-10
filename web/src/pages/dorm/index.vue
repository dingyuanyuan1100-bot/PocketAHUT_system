<template>
  <view class="page">
    <!-- 任务信息卡片 -->
    <view class="task-card" v-if="taskInfo">
      <view class="card-header">
        <view class="header-texture"></view>
        <view class="header-content">
          <view class="header-icon-wrap">
            <text class="header-icon">🏠</text>
          </view>
          <view class="header-text">
            <text class="header-title">签到任务</text>
            <text class="header-desc">晚寝宿舍签到</text>
          </view>
          <view class="status-tag" :class="signed ? 'status-done' : 'status-pending'">
            <text>{{ signed ? '已完成' : '待签到' }}</text>
          </view>
        </view>
      </view>
      
      <view class="card-body">
        <view class="info-grid">
          <view class="info-item">
            <view class="info-icon-wrap">
              <text class="info-icon">🏢</text>
            </view>
            <view class="info-content">
              <text class="info-label">楼栋</text>
              <text class="info-value">{{ taskInfo.dormName }}</text>
            </view>
          </view>
          
          <view class="info-item">
            <view class="info-icon-wrap">
              <text class="info-icon">🚪</text>
            </view>
            <view class="info-content">
              <text class="info-label">房间</text>
              <text class="info-value">{{ taskInfo.roomNo }}</text>
            </view>
          </view>
          
          <view class="info-item">
            <view class="info-icon-wrap">
              <text class="info-icon">🛏️</text>
            </view>
            <view class="info-content">
              <text class="info-label">床位</text>
              <text class="info-value">{{ taskInfo.bedId }}</text>
            </view>
          </view>
        </view>
        
        <view class="divider-stitch"></view>
        
        <view class="sign-section">
          <text class="sign-tip">📍 请确保您在宿舍范围内进行签到</text>
          <button 
            class="sign-btn" 
            :class="{ 'sign-btn-done': signed }"
            :disabled="signed || loading" 
            @click="doSign"
          >
            <view class="btn-content">
              <text class="btn-icon" v-if="!signed">✓</text>
              <text class="btn-icon" v-else>✓</text>
              <text class="btn-text">{{ signed ? '已签到' : '立即签到' }}</text>
            </view>
          </button>
        </view>
      </view>
      
      <!-- 缝线装饰 -->
      <view class="card-stitch-left"></view>
      <view class="card-stitch-right"></view>
    </view>
    
    <!-- 加载状态 -->
    <view class="loading-card" v-else-if="loading">
      <view class="loading-texture"></view>
      <view class="loading-content">
        <view class="loading-spinner"></view>
        <text class="loading-text">正在加载签到任务...</text>
      </view>
    </view>
    
    <!-- 空状态 -->
    <view class="empty-card" v-else>
      <view class="empty-icon-wrap">
        <text class="empty-icon">⚠️</text>
      </view>
      <text class="empty-title">未获取到签到任务</text>
      <text class="empty-desc">请先绑定宿舍系统账号后再进行签到</text>
      <button class="bind-btn" @click="goBind">
        <text>去绑定账号</text>
      </button>
    </view>
    
    <!-- 签到记录入口 -->
    <view class="record-section" v-if="taskInfo">
      <view class="section-header">
        <text class="section-title">签到记录</text>
        <view class="stitch-line"></view>
      </view>
      <view class="record-card" @click="showRecords">
        <view class="record-icon-wrap">
          <text class="record-icon">📋</text>
        </view>
        <text class="record-text">查看历史签到记录</text>
        <text class="record-arrow">›</text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { dormApi } from '@/api'
import type { DormTaskInfo } from '@/api/types'

const loading = ref(false)
const taskInfo = ref<DormTaskInfo | null>(null)
const signed = ref(false)

async function fetchTask() {
  loading.value = true
  try {
    const res = await dormApi.getTask()
    taskInfo.value = res
  } catch (error) {
    // 错误已处理
  } finally {
    loading.value = false
  }
}

async function doSign() {
  loading.value = true
  try {
    await dormApi.sign()
    signed.value = true
    uni.showToast({ title: '签到成功', icon: 'success' })
  } catch (error) {
    // 错误已处理
  } finally {
    loading.value = false
  }
}

function goBind() {
  uni.navigateTo({ url: '/pages/user/bind' })
}

function showRecords() {
  uni.showToast({ title: '功能开发中', icon: 'none' })
}

onMounted(() => {
  fetchTask()
})
</script>

<style lang="scss" scoped>
@import '@/uni.scss';
@import '@/styles/mixins.scss';
.page {
  min-height: 100vh;
  @include linen-texture($linen-cream);
  padding: $spacing-md;
  padding-bottom: 180rpx;
}

/* 任务卡片 */
.task-card {
  @include fabric-card;
  overflow: hidden;
  position: relative;
  
  .card-header {
    position: relative;
    
    .header-texture {
      height: 140rpx;
      @include canvas-texture($sage);
      opacity: 0.85;
    }
    
    .header-content {
      position: relative;
      display: flex;
      align-items: center;
      padding: $spacing-lg;
      padding-top: 50rpx;
      
      .header-icon-wrap {
        width: 72rpx;
        height: 72rpx;
        @include linen-texture($linen-white);
        border-radius: 50%;
        display: flex;
        align-items: center;
        justify-content: center;
        margin-right: $spacing-md;
        border: 2rpx solid $linen-sand;
        
        .header-icon {
          font-size: 36rpx;
        }
      }
      
      .header-text {
        flex: 1;
        
        .header-title {
          display: block;
          font-size: $font-size-lg;
          font-weight: 700;
          color: $charcoal;
        }
        
        .header-desc {
          font-size: $font-size-sm;
          color: $wool-medium;
        }
      }
      
      .status-tag {
        @include fabric-tag;
        padding: 8rpx 20rpx;
        
        &.status-done {
          @include fabric-tag($sage, $linen-white);
        }
        
        &.status-pending {
          @include fabric-tag($terracotta, $linen-white);
        }
        
        text {
          font-size: $font-size-xs;
        }
      }
    }
  }
  
  .card-body {
    padding: $spacing-lg;
    
    .info-grid {
      .info-item {
        display: flex;
        align-items: center;
        padding: $spacing-sm 0;
        border-bottom: 1rpx solid $linen-sand;
        
        &:last-child {
          border-bottom: none;
        }
        
        .info-icon-wrap {
          width: 56rpx;
          height: 56rpx;
          @include linen-texture($linen-beige);
          border-radius: 12rpx;
          display: flex;
          align-items: center;
          justify-content: center;
          margin-right: $spacing-md;
          
          .info-icon {
            font-size: 24rpx;
          }
        }
        
        .info-content {
          flex: 1;
          
          .info-label {
            display: block;
            font-size: $font-size-sm;
            color: $wool-medium;
            margin-bottom: 4rpx;
          }
          
          .info-value {
            font-size: $font-size-base;
            font-weight: 600;
            color: $charcoal;
          }
        }
      }
    }
    
    .divider-stitch {
      height: 4rpx;
      background: linear-gradient(90deg, transparent, $wool-light 20%, $wool-light 80%, transparent);
      margin: $spacing-lg 0;
      position: relative;
      
      &::before,
      &::after {
        content: '';
        position: absolute;
        top: 50%;
        transform: translateY(-50%);
        width: 16rpx;
        height: 16rpx;
        background: $wool-light;
        border-radius: 50%;
      }
      
      &::before {
        left: 50%;
        margin-left: -80rpx;
      }
      
      &::after {
        right: 50%;
        margin-right: -80rpx;
      }
    }
    
    .sign-section {
      .sign-tip {
        display: block;
        font-size: $font-size-sm;
        color: $wool-medium;
        text-align: center;
        margin-bottom: $spacing-md;
        padding: $spacing-sm;
        @include canvas-texture(rgba($warning, 0.1));
        border-radius: 12rpx;
      }
      
      .sign-btn {
        @include stitched-button($sage, $linen-white);
        width: 100%;
        
        &.sign-btn-done {
          @include linen-texture($linen-sand);
          color: $wool-medium;
          box-shadow: none;
          
          .btn-content .btn-icon {
            color: $sage;
          }
        }
        
        .btn-content {
          display: flex;
          align-items: center;
          justify-content: center;
          
          .btn-icon {
            font-size: 32rpx;
            margin-right: $spacing-xs;
          }
          
          .btn-text {
            letter-spacing: 4rpx;
          }
        }
      }
    }
  }
  
  .card-stitch-left,
  .card-stitch-right {
    position: absolute;
    width: 2rpx;
    top: 24rpx;
    bottom: 24rpx;
    background: repeating-linear-gradient(
      180deg,
      transparent 0,
      transparent 12rpx,
      $wool-light 12rpx,
      $wool-light 24rpx
    );
    opacity: 0.4;
  }
  
  .card-stitch-left {
    left: 24rpx;
  }
  
  .card-stitch-right {
    right: 24rpx;
  }
}

/* 加载状态 */
.loading-card {
  @include fabric-card;
  padding: $spacing-xl;
  
  .loading-texture {
    height: 8rpx;
    @include canvas-texture($wool-light);
    margin-bottom: $spacing-lg;
    border-radius: 4rpx;
  }
  
  .loading-content {
    text-align: center;
    
    .loading-spinner {
      width: 48rpx;
      height: 48rpx;
      border: 3rpx solid $linen-sand;
      border-top-color: $terracotta;
      border-radius: 50%;
      animation: spin 1s linear infinite;
      margin: 0 auto $spacing-md;
    }
    
    .loading-text {
      font-size: $font-size-base;
      color: $wool-medium;
    }
  }
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

/* 空状态 */
.empty-card {
  @include fabric-card;
  padding: $spacing-xl;
  text-align: center;
  
  .empty-icon-wrap {
    width: 120rpx;
    height: 120rpx;
    @include linen-texture($linen-beige);
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    margin: 0 auto $spacing-lg;
    border: 2rpx dashed $wool-light;
    
    .empty-icon {
      font-size: 56rpx;
    }
  }
  
  .empty-title {
    display: block;
    font-size: $font-size-md;
    font-weight: 600;
    color: $charcoal;
    margin-bottom: $spacing-xs;
  }
  
  .empty-desc {
    display: block;
    font-size: $font-size-sm;
    color: $wool-medium;
    margin-bottom: $spacing-lg;
  }
  
  .bind-btn {
    @include stitched-button($terracotta, $linen-white);
    width: 60%;
  }
}

/* 签到记录 */
.record-section {
  margin-top: $spacing-md;
  
  .section-header {
    display: flex;
    align-items: center;
    gap: $spacing-sm;
    margin-bottom: $spacing-sm;
    
    .section-title {
      font-size: $font-size-base;
      font-weight: 700;
      color: $charcoal;
      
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
  
  .record-card {
    @include fabric-card;
    display: flex;
    align-items: center;
    padding: $spacing-md;
    
    .record-icon-wrap {
      width: 56rpx;
      height: 56rpx;
      @include linen-texture($linen-beige);
      border-radius: 12rpx;
      display: flex;
      align-items: center;
      justify-content: center;
      margin-right: $spacing-md;
      
      .record-icon {
        font-size: 28rpx;
      }
    }
    
    .record-text {
      flex: 1;
      font-size: $font-size-base;
      color: $charcoal;
    }
    
    .record-arrow {
      font-size: 28rpx;
      color: $wool-medium;
    }
  }
}
</style>