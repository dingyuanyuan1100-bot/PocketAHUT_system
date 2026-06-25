<template>
  <page-meta :page-style="themeStore.pageStyle"></page-meta>
  <view class="page" :style="themeStore.rootStyle">
    <NavBar title="菜品比价" />

    <!-- 筛选栏 -->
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

    <LoadingSpinner v-if="loading" text="加载中..." />
    <EmptyState v-else-if="list.length === 0" icon="icon-search" title="暂无数据" description="选择分类进行比价" />

    <scroll-view class="dish-list" scroll-y @scrolltolower="loadMore" v-else>
      <DishCard v-for="item in list" :key="item.id" :dish="item" variant="compare" />
      <LoadingSpinner v-if="loadingMore" text="加载中..." size="sm" />
      <view v-else-if="list.length < total && list.length > 0" class="loadmore-text">
        上拉加载更多
      </view>
    </scroll-view>
  </view>
</template>

<script setup lang="ts">
import { ref } from "vue"
import { onShow } from "@dcloudio/uni-app"
import NavBar from "@/components/business/NavBar.vue"
import EmptyState from "@/components/common/EmptyState.vue"
import LoadingSpinner from "@/components/common/LoadingSpinner.vue"
import DishCard from "./components/DishCard.vue"
import { cafeteriaApi, type DishVO, type CompareStats, type DishCategory } from "@/api/cafeteria"
import { useThemeStore } from "@/stores/theme"

const themeStore = useThemeStore()

const scopeList = [
  { value: 0, label: "全校比价" },
  { value: 1, label: "本部" },
  { value: 2, label: "东区" },
]
const scopeLabel = ref("全校比价")
const scopeVal = ref(0)

const catList = ref<{ value: number; label: string }[]>([{ value: 0, label: "选择分类" }])
const catLabel = ref("选择分类")
const catVal = ref(0)

const sortList = [
  { value: "asc", label: "价格 ↑" },
  { value: "desc", label: "价格 ↓" },
]
const sortLabel = ref("价格 ↑")
const sortVal = ref("asc")

const keyword = ref("")

const PAGE_SIZE = 20
const list = ref<DishVO[]>([])
const stats = ref<CompareStats | null>(null)
const loading = ref(false)
const loadingMore = ref(false)
const page = ref(1)
const total = ref(0)

onShow(() => { loadCategories() })

async function loadCategories() {
  try {
    const cats = await cafeteriaApi.getCategories()
    catList.value = [
      { value: 0, label: "选择分类" },
      ...cats.map((c: DishCategory) => ({ value: c.id, label: c.name })),
    ]
  } catch {
    /* 静默失败 */
  }
}

async function doCompare() {
  loading.value = true
  page.value = 1
  list.value = []
  stats.value = null
  try {
    const params: Record<string, any> = {
      page: 1, size: PAGE_SIZE,
      category_id: catVal.value,
      sort: sortVal.value,
      keyword: keyword.value,
    }
    if (scopeVal.value > 0) params.campus_id = scopeVal.value
    const res = await cafeteriaApi.compare(params)
    list.value = res.items
    total.value = res.total
    stats.value = res.stats
  } finally {
    loading.value = false
  }
}

async function loadMore() {
  if (loadingMore.value || list.value.length >= total.value) return
  loadingMore.value = true
  const nextPage = page.value + 1
  try {
    const params: Record<string, any> = {
      page: nextPage, size: PAGE_SIZE,
      category_id: catVal.value,
      sort: sortVal.value,
      keyword: keyword.value,
    }
    if (scopeVal.value > 0) params.campus_id = scopeVal.value
    const res = await cafeteriaApi.compare(params)
    list.value.push(...res.items)
    page.value = nextPage
  } finally {
    loadingMore.value = false
  }
}

function onScope(e: any) {
  const i = e.detail.value
  scopeLabel.value = scopeList[i].label
  scopeVal.value = scopeList[i].value
}
function onCat(e: any) {
  const i = e.detail.value
  catLabel.value = catList.value[i].label
  catVal.value = catList.value[i].value
  doCompare()
}
function onSort(e: any) {
  const i = e.detail.value
  sortLabel.value = sortList[i].label
  sortVal.value = sortList[i].value
  doCompare()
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
.loadmore-text {
  padding: 20rpx 0;
  text-align: center;
  font-size: 24rpx;
  color: #ccc;
}
</style>
