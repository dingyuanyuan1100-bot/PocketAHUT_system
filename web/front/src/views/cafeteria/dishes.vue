<template>
  <page-meta :page-style="themeStore.pageStyle"></page-meta>
  <view class="page" :style="themeStore.rootStyle">
    <NavBar title="食堂查询" />

    <!-- 筛选行 -->
    <view class="filter-row">
      <picker
        :range="campusOptions"
        range-key="label"
        @change="onCampus"
        :key="'cp'">
        <view class="filter-tag">{{ campusLabel }} ▼</view>
      </picker>
      <picker
        :range="cafeterias"
        range-key="label"
        @change="onCafe"
        :key="'cf' + activeCampus">
        <view class="filter-tag" :class="{ muted: activeCafe === 0 }"
          >{{ cafeLabel }} ▼</view
        >
      </picker>
      <template v-if="activeTab === 'compare'">
        <picker :range="catList" range-key="label" @change="onCompareCat">
          <view class="filter-tag">{{ catLabel }} ▼</view>
        </picker>
        <picker :range="sortList" range-key="label" @change="onCompareSort">
          <view class="filter-tag">{{ sortDisplayLabel }} ▼</view>
        </picker>
      </template>
    </view>
    <view class="compare-extra" v-if="activeTab === 'compare'">
      <input
        v-model="compareKeyword"
        placeholder="输入关键词"
        class="ce-input"
        @confirm="doCompare" />
      <text class="ce-btn" @click="doCompare">比价</text>
    </view>

    <!-- 内容区 -->
    <view class="content-wrap">
      <template v-if="activeCafe === 0 && activeTab === 'dishes'">
        <view class="placeholder-prompt">
          <view class="prompt-main">
            <text class="prompt-ico icon icon-fork-knife-crossed"></text>
            <text class="prompt-txt">请选择具体的食堂</text>
          </view>
          <view class="group-invite">
            <text class="group-ico icon icon-message-circle"></text>
            <text class="group-txt" @click="openFeedback"
              >欢迎加入用户群，及时反馈菜品更新迭代</text
            >
          </view>
        </view>
      </template>
      <template v-else-if="activeTab === 'dishes'">
        <scroll-view scroll-y class="window-panel">
          <view
            class="window-item"
            v-for="w in windows"
            :key="w.id"
            :class="{ active: activeWindow === w.id }"
            @click="switchWindow(w.id)">
            <text class="win-name">{{ displayName(w) }}</text>
          </view>
          <view class="window-empty" v-if="windows.length === 0"
            ><text>暂无窗口</text></view
          >
        </scroll-view>
        <scroll-view scroll-y class="dish-panel" @scrolltolower="onDishScrollBottom">
          <view class="loading-box" v-if="loading"
            ><text class="loading-text">加载中...</text></view
          >
          <view class="dish-list" v-else-if="dishes.length > 0">
            <view class="dish-card" v-for="d in dishes" :key="d.id">
              <view class="dish-info">
                <text class="dish-name">{{ d.name }}</text>
                <text class="dish-cat">{{ d.category_name }}</text>
                <text class="dish-tags" v-if="d.tags">{{ d.tags }}</text>
              </view>
              <view class="dish-price">
                <text class="price-sale">¥{{ d.price.toFixed(2) }}</text>
                <text class="price-ori" v-if="d.origin_price > d.price"
                  >¥{{ d.origin_price.toFixed(2) }}</text
                >
              </view>
            </view>
            <view class="loadmore-box" v-if="dishLoadingMore"
              ><text class="loadmore-text">加载中...</text></view
            >
            <view class="loadmore-box" v-else-if="dishes.length < dishTotal"
              ><text class="loadmore-text">上拉加载更多</text></view
            >
          </view>
          <view class="empty-box" v-else
            ><text class="empty-ico icon icon-fork-knife-crossed"></text
            ><text class="empty-txt">暂无菜品</text></view
          >
        </scroll-view>
      </template>

      <template v-else-if="activeTab === 'compare'">
        <scroll-view scroll-y class="compare-panel" @scrolltolower="loadMoreCompare">
          <view class="stats-bar" v-if="compareStats">
            <text class="stat-item"
              >最低 ¥{{ compareStats.min_price.toFixed(2) }}</text
            >
            <text class="stat-item"
              >最高 ¥{{ compareStats.max_price.toFixed(2) }}</text
            >
            <text class="stat-item">{{ compareStats.count }} 个</text>
          </view>
          <view class="loading-box" v-if="compareLoading"
            ><text class="loading-text">加载中...</text></view
          >
          <view class="empty-box" v-else-if="compareList.length === 0"
            ><text class="empty-ico icon icon-search"></text
            ><text class="empty-txt">选择分类进行比价</text></view
          >
          <view class="dish-list" v-else>
            <view
              class="dish-card"
              v-for="item in compareList"
              :key="item.id"
              :class="{ lowest: item.is_lowest }">
              <view class="dish-info">
                <text class="dish-name">{{ item.name }}</text>
                <text class="dish-cat"
                  >{{ item.cafeteria_name }} · {{ item.window_name }}</text
                >
              </view>
              <view class="dish-price">
                <text
                  class="price-sale"
                  :class="{ 'is-lowest': item.is_lowest }"
                  >¥{{ item.price.toFixed(2) }}</text
                >
                <text class="lowest-badge" v-if="item.is_lowest">最低价</text>
              </view>
            </view>
            <view class="loadmore-box" v-if="compareLoadingMore"
              ><text class="loadmore-text">加载中...</text></view
            >
            <view class="loadmore-box" v-else-if="compareList.length < compareTotal && compareList.length > 0"
              ><text class="loadmore-text">上拉加载更多</text></view
            >
          </view>
        </scroll-view>
      </template>

      <template v-else>
        <scroll-view scroll-y class="rank-scroll">
          <view class="loading-box" v-if="rankLoading"
            ><text class="loading-text">加载中...</text></view
          >
          <view class="empty-box" v-else-if="rankings.length === 0">
            <text class="empty-ico icon icon-trophy"></text
            ><text class="empty-txt">暂无排行数据</text>
          </view>
          <view
            class="rank-card"
            v-for="item in rankings"
            :key="item.window_id">
            <view class="rank-no" :class="rankClass(item.rank)"
              ><text>{{ item.rank }}</text></view
            >
            <view class="rank-info">
              <text class="rank-name">{{ item.window_name }}</text>
              <text class="rank-meta">{{ item.cafeteria_name }}</text>
            </view>
            <view class="rank-score-box">
              <text class="rank-score">{{
                item.bayesian_score.toFixed(1)
              }}</text>
              <text class="rank-label">分</text>
            </view>
            <view class="rank-votes">
              <text class="rank-vote-num">{{ item.total_votes }}</text>
              <text class="rank-label">次</text>
            </view>
          </view>
        </scroll-view>
      </template>
    </view>

    <!-- 底部 Tab -->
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

    <!-- ===== 打分浮窗（常驻底部，点击圆圈即自动提交） ===== -->
    <view
      class="vote-popup"
      v-if="activeTab === 'rank' && !voteDone && currentTask">
      <view class="vp-header">
        <view class="vp-progress">
          <text class="vp-title">窗口打分</text>
          <text class="vp-step"
            >{{ voteIdx + 1 }} / {{ voteTaskList.length }}</text
          >
        </view>
        <text class="vp-close icon icon-x" @click="voteDone = true"></text>
      </view>

      <view class="vp-windows">
        <text class="vp-name left">{{ currentTask.left_name }}</text>
        <text class="vp-vs">VS</text>
        <text class="vp-name right">{{ currentTask.right_name }}</text>
      </view>
      <view class="vp-dots">
        <view
          v-for="(dot, di) in dots"
          :key="di"
          class="dot"
          :class="[dot.type, { active: voteSelected === di }]"
          :style="{ width: dot.size + 'px', height: dot.size + 'px' }"
          @click="submitOne(di)">
        </view>
      </view>
    </view>

    <FeedbackModal :visible="showFeedback" @close="showFeedback = false" />
  </view>
