<template>
  <page-meta :page-style="themeStore.pageStyle"></page-meta>
  <view class="page" :style="themeStore.rootStyle">
    <NavBar title="关于我们" />

    <!-- Logo 区域 -->
    <view class="logo-section">
      <view class="logo-circle">
        <image
          class="logo-img"
          src="https://s3.bmp.ovh/2026/06/17/dQaPnuYT.webp"
          mode="aspectFill"
          lazy-load
        />
        <view class="circle-stitch"></view>
      </view>
      <text class="app-name">{{ APP_META.NAME }}</text>
      <text class="app-version">v{{ APP_META.VERSION }}</text>
    </view>

    <!-- 主创的话 -->
    <view class="card-quote">
      <view class="card-stitch"></view>
      <text class="quote-mark">"</text>
      <view class="quote-body">
        <text class="quote-text"
          >告别卡顿繁杂教务系统，口袋安工大专为安工大学子打造</text
        >
        <text class="quote-text"
          >绕远路或许是最短的捷径，希望能让同学们少折腾一点，把时间花在真正重要的事情上。</text
        >
      </view>
      <view class="quote-author">—— 主创团队</view>
    </view>

    <!-- 功能列表 -->
    <view class="section">
      <view class="section-header">
        <text class="section-title">核心功能</text>
        <view class="stitch-line"></view>
      </view>
      <view class="feature-grid">
        <view class="feature-item">
          <text class="feature-icon icon icon-book-open"></text>
          <text class="feature-name">课表查询</text>
        </view>
        <view class="feature-item">
          <text class="feature-icon icon icon-bar-chart-3"></text>
          <text class="feature-name">成绩查询</text>
        </view>
        <view class="feature-item">
          <text class="feature-icon icon icon-zap"></text>
          <text class="feature-name">电费查询</text>
        </view>
        <view class="feature-item">
          <text class="feature-icon icon icon-shirt"></text>
          <text class="feature-name">洗衣查询</text>
        </view>
        <view class="feature-item">
          <text class="feature-icon icon icon-file-text"></text>
          <text class="feature-name">宿舍签到</text>
        </view>
        <view class="feature-item">
          <text class="feature-icon icon icon-calendar"></text>
          <text class="feature-name">考试安排</text>
        </view>
      </view>
    </view>

    <!-- 底部信息 -->
    <view class="footer-section">
      <view class="footer-stitch-line"></view>
      <text class="footer-meta">本应用为开源项目 · MIT License</text>
      <text class="footer-meta">反馈建议请前往「我的」页面意见反馈</text>
    </view>
  </view>
</template>

<script setup lang="ts">
import NavBar from "@/components/business/NavBar.vue";
import { APP_META, ROUTES } from "@/constants";
import { usePageRoute } from "@/composables/usePageRoute";
import { useThemeStore } from "@/stores/theme";

const themeStore = useThemeStore();
usePageRoute(ROUTES.USER_ABOUT);
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";

.page {
  min-height: 100vh;
  @include linen-texture($linen-cream);
  padding: 0;
  padding-bottom: 100rpx;
}

/* Logo 区域 */
.logo-section {
  text-align: center;
  padding: 80rpx 0 $spacing-lg;

  .logo-circle {
    width: 140rpx;
    height: 140rpx;
    border-radius: 50%;
    margin: 0 auto $spacing-lg;
    position: relative;
    overflow: hidden;

    .logo-img {
      width: 100%;
      height: 100%;
      border-radius: 50%;
    }

    .circle-stitch {
      position: absolute;
      inset: -8rpx;
      border: 2rpx dashed #{"rgba(var(--terracotta-rgb, 196, 120, 90), 0.3)"};
      border-radius: 50%;
      pointer-events: none;
    }
  }

  .app-name {
    display: block;
    font-size: 48rpx;
    font-weight: 700;
    color: $charcoal;
    margin-bottom: $spacing-xs;
  }

  .app-version {
    font-size: $font-size-sm;
    color: $wool-medium;
  }
}

/* 主创的话卡片 */
.card-quote {
  @include fabric-card;
  margin: 0 $spacing-md $spacing-lg;
  padding: $spacing-lg;
  position: relative;

  .card-stitch {
    position: absolute;
    left: 20rpx;
    top: 20rpx;
    bottom: 20rpx;
    width: 2rpx;
    background: repeating-linear-gradient(
      180deg,
      transparent 0,
      transparent 8rpx,
      $wool-light 8rpx,
      $wool-light 16rpx
    );
    opacity: 0.5;
  }

  .quote-mark {
    position: absolute;
    top: $spacing-sm;
    left: $spacing-lg;
    font-size: 64rpx;
    color: #{"rgba(var(--terracotta-rgb, 196, 120, 90), 0.2)"};
    font-weight: 700;
    line-height: 1;
    font-family: serif;
  }

  .quote-body {
    padding: $spacing-md 0 $spacing-sm;

    .quote-text {
      display: block;
      font-size: $font-size-base;
      color: $wool-medium;
      line-height: 1.8;
      text-indent: 2em;
      margin-bottom: $spacing-xs;
    }
  }

  .quote-author {
    text-align: right;
    font-size: $font-size-sm;
    color: $wool-medium;
    padding-right: $spacing-sm;
  }
}

/* 区块 */
.section {
  margin: 0 $spacing-md $spacing-lg;

  .section-header {
    display: flex;
    align-items: center;
    gap: $spacing-sm;
    margin-bottom: $spacing-sm;

    .section-title {
      font-size: $font-size-base;
      font-weight: 700;
      color: $charcoal;

      &::before {
        display: none;
      }
    }

    .stitch-line {
      flex: 1;
      height: 2rpx;
      background: linear-gradient(90deg, $wool-light 0%, transparent 100%);
    }
  }
}

/* 功能网格 */
.feature-grid {
  @include fabric-card;
  padding: $spacing-lg;
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: $spacing-md;

  .feature-item {
    text-align: center;
    padding: $spacing-sm 0;

    .feature-icon {
      display: block;
      font-size: 48rpx;
      margin-bottom: $spacing-xs;
    }

    .feature-name {
      font-size: $font-size-xs;
      color: $wool-medium;
    }
  }
}

/* 底部 */
.footer-section {
  text-align: center;
  padding: $spacing-lg 0;

  .footer-stitch-line {
    width: 80rpx;
    height: 2rpx;
    background: $wool-light;
    margin: 0 auto $spacing-md;
  }

  .footer-meta {
    display: block;
    font-size: 22rpx;
    color: $wool-light;
    line-height: 2;
  }
}
</style>
