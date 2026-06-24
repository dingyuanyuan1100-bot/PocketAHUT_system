<template>
  <page-meta :page-style="themeStore.pageStyle"></page-meta>
  <view class="page" :style="themeStore.rootStyle">
    <NavBar title="菜品比价" />

    <view class="filter-bar">
      <view class="filter-row">
        <picker :range="scopeList" range-key="label" @change="onScope">
          <view class="filter-tag">{{ scopeLabel }} ▼</view>
        </picker>
        <picker :range="catList" range-key="label" @change="onCat">
          <view class="filter-tag">{{ catLabel }} ▼</view>
        </picker>
        <picker :range="sortList" range-key="label" @change="onSort">
          <view class="filter-tag">{{ sortLabel }} ▼</view>
        </picker>
      </view>
      <view class="search-row">
        <input
          v-model="keyword"
          placeholder="关键词（如：牛肉）"
          class="search-input"
          @confirm="doCompare" />
        <text class="search-btn" @click="doCompare">比价</text>
      </view>
    </view>

    <!-- 聚合统计 -->
    <view class="stats-bar" v-if="stats">
      <text class="stat-item">最低 ¥{{ stats.min_price.toFixed(2) }}</text>
      <text class="stat-item">最高 ¥{{ stats.max_price.toFixed(2) }}</text>
      <text class="stat-item">{{ stats.count }} 个菜品</text>
    </view>

    <view class="loading-box" v-if="loading"
      ><text class="loading-text">加载中...</text></view
    >
    <view class="empty-box" v-else-if="list.length === 0"
      ><text class="empty-ico icon icon-search"></text
      ><text class="empty-txt">暂无数据</text></view
    >
    <scroll-view class="dish-list" scroll-y @scrolltolower="loadMore">
      <view
        class="dish-card"
        v-for="item in list"
        :key="item.id"
        :class="{ lowest: item.is_lowest }">
        <view class="dish-left">
          <text class="dish-name">{{ item.name }}</text>
          <text class="dish-meta"
            >{{ item.cafeteria_name }} · {{ item.window_name }}</text
          >
        </view>
        <view class="dish-right">
          <text class="price-sale" :class="{ 'is-lowest': item.is_lowest }"
            >¥{{ item.price.toFixed(2) }}</text
          >
          <text class="lowest-badge" v-if="item.is_lowest">最低价</text>
        </view>
      </view>
      <view class="loadmore-box" v-if="loadingMore"
        ><text class="loadmore-text">加载中...</text></view
      >
      <view class="loadmore-box" v-else-if="list.length < total && list.length > 0"
        ><text class="loadmore-text">上拉加载更多</text></view
      >
    </scroll-view>
  </view>
</template>

<script setup lang="ts">
import { ref } from "vue";
import { onShow } from "@dcloudio/uni-app";
import NavBar from "@/components/business/NavBar.vue";
import {
  cafeteriaApi,
  type DishVO,
  type CompareStats,
  type DishCategory,
} from "@/api/cafeteria";
import { useThemeStore } from "@/stores/theme";

const themeStore = useThemeStore();
const scopeList = [
  { value: 0, label: "全校比价" },
  { value: 1, label: "本部" },
  { value: 2, label: "东区" },
];
const scopeLabel = ref("全校比价");
const scopeVal = ref(0);

const catList = ref<{ value: number; label: string }[]>([
  { value: 0, label: "选择分类" },
]);
const catLabel = ref("选择分类");
const catVal = ref(0);

const sortList = [
  { value: "asc", label: "价格 ↑" },
  { value: "desc", label: "价格 ↓" },
];
const sortLabel = ref("价格 ↑");
const sortVal = ref("asc");

async function loadCategories() {
  try {
    const cats = await cafeteriaApi.getCategories();
    catList.value = [
      { value: 0, label: "选择分类" },
      ...cats.map((c: DishCategory) => ({ value: c.id, label: c.name })),
    ];
  } catch (e) {}
}

const PAGE_SIZE = 20;
const list = ref<DishVO[]>([]);
const stats = ref<CompareStats | null>(null);
const loading = ref(false);
const loadingMore = ref(false);
const page = ref(1);
const total = ref(0);
const keyword = ref("");

