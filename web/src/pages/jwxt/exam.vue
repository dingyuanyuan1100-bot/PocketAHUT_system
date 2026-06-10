<template>
  <view class="page">
    <!-- 学期筛选 -->
    <view class="filter-bar" @click="showSemesterPicker = true">
      <view class="bar-texture"></view>
      <view class="bar-content">
        <text class="bar-icon">📅</text>
        <view class="bar-text">
          <text class="bar-label">当前学期</text>
          <text class="bar-value">{{ currentSemester }}</text>
        </view>
        <view class="bar-arrow">
          <text>›</text>
        </view>
      </view>
    </view>
    
    <!-- 考试列表 -->
    <view class="exam-list" v-if="examList && examList.length">
      <view 
        class="exam-item" 
        v-for="(item, index) in examList" 
        :key="item.serial_num"
        :style="{ animationDelay: index * 0.05 + 's' }"
      >
        <view class="exam-header">
          <view class="header-texture"></view>
          <view class="header-content">
            <view class="course-wrap">
              <text class="course-name">{{ item.course_name }}</text>
            </view>
            <view class="countdown-tag" v-if="getCountdown(item.exam_time)">
              <text>{{ getCountdown(item.exam_time) }}</text>
            </view>
          </view>
        </view>
        
        <view class="exam-body">
          <view class="info-grid">
            <view class="info-item">
              <view class="info-icon-wrap">
                <text class="info-icon">🕐</text>
              </view>
              <view class="info-content">
                <text class="info-label">考试时间</text>
                <text class="info-value">{{ formatExamTime(item.exam_time) }}</text>
              </view>
            </view>
            
            <view class="info-item">
              <view class="info-icon-wrap">
                <text class="info-icon">📍</text>
              </view>
              <view class="info-content">
                <text class="info-label">考场</text>
                <text class="info-value">{{ item.exam_room }}</text>
              </view>
            </view>
            
            <view class="info-item highlight">
              <view class="info-icon-wrap highlight-icon">
                <text class="info-icon">💺</text>
              </view>
              <view class="info-content">
                <text class="info-label">座位号</text>
                <text class="info-value highlight-value">{{ item.seat_num }}</text>
              </view>
            </view>
            
            <view class="info-item">
              <view class="info-icon-wrap">
                <text class="info-icon">🏫</text>
              </view>
              <view class="info-content">
                <text class="info-label">校区</text>
                <text class="info-value">{{ item.exam_campus || item.campus }}</text>
              </view>
            </view>
          </view>
        </view>
        
        <!-- 缝线装饰 -->
        <view class="exam-stitch"></view>
        
        <!-- 底部提示 -->
        <view class="exam-tip">
          <text class="tip-icon">📌</text>
          <text class="tip-text">请提前15分钟到达考场，携带相关证件</text>
        </view>
      </view>
    </view>
    
    <!-- 加载状态 -->
    <view class="loading-state" v-else-if="loading">
      <view class="loading-spinner"></view>
      <text class="loading-text">正在加载考试安排...</text>
    </view>
    
    <!-- 空状态 -->
    <view class="empty-state" v-else>
      <view class="empty-icon-wrap">
        <text class="empty-icon">📝</text>
      </view>
      <text class="empty-title">暂无考试安排</text>
      <text class="empty-desc">本学期暂无考试安排或请先绑定教务系统</text>
      <button class="empty-btn" @click="goBind">去绑定</button>
    </view>
    
    <!-- 学期选择器 -->
    <view class="picker-modal" v-if="showSemesterPicker" @click="showSemesterPicker = false">
      <view class="picker-content" @click.stop>
        <view class="picker-header">
          <text class="picker-title">选择学期</text>
          <view class="picker-close" @click="showSemesterPicker = false">
            <text>✕</text>
          </view>
        </view>
        <view class="picker-list">
          <view 
            class="picker-item" 
            :class="{ 'picker-item-active': currentSemester === sem }"
            v-for="sem in semesterList" 
            :key="sem"
            @click="selectSemester(sem)"
          >
            <text>{{ sem }}</text>
            <view class="item-stitch" v-if="currentSemester === sem"></view>
          </view>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { jwxtApi } from '@/api'
