<template>
  <view class="page">
    <!-- 查询表单 -->
    <view class="form-card">
      <view class="card-header">
        <view class="header-texture"></view>
        <view class="header-content">
          <text class="header-icon">⚡</text>
          <view class="header-text">
            <text class="header-title">电费查询</text>
            <text class="header-desc">查询宿舍剩余电量</text>
          </view>
        </view>
      </view>
      
      <view class="card-body">
        <!-- 校区选择 -->
        <view class="form-item">
          <view class="item-label">
            <text class="label-icon">🏫</text>
            <text class="label-text">校区</text>
          </view>
          <view class="picker-wrapper" @click="showCampusPicker = true">
            <text class="picker-value" :class="{ 'picker-placeholder': !campusName }">
              {{ campusName || '请选择校区' }}
            </text>
            <text class="picker-arrow">›</text>
          </view>
        </view>
        
        <!-- 楼栋选择 -->
        <view class="form-item">
          <view class="item-label">
            <text class="label-icon">🏢</text>
            <text class="label-text">楼栋</text>
          </view>
          <view class="picker-wrapper" @click="showBuildingPicker = true">
            <text class="picker-value" :class="{ 'picker-placeholder': !buildingName }">
              {{ buildingName || '请选择楼栋' }}
            </text>
            <text class="picker-arrow">›</text>
          </view>
        </view>
        
        <!-- 房间号输入 -->
        <view class="form-item">
          <view class="item-label">
            <text class="label-icon">🚪</text>
            <text class="label-text">房间号</text>
          </view>
          <input 
            v-model="form.roomNo"
            class="fabric-input"
            type="number"
            placeholder="请输入房间号（如301）"
            placeholder-class="input-placeholder"
            :maxlength="10"
          />
        </view>
        
        <!-- 查询按钮 -->
        <button class="query-btn" :disabled="loading" @click="queryBalance">
          <text v-if="!loading">开始查询</text>
          <text v-else>查询中...</text>
        </button>
      </view>
      
      <!-- 缝线装饰 -->
      <view class="card-stitch"></view>
    </view>
    
    <!-- 查询结果 -->
    <view class="result-card" v-if="result">
      <view class="result-header">
        <view class="result-texture"></view>
        <text class="result-title">电量余额</text>
      </view>
      
      <view class="result-body">
        <view class="balance-item">
          <view class="balance-icon-wrap">
            <text class="balance-icon">💡</text>
          </view>
          <view class="balance-content">
            <text class="balance-label">房间电量</text>
            <view class="balance-value">
              <text class="balance-num">{{ result.room_remain_amp }}</text>
              <text class="balance-unit">度</text>
            </view>
          </view>
          <view class="balance-bar bar-terracotta">
            <view class="bar-fill" :style="{ width: Math.min(result.room_remain_amp / 100 * 100, 100) + '%' }"></view>
          </view>
        </view>
        
        <view class="divider-line"></view>
        
        <view class="balance-item">
          <view class="balance-icon-wrap">
            <text class="balance-icon">❄️</text>
          </view>
          <view class="balance-content">
            <text class="balance-label">空调电量</text>
            <view class="balance-value">
              <text class="balance-num">{{ result.air_remain_amp }}</text>
              <text class="balance-unit">度</text>
            </view>
          </view>
          <view class="balance-bar bar-indigo">
            <view class="bar-fill" :style="{ width: Math.min(result.air_remain_amp / 100 * 100, 100) + '%' }"></view>
          </view>
        </view>
      </view>
      
      <!-- 提示信息 -->
      <view class="result-tip">
        <text class="tip-icon">📌</text>
        <text class="tip-text">电量不足时请及时充值，避免断电影响生活</text>
      </view>
    </view>
    
    <!-- Picker 弹窗 -->
    <view class="picker-modal" v-if="showCampusPicker" @click="showCampusPicker = false">
      <view class="picker-content" @click.stop>
        <view class="picker-header">
          <text class="picker-title">选择校区</text>
          <view class="picker-close" @click="showCampusPicker = false">
            <text>✕</text>
          </view>
        </view>
        <view class="picker-options">
          <view 
            class="picker-option" 
            :class="{ 'picker-option-active': form.campus === item.code }"
            v-for="item in campusList" 
            :key="item.code"
            @click="selectCampus(item)"
          >
            <text>{{ item.name }}</text>
            <view class="option-stitch" v-if="form.campus === item.code"></view>
          </view>
        </view>
      </view>
    </view>
    
    <view class="picker-modal" v-if="showBuildingPicker" @click="showBuildingPicker = false">
      <view class="picker-content" @click.stop>
        <view class="picker-header">
          <text class="picker-title">选择楼栋</text>
          <view class="picker-close" @click="showBuildingPicker = false">
            <text>✕</text>
          </view>
        </view>
        <view class="picker-options">
          <view 
            class="picker-option" 
            :class="{ 'picker-option-active': form.building === item.id }"
            v-for="item in buildingList" 
            :key="item.id"
            @click="selectBuilding(item)"
          >
            <text>{{ item.name }}</text>
            <view class="option-stitch" v-if="form.building === item.id"></view>
          </view>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { electricityApi } from '@/api'
