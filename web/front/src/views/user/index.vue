<template>
  <page-meta :page-style="themeStore.pageStyle" />
  <view
    class="page"
    :style="themeStore.rootStyle"
  >
    <!-- 用户信息卡片 -->
    <view
      class="user-header"
      @click="handleHeaderClick"
    >
      <view class="header-texture" />
      <view class="header-content">
        <view class="avatar-section">
          <view class="avatar-wrapper">
            <image
              v-if="avatarSrc"
              class="avatar"
              :src="avatarSrc"
              mode="aspectFill"
              lazy-load
            />
            <view
              v-else
              class="avatar avatar-placeholder"
            >
              <text class="placeholder-text">
                {{ (displayName || '').charAt(0).toUpperCase() }}
              </text>
            </view>
          </view>
          <view class="user-info">
            <text class="name">
              {{ displayName }}
            </text>
            <view class="user-tags">
              <view class="tag">
                <text>UID：{{ userStore.userInfo?.id }}</text>
              </view>
            </view>
          </view>
          <view class="edit-hint">
            <text class="edit-icon icon icon-pencil" />
          </view>
        </view>
      </view>
    </view>

    <!-- 设置弹窗 -->
    <UserSettingsModal
      :visible="showSettings"
      :username="usernameLocal"
      :qq="qqNumber"
      :old-pwd="oldPassword"
      :new-pwd="newPassword"
      :confirm-pwd="confirmPassword"
      :has-password="!!userStore.userInfo?.has_password"
      :saving="saving"
      @close="showSettings = false"
      @save="saveSettings"
    />

    <!-- 账号管理 -->
    <view class="section">
      <SectionHeader title="账号管理" />
      <view class="menu-list">
        <view
          class="menu-item"
          @click="navigateTo(ROUTES.USER_BIND)"
        >
          <view class="menu-icon-wrap menu-icon-terracotta">
            <text class="menu-icon icon icon-link" />
          </view>
          <view class="menu-content">
            <text class="menu-label">
              绑定账号
            </text>
            <text class="menu-desc">
              绑定教务系统、宿舍系统账号
            </text>
          </view>
          <view class="menu-arrow">
            <text>›</text>
          </view>
        </view>
        <view
          class="menu-item"
          @click="navigateTo(ROUTES.ELECTRICITY_BIND)"
        >
          <view class="menu-icon-wrap menu-icon-sage">
            <text class="menu-icon icon icon-home" />
          </view>
          <view class="menu-content">
            <text class="menu-label">
              宿舍绑定
            </text>
            <text class="menu-desc">
              绑定宿舍后可查询电费、洗衣机
            </text>
          </view>
          <view class="menu-arrow">
            <text>›</text>
          </view>
        </view>
      </view>
    </view>

    <view class="section">
      <SectionHeader title="其他" />
      <view class="menu-list">
        <view
          class="menu-item"
          @click="navigateTo(ROUTES.USER_THEME)"
        >
          <view class="menu-icon-wrap menu-icon-sage">
            <text class="menu-icon icon icon-palette" />
          </view>
          <view class="menu-content">
            <text class="menu-label">
              主题设置
            </text>
            <text class="menu-desc">
              切换界面色系，自定义外观
            </text>
          </view>
          <view class="menu-arrow">
            <text>›</text>
          </view>
        </view>
        <view
          class="menu-item"
          @click="showFeedback = true"
        >
          <view class="menu-icon-wrap menu-icon-indigo">
            <text class="menu-icon icon icon-message-circle" />
          </view>
          <view class="menu-content">
            <text class="menu-label">
              意见反馈
            </text>
            <text class="menu-desc">
              加入用户群，帮助我们做得更好
            </text>
          </view>
          <view class="menu-arrow">
            <text>›</text>
          </view>
        </view>
        <view
          class="menu-item"
          @click="navigateTo(ROUTES.USER_ABOUT)"
        >
          <view class="menu-icon-wrap menu-icon-sage">
            <text class="menu-icon icon icon-info" />
          </view>
          <view class="menu-content">
            <text class="menu-label">
              关于我们
            </text>
            <text class="menu-desc">
              版本信息与使用说明
            </text>
          </view>
          <view class="menu-arrow">
            <text>›</text>
          </view>
        </view>
      </view>
    </view>

    <FeedbackModal
      :visible="showFeedback"
      @close="showFeedback = false"
    />

    <!-- 退出登录 -->
    <view
      v-if="userStore.isLoggedIn"
      class="logout-section"
    >
      <button
        class="logout-btn"
        @click="handleLogout"
      >
        <text>退出登录</text>
      </button>
    </view>

    <!-- 底部版本信息 -->
    <view class="footer">
      <view class="footer-stitch" />
      <text class="footer-text">
        校园服务 v1.0.0
      </text>
      <text class="footer-text">
        Made with love
      </text>
    </view>
  </view>
  <TabBar current="user" />
</template>

<script setup lang="ts">
import { onShow } from '@dcloudio/uni-app'
import { ref } from 'vue'


import FeedbackModal from '@/components/business/FeedbackModal.vue'
import TabBar from '@/components/business/TabBar.vue'
import SectionHeader from '@/components/common/SectionHeader.vue'
import { usePageRoute } from '@/composables/usePageRoute'
import { useUserProfile } from '@/composables/useUserProfile'
import { ROUTES } from '@/constants'
import { useThemeStore } from '@/stores/theme'

import UserSettingsModal from './components/UserSettingsModal.vue'

const themeStore = useThemeStore()
usePageRoute(ROUTES.USER_HOME)

