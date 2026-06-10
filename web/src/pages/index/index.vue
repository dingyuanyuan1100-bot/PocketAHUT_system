<template>
  <view class="page">
    <!-- 顶部用户卡片 -->
    <view class="user-card" @click="goUserPage">
      <view class="card-texture"></view>
      <view class="card-content">
        <view class="avatar-wrapper">
          <image
            class="avatar"
            :src="userStore.userInfo?.avatar || '/static/default-avatar.png'"
            mode="aspectFill" />
          <view class="avatar-border"></view>
        </view>
        <view class="user-info">
          <text class="name">{{
            userStore.isLoggedIn
              ? userStore.userInfo?.username || "用户"
              : "未登录"
          }}</text>
          <text class="student-id">{{
            userStore.isLoggedIn
              ? userStore.userInfo?.student_id || "未绑定学号"
              : "点击登录账号"
          }}</text>
        </view>
        <view class="arrow-icon">
          <text>›</text>
        </view>
      </view>
    </view>

    <!-- 功能网格 -->
    <view class="section">
      <view class="section-header">
        <text class="section-title">校园服务</text>
        <view class="stitch-decoration"></view>
      </view>

      <view class="menu-grid">
        <view
          class="menu-item"
          v-for="(item, index) in menuList"
          :key="item.id"
          :style="{ animationDelay: index * 0.1 + 's' }"
          @click="navigateTo(item.path)">
          <view
            class="menu-icon-wrap"
            :style="{ backgroundColor: item.bgColor }">
            <text class="menu-icon">{{ item.icon }}</text>
            <view class="icon-stitch"></view>
          </view>
          <text class="menu-label">{{ item.label }}</text>
        </view>
      </view>
    </view>

    <!-- 快捷操作 -->
    <view class="section">
      <view class="section-header">
        <text class="section-title">快捷操作</text>
        <view class="stitch-decoration"></view>
      </view>

      <view class="quick-actions">
        <view class="action-card" @click="doDormSign">
          <view class="action-texture"></view>
          <view class="action-content">
            <view class="action-icon-wrap">
              <text class="action-icon">📍</text>
            </view>
            <view class="action-text">
              <text class="action-title">宿舍签到</text>
              <text class="action-desc">一键完成签到</text>
            </view>
          </view>
          <view class="action-tag">
            <text>GO</text>
          </view>
        </view>

        <view
          class="action-card"
          @click="navigateTo('/pages/electricity/index')">
          <view class="action-texture"></view>
          <view class="action-content">
            <view class="action-icon-wrap">
              <text class="action-icon">⚡</text>
            </view>
            <view class="action-text">
              <text class="action-title">电费查询</text>
              <text class="action-desc">查看剩余电量</text>
            </view>
          </view>
          <view class="action-tag action-tag-indigo">
            <text>查询</text>
          </view>
        </view>
      </view>
    </view>

    <!-- 今日课表 -->
    <view class="section" v-if="userStore.isLoggedIn">
      <view class="section-header">
        <text class="section-title">今日课表</text>
        <view class="stitch-decoration"></view>
        <text class="section-more" @click="navigateTo('/pages/jwxt/course')">查看全部 ›</text>
      </view>

      <!-- 加载中 -->
      <view class="schedule-loading" v-if="scheduleLoading">
        <text>加载中...</text>
      </view>

      <!-- 无课 -->
      <view class="schedule-empty" v-else-if="todayCourses.length === 0">
        <text class="empty-icon">🎉</text>
        <text class="empty-text">今天没课，享受自由时光吧！</text>
      </view>

      <!-- 课表列表 -->
      <view class="schedule-list" v-else>
        <view
          class="schedule-item"
          v-for="(course, index) in todayCourses"
          :key="index">
          <!-- 左侧时间轴 -->
          <view class="time-axis">
            <text class="time-label">{{ sectionTime[course.section] || course.section }}</text>
            <view class="time-dot"></view>
            <view class="time-line" v-if="index < todayCourses.length - 1"></view>
          </view>

          <!-- 右侧课程卡片（配色由 .schedule-item:nth-child 控制） -->
          <view class="course-card">
            <view class="card-stitch-left"></view>
            <view class="card-stitch-right"></view>
            <text class="course-name">{{ course.course_name }}</text>
            <text class="course-room">{{ course.class_room }}</text>
          </view>
        </view>
      </view>
    </view>

    <!-- 公告区域 -->
    <view class="notice-section">
      <view class="notice-content">
        <text class="notice-icon">📢</text>
        <text class="notice-text">欢迎使用校园服务小程序，祝您学习愉快！</text>
      </view>
    </view>
  </view>
  <TabBar />
