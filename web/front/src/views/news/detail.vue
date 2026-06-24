<template>
  <page-meta :page-style="themeStore.pageStyle"></page-meta>
  <view class="page" :style="themeStore.rootStyle">
    <NavBar title="新闻详情" showBack />

    <view class="loading-box" v-if="loading">
      <text class="loading-text">加载中...</text>
    </view>

    <scroll-view class="article-wrap" scroll-y v-else-if="article.content">
      <text class="article-title">{{ article.title }}</text>
      <view class="article-body">
        <rich-text :nodes="article.content"></rich-text>
      </view>
    </scroll-view>

    <view class="empty-box" v-else>
      <text class="empty-txt">暂无内容</text>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import NavBar from '@/components/business/NavBar.vue'
import { newsApi, type ArticleContent } from '@/api'
import { useThemeStore } from "@/stores/theme";


const themeStore = useThemeStore();
const article = reactive<ArticleContent>({ title: '', content: '' })
const loading = ref(true)

/** 安全解码 URL，避免对已解码字符串抛异常 */
function tryDecodeURIComponent(str: string): string {
  try {
    return decodeURIComponent(str)
  } catch {
    return str
  }
}

onLoad(async (query) => {
  const url = query?.url as string
  if (!url) {
    loading.value = false
    return
  }

  try {
    // 尝试解码，若已解码则原样传递
    const decodedUrl = tryDecodeURIComponent(url)
    const res = await newsApi.getArticle(decodedUrl)
    article.title = res.title
    article.content = res.content
  } catch {
    uni.showToast({ title: '获取文章失败', icon: 'none' })
  } finally {
    loading.value = false
  }
})
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";

.page {
  height: 100vh;
  display: flex;
  flex-direction: column;
  @include linen-texture($linen-cream);
}

.article-wrap {
  flex: 1;
  padding: $spacing-lg;
  box-sizing: border-box;

  .article-title {
    display: block;
    font-size: $font-size-lg;
    font-weight: 700;
    color: $charcoal;
    line-height: 1.5;
    margin-bottom: $spacing-lg;
    text-align: center;
  }

  .article-body {
    font-size: $font-size-base;
    color: $charcoal;
    line-height: 1.8;

    /* #ifdef H5 */
    /* H5 端 rich-text 使用 img 标签 */
    :deep(img) {
      max-width: 100%;
      height: auto;
    }
    /* #endif */

    /* #ifdef H5 */
    :deep(p) {
      margin-bottom: $spacing-sm;
    }
    /* #endif */
  }
}

.loading-box {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 60vh;

  .loading-text {
    font-size: $font-size-base;
    color: $wool-medium;
  }
}

.empty-box {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 60vh;

  .empty-txt {
    font-size: $font-size-base;
    color: $wool-medium;
  }
}
</style>
