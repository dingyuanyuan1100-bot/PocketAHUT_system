<template>
  <page-meta :page-style="themeStore.pageStyle"></page-meta>
  <view class="page" :style="themeStore.rootStyle">
    <NavBar title="食堂查询" />

    <!-- ===== 筛选行 ===== -->
    <view class="filter-row">
      <picker :range="campusOptions" range-key="label" @change="onCampus">
        <view class="filter-tag">{{ campusLabel }} ▼</view>
      </picker>
      <picker :range="cafeterias" range-key="label" @change="onCafe">
        <view class="filter-tag" :class="{ muted: activeCafe === 0 }">
          {{ cafeLabel }} ▼
        </view>
      </picker>
      <template v-if="activeTab === 'compare'">
        <picker :range="catList" range-key="label" @change="onCompareCat">
          <view class="filter-tag">{{ catLabel }} ▼</view>
        </picker>
        <picker :range="sortOptions" range-key="label" @change="onCompareSort">
          <view class="filter-tag">{{ sortDisplayLabel }} ▼</view>
        </picker>
      </template>
    </view>

    <!-- 比价搜索栏 -->
    <view class="compare-extra" v-if="activeTab === 'compare'">
      <input
        v-model="compareKeyword"
        placeholder="输入关键词"
        class="ce-input"
        @confirm="doCompare" />
      <text class="ce-btn" @click="doCompare">比价</text>
    </view>

    <!-- ===== 内容区 ===== -->
    <view class="content-wrap">
      <!-- 未选择食堂 -->
      <template v-if="activeCafe === 0 && activeTab === 'dishes'">
        <view class="placeholder-prompt">
          <EmptyState icon="icon-fork-knife-crossed" title="请选择具体的食堂" />
          <view class="group-invite" @click="openFeedback">
            <text class="group-ico icon icon-message-circle"></text>
            <text class="group-txt">欢迎加入用户群，及时反馈菜品更新迭代</text>
          </view>
        </view>
      </template>

      <!-- 菜谱 Tab -->
      <template v-else-if="activeTab === 'dishes'">
        <scroll-view scroll-y class="window-panel">
          <view
            class="window-item"
            v-for="w in windows" :key="w.id"
            :class="{ active: activeWindow === w.id }"
            @click="switchWindow(w.id)">
            <text class="win-name">{{ displayName(w) }}</text>
          </view>
          <EmptyState v-if="windows.length === 0" title="暂无窗口" size="sm" />
        </scroll-view>
        <scroll-view scroll-y class="dish-panel" @scrolltolower="onDishScrollBottom">
          <LoadingSpinner v-if="loading" text="加载中..." />
          <view v-else-if="dishes.length > 0" class="dish-list">
            <DishCard v-for="d in dishes" :key="d.id" :dish="d" variant="normal" />
            <LoadingSpinner v-if="dishLoadingMore" text="加载中..." size="sm" />
            <view v-else-if="dishes.length < dishTotal" class="loadmore-text">
              上拉加载更多
            </view>
          </view>
          <EmptyState v-else icon="icon-fork-knife-crossed" title="暂无菜品" />
        </scroll-view>
      </template>

      <!-- 比价 Tab -->
      <template v-else-if="activeTab === 'compare'">
        <scroll-view scroll-y class="compare-panel" @scrolltolower="loadMoreCompare">
          <view class="stats-bar" v-if="compareStats">
            <text class="stat-item">最低 ¥{{ compareStats.min_price.toFixed(2) }}</text>
            <text class="stat-item">最高 ¥{{ compareStats.max_price.toFixed(2) }}</text>
            <text class="stat-item">{{ compareStats.count }} 个</text>
          </view>
          <LoadingSpinner v-if="compareLoading" text="加载中..." />
          <EmptyState
            v-else-if="compareList.length === 0"
            icon="icon-search"
            title="暂无比价数据"
            description="选择分类进行比价" />
          <view v-else class="dish-list">
            <DishCard v-for="item in compareList" :key="item.id" :dish="item" variant="compare" />
            <LoadingSpinner v-if="compareLoadingMore" text="加载中..." size="sm" />
            <view v-else-if="compareList.length < compareTotal && compareList.length > 0" class="loadmore-text">
              上拉加载更多
            </view>
          </view>
        </scroll-view>
      </template>

      <!-- 排行 Tab -->
      <template v-else>
        <scroll-view scroll-y class="rank-scroll">
          <LoadingSpinner v-if="rankLoading" text="加载中..." />
          <EmptyState v-else-if="rankings.length === 0" icon="icon-trophy" title="暂无排行数据" />
          <view v-else>
            <RankCard v-for="item in rankings" :key="item.window_id" :item="item" />
          </view>
        </scroll-view>
      </template>
    </view>

    <!-- ===== 底部 Tab ===== -->
    <view class="bottom-tab">
      <view class="bt-item" :class="{ active: activeTab === 'dishes' }" @click="switchTab('dishes')">
        <text class="bt-icon icon icon-fork-knife-crossed"></text>
        <text class="bt-label">菜谱</text>
      </view>
      <view class="bt-item" :class="{ active: activeTab === 'compare' }" @click="switchTab('compare')">
        <text class="bt-icon icon icon-dollar-sign"></text>
        <text class="bt-label">比价</text>
      </view>
      <view class="bt-item" :class="{ active: activeTab === 'rank' }" @click="switchTab('rank')">
        <text class="bt-icon icon icon-trophy"></text>
        <text class="bt-label">排行</text>
      </view>
    </view>

    <!-- ===== 打分浮窗 ===== -->
    <view class="vote-popup-fixed" v-if="activeTab === 'rank' && !voteDone && currentTask">
      <VotePopup
        :current-task="currentTask"
        :vote-idx="voteIdx"
        :total="voteTaskList.length"
        :vote-dots="voteDots"
        :vote-selected="voteSelected"
        @submit="submitOne"
        @close="voteDone = true" />
    </view>

    <FeedbackModal :visible="showFeedback" @close="showFeedback = false" />
  </view>
