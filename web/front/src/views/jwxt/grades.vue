<template>
  <page-meta :page-style="themeStore.pageStyle" />
  <view class="page" :style="themeStore.rootStyle">
    <NavBar title="成绩查询" />

    <!-- 筛选栏 -->
    <view class="filter-section">
      <view class="search-bar">
        <view class="bar-texture search-texture" />
        <view class="bar-content">
          <text class="bar-icon icon icon-search" />
          <input
            v-model="grade.courseName.value"
            class="search-input"
            placeholder="搜索课程名称"
            placeholder-class="placeholder-style"
            @confirm="grade.handleSearch()" />
          <view class="search-btn" @click="grade.handleSearch()">
            <text>查询</text>
          </view>
        </view>
      </view>

      <view class="filter-row">
        <view
          class="filter-bar half"
          @click="grade.showSemesterPicker.value = true">
          <view class="bar-content">
            <text class="bar-icon icon icon-calendar" />
            <text class="bar-value">
              {{ grade.currentSemesterName.value }}
            </text>
            <text class="bar-arrow"> › </text>
          </view>
        </view>
        <view
          class="filter-bar half"
          @click="grade.showTypePicker.value = true">
          <view class="bar-content">
            <text class="bar-icon icon icon-book-open" />
            <text class="bar-value">
              {{ grade.currentTypeName.value }}
            </text>
            <text class="bar-arrow"> › </text>
          </view>
        </view>
      </view>
    </view>

    <!-- 成绩列表 -->
    <view v-if="grade.gradeList.value.length > 0" class="grade-list">
      <view
        v-for="(item, index) in grade.gradeList.value"
        :key="item.serial_number ?? index"
        class="grade-card fade-in-item"
        :style="{ animationDelay: (index % 10) * 0.06 + 's' }"
        @click="grade.showDetail(item)">
        <view
          class="score-section"
          :class="'level-' + grade.getScoreLevel(grade.displayScore(item))">
          <text class="score-num">
            {{ grade.displayScore(item) }}
          </text>
          <text class="score-label">
            {{ grade.getScoreLabel(grade.displayScore(item)) }}
          </text>
        </view>
        <view class="info-section">
          <text class="course-name">
            {{ item.course_name }}
          </text>
          <view class="meta-row">
            <text class="meta-item">
              {{ item.course_nature }}
            </text>
            <text class="meta-dot"> · </text>
            <text class="meta-item"> 学分 {{ item.credit }} </text>
            <text class="meta-dot"> · </text>
            <text class="meta-item"> 绩点 {{ item.gpa }} </text>
          </view>
        </view>
        <view class="card-stitch" />
      </view>
    </view>

    <LoadingSpinner
      v-else-if="grade.loading.value"
      size="md"
      text="加载中..." />

    <EmptyState
      v-else
      icon="icon icon-clipboard-list"
      title="暂无成绩数据"
    />

    <PickerModal
      :visible="grade.showSemesterPicker.value"
      title="选择学期"
      :items="semesterOptions"
      :selected-value="grade.currentSemester.value"
      @close="grade.showSemesterPicker.value = false"
      @select="grade.selectSemester" />

    <PickerModal
      :visible="grade.showTypePicker.value"
      title="选择课程类型"
      :items="courseTypes"
      :selected-value="grade.currentType.value"
      @close="grade.showTypePicker.value = false"
      @select="grade.selectType" />

    <GradeDetailModal
      :visible="grade.showDetailModal.value"
      :course-name="grade.detailCourseName.value"
      :loading="grade.detailLoading.value"
      :data="grade.detailData.value"
      :error="grade.detailError.value"
      @close="grade.showDetailModal.value = false" />
  </view>
</template>

<script setup lang="ts">
import { onShow } from "@dcloudio/uni-app";

import NavBar from "@/components/business/NavBar.vue";
import EmptyState from "@/components/common/EmptyState.vue";
import LoadingSpinner from "@/components/common/LoadingSpinner.vue";
import {
  useGrades,
  semesterOptions,
  courseTypes,
} from "@/composables/useGrades";
import { usePageRoute } from "@/composables/usePageRoute";
import { ROUTES } from "@/constants";
import { useThemeStore } from "@/stores/theme";

