<template>
  <page-meta :page-style="themeStore.pageStyle"></page-meta>
  <view class="page" :style="themeStore.rootStyle">
    <NavBar title="食堂查询" />

    <!-- ===== 筛选行 ===== -->
    <view class="filter-row">
      <picker
        :range="campusOptions"
        range-key="label"
        @change="onCampus">
        <view class="filter-tag">{{ campusLabel }} ▼</view>
      </picker>
      <picker
        :range="cafeterias"
        range-key="label"
        @change="onCafe">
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
      <!-- ----- 未选择食堂 ----- -->
      <template v-if="activeCafe === 0 && activeTab === 'dishes'">
        <view class="placeholder-prompt">
          <EmptyState
            icon="icon-fork-knife-crossed"
            title="请选择具体的食堂" />
          <view class="group-invite" @click="openFeedback">
            <text class="group-ico icon icon-message-circle"></text>
            <text class="group-txt">欢迎加入用户群，及时反馈菜品更新迭代</text>
          </view>
        </view>
      </template>

      <!-- ----- 菜谱 Tab ----- -->
      <template v-else-if="activeTab === 'dishes'">
        <!-- 窗口列表 -->
        <scroll-view scroll-y class="window-panel">
          <view
            class="window-item"
            v-for="w in windows"
            :key="w.id"
            :class="{ active: activeWindow === w.id }"
            @click="switchWindow(w.id)">
            <text class="win-name">{{ displayName(w) }}</text>
          </view>
          <EmptyState
            v-if="windows.length === 0"
            title="暂无窗口"
            size="sm" />
        </scroll-view>

        <!-- 菜品列表 -->
        <scroll-view
          scroll-y
          class="dish-panel"
          @scrolltolower="onDishScrollBottom">
          <LoadingSpinner
            v-if="loading"
            text="加载中..." />

          <view
            v-else-if="dishes.length > 0"
            class="dish-list">
            <view
              class="dish-card"
              v-for="d in dishes"
              :key="d.id">
              <view class="dish-info">
                <text class="dish-name">{{ d.name }}</text>
                <text class="dish-cat">{{ d.category_name }}</text>
                <text class="dish-tags" v-if="d.tags">{{ d.tags }}</text>
              </view>
              <view class="dish-price">
                <text class="price-sale">¥{{ d.price.toFixed(2) }}</text>
                <text
                  class="price-ori"
                  v-if="d.origin_price > d.price">
                  ¥{{ d.origin_price.toFixed(2) }}
                </text>
              </view>
            </view>
            <LoadingSpinner
              v-if="dishLoadingMore"
              text="加载中..."
              size="sm" />
            <view
              v-else-if="dishes.length < dishTotal"
              class="loadmore-text">
              上拉加载更多
            </view>
          </view>

          <EmptyState
            v-else
            icon="icon-fork-knife-crossed"
            title="暂无菜品" />
        </scroll-view>
      </template>

      <!-- ----- 比价 Tab ----- -->
      <template v-else-if="activeTab === 'compare'">
        <scroll-view
          scroll-y
          class="compare-panel"
          @scrolltolower="loadMoreCompare">
          <view class="stats-bar" v-if="compareStats">
            <text class="stat-item">
              最低 ¥{{ compareStats.min_price.toFixed(2) }}
            </text>
            <text class="stat-item">
              最高 ¥{{ compareStats.max_price.toFixed(2) }}
            </text>
            <text class="stat-item">{{ compareStats.count }} 个</text>
          </view>

          <LoadingSpinner
            v-if="compareLoading"
            text="加载中..." />

          <EmptyState
            v-else-if="compareList.length === 0"
            icon="icon-search"
            title="暂无比价数据"
            description="选择分类进行比价" />

          <view
            v-else
            class="dish-list">
            <view
              class="dish-card"
              v-for="item in compareList"
              :key="item.id"
              :class="{ lowest: item.is_lowest }">
              <view class="dish-info">
                <text class="dish-name">{{ item.name }}</text>
                <text class="dish-cat">
                  {{ item.cafeteria_name }} · {{ item.window_name }}
                </text>
              </view>
              <view class="dish-price">
                <text
                  class="price-sale"
                  :class="{ 'is-lowest': item.is_lowest }">
                  ¥{{ item.price.toFixed(2) }}
                </text>
                <text class="lowest-badge" v-if="item.is_lowest">最低价</text>
              </view>
            </view>
            <LoadingSpinner
              v-if="compareLoadingMore"
              text="加载中..."
              size="sm" />
            <view
              v-else-if="compareList.length < compareTotal && compareList.length > 0"
              class="loadmore-text">
              上拉加载更多
            </view>
          </view>
        </scroll-view>
      </template>

      <!-- ----- 排行 Tab ----- -->
      <template v-else>
        <scroll-view scroll-y class="rank-scroll">
          <LoadingSpinner
            v-if="rankLoading"
            text="加载中..." />

          <EmptyState
            v-else-if="rankings.length === 0"
            icon="icon-trophy"
            title="暂无排行数据" />

          <view v-else>
            <view
              class="rank-card"
              v-for="item in rankings"
              :key="item.window_id">
              <view class="rank-no" :class="rankClass(item.rank)">
                <text>{{ item.rank }}</text>
              </view>
              <view class="rank-info">
                <text class="rank-name">{{ item.window_name }}</text>
                <text class="rank-meta">{{ item.cafeteria_name }}</text>
              </view>
              <view class="rank-score-box">
                <text class="rank-score">
                  {{ item.bayesian_score.toFixed(1) }}
                </text>
                <text class="rank-label">分</text>
              </view>
              <view class="rank-votes">
                <text class="rank-vote-num">{{ item.total_votes }}</text>
                <text class="rank-label">次</text>
              </view>
            </view>
          </view>
        </scroll-view>
      </template>
    </view>

    <!-- ===== 底部 Tab ===== -->
    <view class="bottom-tab">
      <view
        class="bt-item"
        :class="{ active: activeTab === 'dishes' }"
        @click="switchTab('dishes')">
        <text class="bt-icon icon icon-fork-knife-crossed"></text>
        <text class="bt-label">菜谱</text>
      </view>
      <view
        class="bt-item"
        :class="{ active: activeTab === 'compare' }"
        @click="switchTab('compare')">
        <text class="bt-icon icon icon-dollar-sign"></text>
        <text class="bt-label">比价</text>
      </view>
      <view
        class="bt-item"
        :class="{ active: activeTab === 'rank' }"
        @click="switchTab('rank')">
        <text class="bt-icon icon icon-trophy"></text>
        <text class="bt-label">排行</text>
      </view>
    </view>

    <!-- ===== 打分浮窗 ===== -->
    <view
      class="vote-popup"
      v-if="activeTab === 'rank' && !voteDone && currentTask">
      <view class="vp-header">
        <view class="vp-progress">
          <text class="vp-title">窗口打分</text>
          <text class="vp-step">
            {{ voteIdx + 1 }} / {{ voteTaskList.length }}
          </text>
        </view>
        <text
          class="vp-close icon icon-x"
          @click="voteDone = true"></text>
      </view>
      <view class="vp-windows">
        <text class="vp-name left">{{ currentTask.left_name }}</text>
        <text class="vp-vs">VS</text>
        <text class="vp-name right">{{ currentTask.right_name }}</text>
      </view>
      <view class="vp-dots">
        <!-- 静态评分圆点列表，顺序固定，使用 index 作为 key -->
        <view
          v-for="(dot, di) in voteDots"
          :key="di"
          class="dot"
          :class="[dot.type, { active: voteSelected === di }]"
          :style="{ width: dot.size + 'px', height: dot.size + 'px' }"
          @click="submitOne(di)">
        </view>
      </view>
    </view>

    <FeedbackModal
      :visible="showFeedback"
      @close="showFeedback = false" />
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

