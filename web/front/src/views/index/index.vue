<template>
  <page-meta :page-style="themeStore.pageStyle"></page-meta>
  <view
    class="page"
    :style="[themeStore.rootStyle, { paddingTop: statusBarHeight + 'px' }]">
    <!-- 顶部标题栏 -->
    <view class="header-title">
      <text class="header-title-text">校园服务</text>
    </view>
    <!-- 主功能卡片（长条形） -->
    <view class="feature-cards">
      <view
        class="feature-card card-blue"
        @click="navigateTo('/views/jwxt/course')">
        <view class="card-icon-wrap">
          <view class="card-icon lucide-icon">{{
            LUCIDE_UNICODE["icon-notebook-text"]
          }}</view>
        </view>
        <view class="card-info">
          <text class="card-title">课程表</text>
          <text class="card-desc">查看每日课表</text>
        </view>
      </view>
      <view
        class="feature-card card-orange"
        @click="navigateTo('/views/electricity/index')">
        <view class="card-icon-wrap">
          <view class="card-icon lucide-icon">{{
            LUCIDE_UNICODE["icon-zap"]
          }}</view>
        </view>
        <view class="card-info">
          <text class="card-title">电费查询</text>
          <text class="card-desc">宿舍剩余电量</text>
        </view>
      </view>
    </view>

    <!-- 功能网格 -->
    <view class="grid-items">
      <view
        class="grid-item"
        v-for="item in menuList"
        :key="item.id"
        @click="navigateTo(item.path)">
        <view class="grid-icon-wrap">
          <view class="grid-icon lucide-icon" :style="{ color: item.color }">{{
            LUCIDE_UNICODE[item.icon]
          }}</view>
        </view>
        <text class="grid-label">{{ item.label }}</text>
      </view>
    </view>

    <!-- 课表/考试卡片 -->
    <view class="section schedule-tab-section" v-if="userStore.isLoggedIn">
      <!-- 标签栏 -->
      <view class="section-tabs">
        <view
          class="tab-item"
          :class="{ active: activeTab === 'today' }"
          @click="switchTab('today')">
          <text class="tab-text">今日课表</text>
        </view>
        <view
          class="tab-item"
          :class="{ active: activeTab === 'tomorrow' }"
          @click="switchTab('tomorrow')">
          <text class="tab-text">明日课表</text>
        </view>
        <view
          class="tab-item"
          :class="{ active: activeTab === 'exam' }"
          @click="switchTab('exam')">
          <text class="tab-text">最近考试</text>
        </view>
        <view class="tab-stitch"></view>
      </view>

      <!-- 课表内容 -->
      <view v-if="activeTab !== 'exam'">
        <view class="schedule-loading" v-if="scheduleLoading">
          <text>加载中...</text>
        </view>

        <view class="schedule-empty" v-else-if="todayCourses.length === 0">
          <text class="empty-icon icon icon-party-popper"></text>
          <text class="empty-text">
            {{
              activeTab === "today"
                ? "今天没课，享受自由时光吧！"
                : "明天没课～"
            }}
          </text>
        </view>

        <view class="schedule-list" v-else>
          <view
            class="schedule-item fade-in-item"
            v-for="(course, index) in todayCourses"
            :key="index"
            :style="{ animationDelay: (index % 8) * 0.06 + 's' }">
            <view class="time-axis">
              <text class="time-label">{{
                sectionTime[course.section] || course.section
              }}</text>
              <view class="time-dot"></view>
              <view
                class="time-line"
                v-if="index < todayCourses.length - 1"></view>
            </view>
            <view class="course-card">
              <view class="card-stitch-left"></view>
              <view class="card-stitch-right"></view>
              <text class="course-name">{{ course.course_name }}</text>
              <text class="course-room">{{ course.class_room }}</text>
            </view>
          </view>
        </view>
      </view>

      <!-- 考试内容 -->
      <view v-else>
        <view class="schedule-loading" v-if="examLoading">
          <text>加载中...</text>
        </view>

        <view class="schedule-empty" v-else-if="examList.length === 0">
          <text class="empty-icon icon icon-check-circle"></text>
          <text class="empty-text">暂无考试安排</text>
        </view>

        <view class="schedule-list" v-else>
          <view
            class="schedule-item fade-in-item"
            v-for="(exam, index) in examList"
            :key="index"
            :style="{ animationDelay: (index % 8) * 0.06 + 's' }">
            <view class="time-axis">
              <text class="time-label exam-day">{{
                examDaysUntil(exam.exam_time)
              }}</text>
              <view class="time-dot"></view>
              <view class="time-line" v-if="index < examList.length - 1"></view>
            </view>
            <view class="course-card">
              <view class="card-stitch-left"></view>
              <view class="card-stitch-right"></view>
              <text class="course-name"
                >{{ exam.course_name
                }}<text class="course-date">
                  · {{ examDate(exam.exam_time) }}</text
                ></text
              >
              <text class="course-room"
                >{{ examTimeRange(exam.exam_time) }} · {{ exam.exam_room }} ·
                座位{{ exam.seat_num }}</text
              >
            </view>
          </view>
        </view>
      </view>
    </view>
  </view>

  <!-- 通知弹窗 -->
  <view class="notification-overlay" v-if="showNotification" @click="ignoreNotification">
    <view class="notification-modal" @click.stop>
      <!-- 标题 -->
      <view class="notification-title-wrap">
        <text class="notification-title">{{ latestNotification?.title }}</text>
      </view>

      <!-- 正文 -->
      <view class="notification-body">
        <text class="notification-content">{{ latestNotification?.content }}</text>
      </view>

      <!-- 操作栏 -->
      <view class="notification-actions">
        <view class="notification-btn notification-btn-ghost" @click="ignoreNotification">忽略</view>
        <view class="notification-btn notification-btn-primary" @click="readNotification">已阅</view>
      </view>
    </view>
  </view>

  <TabBar current="home" />