import type { ElectricityBalanceResult } from '@/api/types'

const loading = ref(false)
const result = ref<ElectricityBalanceResult | null>(null)

const showCampusPicker = ref(false)
const showBuildingPicker = ref(false)

const form = reactive({
  campus: '',
  building: '',
  roomNo: ''
})

const campusName = ref('')
const buildingName = ref('')

// 示例数据
const campusList = [
  { name: '主校区', code: '1' },
  { name: '南校区', code: '2' }
]

const buildingList = [
  { name: '1号楼', id: '1', code: 'LD001' },
  { name: '2号楼', id: '2', code: 'LD002' },
  { name: '3号楼', id: '3', code: 'LD003' },
  { name: '4号楼', id: '4', code: 'LD004' },
  { name: '5号楼', id: '5', code: 'LD005' }
]

function selectCampus(item: any) {
  form.campus = item.code
  campusName.value = item.name
  showCampusPicker.value = false
}

function selectBuilding(item: any) {
  form.building = item.id
  buildingName.value = item.name
  showBuildingPicker.value = false
}

async function queryBalance() {
  if (!form.campus) {
    uni.showToast({ title: '请选择校区', icon: 'none' })
    return
  }
  
  if (!form.building) {
    uni.showToast({ title: '请选择楼栋', icon: 'none' })
    return
  }
  
  if (!form.roomNo) {
    uni.showToast({ title: '请输入房间号', icon: 'none' })
    return
  }
  
  if (form.roomNo.length !== 3) {
    uni.showToast({ title: '房间号需为3位数字', icon: 'none' })
    return
  }
  
  loading.value = true
  try {
    const campus = campusList.find(c => c.code === form.campus)
    const building = buildingList.find(b => b.id === form.building)
    
    const res = await electricityApi.getBalance({
      xiaoqu: campus?.code || '',
      ld_Name: building?.name || '',
      ld_Id: building?.id || '',
      Room_No: form.roomNo
    })
    
    result.value = res
  } catch (error) {
    // 错误已处理
  } finally {
    loading.value = false
  }
}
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

