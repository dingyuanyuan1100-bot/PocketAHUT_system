<template>
  <page-meta :page-style="themeStore.pageStyle"></page-meta>
  <view class="page" :style="themeStore.rootStyle">
    <NavBar title="空教室查询" />

    <!-- 查询条件 -->
    <view class="query-bar">
      <view class="query-row">
        <view class="qf-item" @click="showPopup('campus')">
          <text class="qf-lbl">校区</text>
          <text class="qf-val" :class="form.campus ? '' : 'muted'">{{ form.campus || '请选' }}</text>
          <text class="qf-arr">›</text>
        </view>
        <view class="qf-split"></view>
        <view class="qf-item" @click="showPopup('building')">
          <text class="qf-lbl">楼栋</text>
          <text class="qf-val" :class="form.building ? '' : 'muted'">{{ form.building || '请选' }}</text>
          <text class="qf-arr">›</text>
        </view>
        <view class="qf-split"></view>
        <picker mode="date" :value="form.date" @change="onDate" class="qf-picker">
          <view class="qf-item">
            <text class="qf-lbl">日期</text>
            <text class="qf-val">{{ form.date.slice(5) }}</text>
            <text class="qf-arr">›</text>
          </view>
        </picker>
      </view>
      <view class="query-row">
        <view class="qf-item" @click="showPopup('time')">
          <text class="qf-lbl">节次</text>
          <text class="qf-val" :class="form.timeLabel ? '' : 'muted'">{{ form.timeLabel || '请选' }}</text>
          <text class="qf-arr">›</text>
        </view>
        <view class="qf-split"></view>
        <view class="qf-item">
          <text class="qf-lbl">人数</text>
          <input v-model="form.zws" class="qf-inp" type="number" placeholder="不限" placeholder-class="qf-ph" />
        </view>
        <view class="qf-split"></view>
        <button class="qf-btn" :disabled="loading" @click="doQuery">
          <text>{{ loading ? '...' : '查询' }}</text>
        </button>
      </view>
    </view>

    <!-- 查询结果 -->
    <view class="result-wrap" v-if="queried">
      <view class="result-hd">
        <text class="result-tt">空闲教室</text>
        <text class="result-cnt" v-if="list.length > 0">共 {{ list.length }} 间</text>
      </view>

      <EmptyState
        v-if="list.length === 0 && !loading"
        icon="icon-school"
        title="没有符合条件的空闲教室" />

      <view v-if="list.length > 0">
        <view class="floor-group" v-for="group in floorGroups" :key="group.floor">
          <view class="floor-hd" @click="toggleFloor(group.floor)">
            <view class="floor-hd-left">
              <text class="floor-num">{{ group.floor }}楼</text>
              <text class="floor-cnt">{{ group.items.length }}间</text>
            </view>
            <text class="floor-arrow" :class="{ open: floorOpen(group.floor) }">›</text>
          </view>
          <view class="tag-box" v-if="floorOpen(group.floor)">
            <view class="tag" v-for="(item, i) in group.items" :key="item.JSMC + i"
              :style="{ animationDelay: (i % 20) * 0.03 + 's' }">
              <text class="tag-nm">{{ item.JSMC }}</text>
              <text class="tag-zw">{{ item.ZWS }}座</text>
            </view>
          </view>
        </view>
      </view>
    </view>

    <!-- 弹出选择 -->
    <view class="popup" v-if="popupType" @click="closePopup">
      <view class="popup-bd" @click.stop>
        <view class="popup-hd">
          <text class="popup-tt">{{ popupTitle }}</text>
          <text class="popup-x icon icon-x" @click="closePopup"></text>
        </view>
        <scroll-view class="popup-list" scroll-y>
          <view class="popup-item" :class="popupActive(item) ? 'active' : ''"
            v-for="item in popupItems" :key="item" @click="pickItem(item)">
            <text>{{ item }}</text>
            <text class="popup-ck icon icon-check" v-if="popupActive(item)"></text>
          </view>
        </scroll-view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { onPullDownRefresh } from '@dcloudio/uni-app'
import NavBar from '@/components/business/NavBar.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import { useThemeStore } from '@/stores/theme'
import { useClassroom } from '@/composables/useClassroom'

const themeStore = useThemeStore()

const {
  form, loading, queried, list, floorGroups,
  popupType, popupTitle, popupItems,
  toggleFloor, floorOpen, showPopup, closePopup,
  popupActive, pickItem, onDate, doQuery, onPullRefresh,
} = useClassroom()

onPullDownRefresh(() => {
  onPullRefresh()
  uni.stopPullDownRefresh()
})
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";

.page {
  min-height: 100vh;
  padding-bottom: $spacing-xl;
  @include linen-texture($linen-cream);
}