</template>

<script setup lang="ts">
import { ref } from "vue";
import { onShow, onPullDownRefresh, onUnload } from "@dcloudio/uni-app";
import { useUserStore } from "@/stores/user";
import { ROUTES, COLORS } from "@/constants";
import { usePageRoute } from "@/composables/usePageRoute";
import { useSchedule } from "@/composables/useSchedule";
import { useStatusBar } from "@/composables/useStatusBar";
import { SECTION_TIME } from "@/constants";
import { getCurrentSemester } from "@/utils/semester";
import TabBar from "@/components/business/TabBar.vue";
import { useThemeStore } from "@/stores/theme";
import { notificationApi } from "@/api";
import type { LatestNotification } from "@/api/notification";

const { statusBarHeight } = useStatusBar();
usePageRoute(ROUTES.HOME);

// 定时器句柄，页面卸载时清理
let navigateTimer: ReturnType<typeof setTimeout> | null = null;
onUnload(() => {
  if (navigateTimer) clearTimeout(navigateTimer);
});

const userStore = useUserStore();
const themeStore = useThemeStore();
const {
  courses: todayCourses,
  loading: scheduleLoading,
  exams: examList,
  examLoading,
  fetchByDate,
  fetchExams,
} = useSchedule();
const sectionTime = SECTION_TIME;

// 标签切换
const activeTab = ref<"today" | "tomorrow" | "exam">("today");

function formatDate(d: Date): string {
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
}

function currentSemester(): string {
  return getCurrentSemester().current;
}

function parseExamDateTime(
  t: string,
): { date: Date; dateStr: string; startTime: string; endTime: string } | null {
  const m = t.match(
    /(\d{4})-(\d{2})-(\d{2}) (\d{2}):(\d{2})[~-](\d{2}):(\d{2})/,
  );
  if (!m) return null;
  const date = new Date(+m[1], +m[2] - 1, +m[3]);
  return {
    date,
    dateStr: `${m[2]}-${m[3]}`,
    startTime: `${m[4]}:${m[5]}`,
    endTime: `${m[6]}:${m[7]}`,
  };
}

function switchTab(tab: "today" | "tomorrow" | "exam") {
  activeTab.value = tab;
  if (tab === "today") {
    fetchByDate(formatDate(new Date()));
  } else if (tab === "tomorrow") {
    const d = new Date();
    d.setDate(d.getDate() + 1);
    fetchByDate(formatDate(d));
  } else {
    fetchExams(currentSemester());
  }
}

