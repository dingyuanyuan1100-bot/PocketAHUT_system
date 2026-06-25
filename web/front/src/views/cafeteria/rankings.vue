<template>
  <page-meta :page-style="themeStore.pageStyle"></page-meta>
  <view class="page" :style="themeStore.rootStyle">
    <NavBar title="窗口排行" />

    <!-- 校区 Tab -->
    <view class="campus-bar">
      <view
        class="cp-item"
        :class="{ active: activeCampus === 0 }"
        @click="switchCampus(0)">
        <text>全校</text>
      </view>
      <view
        class="cp-item"
        :class="{ active: activeCampus === 1 }"
        @click="switchCampus(1)">
        <text>本部</text>
      </view>
      <view
        class="cp-item"
        :class="{ active: activeCampus === 2 }"
        @click="switchCampus(2)">
        <text>东区</text>
      </view>
    </view>

    <LoadingSpinner v-if="loading" text="加载中..." />
    <EmptyState v-else-if="list.length === 0" icon="icon-trophy" title="暂无排行数据" />

    <view class="rank-list" v-else>
      <RankCard v-for="item in list" :key="item.window_id" :item="item" />
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref } from "vue"
import { onShow } from "@dcloudio/uni-app"
import NavBar from "@/components/business/NavBar.vue"
import EmptyState from "@/components/common/EmptyState.vue"
import LoadingSpinner from "@/components/common/LoadingSpinner.vue"
import RankCard from "./components/RankCard.vue"
import { voteApi, type RankingVO } from "@/api/cafeteria"
import { useThemeStore } from "@/stores/theme"

const themeStore = useThemeStore()

const activeCampus = ref(0)
const list = ref<RankingVO[]>([])
const loading = ref(true)

onShow(() => { loadRankings() })

async function loadRankings() {
  loading.value = true
  try {
    const params: Record<string, any> = { page: 1, size: 50 }
    if (activeCampus.value > 0) params.campus_id = activeCampus.value
    list.value = (await voteApi.getRankings(params)).rows
  } finally {
    loading.value = false
  }
}

function switchCampus(v: number) {
  activeCampus.value = v
  loadRankings()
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

/* 校区切换栏 */
.campus-bar {
  display: flex;
  background: $linen-white;
  padding: 0 32rpx;
  border-bottom: 1rpx solid #eee;
  position: sticky;
  top: 0;
  z-index: 10;
}
.cp-item {
  flex: 1;
  text-align: center;
  padding: 24rpx 0;
  font-size: 28rpx;
  color: #999;
  position: relative;
}
.cp-item.active {
  color: #2c2c2c;
  font-weight: 600;
}
.cp-item.active::after {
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
</style>