onShow(() => {
  loadCategories();
});

async function doCompare() {
  loading.value = true;
  page.value = 1;
  list.value = [];
  try {
    const params: Record<string, any> = {
      page: 1,
      size: PAGE_SIZE,
      category_id: catVal.value,
      sort: sortVal.value,
      keyword: keyword.value,
    };
    if (scopeVal.value > 0) params.campus_id = scopeVal.value;
    const res = await cafeteriaApi.compare(params);
    list.value = res.items;
    total.value = res.total;
    stats.value = res.stats;
  } finally {
    loading.value = false;
  }
}

async function loadMore() {
  if (loadingMore.value || list.value.length >= total.value) return;
  loadingMore.value = true;
  const nextPage = page.value + 1;
  try {
    const params: Record<string, any> = {
      page: nextPage,
      size: PAGE_SIZE,
      category_id: catVal.value,
      sort: sortVal.value,
      keyword: keyword.value,
    };
    if (scopeVal.value > 0) params.campus_id = scopeVal.value;
    const res = await cafeteriaApi.compare(params);
    list.value.push(...res.items);
    page.value = nextPage;
  } finally {
    loadingMore.value = false;
  }
}

function onScope(e: any) {
  const i = e.detail.value;
  scopeLabel.value = scopeList[i].label;
  scopeVal.value = scopeList[i].value;
}
function onCat(e: any) {
  const i = e.detail.value;
  catLabel.value = catList.value[i].label;
  catVal.value = catList.value[i].value;
  doCompare();
}
function onSort(e: any) {
  const i = e.detail.value;
  sortLabel.value = sortList[i].label;
  sortVal.value = sortList[i].value;
  doCompare();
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
.filter-bar {
  background: $linen-white;
  padding: 20rpx 32rpx;
  border-bottom: 1rpx solid #eee;
}
.filter-row {
  display: flex;
  gap: 16rpx;
  margin-bottom: 16rpx;
  flex-wrap: wrap;
}
.filter-tag {
  background: $linen-cream;
  padding: 8rpx 20rpx;
  border-radius: 20rpx;
  font-size: 26rpx;
  color: #5a4a3a;
}
.search-row {
  display: flex;
  gap: 16rpx;
}
.search-input {
  flex: 1;
  background: $linen-cream;
  padding: 12rpx 20rpx;
  border-radius: 16rpx;
  font-size: 26rpx;
}
.search-btn {
  background: #5b6b8c;
  color: #fff;
  padding: 12rpx 32rpx;
  border-radius: 16rpx;
  font-size: 26rpx;
}
.stats-bar {
  display: flex;
  gap: 8rpx;
  padding: 16rpx 32rpx;
  background: $linen-sand;
  flex-wrap: wrap;
}
.stat-item {
  @include linen-texture($linen-white);
  padding: 6rpx 16rpx;
  border-radius: 12rpx;
  font-size: 22rpx;
  color: #5a4a3a;
}
.dish-list {
  height: calc(100vh - 280rpx);
  padding: 16rpx 32rpx;
}
.dish-card {
  @include linen-texture($linen-white);
  border-radius: 16rpx;
  padding: 24rpx;
  margin-bottom: 12rpx;
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.dish-card.lowest {
  border: 2rpx solid $terracotta;
}
.dish-name {
  display: block;
  font-size: 28rpx;
  font-weight: 600;
  color: #2c2c2c;
}
.dish-meta {
  display: block;
  font-size: 22rpx;
  color: #999;
  margin-top: 4rpx;
}
.dish-right {
  text-align: right;
}
.price-sale {
  font-size: 34rpx;
  font-weight: 700;
  color: #5a4a3a;
}
.price-sale.is-lowest {
  color: $terracotta;
  font-size: 38rpx;
}
.lowest-badge {
  display: block;
  background: $terracotta;
  color: #fff;
  padding: 4rpx 12rpx;
  border-radius: 8rpx;
  font-size: 20rpx;
  margin-top: 4rpx;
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