const {
  userStore,
  qqNumber, usernameLocal, oldPassword, newPassword, confirmPassword,
  showSettings, saving,
  avatarSrc, displayName,
  saveSettings, syncFromStore, handleLogout,
} = useUserProfile()
const showFeedback = ref(false)

function handleHeaderClick() {
  if (!userStore.isLoggedIn) {
    uni.navigateTo({ url: ROUTES.LOGIN })
  } else {
    showSettings.value = true
  }
}

function navigateTo(path: string) {
  uni.navigateTo({ url: path })
}

onShow(() => { syncFromStore() })
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";

.page {
  min-height: 100vh;
  @include linen-texture($linen-cream);
  padding-bottom: 180rpx;
  padding-bottom: calc(180rpx + env(safe-area-inset-bottom));
}

/* 用户头部 */
.user-header {
  position: relative;
  margin-bottom: $spacing-md;

  .header-texture {
    height: 240rpx;
    padding-top: 20px;
    padding-top: calc(env(safe-area-inset-top) + 20px);
    @include canvas-texture($terracotta);
    opacity: 0.9;
  }

  .header-content {
    position: relative;
    margin: -120rpx $spacing-md 0;
    @include fabric-card;
    padding: $spacing-lg;
  }

  .avatar-section {
    display: flex;
    align-items: center;

    .avatar-wrapper {
      position: relative;
      margin-right: $spacing-md;

      .avatar {
        width: 120rpx;
        height: 120rpx;
        border-radius: 50%;
        background: $linen-beige;
        border: 4rpx solid $linen-white;
        box-shadow: 0 8rpx 24rpx rgba(0, 0, 0, 0.12);
      }

      .avatar-placeholder {
        display: flex;
        align-items: center;
        justify-content: center;
        background: linear-gradient(135deg, $terracotta-light, $terracotta);

        .placeholder-text {
          font-size: 48rpx;
          font-weight: 700;
          color: $linen-white;
        }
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

      .user-tags {
        display: flex;
        flex-wrap: wrap;
        gap: $spacing-xs;

        .tag {
          @include fabric-tag($sage, $linen-white);
          padding: 6rpx 16rpx;
          text { font-size: $font-size-xs; }
        }
      }
    }
  }

  .edit-hint {
    position: absolute;
    right: 0;
    top: 50%;
    transform: translateY(-50%);
    width: 48rpx;
    height: 48rpx;
    @include linen-texture($linen-beige);
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    opacity: 0.6;
    transition: opacity $transition-fast;

    .edit-icon { font-size: 28rpx; color: $wool-medium; }
  }
}

/* 区块 */
.section {
  margin: 0 $spacing-md $spacing-md;
}

/* 菜单列表 */
.menu-list {
  @include fabric-card;
  overflow: hidden;

  .menu-item {
    display: flex;
    align-items: center;
    padding: $spacing-md;
    border-bottom: 1rpx solid $linen-sand;
    transition: all $transition-fast;

    &:last-child { border-bottom: none; }
    &:active { background: rgba(0, 0, 0, 0.02); }

    .menu-icon-wrap {
      width: 72rpx; height: 72rpx;
      border-radius: 16rpx;
      display: flex;
      align-items: center;
      justify-content: center;
      margin-right: $spacing-md;

      .menu-icon { font-size: 32rpx; }

      &.menu-icon-terracotta {
        @include linen-texture($linen-beige);
        background-color: #{'rgba(var(--terracotta-rgb, 196, 120, 90), 0.15)'};
        border: 1rpx solid #{'rgba(var(--terracotta-rgb, 196, 120, 90), 0.2)'};
      }
      &.menu-icon-sage {
        @include linen-texture($linen-beige);
        background-color: #{'rgba(var(--sage-rgb, 139, 154, 125), 0.15)'};
        border: 1rpx solid #{'rgba(var(--sage-rgb, 139, 154, 125), 0.2)'};
      }
      &.menu-icon-indigo {
        @include linen-texture($linen-beige);
        background-color: #{'rgba(var(--indigo-rgb, 91, 107, 140), 0.15)'};
        border: 1rpx solid #{'rgba(var(--indigo-rgb, 91, 107, 140), 0.2)'};
      }
    }

    .menu-content { flex: 1; }
    .menu-label { display: block; font-size: $font-size-base; font-weight: 600; color: $charcoal; margin-bottom: 4rpx; }
    .menu-desc { font-size: $font-size-xs; color: $wool-medium; }

    .menu-arrow {
      width: 40rpx; height: 40rpx;
      @include linen-texture($linen-beige);
      border-radius: 50%;
      display: flex;
      align-items: center;
      justify-content: center;
      text { font-size: 28rpx; color: $wool-medium; }
    }
  }
}

/* 退出登录 */
.logout-section { margin: $spacing-xl $spacing-md; }
.logout-btn { @include stitched-button($error, $linen-white); width: 100%; }

/* 底部 */
.footer { text-align: center; padding: $spacing-lg 0; }
.footer-stitch {
  width: 120rpx; height: 4rpx; background: $wool-light;
  margin: 0 auto $spacing-md; border-radius: 2rpx; position: relative;
  &::before, &::after { content: ''; position: absolute; top: 50%; transform: translateY(-50%); width: 12rpx; height: 12rpx; background: $wool-light; border-radius: 50%; }
  &::before { left: -6rpx; } &::after { right: -6rpx; }
}
.footer-text { display: block; font-size: $font-size-xs; color: $wool-medium; line-height: 2; }
</style>