</template>

<script setup lang="ts">
import { ref } from "vue";
import { onShow } from "@dcloudio/uni-app";
import { useUserStore } from "@/stores/user";
import { dormApi, jwxtApi } from "@/api";
import type { JwxtCourseItem } from "@/api/types";
import TabBar from "@/components/TabBar.vue";

const userStore = useUserStore();

// 节次 -> 时间映射
const sectionTime: Record<string, string> = {
  "第1,2节": "8:00",
  "第3,4节": "10:00",
  "第5,6节": "14:30",
  "第7,8节": "16:30",
  "第9,10,11节": "19:00",
};

const todayCourses = ref<JwxtCourseItem[]>([]);
const scheduleLoading = ref(false);

// 获取今日课表
async function fetchTodaySchedule() {
  if (!userStore.isLoggedIn) return;

  scheduleLoading.value = true;
  try {
    const today = new Date();
    const rq = `${today.getFullYear()}-${String(today.getMonth() + 1).padStart(2, "0")}-${String(today.getDate()).padStart(2, "0")}`;
    const courses = await jwxtApi.getDaily(rq);
    todayCourses.value = courses;
  } catch (e) {
    console.log("获取课表失败", e);
  } finally {
    scheduleLoading.value = false;
  }
}

const menuList = [
  {
    id: 1,
    label: "课程表",
    icon: "📚",
    bgColor: "#FDF2E9",
    path: "/pages/jwxt/course",
  },
  {
    id: 2,
    label: "成绩查询",
    icon: "📋",
    bgColor: "#EDF4E5",
    path: "/pages/jwxt/grades",
  },
  {
    id: 3,
    label: "考试安排",
    icon: "📝",
    bgColor: "#EBF0F5",
    path: "/pages/jwxt/exam",
  },
  {
    id: 4,
    label: "宿舍签到",
    icon: "🏠",
    bgColor: "#F5EBEB",
    path: "/pages/dorm/index",
  },
];

onShow(async () => {
  await userStore.init();
  fetchTodaySchedule();
});

function navigateTo(path: string) {
  if (!userStore.isLoggedIn) {
    uni.showToast({ title: "请先登录", icon: "none" });
    setTimeout(() => {
      uni.navigateTo({ url: "/pages/login/index" });
    }, 1000);
    return;
  }
  uni.navigateTo({ url: path });
}

function goUserPage() {
  if (userStore.isLoggedIn) {
    uni.reLaunch({ url: "/pages/user/index" });
  } else {
    uni.navigateTo({ url: "/pages/login/index" });
  }
}

async function doDormSign() {
  if (!userStore.isLoggedIn) {
    uni.showToast({ title: "请先登录", icon: "none" });
    return;
  }

  uni.showLoading({ title: "签到中..." });
  try {
    await dormApi.sign();
    uni.showToast({ title: "签到成功", icon: "success" });
  } catch (error) {
    // 错误已处理
  } finally {
    uni.hideLoading();
  }
}
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";
.page {
  min-height: 100vh;
  @include linen-texture($linen-cream);
  padding: $spacing-md;
  padding-top: calc(env(safe-area-inset-top) + 20px);
  padding-bottom: calc(180rpx + env(safe-area-inset-bottom));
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
.menu-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: $spacing-sm;

  .menu-item {
    display: flex;
    flex-direction: column;
    align-items: center;
    padding: $spacing-md 0;
    @include fabric-card;
    cursor: pointer;
    transition: all $transition-base;

    &:active {
      transform: scale(0.96);
      box-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.08);
    }

    .menu-icon-wrap {
      width: 96rpx;
      height: 96rpx;
      border-radius: 24rpx;
      display: flex;
      align-items: center;
      justify-content: center;
      margin-bottom: $spacing-sm;
      position: relative;

      .menu-icon {
        font-size: 44rpx;
      }

      .icon-stitch {
        position: absolute;
        top: 8rpx;
        left: 8rpx;
        right: 8rpx;
        bottom: 8rpx;
        border: 2rpx dashed rgba(0, 0, 0, 0.06);
        border-radius: 18rpx;
      }
    }

    .menu-label {
      font-size: $font-size-sm;
      color: $charcoal;
      font-weight: 500;
    }
  }
}