function examDaysUntil(t: string): string {
  const p = parseExamDateTime(t);
  if (!p) return t;
  const now = new Date();
  const diff = Math.ceil(
    (p.date.getTime() -
      new Date(now.getFullYear(), now.getMonth(), now.getDate()).getTime()) /
      86400000,
  );
  if (diff === 0) return "今天";
  if (diff === 1) return "明天";
  if (diff === -1) return "昨天";
  if (diff > 0) return `${diff}天后`;
  return `${Math.abs(diff)}天前`;
}

function examDate(t: string): string {
  const p = parseExamDateTime(t);
  return p ? p.dateStr : t;
}

function examTimeRange(t: string): string {
  const p = parseExamDateTime(t);
  return p ? `${p.startTime}-${p.endTime}` : t;
}

// 通知弹窗
const showNotification = ref(false);
const latestNotification = ref<LatestNotification | null>(null);

const NOTIFICATION_CACHE_KEY = 'notification_cache';    // 缓存 { id, title, content, created_at }
const NOTIFICATION_TS_KEY = 'notification_timestamp';    // 最新通知时间戳
const READ_NOTIFICATION_KEY = 'read_notification_id';    // 已读 ID

async function checkNotification() {
  try {
    // 带上本地时间戳请求，仅当有新通知时才返回数据
    const ts = uni.getStorageSync(NOTIFICATION_TS_KEY) as string | '';
    const n = await notificationApi.getLatest(ts || undefined);

    if (n) {
      // 有新通知 → 缓存 + 更新戳
      uni.setStorageSync(NOTIFICATION_CACHE_KEY, n);
      uni.setStorageSync(NOTIFICATION_TS_KEY, n.created_at);

      const readId = uni.getStorageSync(READ_NOTIFICATION_KEY);
      if (readId === n.id) return;

      latestNotification.value = n;
      showNotification.value = true;
    } else {
      // 无新通知 → 读本地缓存
      const cached = uni.getStorageSync(NOTIFICATION_CACHE_KEY) as LatestNotification | null;
      if (!cached) return;

      const readId = uni.getStorageSync(READ_NOTIFICATION_KEY);
      if (readId === cached.id) return;

      latestNotification.value = cached;
      showNotification.value = true;
    }
  } catch {
    // 静默失败，不影响首页加载
  }
}

function ignoreNotification() {
  showNotification.value = false;
}

function readNotification() {
  if (latestNotification.value) {
    uni.setStorageSync(READ_NOTIFICATION_KEY, latestNotification.value.id);
  }
  showNotification.value = false;
}

onShow(() => {
  // 用户信息已在 App.vue 中非阻塞初始化，无需再 await
  // 直接加载课表（缓存优先）
  switchTab(activeTab.value);
  // 非阻塞检查最新通知
  checkNotification();
});

// 下拉刷新
onPullDownRefresh(() => {
  switchTab(activeTab.value);
  uni.stopPullDownRefresh();
});

const LUCIDE_UNICODE: Record<string, string> = {
  "icon-notebook-text": "\ue598",
  "icon-zap": "\ue1b4",
  "icon-bell": "\ue05d",
  "icon-bar-chart-3": "\ue2a3",
  "icon-calendar-check": "\ue2b7",
  "icon-clipboard-check": "\ue219",
  "icon-washing-machine": "\ue590",
  "icon-school": "\ue3e3",
  "icon-newspaper": "\ue348",
  "icon-fork-knife-crossed": "\ue2f7",
};

const menuList = [
  {
    id: 1,
    label: "成绩查询",
    icon: "icon-bar-chart-3",
    color: COLORS.SAGE,
    path: ROUTES.JWXT_GRADES,
  },
  {
    id: 2,
    label: "考试安排",
    icon: "icon-calendar-check",
    color: COLORS.INDIGO_LIGHT,
    path: ROUTES.JWXT_EXAM,
  },
  {
    id: 3,
    label: "宿舍签到",
    icon: "icon-clipboard-check",
    color: COLORS.TERRACOTTA,
    path: ROUTES.DORM_HOME,
  },
  {
    id: 4,
    label: "洗衣机查询",
    icon: "icon-washing-machine",
    color: COLORS.INDIGO_LIGHT,
    path: ROUTES.LAUNDRY_HOME,
  },
  {
    id: 5,
    label: "空教室查询",
    icon: "icon-school",
    color: COLORS.SAGE,
    path: ROUTES.CLASSROOM_HOME,
  },
  {
    id: 6,
    label: "校园新闻",
    icon: "icon-newspaper",
    color: COLORS.INDIGO,
    path: ROUTES.NEWS_HOME,
  },
  {
    id: 8,
    label: "食堂查询",
    icon: "icon-fork-knife-crossed",
    color: COLORS.SAGE,
    path: ROUTES.CAFETERIA_DISHES,
  },
];