</template>

<script setup lang="ts">
import { ref, computed } from "vue";
import { onShow } from "@dcloudio/uni-app";
import NavBar from "@/components/business/NavBar.vue";
import FeedbackModal from "@/components/business/FeedbackModal.vue";
import {
  cafeteriaApi,
  voteApi,
  type DishVO,
  type RankingVO,
  type VoteTaskVO,
} from "@/api/cafeteria";
import { http } from "@/api/request";
import { useThemeStore } from "@/stores/theme";

const themeStore = useThemeStore();
// ===== 常量 =====
const cafeNameMap: Record<number, string> = {
  1: "一食堂",
  2: "二食堂",
  3: "三食堂",
  4: "四食堂",
  6: "六食堂",
  7: "七食堂",
  81: "八食堂一楼",
  82: "八食堂二楼",
  91: "九食堂一楼",
  92: "九食堂二楼",
  10: "东苑",
  111: "西苑一楼",
  112: "西苑二楼",
  12: "风味食堂",
};

const campusCafeterias: Record<number, { value: number; label: string }[]> = {
  1: [
    { value: 1, label: "一食堂" },
    { value: 2, label: "二食堂" },
    { value: 3, label: "三食堂" },
    { value: 4, label: "四食堂" },
  ],
  2: [
    { value: 6, label: "六食堂" },
    { value: 7, label: "七食堂" },
    { value: 81, label: "八食堂一楼" },
    { value: 82, label: "八食堂二楼" },
    { value: 91, label: "九食堂一楼" },
    { value: 92, label: "九食堂二楼" },
    { value: 10, label: "东苑" },
    { value: 111, label: "西苑一楼" },
    { value: 112, label: "西苑二楼" },
    { value: 12, label: "风味食堂" },
  ],
};