const themeStore = useThemeStore()

const {
  // 筛选状态
  activeTab, activeCampus, campusLabel, activeCafe, cafeLabel, cafeterias,
  // 菜谱状态
  windows, activeWindow, dishes, loading, dishTotal, dishLoadingMore,
  // 比价状态
  catList, catLabel, compareKeyword, sortDisplayLabel, compareList,
  compareStats, compareLoading, compareLoadingMore, compareTotal,
  // 排行状态
  rankings, rankLoading,
  // 打分状态
  voteTaskList, voteIdx, voteSelected, voteDone, currentTask, showFeedback,
  // 常量
  campusOptions, sortOptions, voteDots,
  // 方法
  displayName, onCampus, onCafe, switchTab, switchWindow,
  onDishScrollBottom, doCompare, loadMoreCompare,
  onCompareCat, onCompareSort,
  rankClass, submitOne, openFeedback, init,
} = useCafeteria()

onShow(() => {
  init()
})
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

/* ===== 筛选行 ===== */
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
.filter-tag.muted {
  color: #bbb;
}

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
.group-ico {
  font-size: 28rpx;
  color: #8b9a7d;
}
.group-txt {
  font-size: 24rpx;
  color: #8b9a7d;
  letter-spacing: 1rpx;
}

/* ===== 内容区布局 ===== */
.content-wrap {
  flex: 1;
  display: flex;
  overflow: hidden;
  min-height: 0;
}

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

.dish-panel {
  flex: 1;
  padding: 16rpx;
  height: 100%;
}

.compare-panel {
  height: 100%;
  padding: 16rpx;
}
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

.rank-scroll {
  height: 100%;
  padding: 16rpx 16rpx 260rpx;
}