import type { JwxtExamSchedule } from '@/api/types'
import { getCurrentSemester, getSemesterList } from '@/utils/semester'

const loading = ref(false)
const showSemesterPicker = ref(false)
const examList = ref<JwxtExamSchedule[]>([])

const currentSemester = ref(getCurrentSemester().current)
const semesterList = getSemesterList(8)

function formatExamTime(time: string) {
  if (!time) return ''
  // 格式化考试时间显示
  return time.replace(/\s+/g, ' ')
}

function getCountdown(examTime: string) {
  if (!examTime) return ''
  
  // 解析考试时间
  const match = examTime.match(/(\d{4})[年-](\d{1,2})[月-](\d{1,2})/)
  if (!match) return ''
  
  const year = parseInt(match[1])
  const month = parseInt(match[2])
  const day = parseInt(match[3])
  
  const examDate = new Date(year, month - 1, day)
  const now = new Date()
  
  const diff = examDate.getTime() - now.getTime()
  const days = Math.floor(diff / (1000 * 60 * 60 * 24))
  
  if (days < 0) return '已结束'
  if (days === 0) return '今天'
  if (days === 1) return '明天'
  if (days <= 7) return `${days}天后`
  return ''
}

function selectSemester(sem: string) {
  currentSemester.value = sem
  showSemesterPicker.value = false
  fetchExams()
}

function goBind() {
  uni.navigateTo({ url: '/pages/user/bind' })
}

