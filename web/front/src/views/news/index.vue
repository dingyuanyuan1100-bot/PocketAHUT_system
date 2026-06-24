<template>
  <page-meta :page-style="themeStore.pageStyle"></page-meta>
  <view class="page" :style="themeStore.rootStyle">
    <NavBar title="校园新闻" />

    <!-- Tab 切换栏 -->
    <view class="tab-bar">
      <view
        class="tab-item"
        :class="{ active: activeTab === tab.value }"
        v-for="tab in tabs"
        :key="tab.value"
        @click="switchTab(tab.value)">
        <text class="tab-label">{{ tab.label }}</text>
        <view class="tab-stitch" v-if="activeTab === tab.value"></view>
      </view>
    </view>

    <!-- 新闻列表 -->
    <view class="news-wrap">
      <view class="loading-box" v-if="loading">
        <text class="loading-text">加载中...</text>
      </view>

      <view class="empty-box" v-else-if="list.length === 0 && !loading">
        <text class="empty-ico icon icon-newspaper"></text>
        <text class="empty-txt">{{ errorMsg || '暂无新闻' }}</text>
      </view>

      <view class="news-list" v-else>
        <view
          class="news-item"
          v-for="(item, i) in list"
          :key="i"
          @click="openLink(item.url)">
          <view class="news-content">
            <text class="news-title">{{ item.title }}</text>
            <text class="news-desc" v-if="item.content">{{ item.content }}</text>
          </view>
          <text class="news-date">{{ item.date }}</text>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { onShow, onUnload } from '@dcloudio/uni-app'
import NavBar from "@/components/business/NavBar.vue";
import { useThemeStore } from "@/stores/theme";

const themeStore = useThemeStore();
import { newsApi, type NewsItem } from '@/api'

const tabs = [
  { label: '公告通知', value: 'announcement' },
  { label: '学业通知', value: 'academic' },
  { label: '学校要闻', value: 'school' },
]

const activeTab = ref('announcement')
const list = ref<NewsItem[]>([])
const loading = ref(false)
const errorMsg = ref('')

async function switchTab(value: string) {
  activeTab.value = value
  await fetchNews()
}

async function fetchNews() {
  loading.value = true
  errorMsg.value = ''
  try {
    list.value = (await newsApi.getNews(activeTab.value)) || []
  } catch (e: any) {
    errorMsg.value = e?.message || '获取失败'
    list.value = []
  } finally {
    loading.value = false
  }
}

function openLink(url: string) {
  // 避免对已有编码的 URL 二次编码，只编码查询参数部分
  const encodedUrl = encodeURIComponent(url)
  uni.navigateTo({ url: '/views/news/detail?url=' + encodedUrl })
}

onShow(() => {
  fetchNews()
})
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";

.page {
  min-height: 100vh;
  @include linen-texture($linen-cream);
  padding-bottom: $spacing-xl;
}

/* Tab 栏 */
.tab-bar {
  display: flex;
  margin: $spacing-md $spacing-md;
  @include fabric-card;
  padding: $spacing-sm;

  .tab-item {
    flex: 1;
    text-align: center;
    padding: 16rpx 0;
    position: relative;

    .tab-label {
      font-size: $font-size-sm;
      color: $wool-medium;
      font-weight: 500;
    }

    &.active .tab-label {
      color: $terracotta;
      font-weight: 600;
    }

    .tab-stitch {
      position: absolute;
      bottom: 4rpx;
      left: 50%;
      transform: translateX(-50%);
      width: 40rpx;
      height: 4rpx;
      background: $terracotta;
      border-radius: 2rpx;
    }

    &:active {
      opacity: 0.7;
    }
  }
}

/* 新闻列表 */
.news-wrap {
  margin: 0 $spacing-md;
}

.news-list {
  @include fabric-card;
  overflow: hidden;
}

.news-item {
  display: flex;
  flex-direction: column;
  padding: $spacing-md;
  border-bottom: 1rpx solid $linen-sand;
  transition: background $transition-fast;

  &:last-child {
    border-bottom: none;
  }

  &:active {
    background: rgba(0, 0, 0, 0.02);
  }

  .news-content {
    flex: 1;
    margin-bottom: $spacing-xs;
  }

  .news-title {
    display: block;
    font-size: $font-size-base;
    font-weight: 600;
    color: $charcoal;
    line-height: 1.5;
    margin-bottom: $spacing-xs;
  }

  .news-desc {
    display: block;
    font-size: $font-size-xs;
    color: $wool-medium;
    line-height: 1.4;
    margin-bottom: $spacing-xs;
  }

  .news-date {
    font-size: 20rpx;
    color: $wool-light;
    align-self: flex-end;
  }
}

.loading-box {
  padding: 80rpx 0;
  text-align: center;

  .loading-text {
    font-size: $font-size-sm;
    color: $wool-medium;
  }
}

.empty-box {
  @include fabric-card;
  padding: 60rpx 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;

  .empty-ico {
    font-size: 48rpx;
    margin-bottom: $spacing-sm;
  }

  .empty-txt {
    font-size: $font-size-base;
    color: $wool-medium;
  }
}
</style>