function navigateTo(path: string) {
  if (!userStore.isLoggedIn) {
    uni.showToast({ title: "请先登录", icon: "none" });
    navigateTimer = setTimeout(() => {
      uni.navigateTo({ url: ROUTES.LOGIN });
    }, 1000);
    return;
  }
  uni.navigateTo({ url: path });
}
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";
.page {
  min-height: 100vh;
  @include linen-texture($linen-cream);
  padding: 0 32rpx;
  /* env(safe-area-inset-bottom) 在桌面 H5 浏览器中不可用，需提供独立 fallback */
  padding-bottom: 180rpx;
  padding-bottom: calc(180rpx + env(safe-area-inset-bottom));
}

/* 顶部标题 */
.header-title {
  position: sticky;
  top: 0;
  z-index: 50;
  display: flex;
  align-items: center;
  height: 88rpx;
  padding: 0 32rpx;
  margin-bottom: $spacing-sm;
  @include linen-texture($linen-cream);

  .header-title-text {
    font-size: $font-size-xl;
    font-weight: 700;
    color: $charcoal;
    letter-spacing: 2rpx;
  }
}

/* 用户卡片 */
.user-card {
  @include fabric-card;
  padding: 0;
  overflow: hidden;
  position: relative;
  margin-bottom: $spacing-lg;

  .card-texture {
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    height: 180rpx;
    @include canvas-texture($terracotta);
    opacity: 0.9;
  }

  .card-content {
    position: relative;
    z-index: 1;
    display: flex;
    align-items: center;
    padding: $spacing-lg;
    padding-top: 80rpx;
  }

  .avatar-wrapper {
    position: relative;
    margin-right: $spacing-md;

    .avatar {
      width: 120rpx;
      height: 120rpx;
      border-radius: 50%;
      background: $linen-beige;
      border: 4rpx solid $linen-white;
      box-shadow: 0 8rpx 24rpx rgba(0, 0, 0, 0.15);
    }

    .avatar-border {
      position: absolute;
      top: -6rpx;
      left: -6rpx;
      right: -6rpx;
      bottom: -6rpx;
      border: 2rpx dashed rgba(255, 255, 255, 0.5);
      border-radius: 50%;
    }
  }

  .user-info {
    flex: 1;

    .name {
      display: block;
      font-size: $font-size-lg;
      font-weight: 700;
      color: $charcoal;
      margin-bottom: $spacing-xs;
    }

    .student-id {
      font-size: $font-size-sm;
      color: $wool-medium;
    }
  }

  .arrow-icon {
    width: 48rpx;
    height: 48rpx;
    @include linen-texture($linen-beige);
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;

    text {
      font-size: 32rpx;
      color: $wool-medium;
    }
  }
}

/* 区块 */
.section {
  margin-bottom: $spacing-lg;

  .section-header {
    margin-bottom: $spacing-md;
    display: flex;
    align-items: center;
    gap: $spacing-sm;

    .section-title {
      font-size: $font-size-md;
      font-weight: 700;
      color: $charcoal;
      padding-left: 0;

      &::before {
        display: none;
      }
    }

    .stitch-decoration {
      flex: 1;
      height: 2rpx;
      background: linear-gradient(90deg, $wool-light 0%, transparent 100%);
    }
  }
}