async function fetchExams() {
  loading.value = true
  try {
    const res = await jwxtApi.getExam({ semester: currentSemester.value })
    examList.value = res
  } catch (error) {
    // 错误已处理
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchExams()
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

/* 筛选栏 */
.filter-bar {
  @include fabric-card;
  overflow: hidden;
  margin-bottom: $spacing-md;
  
  .bar-texture {
    height: 8rpx;
    @include canvas-texture($warning);
    opacity: 0.8;
  }
  
  .bar-content {
    display: flex;
    align-items: center;
    padding: $spacing-md;
    
    .bar-icon {
      font-size: 28rpx;
      margin-right: $spacing-sm;
    }
    
    .bar-text {
      flex: 1;
      
      .bar-label {
        display: block;
        font-size: $font-size-xs;
        color: $wool-medium;
      }
      
      .bar-value {
        font-size: $font-size-base;
        font-weight: 600;
        color: $charcoal;
      }
    }
    
    .bar-arrow {
      width: 40rpx;
      height: 40rpx;
      @include linen-texture($linen-beige);
      border-radius: 50%;
      display: flex;
      align-items: center;
      justify-content: center;
      
      text {
        font-size: 24rpx;
        color: $wool-medium;
      }
    }
  }
}

/* 考试列表 */
.exam-list {
  .exam-item {
    @include fabric-card;
    overflow: hidden;
    position: relative;
    margin-bottom: $spacing-md;
    animation: fadeIn 0.3s ease forwards;
    opacity: 0;
    
    .exam-header {
      position: relative;
      
      .header-texture {
        height: 100rpx;
        @include canvas-texture($terracotta);
        opacity: 0.85;
      }
      
      .header-content {
        position: relative;
        display: flex;
        align-items: center;
        justify-content: space-between;
        padding: $spacing-md;
        padding-top: 28rpx;
        
        .course-wrap {
          flex: 1;
          
          .course-name {
            font-size: $font-size-lg;
            font-weight: 700;
            color: $charcoal;
          }
        }
        
        .countdown-tag {
          @include fabric-tag($warning, $linen-white);
          padding: 8rpx 20rpx;
          
          text {
            font-size: $font-size-xs;
            font-weight: 600;
          }
        }
      }
    }
    
    .exam-body {
      padding: $spacing-md;
      
      .info-grid {
        display: grid;
        grid-template-columns: repeat(2, 1fr);
        gap: $spacing-md;
        
        .info-item {
          display: flex;
          align-items: center;
          padding: $spacing-sm;
          @include linen-texture($linen-white);
          border-radius: 12rpx;
          border: 1rpx solid $linen-sand;
          
          .info-icon-wrap {
            width: 48rpx;
            height: 48rpx;
            @include linen-texture($linen-beige);
            border-radius: 12rpx;
            display: flex;
            align-items: center;
            justify-content: center;
            margin-right: $spacing-sm;
            
            .info-icon {
              font-size: 24rpx;
            }
            
            &.highlight-icon {
              @include linen-texture(rgba($terracotta, 0.15));
              border: 2rpx solid $terracotta;
            }
          }
          
          .info-content {
            .info-label {
              display: block;
              font-size: $font-size-xs;
              color: $wool-medium;
              margin-bottom: 4rpx;
            }
            
            .info-value {
              font-size: $font-size-base;
              font-weight: 600;
              color: $charcoal;
              
              &.highlight-value {
                color: $terracotta;
              }
            }
          }
          
          &.highlight {
            @include linen-texture(rgba($terracotta, 0.05));
            border: 2rpx solid rgba($terracotta, 0.3);
          }
        }
      }
    }
    
    .exam-stitch {
      position: absolute;
      left: 24rpx;
      top: 24rpx;
      bottom: 24rpx;
      width: 2rpx;
      background: repeating-linear-gradient(
        180deg,
        transparent 0,
        transparent 12rpx,
        $wool-light 12rpx,
        $wool-light 24rpx
      );
      opacity: 0.4;
    }
    
    .exam-tip {
      margin: $spacing-sm $spacing-md $spacing-md;
      @include canvas-texture(rgba($warning, 0.1));
      border-radius: 12rpx;
      padding: $spacing-sm;
      display: flex;
      align-items: center;
      
      .tip-icon {
        font-size: 20rpx;
        margin-right: $spacing-sm;
      }
      
      .tip-text {
        font-size: $font-size-xs;
        color: $wool-dark;
        line-height: 1.6;
      }
    }
  }
}

@keyframes fadeIn {
  from {
    opacity: 0;
    transform: translateY(10rpx);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

/* 加载状态 */
.loading-state,
.empty-state {
  @include fabric-card;
  padding: $spacing-xl;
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
  
  .empty-btn {
    @include stitched-button($terracotta, $linen-white);
    width: 60%;
  }
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

/* 选择器 */
.picker-modal {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  z-index: 1000;
  display: flex;
  align-items: flex-end;
  
  .picker-content {
    width: 100%;
    @include fabric-card;
    border-radius: 24rpx 24rpx 0 0;
    padding-bottom: constant(safe-area-inset-bottom);
    padding-bottom: env(safe-area-inset-bottom);
    animation: slideUp 0.2s ease;
    
    .picker-header {
      display: flex;
      align-items: center;
      justify-content: space-between;
      padding: $spacing-lg;
      border-bottom: 2rpx dashed $wool-light;
      
      .picker-title {
        font-size: $font-size-md;
        font-weight: 700;
        color: $charcoal;
      }
      
      .picker-close {
        width: 48rpx;
        height: 48rpx;
        @include linen-texture($linen-beige);
        border-radius: 50%;
        display: flex;
        align-items: center;
        justify-content: center;
        
        text {
          font-size: 24rpx;
          color: $wool-medium;
        }
      }
    }
    
    .picker-list {
      padding: $spacing-md;
      
      .picker-item {
        padding: $spacing-md;
        margin-bottom: $spacing-xs;
        @include linen-texture($linen-white);
        border-radius: 12rpx;
        border: 2rpx solid $linen-sand;
        display: flex;
        align-items: center;
        position: relative;
        
        text {
          flex: 1;
          font-size: $font-size-base;
          color: $charcoal;
        }
        
        &.picker-item-active {
          @include linen-texture(rgba($terracotta, 0.1));
          border-color: $terracotta;
          
          text {
            color: $terracotta;
            font-weight: 600;
          }
          
          .item-stitch {
            position: absolute;
            right: $spacing-md;
            top: 50%;
            transform: translateY(-50%);
            width: 32rpx;
            height: 4rpx;
            background: $terracotta;
            border-radius: 2rpx;
          }
        }
      }
    }
  }
}

@keyframes slideUp {
  from { transform: translateY(100%); }
  to { transform: translateY(0); }
}
</style>