const campusOptions = [
  { value: 0, label: "全部校区" },
  { value: 1, label: "本部" },
  { value: 2, label: "东区" },
];

// 圆点配置：索引 0-8 → score_left（缩小适配手机屏幕）
const dots = [
  { size: 36, type: "a" }, // 10
  { size: 32, type: "a" }, // 9
  { size: 28, type: "a" }, // 8
  { size: 24, type: "a" }, // 7
  { size: 18, type: "mid" }, // 5
  { size: 24, type: "b" }, // 3
  { size: 28, type: "b" }, // 2
  { size: 32, type: "b" }, // 1
  { size: 36, type: "b" }, // 0
];
const dotScores = [10, 9, 8, 7, 5, 3, 2, 1, 0];

// ===== 共用状态 =====
const campusLabel = ref("全部校区");
const activeCampus = ref(0);
const cafeLabel = ref("全部食堂");
const activeCafe = ref(0);
const cafeterias = ref<{ value: number; label: string }[]>([
  { value: 0, label: "全部食堂" },
]);
const activeTab = ref<"dishes" | "compare" | "rank">("dishes");

// ===== 菜谱状态 =====
const activeWindow = ref(0);
const windows = ref<{ id: number; cafeteria_id: number; name: string }[]>([]);
const dishes = ref<DishVO[]>([]);
const loading = ref(false);
const dishPage = ref(1);
const dishTotal = ref(0);
const dishLoadingMore = ref(false);

// ===== 比价状态 =====
const catList = ref<{ value: number; label: string }[]>([
  { value: 0, label: "选择分类" },
]);
const catLabel = ref("选择分类");
const compareKeyword = ref("");
const sortList = [
  { value: "asc", label: "价格↑" },
  { value: "desc", label: "价格↓" },
];
const sortLabel = ref("asc");
const sortDisplayLabel = computed(
  () => sortList.find(s => s.value === sortLabel.value)?.label || "价格↑"
);
const COMPARE_PAGE_SIZE = 20;
const compareList = ref<DishVO[]>([]);
const compareStats = ref<{
  min_price: number;
  max_price: number;
  count: number;
} | null>(null);
const compareLoading = ref(false);
const compareLoadingMore = ref(false);
const comparePage = ref(1);
const compareTotal = ref(0);