/* 快捷操作 */
.quick-actions {
  display: flex;
  gap: $spacing-md;

  .action-card {
    flex: 1;
    @include fabric-card;
    padding: $spacing-md;
    position: relative;
    overflow: hidden;
    cursor: pointer;
    transition: all $transition-base;

    &:active {
      transform: translateY(4rpx);
    }

    .action-texture {
      position: absolute;
      top: 0;
      left: 0;
      right: 0;
      height: 8rpx;
      @include canvas-texture($terracotta);
      opacity: 0.8;
    }

    &:nth-child(2) .action-texture {
      @include canvas-texture($indigo);
    }

    .action-content {
      display: flex;
      align-items: center;

      .action-icon-wrap {
        width: 72rpx;
        height: 72rpx;
        @include linen-texture($linen-beige);
        border-radius: 50%;
        display: flex;
        align-items: center;
        justify-content: center;
        margin-right: $spacing-sm;
        border: 2rpx solid $linen-sand;

        .action-icon {
          font-size: 36rpx;
        }
      }

      .action-text {
        flex: 1;

        .action-title {
          display: block;
          font-size: $font-size-base;
          font-weight: 600;
          color: $charcoal;
          margin-bottom: 4rpx;
        }

        .action-desc {
          font-size: $font-size-xs;
          color: $wool-medium;
        }
      }
    }

    .action-tag {
      position: absolute;
      top: $spacing-md;
      right: $spacing-md;
      @include fabric-tag($terracotta, $linen-white);
      padding: 4rpx 16rpx;
      font-size: $font-size-xs;

      &.action-tag-indigo {
        @include fabric-tag($indigo, $linen-white);
      }

      text {
        font-size: $font-size-xs;
      }
    }
  }
}

/* 课表区域 */
.section-more {
  font-size: $font-size-xs;
  color: $wool-medium;
  cursor: pointer;
  flex-shrink: 0;
  padding: 8rpx 16rpx;
  border-radius: 100rpx;
  transition: all $transition-fast;

  &:active {
    background: $linen-beige;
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
    box-shadow:
      0 2rpx 8rpx rgba(0, 0, 0, 0.05);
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
.schedule-item:nth-child(6n+1) .time-dot {
  background: $terracotta-light;
}
.schedule-item:nth-child(6n+1) .course-card {
  background: linear-gradient(135deg, #FDF5F0 0%, $linen-white 100%);
  .course-name { color: $terracotta-dark; }
  .course-room { color: $terracotta-light; }
}

.schedule-item:nth-child(6n+2) .time-dot {
  background: $indigo-light;
}
.schedule-item:nth-child(6n+2) .course-card {
  background: linear-gradient(135deg, #F0F5F5 0%, $linen-white 100%);
  .course-name { color: $indigo; }
  .course-room { color: $indigo-light; }
}

.schedule-item:nth-child(6n+3) .time-dot {
  background: $sage;
}
.schedule-item:nth-child(6n+3) .course-card {
  background: linear-gradient(135deg, #F0F5ED 0%, $linen-white 100%);
  .course-name { color: darken($sage, 10%); }
  .course-room { color: $sage-light; }
}

.schedule-item:nth-child(6n+4) .time-dot {
  background: $error;
}
.schedule-item:nth-child(6n+4) .course-card {
  background: linear-gradient(135deg, #F5EDF0 0%, $linen-white 100%);
  .course-name { color: darken($error, 10%); }
  .course-room { color: lighten($error, 10%); }
}

.schedule-item:nth-child(6n+5) .time-dot {
  background: $warning;
}
.schedule-item:nth-child(6n+5) .course-card {
  background: linear-gradient(135deg, #F5F0E8 0%, $linen-white 100%);
  .course-name { color: darken($warning, 15%); }
  .course-room { color: lighten($warning, 5%); }
}

.schedule-item:nth-child(6n+6) .time-dot {
  background: #7D8DA8;
}
.schedule-item:nth-child(6n+6) .course-card {
  background: linear-gradient(135deg, #EEF0F5 0%, $linen-white 100%);
  .course-name { color: darken(#7D8DA8, 15%); }
  .course-room { color: #7D8DA8; }
}

/* 公告区域 */
.notice-section {
  @include canvas-texture($linen-beige);
  border-radius: 16rpx;
  padding: $spacing-md;
  @include soft-shadow(4rpx, 16rpx, 0.06);
  border: 1rpx solid $linen-sand;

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
</style>