/* 功能网格 */
.feature-cards {
  display: flex;
  gap: 20rpx;
  margin-bottom: 36rpx;

  .feature-card {
    flex: 1;
    display: flex;
    align-items: center;
    padding: 22rpx 24rpx;
    border-radius: 18rpx;
    cursor: pointer;
    transition:
      transform 0.25s ease,
      box-shadow 0.25s ease;
    @include soft-shadow(6rpx, 18rpx, 0.06);
    border: 1rpx solid $linen-sand;
    position: relative;

    &::before {
      content: "";
      position: absolute;
      top: 8rpx;
      left: 10rpx;
      right: 10rpx;
      bottom: 8rpx;
      border: 1rpx dashed rgba(0, 0, 0, 0.04);
      border-radius: 12rpx;
      pointer-events: none;
    }

    &:active {
      transform: translateY(3rpx);
      box-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.06);
    }

    .card-icon-wrap {
      width: 64rpx;
      height: 64rpx;
      border-radius: 14rpx;
      display: flex;
      align-items: center;
      justify-content: center;
      margin-right: 16rpx;
      flex-shrink: 0;
      border: 1rpx solid rgba(0, 0, 0, 0.04);

      .card-icon {
        font-size: 38rpx;
      }
    }

    .card-info {
      flex: 1;
      min-width: 0;
    }

    .card-title {
      display: block;
      font-size: $font-size-base;
      font-weight: 700;
      margin-bottom: 4rpx;
    }

    .card-desc {
      display: block;
      font-size: 20rpx;
    }
  }

  .card-blue {
    @include linen-texture($linen-beige);
    background-color: #{"rgba(var(--indigo-rgb, 91, 107, 140), 0.05)"};

    .card-icon-wrap {
      background: #{"rgba(var(--indigo-rgb, 91, 107, 140), 0.1)"};
    }
    .card-title {
      color: $indigo;
    }
    .card-desc {
      color: $indigo-light;
    }
  }

  .card-orange {
    @include linen-texture($linen-beige);
    background-color: #{"rgba(var(--terracotta-rgb, 196, 120, 90), 0.08)"};

    .card-icon-wrap {
      background: #{"rgba(var(--terracotta-rgb, 196, 120, 90), 0.12)"};
    }
    .card-title {
      color: $terracotta-dark;
    }
    .card-desc {
      color: $terracotta-light;
    }
  }
}

/* 功能网格 */
.grid-items {
  @include fabric-card;
  display: flex;
  flex-wrap: wrap;
  padding: 24rpx 8rpx;
  margin-bottom: $spacing-lg;
  position: relative;

  &::before {
    content: "";
    position: absolute;
    top: 12rpx;
    left: 14rpx;
    right: 14rpx;
    bottom: 12rpx;
    border: 1rpx dashed rgba(0, 0, 0, 0.04);
    border-radius: 14rpx;
    pointer-events: none;
  }

  .grid-item {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 12rpx;
    padding: 16rpx 0;
    cursor: pointer;
    transition:
      transform 0.2s ease,
      opacity 0.2s ease;
    position: relative;
    z-index: 1;
    width: 25%;
    box-sizing: border-box;

    &:active {
      opacity: 0.7;
    }

    .grid-icon-wrap {
      width: 80rpx;
      height: 80rpx;
      border-radius: 50%;
      display: flex;
      align-items: center;
      justify-content: center;
      background: $linen-beige;
      transition: transform 0.2s ease;
      border: 2rpx solid $linen-sand;
      overflow: hidden;
      flex-shrink: 0;

      .grid-icon {
        font-size: 38rpx;
        line-height: 1;
        text-align: center;
        display: flex;
        align-items: center;
        justify-content: center;
      }
    }

    &:active .grid-icon-wrap {
      background: $linen-sand;
      transform: scale(0.92);
    }

    .grid-label {
      font-size: $font-size-xs;
      color: $wool-dark;
      font-weight: 500;
      letter-spacing: 1rpx;
    }
  }
}

/* 课表区域 */
/* 标签栏 */
.section-tabs {
  display: flex;
  gap: 0;
  position: relative;
  margin-bottom: $spacing-md;
  border-bottom: 2rpx solid $wool-light;

  .tab-item {
    flex: 1;
    text-align: center;
    padding: 20rpx 0 16rpx;
    position: relative;
    cursor: pointer;
    transition: all $transition-fast;

    .tab-text {
      font-size: $font-size-sm;
      font-weight: 500;
      color: $wool-medium;
      transition: all $transition-fast;
      letter-spacing: 1rpx;
    }

    &.active {
      .tab-text {
        font-weight: 700;
        color: $charcoal;
      }

      &::after {
        content: "";
        position: absolute;
        bottom: -2rpx;
        left: 20%;
        right: 20%;
        height: 4rpx;
        background: $terracotta;
        border-radius: 2rpx;
      }
    }
  }

  .tab-stitch {
    display: none;
  }
}

