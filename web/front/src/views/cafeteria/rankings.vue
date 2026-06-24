<template>
  <page-meta :page-style="themeStore.pageStyle"></page-meta>
  <view class="page" :style="themeStore.rootStyle">
    <NavBar title="窗口排行" />

    <!-- 顶部 Tab -->
    <view class="tab-bar">
      <view
        class="tab-item"
        :class="{ active: activeCampus === 0 }"
        @click="switchCampus(0)"
        ><text>全校</text></view
      >
      <view
        class="tab-item"
        :class="{ active: activeCampus === 1 }"
        @click="switchCampus(1)"
        ><text>本部</text></view
      >
      <view
        class="tab-item"
        :class="{ active: activeCampus === 2 }"
        @click="switchCampus(2)"
        ><text>东区</text></view
      >
    </view>

    <view class="loading-box" v-if="loading"
      ><text class="loading-text">加载中...</text></view
    >
    <view class="empty-box" v-else-if="list.length === 0"
      ><text class="empty-ico icon icon-trophy"></text
      ><text class="empty-txt">暂无排行数据</text></view
    >

    <view class="rank-list" v-else>
      <view class="rank-card" v-for="item in list" :key="item.window_id">
        <view class="rank-no" :class="rankClass(item.rank)">
          <text>{{ item.rank }}</text>
        </view>
        <view class="rank-info">
          <text class="rank-name">{{ item.window_name }}</text>
          <text class="rank-meta">{{ item.cafeteria_name }}</text>
        </view>
        <view class="rank-score">
          <text class="score-num">{{ item.bayesian_score.toFixed(1) }}</text>
          <text class="score-label">分</text>
        </view>
        <view class="rank-votes">
          <text class="votes-num">{{ item.total_votes }}</text>
          <text class="votes-label">次</text>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref } from "vue";
import { onShow } from "@dcloudio/uni-app";
import NavBar from "@/components/business/NavBar.vue";
import { voteApi, type RankingVO } from "@/api/cafeteria";
import { useThemeStore } from "@/stores/theme";

const themeStore = useThemeStore();
const activeCampus = ref(0);
const list = ref<RankingVO[]>([]);
const loading = ref(true);

onShow(() => loadRankings());

async function loadRankings() {
  loading.value = true;
  try {
    const params: Record<string, any> = { page: 1, size: 50 };
    if (activeCampus.value > 0) params.campus_id = activeCampus.value;
    const res = await voteApi.getRankings(params);
    list.value = res.rows;
  } finally {
    loading.value = false;
  }
}

function switchCampus(v: number) {
  activeCampus.value = v;
  loadRankings();
}

function rankClass(rank: number): string {
  if (rank === 1) return "gold";
  if (rank === 2) return "silver";
  if (rank === 3) return "bronze";
  return "normal";
}
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";
.page {
  min-height: 100vh;
  @include linen-texture($linen-cream);
  padding-bottom: 40rpx;
}
.tab-bar {
  display: flex;
  background: $linen-white;
  padding: 0 32rpx;
  border-bottom: 1rpx solid #eee;
  position: sticky;
  top: 0;
  z-index: 10;
}
.tab-item {
  flex: 1;
  text-align: center;
  padding: 24rpx 0;
  font-size: 28rpx;
  color: #999;
  position: relative;
}
.tab-item.active {
  color: #2c2c2c;
  font-weight: 600;
}
.tab-item.active::after {
  content: "";
  position: absolute;
  bottom: 0;
  left: 30%;
  right: 30%;
  height: 4rpx;
  background: $terracotta;
  border-radius: 2rpx;
}
.rank-list {
  padding: 16rpx 32rpx;
}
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
.rank-score {
  text-align: center;
  min-width: 80rpx;
}
.score-num {
  display: block;
  font-size: 36rpx;
  font-weight: 700;
  color: $terracotta;
}
.score-label {
  font-size: 20rpx;
  color: #999;
}
.rank-votes {
  text-align: center;
  min-width: 60rpx;
}
.votes-num {
  display: block;
  font-size: 24rpx;
  font-weight: 600;
  color: #5a4a3a;
}
.votes-label {
  font-size: 20rpx;
  color: #999;
}
.loading-box,
.empty-box {
  padding: 80rpx 0;
  text-align: center;
}
.loading-text,
.empty-txt {
  font-size: 26rpx;
  color: #999;
}
.empty-ico {
  font-size: 60rpx;
  display: block;
  margin-bottom: 16rpx;
}
</style>
c