/* ===== 菜品卡片 ===== */
.dish-card {
  @include linen-texture($linen-white);
  border-radius: 14rpx;
  padding: 20rpx;
  margin-bottom: 12rpx;
  display: flex;
  justify-content: space-between;
  align-items: center;
  box-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.04);
}
.dish-card.lowest {
  border: 2rpx solid $terracotta;
}
.dish-info {
  flex: 1;
  min-width: 0;
}
.dish-name {
  display: block;
  font-size: 28rpx;
  font-weight: 600;
  color: #2c2c2c;
  margin-bottom: 4rpx;
}
.dish-cat {
  display: block;
  font-size: 22rpx;
  color: #999;
}
.dish-tags {
  display: inline-block;
  margin-top: 6rpx;
  background: $linen-sand;
  padding: 2rpx 12rpx;
  border-radius: 6rpx;
  font-size: 20rpx;
  color: #8a7a6a;
}
.dish-price {
  text-align: right;
  flex-shrink: 0;
}
.price-sale {
  font-size: 32rpx;
  font-weight: 700;
  color: $terracotta;
}
.price-sale.is-lowest {
  color: $terracotta;
  font-size: 34rpx;
}
.price-ori {
  display: block;
  font-size: 22rpx;
  color: #ccc;
  text-decoration: line-through;
  text-align: right;
}
.lowest-badge {
  display: inline-block;
  background: $terracotta;
  color: #fff;
  padding: 2rpx 12rpx;
  border-radius: 8rpx;
  font-size: 20rpx;
  margin-top: 4rpx;
}

.loadmore-text {
  padding: 20rpx 0;
  text-align: center;
  font-size: 24rpx;
  color: #ccc;
}

/* ===== 比价统计 ===== */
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

/* ===== 排行卡片 ===== */
.rank-card {
  @include linen-texture($linen-white);
  border-radius: 16rpx;
  padding: 20rpx 24rpx;
  margin-bottom: 12rpx;
  display: flex;
  align-items: center;
  gap: 16rpx;
  box-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.04);
}
.rank-no {
  width: 48rpx;
  height: 48rpx;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 26rpx;
  font-weight: 700;
  flex-shrink: 0;
}
.rank-no.gold {
  background: linear-gradient(135deg, #f7d875, #e8b830);
  color: #fff;
}
.rank-no.silver {
  background: linear-gradient(135deg, #e0e0e0, #b8b8b8);
  color: #fff;
}
.rank-no.bronze {
  background: linear-gradient(135deg, #e8c8a0, #d4a070);
  color: #fff;
}
.rank-no.normal {
  background: $linen-sand;
  color: #8a7a6a;
}
.rank-info {
  flex: 1;
}
.rank-name {
  display: block;
  font-size: 28rpx;
  font-weight: 600;
  color: #2c2c2c;
}
.rank-meta {
  display: block;
  font-size: 22rpx;
  color: #999;
  margin-top: 4rpx;
}
.rank-score-box {
  text-align: center;
  min-width: 70rpx;
}
.rank-score {
  display: block;
  font-size: 36rpx;
  font-weight: 700;
  color: $terracotta;
}
.rank-votes {
  text-align: center;
  min-width: 50rpx;
}
.rank-vote-num {
  display: block;
  font-size: 24rpx;
  font-weight: 600;
  color: #5a4a3a;
}
.rank-label {
  font-size: 20rpx;
  color: #999;
}

/* ===== 底部 Tab ===== */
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
.bt-icon {
  font-size: 40rpx;
}
.bt-label {
  font-size: 22rpx;
  color: #999;
  margin-top: 4rpx;
}

/* ===== 打分浮窗 ===== */
.vote-popup {
  position: fixed;
  left: 24rpx;
  right: 24rpx;
  bottom: 230rpx;
  z-index: 999;
  background: $linen-white;
  border-radius: 24rpx;
  padding: 20rpx 24rpx 28rpx;
  box-shadow: 0 4rpx 24rpx rgba(0, 0, 0, 0.12);
  border: 1rpx solid #eee;
}
.vp-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16rpx;
}
.vp-progress {
  display: flex;
  align-items: baseline;
  gap: 10rpx;
}
.vp-title {
  font-size: 26rpx;
  font-weight: 700;
  color: #2c2c2c;
}
.vp-step {
  font-size: 22rpx;
  color: #999;
}
.vp-close {
  font-size: 32rpx;
  color: #bbb;
  padding: 4rpx;
  line-height: 1;
}
.vp-windows {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12rpx;
  margin-bottom: 20rpx;
}
.vp-name {
  font-size: 24rpx;
  font-weight: 600;
  max-width: 35%;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}
.vp-name.left {
  color: $terracotta;
}
.vp-name.right {
  color: #5b6b8c;
}
.vp-vs {
  font-size: 20rpx;
  font-weight: 700;
  color: #ccc;
  flex-shrink: 0;
}
.vp-dots {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 6rpx;
}
.dot {
  border-radius: 50%;
  flex-shrink: 0;
  transition: all 0.15s ease;
  background: transparent;
}
.dot.a {
  border: 3px solid $terracotta;
}
.dot.mid {
  border: 3px solid #ccc;
}
.dot.b {
  border: 3px solid #5b6b8c;
}
.dot.a.active {
  background-color: $terracotta;
}
.dot.mid.active {
  background-color: #ccc;
}
.dot.b.active {
  background-color: #5b6b8c;
}
</style>