import GradeDetailModal from "./components/GradeDetailModal.vue";
import PickerModal from "./components/PickerModal.vue";

const themeStore = useThemeStore();
usePageRoute(ROUTES.JWXT_GRADES);

const grade = useGrades();

onShow(() => {
  grade.fetchGrades();
});
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";

.page {
  min-height: 100vh;
  @include linen-texture($linen-cream);
  padding: 0;
  padding-bottom: 180rpx;
}

.filter-section {
  padding: 0 $spacing-sm;
  margin: $spacing-md 0 $spacing-sm;
}

.search-bar {
  @include fabric-card;
  overflow: hidden;
  margin-bottom: $spacing-xs;
  .bar-texture {
    height: 6rpx;
    @include canvas-texture($terracotta);
    opacity: 0.8;
  }
  .bar-content {
    display: flex;
    align-items: center;
    padding: $spacing-sm $spacing-md;
    .bar-icon {
      font-size: 24rpx;
      margin-right: $spacing-sm;
    }
    .search-input {
      flex: 1;
      font-size: $font-size-base;
      color: $charcoal;
      height: 60rpx;
      line-height: normal;
    }
    .placeholder-style {
      color: $wool-medium;
    }
    .search-btn {
      padding: 8rpx 20rpx;
      @include linen-texture($terracotta);
      border-radius: 8rpx;
      text {
        font-size: $font-size-sm;
        color: $linen-white;
        font-weight: 500;
      }
    }
  }
}

.filter-row {
  display: flex;
  gap: $spacing-xs;
}

.filter-bar {
  @include fabric-card;
  overflow: hidden;
  &.half {
    flex: 1;
  }
  .bar-content {
    display: flex;
    align-items: center;
    padding: $spacing-sm $spacing-md;
  }
  .bar-icon {
    font-size: 24rpx;
    margin-right: $spacing-sm;
  }
  .bar-value {
    flex: 1;
    font-size: $font-size-sm;
    font-weight: 600;
    color: $charcoal;
  }
  .bar-arrow {
    font-size: 20rpx;
    color: $wool-medium;
  }
}

.grade-list {
  padding: 0 $spacing-sm;
}
.grade-card {
  @include fabric-card;
  display: flex;
  align-items: center;
  margin-bottom: $spacing-xs;
  padding: 0;
  position: relative;
  overflow: hidden;

  .score-section {
    width: 100rpx;
    padding: $spacing-sm;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    border-right: 2rpx dashed $linen-sand;
    .score-num {
      font-size: $font-size-lg;
      font-weight: 700;
    }
    .score-label {
      font-size: $font-size-xs;
      margin-top: 4rpx;
    }
    &.level-excellent {
      @include linen-texture(rgba($sage, 0.15));
      .score-num,
      .score-label {
        color: $sage;
      }
    }
    &.level-good {
      @include linen-texture(rgba($indigo, 0.12));
      .score-num,
      .score-label {
        color: $indigo;
      }
    }
    &.level-medium {
      @include linen-texture(rgba($warning, 0.12));
      .score-num,
      .score-label {
        color: $warning;
      }
    }
    &.level-pass {
      @include linen-texture(rgba($indigo-light, 0.15));
      .score-num,
      .score-label {
        color: $indigo;
      }
    }
    &.level-fail {
      @include linen-texture(rgba($error, 0.12));
      .score-num,
      .score-label {
        color: $error;
      }
    }
  }

  .info-section {
    flex: 1;
    padding: $spacing-sm $spacing-md;
  }
  .course-name {
    display: block;
    font-size: $font-size-base;
    font-weight: 600;
    color: $charcoal;
    margin-bottom: 6rpx;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .meta-row {
    display: flex;
    align-items: center;
  }
  .meta-item {
    font-size: $font-size-xs;
    color: $wool-medium;
  }
  .meta-dot {
    margin: 0 6rpx;
    color: $wool-light;
  }

  .card-stitch {
    position: absolute;
    left: 12rpx;
    top: 12rpx;
    bottom: 12rpx;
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
}

.bind-btn {
  @include stitched-button($terracotta, $linen-white);
  margin-top: $spacing-md;
}
</style>