// ===== 排行状态 =====
const rankings = ref<RankingVO[]>([]);
const rankLoading = ref(false);

// ===== 打分状态 =====
const voteTaskList = ref<VoteTaskVO[]>([]);
const voteIdx = ref(0);
const voteSelected = ref(-1);
const submitting = ref(false);
const voteDone = ref(false);

const showFeedback = ref(false);
function openFeedback() {
  showFeedback.value = true;
}

const currentTask = computed(() => voteTaskList.value[voteIdx.value]);
const isLast = computed(() => voteIdx.value >= voteTaskList.value.length - 1);
// ===== 校区食堂切换 =====

function updateCafeterias() {
  const list: { value: number; label: string }[] = [
    { value: 0, label: "全部食堂" },
  ];
  if (activeCampus.value === 0) {
    [...(campusCafeterias[1] || []), ...(campusCafeterias[2] || [])].forEach(
      (c) => list.push(c),
    );
  } else {
    (campusCafeterias[activeCampus.value] || []).forEach((c) => list.push(c));
  }
  cafeterias.value = list;
}

function displayName(w: {
  id: number;
  cafeteria_id: number;
  name: string;
}): string {
  if (activeCafe.value === 0) return w.name;
  const prefix = cafeNameMap[activeCafe.value];
  if (prefix && w.name.startsWith(prefix + "·"))
    return w.name.slice(prefix.length + 1);
  return w.name;
}

function onCampus(e: any) {
  const idx = e.detail.value;
  campusLabel.value = campusOptions[idx].label;
  activeCampus.value = campusOptions[idx].value;
  activeCafe.value = 0;
  cafeLabel.value = "全部食堂";
  activeWindow.value = 0;
  updateCafeterias();
  refreshCurrent();
  if (activeTab.value === "compare") doCompare();
}

function onCafe(e: any) {
  const idx = e.detail.value;
  const item = cafeterias.value[idx] || cafeterias.value[0];
  cafeLabel.value = item.label;
  activeCafe.value = item.value;
  activeWindow.value = 0;
  refreshCurrent();
  if (activeTab.value === "compare") doCompare();
}

function switchTab(tab: "dishes" | "compare" | "rank") {
  activeTab.value = tab;
  if (tab === "rank") loadVoteTasks();
  if (tab === "compare") {
    loadCompareCategories();
    doCompare();
  }
  refreshCurrent();
}

function switchWindow(v: number) {
  activeWindow.value = v;
  loadDishes();
}

async function onDishScrollBottom() {
  if (dishLoadingMore.value || dishes.value.length >= dishTotal.value) return
  dishLoadingMore.value = true
  dishPage.value++
  try {
    const params: Record<string, any> = { page: dishPage.value, size: 20 }
    if (activeCampus.value > 0) params.campus_id = activeCampus.value
    if (activeCafe.value > 0) params.cafeteria_id = activeCafe.value
    if (activeWindow.value > 0) params.window_id = activeWindow.value
    const res = await cafeteriaApi.getDishes(params)
    dishes.value.push(...res.rows)
  } catch (_) { dishPage.value-- } finally { dishLoadingMore.value = false }
}

async function refreshCurrent() {
  if (activeTab.value === "dishes") {
    await loadWindows();
    if (windows.value.length > 0) {
      activeWindow.value = windows.value[0].id;
    } else {
      activeWindow.value = 0;
    }
    await loadDishes();
  } else if (activeTab.value === "compare") {
    /* categories loaded on tab switch */
  } else {
    await loadRankings();
  }
}

// ===== 菜谱 =====