.schedule-loading,
.schedule-empty {
  @include fabric-card;
  padding: $spacing-lg 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 180rpx;

  .empty-icon {
    font-size: 56rpx;
    margin-bottom: $spacing-xs;
  }

  .empty-text {
    font-size: $font-size-sm;
    color: $wool-medium;
    letter-spacing: 1rpx;
  }
}

.schedule-list {
  padding-left: 0;
}

.schedule-item {
  display: flex;
  align-items: stretch;
  margin-bottom: $spacing-md;
  position: relative;

  &:last-child {
    margin-bottom: 0;
  }
}

/* 左侧时间轴 */
.time-axis {
  display: flex;
  flex-direction: column;
  align-items: center;
  width: 90rpx;
  flex-shrink: 0;
  padding-top: 12rpx;
  position: relative;

  .time-label {
    font-size: $font-size-xs;
    font-weight: 700;
    color: $charcoal;
    letter-spacing: 0.5rpx;
    margin-bottom: 10rpx;
    background: $linen-cream;
    padding: 0 4rpx;
    z-index: 1;
  }

  .time-dot {
    width: 18rpx;
    height: 18rpx;
    border-radius: 50%;
    flex-shrink: 0;
    z-index: 1;
    border: 3rpx solid $linen-white;
    box-shadow: 0 2rpx 6rpx rgba(0, 0, 0, 0.1);
    position: relative;

    &::after {
      content: "";
      position: absolute;
      top: 2rpx;
      left: 2rpx;
      right: 2rpx;
      bottom: 2rpx;
      border-radius: 50%;
      border: 1rpx dashed rgba(255, 255, 255, 0.4);
    }
  }

  .time-line {
    position: absolute;
    top: 72rpx;
    bottom: -$spacing-md;
    width: 2rpx;
    background: repeating-linear-gradient(
      to bottom,
      $wool-light 0rpx,
      $wool-light 6rpx,
      transparent 6rpx,
      transparent 12rpx
    );
    left: 50%;
    transform: translateX(-50%);
  }
}

/* 右侧课程卡片 */
.course-card {
  flex: 1;
  margin-left: $spacing-md;
  border-radius: 20rpx;
  padding: $spacing-md $spacing-lg;
  position: relative;
  overflow: hidden;
  border: 1rpx solid rgba(0, 0, 0, 0.04);
  box-shadow:
    0 4rpx 20rpx rgba(0, 0, 0, 0.05),
    inset 0 1rpx 0 rgba(255, 255, 255, 0.8);
  display: flex;
  flex-direction: column;
  transition: all $transition-base;

  &:active {
    transform: translateY(2rpx);
    box-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.05);
  }

  .card-stitch-left,
  .card-stitch-right {
    position: absolute;
    width: 2rpx;
    top: 20rpx;
    bottom: 20rpx;
    background: repeating-linear-gradient(
      180deg,
      transparent 0,
      transparent 10rpx,
      $wool-light 10rpx,
      $wool-light 18rpx
    );
    opacity: 0.35;
    pointer-events: none;
  }

  .card-stitch-left {
    left: 14rpx;
  }

  .card-stitch-right {
    right: 14rpx;
  }

  .course-name {
    font-size: $font-size-base;
    font-weight: 700;
    margin-bottom: 8rpx;
    position: relative;
    z-index: 1;
  }

  .course-room {
    font-size: $font-size-xs;
    line-height: 1.4;
    position: relative;
    z-index: 1;
  }
}

/* 各配色卡片 + 时间轴圆点 */
/* 所有卡片背景统一使用织布纹理，通过圆点和文字色区分课程类型 */
.schedule-item:nth-child(6n + 1) .time-dot {
  background: $terracotta-light;
}
.schedule-item:nth-child(6n + 1) .course-card {
  @include linen-texture($linen-white);
  .course-name {
    color: $terracotta-dark;
  }
  .course-room {
    color: $terracotta-light;
  }
}

.schedule-item:nth-child(6n + 2) .time-dot {
  background: $indigo-light;
}
.schedule-item:nth-child(6n + 2) .course-card {
  @include linen-texture($linen-white);
  .course-name {
    color: $indigo;
  }
  .course-room {
    color: $indigo-light;
  }
}