/* 表单卡片 */
.form-card {
  @include fabric-card;
  overflow: hidden;
  position: relative;
  
  .card-header {
    position: relative;
    
    .header-texture {
      height: 120rpx;
      @include canvas-texture($indigo);
      opacity: 0.85;
    }
    
    .header-content {
      position: relative;
      display: flex;
      align-items: center;
      padding: $spacing-lg;
      padding-top: 40rpx;
      
      .header-icon {
        font-size: 48rpx;
        margin-right: $spacing-md;
      }
      
      .header-text {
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
    }
  }
  
  .card-body {
    padding: $spacing-lg;
    
    .form-item {
      margin-bottom: $spacing-md;
      
      .item-label {
        display: flex;
        align-items: center;
        margin-bottom: $spacing-xs;
        
        .label-icon {
          font-size: 24rpx;
          margin-right: $spacing-xs;
        }
        
        .label-text {
          font-size: $font-size-sm;
          color: $wool-dark;
          font-weight: 500;
        }
      }
      
      .picker-wrapper {
        @include linen-texture($linen-white);
        border: 2rpx solid $wool-light;
        border-radius: 12rpx;
        padding: 20rpx 24rpx;
        display: flex;
        align-items: center;
        justify-content: space-between;
        box-shadow: inset 0 2rpx 4rpx rgba(0, 0, 0, 0.03);
        
        .picker-value {
          font-size: $font-size-base;
          color: $charcoal;
          
          &.picker-placeholder {
            color: $wool-medium;
          }
        }
        
        .picker-arrow {
          font-size: 24rpx;
          color: $wool-medium;
        }
      }
      
      .fabric-input {
        @include embroidered-input;
        width: 100%;
      }
      
      :deep(.input-placeholder) {
        color: $wool-medium;
      }
    }
    
    .query-btn {
      @include stitched-button($indigo, $linen-white);
      width: 100%;
      margin-top: $spacing-md;
      
      &:disabled {
        opacity: 0.6;
      }
    }
  }
  
  .card-stitch {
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
}

/* 结果卡片 */
.result-card {
  @include fabric-card;
  margin-top: $spacing-md;
  overflow: hidden;
  
  .result-header {
    position: relative;
    
    .result-texture {
      height: 60rpx;
      @include canvas-texture($sage);
      opacity: 0.7;
    }
    
    .result-title {
      position: relative;
      display: block;
      padding: $spacing-md $spacing-lg;
      padding-top: 20rpx;
      font-size: $font-size-md;
      font-weight: 700;
      color: $charcoal;
    }
  }
  
  .result-body {
    padding: $spacing-lg;
    
    .balance-item {
      display: flex;
      align-items: center;
      
      .balance-icon-wrap {
        width: 72rpx;
        height: 72rpx;
        @include linen-texture($linen-beige);
        border-radius: 50%;
        display: flex;
        align-items: center;
        justify-content: center;
        margin-right: $spacing-md;
        border: 2rpx solid $linen-sand;
        
        .balance-icon {
          font-size: 32rpx;
        }
      }
      
      .balance-content {
        flex: 1;
        
        .balance-label {
          display: block;
          font-size: $font-size-sm;
          color: $wool-medium;
          margin-bottom: 4rpx;
        }
        
        .balance-value {
          display: flex;
          align-items: baseline;
          
          .balance-num {
            font-size: $font-size-xl;
            font-weight: 700;
            color: $charcoal;
          }
          
          .balance-unit {
            font-size: $font-size-sm;
            color: $wool-medium;
            margin-left: 8rpx;
          }
        }
      }
      
      .balance-bar {
        width: 100rpx;
        height: 12rpx;
        @include linen-texture($linen-sand);
        border-radius: 6rpx;
        overflow: hidden;
        margin-left: $spacing-sm;
        
        &.bar-terracotta .bar-fill {
          background: $terracotta;
          height: 100%;
          border-radius: 6rpx;
        }
        
        &.bar-indigo .bar-fill {
          background: $indigo;
          height: 100%;
          border-radius: 6rpx;
        }
      }
    }
    
    .divider-line {
      height: 2rpx;
      background: repeating-linear-gradient(
        90deg,
        transparent 0,
        transparent 8rpx,
        $wool-light 8rpx,
        $wool-light 16rpx
      );
      margin: $spacing-md 0;
    }
  }
  
  .result-tip {
    margin: $spacing-md $spacing-lg $spacing-lg;
    @include canvas-texture(rgba($warning, 0.15));
    border-radius: 12rpx;
    padding: $spacing-md;
    display: flex;
    align-items: center;
    
    .tip-icon {
      font-size: 24rpx;
      margin-right: $spacing-sm;
    }
    
    .tip-text {
      font-size: $font-size-sm;
      color: $wool-dark;
      line-height: 1.6;
    }
  }
}

/* Picker 弹窗 */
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
  }
  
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
  
  .picker-options {
    padding: $spacing-md;
    
    .picker-option {
      padding: $spacing-md;
      margin-bottom: $spacing-xs;
      @include linen-texture($linen-white);
      border-radius: 12rpx;
      border: 2rpx solid $linen-sand;
      display: flex;
      align-items: center;
      position: relative;
      transition: all $transition-fast;
      
      text {
        flex: 1;
        font-size: $font-size-base;
        color: $charcoal;
      }
      
      &.picker-option-active {
        @include linen-texture(rgba($terracotta, 0.1));
        border-color: $terracotta;
        
        text {
          color: $terracotta;
          font-weight: 600;
        }
        
        .option-stitch {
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
      
      &:active {
        transform: scale(0.98);
      }
    }
  }
}

@keyframes slideUp {
  from {
    transform: translateY(100%);
  }
  to {
    transform: translateY(0);
  }
}
</style>