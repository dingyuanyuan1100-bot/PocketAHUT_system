<template>
  <page-meta :page-style="themeStore.pageStyle" />
  <view
    class="page"
    :style="themeStore.rootStyle"
  >
    <NavBar title="主题设置" />

    <!-- 当前主题预览 -->
    <view class="preview-section">
      <view class="preview-card">
        <view
          class="preview-header"
          :style="{ background: themeStore.theme.preview.primary }"
        >
          <view class="preview-dot" />
          <view
            class="preview-line"
            :style="{ background: themeStore.theme.preview.accent }"
          />
        </view>
        <view class="preview-body">
          <view class="preview-row">
            <view class="preview-block primary-bg" />
            <view class="preview-block secondary-bg" />
          </view>
          <view class="preview-row">
            <view class="preview-block accent-bg" />
            <view class="preview-block light-bg" />
          </view>
        </view>
        <view
          class="preview-footer"
          :style="{ background: themeStore.theme.preview.bg }"
        >
          <text
            class="preview-footer-text"
            :style="{ color: themeStore.theme.preview.primary }"
          >
            {{ themeStore.theme.displayName }}
          </text>
        </view>
      </view>
    </view>

    <!-- 主题列表 -->
    <view class="section">
      <view class="section-header">
        <text class="section-title">
          选择色系
        </text>
        <view class="stitch-line" />
      </view>
      <view class="theme-list">
        <view
          v-for="t in themeStore.themes"
          :key="t.name"
          class="theme-item"
          :class="{ 'theme-item-active': themeStore.current === t.name }"
          @click="handleSelect(t.name)"
        >
          <!-- 主题色块 -->
          <view class="theme-colors">
            <view
              class="color-chip"
              :style="{ background: t.preview.primary }"
              title="主色"
            />
            <view
              class="color-chip"
              :style="{ background: t.preview.secondary }"
              title="辅助色"
            />
            <view
              class="color-chip"
              :style="{ background: t.preview.accent }"
              title="强调色"
            />
          </view>
          <!-- 主题信息 -->
          <view class="theme-info">
            <text class="theme-name">
              {{ t.displayName }}
            </text>
            <text class="theme-desc">
              {{ t.desc }}
            </text>
          </view>
          <!-- 选中标记 -->
          <view
            v-if="themeStore.current === t.name"
            class="theme-check"
          >
            <text class="check-icon icon icon-check" />
          </view>
        </view>
      </view>
    </view>

    <!-- 说明 -->
    <view class="section">
      <view class="section-header">
        <text class="section-title">
          说明
        </text>
        <view class="stitch-line" />
      </view>
      <view class="tips-card">
        <text class="tip-text">
          切换主题后，色系会立即应用在支持换肤的页面上。部分页面可能仍为默认色系，后续将逐步更新。
        </text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import NavBar from "@/components/business/NavBar.vue";
import { usePageRoute } from "@/composables/usePageRoute";
import { ROUTES } from "@/constants";
import { useThemeStore } from "@/stores/theme";

const themeStore = useThemeStore();
usePageRoute(ROUTES.USER_THEME);

function handleSelect(name: string) {
  if (name === themeStore.current) {return;}
  themeStore.setTheme(name);
  uni.showToast({
    title: `已切换为「${themeStore.theme.displayName}」`,
    icon: "success",
  });
}
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";

.page {
  min-height: 100vh;
  @include linen-texture($linen-cream);
  padding-bottom: 100rpx;
}

/* ===== 预览卡片 ===== */
.preview-section {
  margin: $spacing-md;
}

.preview-card {
  @include fabric-card;
  overflow: hidden;
  border-radius: 24rpx;

  .preview-header {
    height: 80rpx;
    display: flex;
    align-items: center;
    padding: 0 $spacing-md;
    gap: $spacing-sm;

    .preview-dot {
      width: 16rpx;
      height: 16rpx;
      border-radius: 50%;
      background: rgba(255, 255, 255, 0.4);
    }

    .preview-line {
      flex: 1;
      height: 12rpx;
      border-radius: 6rpx;
      opacity: 0.3;
    }
  }

  .preview-body {
    padding: $spacing-md;
    display: flex;
    flex-direction: column;
    gap: $spacing-sm;

    .preview-row {
      display: flex;
      gap: $spacing-sm;

      .preview-block {
        flex: 1;
        height: 48rpx;
        border-radius: 12rpx;

        &.primary-bg {
          background: var(--terracotta, #c4785a);
          opacity: 0.9;
        }

        &.secondary-bg {
          background: var(--sage, #8b9a7d);
          opacity: 0.9;
        }

        &.accent-bg {
          background: var(--indigo, #5b6b8c);
          opacity: 0.9;
        }

        &.light-bg {
          @include linen-texture($linen-white);
          border: 2rpx solid $linen-sand;
        }
      }
    }
  }

  .preview-footer {
    padding: $spacing-sm $spacing-md;
    text-align: center;

    .preview-footer-text {
      font-size: $font-size-sm;
      font-weight: 600;
      letter-spacing: 2rpx;
    }
  }
}

/* ===== 区块标题 ===== */
.section {
  margin: 0 $spacing-md $spacing-md;

  .section-header {
    display: flex;
    align-items: center;
    gap: $spacing-sm;
    margin-bottom: $spacing-sm;

    .section-title {
      font-size: $font-size-base;
      font-weight: 700;
      color: $charcoal;
      padding-left: 0;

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

/* ===== 主题列表 ===== */
.theme-list {
  @include fabric-card;
  overflow: hidden;
}

.theme-item {
  display: flex;
  align-items: center;
  padding: $spacing-md;
  border-bottom: 1rpx solid $linen-sand;
  transition: all $transition-fast;
  position: relative;

  &:last-child {
    border-bottom: none;
  }

  &:active {
    background: rgba(0, 0, 0, 0.02);
  }

  &.theme-item-active {
    background: rgba(0, 0, 0, 0.015);
  }

  .theme-colors {
    display: flex;
    gap: 8rpx;
    margin-right: $spacing-md;

    .color-chip {
      width: 48rpx;
      height: 48rpx;
      border-radius: 12rpx;
      box-shadow: 0 2rpx 8rpx rgba(0, 0, 0, 0.1);
      transition: transform $transition-fast;

      .theme-item-active & {
        transform: scale(1.1);
      }
    }
  }

  .theme-info {
    flex: 1;

    .theme-name {
      display: block;
      font-size: $font-size-base;
      font-weight: 600;
      color: $charcoal;
      margin-bottom: 4rpx;
    }

    .theme-desc {
      display: block;
      font-size: $font-size-xs;
      color: $wool-medium;
    }
  }

  .theme-check {
    width: 44rpx;
    height: 44rpx;
    border-radius: 50%;
    background: var(--terracotta, #c4785a);
    display: flex;
    align-items: center;
    justify-content: center;

    .check-icon {
      font-size: 24rpx;
      color: $linen-white;
      font-weight: 700;
    }
  }
}

/* ===== 说明 ===== */
.tips-card {
  @include fabric-card;
  padding: $spacing-md;

  .tip-text {
    font-size: $font-size-sm;
    color: $wool-medium;
    line-height: 1.8;
  }
}
</style>