.schedule-item:nth-child(6n + 3) .time-dot {
  background: $sage;
}
.schedule-item:nth-child(6n + 3) .course-card {
  @include linen-texture($linen-white);
  .course-name {
    color: $sage;
  }
  .course-room {
    color: $sage-light;
  }
}

.schedule-item:nth-child(6n + 4) .time-dot {
  background: $error;
}
.schedule-item:nth-child(6n + 4) .course-card {
  @include linen-texture($linen-white);
  .course-name {
    color: $error;
  }
  .course-room {
    color: $error;
  }
}

.schedule-item:nth-child(6n + 5) .time-dot {
  background: $warning;
}
.schedule-item:nth-child(6n + 5) .course-card {
  @include linen-texture($linen-white);
  .course-name {
    color: $warning;
  }
  .course-room {
    color: $warning;
  }
}

.schedule-item:nth-child(6n + 6) .time-dot {
  background: $indigo-light;
}
.schedule-item:nth-child(6n + 6) .course-card {
  @include linen-texture($linen-white);
  .course-name {
    color: $indigo;
  }
  .course-room {
    color: $indigo-light;
  }
}

/* 公告区域 */
.notice-section {
  @include linen-texture($linen-beige);
  border-radius: 16rpx;
  padding: $spacing-md;
  @include soft-shadow(4rpx, 16rpx, 0.06);
  border: 1rpx solid $linen-sand;
  position: relative;
  margin-top: $spacing-lg;
  margin-bottom: 10px;
  &::before {
    content: "";
    position: absolute;
    top: 10rpx;
    left: 12rpx;
    right: 12rpx;
    bottom: 10rpx;
    border: 1rpx dashed rgba(0, 0, 0, 0.04);
    border-radius: 10rpx;
    pointer-events: none;
  }

  .notice-content {
    display: flex;
    align-items: center;

    .notice-icon {
      font-size: 32rpx;
      margin-right: $spacing-sm;
    }

    .notice-text {
      flex: 1;
      font-size: $font-size-sm;
      color: $wool-dark;
      line-height: 1.6;
    }
  }
}

/* ================================
   通知弹窗
   ================================ */
.notification-overlay {
  position: fixed;
  inset: 0;
  z-index: 999;
  background: rgba(0, 0, 0, 0.3);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 56rpx;
  animation: notiFadeIn 0.2s ease;
}

.notification-modal {
  width: 100%;
  max-width: 580rpx;
  background: var(--card-bg);
  border-radius: 24rpx;
  box-shadow: 0 12rpx 40rpx rgba(0, 0, 0, 0.1);
  animation: notiScaleIn 0.25s ease;
  overflow: hidden;
}

/* 标题 — 居中醒目 */
.notification-title-wrap {
  padding: 36rpx 36rpx 0;
  text-align: center;

  .notification-title {
    display: inline;
    font-size: 36rpx;
    font-weight: 700;
    color: $charcoal;
    line-height: 1.4;
    padding-bottom: 24rpx;
    border-bottom: 4rpx solid var(--terracotta);
  }
}

/* 正文 — 超出可滚动 */
.notification-body {
  padding: 28rpx 36rpx;
  max-height: 60vh;
  overflow-y: scroll;
  -webkit-overflow-scrolling: touch;

  .notification-content {
    display: block;
    font-size: 28rpx;
    color: $wool-dark;
    line-height: 1.8;
    white-space: pre-wrap;
    word-break: break-word;
  }
}

/* 操作栏 — 分隔线 + 双按钮 */
.notification-actions {
  display: flex;
  border-top: 2rpx solid var(--border-bg);

  .notification-btn {
    flex: 1;
    display: flex;
    align-items: center;
    justify-content: center;
    height: 96rpx;
    font-size: 30rpx;
    cursor: pointer;
    transition: opacity 0.15s;

    &:active {
      opacity: 0.5;
    }
  }

  .notification-btn-ghost {
    color: var(--terracotta);
    border-right: 2rpx solid var(--border-bg);
  }

  .notification-btn-primary {
    color: var(--terracotta);
    font-weight: 600;
  }
}

@keyframes notiFadeIn {
  from { opacity: 0; }
  to { opacity: 1; }
}

@keyframes notiScaleIn {
  from {
    opacity: 0;
    transform: scale(0.9);
  }
  to {
    opacity: 1;
    transform: scale(1);
  }
}
</style>
