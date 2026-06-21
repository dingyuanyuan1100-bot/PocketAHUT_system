<template>
  <view class="page">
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

const article = reactive<ArticleContent>({ title: '', content: '' })
const loading = ref(true)

onLoad(async (query) => {
  const url = query?.url as string
  if (!url) {
    loading.value = false
    return
  }

  try {
    const res = await newsApi.getArticle(decodeURIComponent(url))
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

    :deep(img) {
      max-width: 100%;
      height: auto;
    }

    :deep(p) {
      margin-bottom: $spacing-sm;
    }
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