async function loadWindows() {
  if (activeCafe.value === 0) {
    windows.value = [];
    return;
  }
  try {
    const params: Record<string, any> = {};
    if (activeCampus.value > 0) params.campus_id = activeCampus.value;
    if (activeCafe.value > 0) params.cafeteria_id = activeCafe.value;
    const p = Object.keys(params).length > 0 ? params : undefined;
    const res = await cafeteriaApi.getWindows(p);
    windows.value = (res.rows || []).map((w: any) => ({
      id: w.id,
      cafeteria_id: w.cafeteria_id,
      name: w.name,
    }));
  } catch (_) {}
}

async function loadDishes() {
  if (activeCafe.value === 0) {
    dishes.value = [];
    loading.value = false;
    return;
  }
  loading.value = true;
  dishPage.value = 1;
  try {
    const params: Record<string, any> = { page: 1, size: 20 };
    if (activeCampus.value > 0) params.campus_id = activeCampus.value;
    if (activeCafe.value > 0) params.cafeteria_id = activeCafe.value;
    if (activeWindow.value > 0) params.window_id = activeWindow.value;
    const res = await cafeteriaApi.getDishes(params);
    dishes.value = res.rows;
    dishTotal.value = res.total;
  } finally {
    loading.value = false;
  }
}

// ===== 比价 =====

async function loadCompareCategories() {
  try {
    const cats = await cafeteriaApi.getCategories();
    catList.value = [
      { value: 0, label: "选择分类" },
      ...cats.map((c: any) => ({ value: c.id, label: c.name })),
    ];
  } catch (_) {}
}

function onCompareCat(e: any) {
  const idx = e.detail.value;
  catLabel.value = catList.value[idx].label;
  doCompare();
}

function onCompareSort(e: any) {
  const idx = e.detail.value;
  sortLabel.value = sortList[idx].value;
  if (catLabel.value !== "选择分类") doCompare();
}

async function doCompare() {
  compareLoading.value = true;
  comparePage.value = 1;
  compareList.value = [];
  try {
    const params: Record<string, any> = {
      page: 1,
      size: COMPARE_PAGE_SIZE,
      category_id:
        catList.value.find((c) => c.label === catLabel.value)?.value || 0,
      sort: sortLabel.value,
    };
    if (activeCampus.value > 0) params.campus_id = activeCampus.value;
    if (activeCafe.value > 0) params.cafeteria_id = activeCafe.value;
    if (compareKeyword.value) params.keyword = compareKeyword.value;
    const res = await cafeteriaApi.compare(params);
    compareList.value = res.items;
    compareTotal.value = res.total;
    compareStats.value = res.stats;
  } finally {
    compareLoading.value = false;
  }
}

async function loadMoreCompare() {
  if (compareLoadingMore.value || compareList.value.length >= compareTotal.value) return;
  compareLoadingMore.value = true;
  const nextPage = comparePage.value + 1;
  try {
    const params: Record<string, any> = {
      page: nextPage,
      size: COMPARE_PAGE_SIZE,
      category_id:
        catList.value.find((c) => c.label === catLabel.value)?.value || 0,
      sort: sortLabel.value,
    };
    if (activeCampus.value > 0) params.campus_id = activeCampus.value;
    if (activeCafe.value > 0) params.cafeteria_id = activeCafe.value;
    if (compareKeyword.value) params.keyword = compareKeyword.value;
    const res = await cafeteriaApi.compare(params);
    compareList.value.push(...res.items);
    comparePage.value = nextPage;
  } finally {
    compareLoadingMore.value = false;
  }
}

// ===== 排行 =====

async function loadRankings() {
  rankLoading.value = true;
  try {
    const params: Record<string, any> = { page: 1, size: 50 };
    if (activeCampus.value > 0) params.campus_id = activeCampus.value;
    if (activeCafe.value > 0) params.cafeteria_id = activeCafe.value;
    rankings.value = (await voteApi.getRankings(params)).rows;
  } finally {
    rankLoading.value = false;
  }
}

function rankClass(rank: number): string {
  if (rank === 1) return "gold";
  if (rank === 2) return "silver";
  if (rank === 3) return "bronze";
  return "normal";
}