.query-bar {
  @include fabric-card;
  padding: 12rpx 20rpx;
  margin: $spacing-md 32rpx;

  .query-row {
    display: flex;
    align-items: center;
    min-height: 72rpx;
    & + .query-row { border-top: 1rpx solid $wool-light; }
  }
  .qf-item {
    flex: 1;
    display: flex;
    align-items: center;
    gap: 6rpx;
    padding: 8rpx 0;
    min-width: 0;
  }
  .qf-lbl {
    font-size: 22rpx;
    color: $wool-medium;
    flex-shrink: 0;
  }
  .qf-val {
    font-size: 26rpx;
    color: $charcoal;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .qf-val.muted { color: #aaa; }
  .qf-arr {
    font-size: 28rpx;
    color: #bbb;
    flex-shrink: 0;
    line-height: 1;
  }
  .qf-split {
    width: 1rpx;
    height: 32rpx;
    background: $wool-light;
    margin: 0 16rpx;
    flex-shrink: 0;
  }
  .qf-picker {
    flex: 1;
    display: flex;
  }
  .qf-picker .qf-item { flex: none; }
  .qf-inp {
    flex: 1;
    height: 48rpx;
    font-size: 26rpx;
    color: $charcoal;
    text-align: right;
    min-width: 0;
  }
  :deep(.qf-ph) {
    color: #aaa;
    font-size: 26rpx;
  }
  .qf-btn {
    flex-shrink: 0;
    height: 52rpx;
    padding: 0 28rpx;
    border-radius: 26rpx;
    @include canvas-texture($sage);
    color: $linen-white;
    font-size: 24rpx;
    font-weight: 700;
    display: flex;
    align-items: center;
    justify-content: center;
    border: none;
    &[disabled] { opacity: 0.6; }
    &:active { opacity: 0.8; }
  }
}

.result-wrap {
  margin-bottom: $spacing-lg;
  padding: 0 32rpx;
}
.result-hd {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: $spacing-sm;
  .result-tt {
    font-size: 30rpx;
    font-weight: 700;
    color: $charcoal;
  }
  .result-cnt {
    font-size: 22rpx;
    color: $wool-medium;
    background: $linen-beige;
    padding: 4rpx 16rpx;
    border-radius: 16rpx;
  }
}

.floor-group { margin-bottom: $spacing-md; }
.floor-hd {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 20rpx 0 16rpx;
  border-bottom: 1rpx solid $wool-light;
  .floor-hd-left {
    display: flex;
    align-items: center;
    gap: 12rpx;
  }
  .floor-num {
    font-size: $font-size-sm;
    font-weight: 700;
    color: $charcoal;
  }
  .floor-cnt {
    font-size: 20rpx;
    color: $wool-medium;
    background: $linen-beige;
    padding: 2rpx 12rpx;
    border-radius: 12rpx;
  }
  .floor-arrow {
    font-size: 36rpx;
    color: $wool-medium;
    transition: transform 0.25s ease;
    &.open { transform: rotate(90deg); }
  }
}

.tag-box {
  display: flex;
  flex-wrap: wrap;
  gap: 14rpx;
  padding-top: 14rpx;
}
.tag {
  @include fabric-card;
  flex: 1;
  min-width: 200rpx;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6rpx;
  padding: 16rpx 22rpx;
  border-radius: 16rpx;
  border: 1rpx solid #e8e0d6;
  &:active { transform: translateY(2rpx); }
  .tag-nm {
    font-size: 24rpx;
    font-weight: 600;
    color: $charcoal;
  }
  .tag-zw {
    font-size: 20rpx;
    color: #8b9a7d;
    background: rgba(139, 154, 125, 0.1);
    padding: 2rpx 10rpx;
    border-radius: 10rpx;
    white-space: nowrap;
  }
}

/* 弹出选择 */
.popup {
  position: fixed;
  top: 0; left: 0; right: 0; bottom: 0;
  background: rgba(0, 0, 0, 0.4);
  z-index: 9999;
  display: flex;
  align-items: flex-end;
  justify-content: center;
}
.popup-bd {
  width: 100%;
  max-height: 60vh;
  background: #fff;
  border-radius: 28rpx 28rpx 0 0;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}
.popup-hd {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 30rpx 32rpx;
  border-bottom: 1rpx solid #eee;
  .popup-tt { font-size: 30rpx; font-weight: 700; color: $charcoal; }
  .popup-x { font-size: 32rpx; color: #999; padding: 8rpx; }
}
.popup-list { overflow-y: auto; }
.popup-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 28rpx 32rpx;
  font-size: 28rpx;
  color: $charcoal;
  border-bottom: 1rpx solid $linen-sand;
  &:active { background: $linen-beige; }
  &.active {
    background: rgba(139, 154, 125, 0.08);
    color: $sage;
    font-weight: 600;
  }
  .popup-ck { color: $sage; font-weight: 700; font-size: 28rpx; }
}
</style>