</template>

<script setup lang="ts">
import { onShow } from '@dcloudio/uni-app'
import NavBar from '@/components/business/NavBar.vue'
import FeedbackModal from '@/components/business/FeedbackModal.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import { useThemeStore } from '@/stores/theme'
import { useCafeteria } from '@/composables/useCafeteria'
import DishCard from './components/DishCard.vue'
import RankCard from './components/RankCard.vue'
import VotePopup from './components/VotePopup.vue'

const themeStore = useThemeStore()

const {
  activeTab, activeCampus, campusLabel, activeCafe, cafeLabel, cafeterias,
  windows, activeWindow, dishes, loading, dishTotal, dishLoadingMore,
  catList, catLabel, compareKeyword, sortDisplayLabel, compareList,
  compareStats, compareLoading, compareLoadingMore, compareTotal,
  rankings, rankLoading,
  voteTaskList, voteIdx, voteSelected, voteDone, currentTask, showFeedback,
  campusOptions, sortOptions, voteDots,
  displayName, onCampus, onCafe, switchTab, switchWindow,
  onDishScrollBottom, doCompare, loadMoreCompare,
  onCompareCat, onCompareSort,
  submitOne, openFeedback, init,
} = useCafeteria()

onShow(() => { init() })
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";

.page {
  height: 100vh;
  @include linen-texture($linen-cream);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

/* 筛选行 */
.filter-row {
  background: $linen-white;
  padding: 16rpx 24rpx;
  display: flex;
  align-items: center;
  gap: 12rpx;
  border-bottom: 1rpx solid #eee;
  flex-shrink: 0;
}
.filter-tag {
  background: $linen-cream;
  padding: 10rpx 20rpx;
  border-radius: 16rpx;
  font-size: 26rpx;
  color: #5a4a3a;
  white-space: nowrap;
  flex-shrink: 0;
}
.filter-tag.muted { color: #bbb; }

/* 空食堂占位 */
.placeholder-prompt {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 40rpx;
}
.group-invite {
  display: flex;
  align-items: center;
  gap: 8rpx;
  padding: 14rpx 24rpx;
  background: rgba(139, 154, 125, 0.08);
  border-radius: 12rpx;
}
.group-ico { color: #8b9a7d; }
.group-txt {
  font-size: 24rpx;
  color: #8b9a7d;
  letter-spacing: 1rpx;
}

/* 内容区布局 */
.content-wrap {
  flex: 1;
  display: flex;
  overflow: hidden;
  min-height: 0;
}

/* 窗口面板 */
.window-panel {
  width: 240rpx;
  background: $linen-white;
  border-right: 1rpx solid #eee;
  flex-shrink: 0;
}
.window-item {
  padding: 20rpx 16rpx;
  border-bottom: 1rpx solid #f5f1eb;
}
.window-item.active {
  background: $linen-beige;
  border-left: 4rpx solid $terracotta;
}
.win-name {
  display: block;
  font-size: 26rpx;
  color: #2c2c2c;
  line-height: 1.4;
}

/* 菜品/比价/排行面板 */
.dish-panel, .compare-panel {
  flex: 1;
  padding: 16rpx;
  height: 100%;
}
.rank-scroll {
  height: 100%;
  padding: 16rpx 16rpx 260rpx;
}

/* 比价 */
.compare-extra {
  display: flex;
  align-items: center;
  gap: 12rpx;
  padding: 12rpx 24rpx;
  background: $linen-white;
  border-bottom: 1rpx solid #eee;
  flex-shrink: 0;
}
.ce-input {
  flex: 1;
  background: $linen-cream;
  padding: 10rpx 16rpx;
  border-radius: 12rpx;
  font-size: 26rpx;
  min-width: 0;
}
.ce-btn {
  background: $terracotta;
  color: #fff;
  padding: 10rpx 28rpx;
  border-radius: 12rpx;
  font-size: 26rpx;
  flex-shrink: 0;
}
.stats-bar {
  display: flex;
  gap: 8rpx;
  flex-wrap: wrap;
  margin-bottom: 16rpx;
}
.stat-item {
  background: $linen-sand;
  padding: 6rpx 16rpx;
  border-radius: 12rpx;
  font-size: 22rpx;
  color: #5a4a3a;
}

.loadmore-text {
  padding: 20rpx 0;
  text-align: center;
  font-size: 24rpx;
  color: #ccc;
}

/* 底部 Tab */
.bottom-tab {
  display: flex;
  background: $linen-white;
  border-top: 1rpx solid #eee;
  flex-shrink: 0;
  padding-bottom: env(safe-area-inset-bottom);
}
.bt-item {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 12rpx 0;
}
.bt-item.active .bt-label {
  color: $terracotta;
  font-weight: 600;
}
.bt-icon { font-size: 40rpx; }
.bt-label {
  font-size: 22rpx;
  color: #999;
  margin-top: 4rpx;
}

/* 打分浮窗容器 */
.vote-popup-fixed {
  position: fixed;
  left: 24rpx;
  right: 24rpx;
  bottom: 230rpx;
  z-index: 999;
}
</style>