// ===== 打分弹窗 =====

async function loadVoteTasks() {
  try {
    const tasks = await voteApi.getTasks();
    const pending = tasks.filter((t) => t.status !== 1);
    if (pending.length === 0) {
      voteDone.value = true;
      return;
    }
    voteDone.value = false;
    voteTaskList.value = pending;
    voteIdx.value = 0;
    voteSelected.value = -1;
  } catch (_) {}
}

async function submitOne(dotIdx: number) {
  if (submitting.value || !currentTask.value) return;
  submitting.value = true;
  try {
    const task = currentTask.value;
    const scoreLeft = dotScores[dotIdx];
    await voteApi.submit({
      tasks: [
        {
          task_id: task.id,
          score_left: scoreLeft,
          score_right: 10 - scoreLeft,
        },
      ],
    });

    if (isLast.value) {
      // 全部完成，刷新排行，弹窗自动消失（v-if 条件不再满足）
      voteDone.value = true;
      await loadRankings();
    } else {
      voteIdx.value++;
    }
  } catch (e: any) {
    uni.showToast({ title: e.message || "提交失败", icon: "none" });
  } finally {
    submitting.value = false;
  }
}

// ===== 初始化 =====

onShow(async () => {
  try {
    const binding = await http.get<{ xiaoqu?: string }>(
      "/dorm/binding",
      undefined,
      { showError: false },
    );
    if (binding?.xiaoqu) {
      const v =
        binding.xiaoqu === "OldS" ? 1 : binding.xiaoqu === "NewS" ? 2 : 0;
      if (v > 0) {
        activeCampus.value = v;
        campusLabel.value =
          campusOptions.find((o) => o.value === v)?.label || "全部校区";
      }
    }
  } catch (_) {}
  updateCafeterias();
  if (activeTab.value === "dishes") {
    await Promise.all([loadWindows(), loadDishes()]);
  } else if (activeTab.value === "compare") {
    await loadCompareCategories();
  } else {
    await Promise.all([loadRankings(), loadVoteTasks()]);
  }
});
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
.window-empty {
  padding: 40rpx 16rpx;
  text-align: center;
  font-size: 24rpx;
  color: #ccc;
}

.dish-panel {
  flex: 1;
  padding: 16rpx;
  height: 100%;
}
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
}
.price-sale {
  font-size: 32rpx;
  font-weight: 700;
  color: $terracotta;
}
.price-ori {
  display: block;
  font-size: 22rpx;
  color: #ccc;
  text-decoration: line-through;
  text-align: right;
}

.rank-scroll {
  height: 100%;
  padding: 16rpx 16rpx 260rpx;
}

.compare-panel {
  height: 100%;
  padding: 16rpx;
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
.dish-card.lowest {
  border: 2rpx solid $terracotta;
}
.price-sale.is-lowest {
  color: $terracotta;
  font-size: 34rpx;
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
.bt-icon {
  font-size: 40rpx;
}
.bt-label {
  font-size: 22rpx;
  color: #999;
  margin-top: 4rpx;
}

/* ===== 打分浮窗（常驻底部） ===== */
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
.vp-loading {
  text-align: center;
  padding: 20rpx 0;
  font-size: 24rpx;
  color: #999;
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

.placeholder-prompt {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 40rpx;
}
.prompt-main {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 20rpx;
}
.prompt-ico {
  font-size: 80rpx;
}
.prompt-txt {
  font-size: 30rpx;
  color: #999;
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

.loading-box {
  padding: 60rpx 0;
  text-align: center;
}
.loading-text {
  font-size: 26rpx;
  color: #999;
}
.empty-box {
  padding: 60rpx 0;
  text-align: center;
}
.empty-ico {
  font-size: 60rpx;
  display: block;
  margin-bottom: 16rpx;
}
.empty-txt {
  font-size: 26rpx;
  color: #999;
}
.loadmore-box { padding: 20rpx 0; text-align: center; }
.loadmore-text { font-size: 24rpx; color: #ccc; }
</style>
