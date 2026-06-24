<template>
  <page-meta :page-style="themeStore.pageStyle"></page-meta>
  <view class="page" :style="themeStore.rootStyle">
    <NavBar title="成绩查询" />
    <!-- 筛选栏 -->
    <view class="filter-section">
      <!-- 课程名称搜索 -->
      <view class="search-bar">
        <view class="bar-texture search-texture"></view>
        <view class="bar-content">
          <text class="bar-icon icon icon-search"></text>
          <input
            v-model="courseName"
            class="search-input"
            placeholder="搜索课程名称"
            placeholder-class="placeholder-style"
            @confirm="handleSearch" />
          <view class="search-btn" @click="handleSearch">
            <text>查询</text>
          </view>
        </view>
      </view>

      <!-- 学期 + 类型 并排 -->
      <view class="filter-row">
        <view class="filter-bar half" @click="showSemesterPicker = true">
          <view class="bar-content">
            <text class="bar-icon icon icon-calendar"></text>
            <text class="bar-value">{{ currentSemesterName }}</text>
            <text class="bar-arrow">›</text>
          </view>
        </view>
        <view class="filter-bar half" @click="showTypePicker = true">
          <view class="bar-content">
            <text class="bar-icon icon icon-book-open"></text>
            <text class="bar-value">{{ currentTypeName }}</text>
            <text class="bar-arrow">›</text>
          </view>
        </view>
      </view>
    </view>

    <!-- 成绩列表 -->
    <view class="grade-list" v-if="gradeList && gradeList.length">
      <view
        class="grade-card fade-in-item"
        v-for="(item, index) in gradeList"
        :key="item.serial_number"
        :style="{ animationDelay: (index % 10) * 0.06 + 's' }"
        @click="showDetail(item)">
        <!-- 左侧分数 -->
        <view
          class="score-section"
          :class="'level-' + getScoreLevel(displayScore(item))">
          <text class="score-num">{{ displayScore(item) }}</text>
          <text class="score-label">{{
            getScoreLabel(displayScore(item))
          }}</text>
        </view>

        <!-- 右侧信息 -->
        <view class="info-section">
          <text class="course-name">{{ item.course_name }}</text>
          <view class="meta-row">
            <text class="meta-item">{{ item.course_nature }}</text>
            <text class="meta-dot">·</text>
            <text class="meta-item">学分 {{ item.credit }}</text>
            <text class="meta-dot">·</text>
            <text class="meta-item">绩点 {{ item.gpa }}</text>
          </view>
        </view>

        <!-- 缝线装饰 -->
        <view class="card-stitch"></view>
      </view>
    </view>

    <!-- 加载状态 -->
    <view class="loading-state" v-else-if="loading">
      <view class="loading-spinner"></view>
      <text class="loading-text">加载中...</text>
    </view>

    <!-- 空状态 -->
    <view class="empty-state" v-else>
      <text class="empty-icon icon icon-clipboard-list"></text>
      <text class="empty-title">暂无成绩数据</text>
      <button class="empty-btn" @click="goBind">绑定账号</button>
    </view>

    <!-- 学期选择器 -->
    <view
      class="picker-modal"
      v-if="showSemesterPicker"
      @click="showSemesterPicker = false">
      <view class="picker-content" @click.stop>
        <view class="picker-header">
          <text class="picker-title">选择学期</text>
          <view class="picker-close" @click="showSemesterPicker = false"
            ><text class="icon icon-x"></text
          ></view>
        </view>
        <scroll-view class="picker-list scrollable" scroll-y>
          <view
            class="picker-item"
            :class="{ active: currentSemester === sem.value }"
            v-for="sem in semesterOptions"
            :key="sem.value"
            @click="selectSemester(sem)">
            {{ sem.label }}
          </view>
        </scroll-view>
      </view>
    </view>

    <!-- 课程类型选择器 -->
    <view
      class="picker-modal"
      v-if="showTypePicker"
      @click="showTypePicker = false">
      <view class="picker-content" @click.stop>
        <view class="picker-header">
          <text class="picker-title">选择课程类型</text>
          <view class="picker-close" @click="showTypePicker = false"
            ><text class="icon icon-x"></text
          ></view>
        </view>
        <scroll-view class="picker-list scrollable" scroll-y>
          <view
            class="picker-item"
            :class="{ active: currentType === type.value }"
            v-for="type in courseTypes"
            :key="type.value"
            @click="selectType(type)">
            {{ type.label }}
          </view>
        </scroll-view>
      </view>
    </view>

    <!-- 成绩明细弹窗 -->
    <view
      class="detail-modal"
      v-if="showDetailModal"
      @click="showDetailModal = false">
      <view class="detail-content" @click.stop>
        <view class="detail-header">
          <text class="detail-title">{{ detailCourseName }}</text>
          <view class="detail-close" @click="showDetailModal = false"
            ><text class="icon icon-x"></text
          ></view>
        </view>

        <view class="detail-loading" v-if="detailLoading">
          <view class="loading-spinner"></view>
          <text class="detail-loading-text">加载中...</text>
        </view>

        <block v-else-if="detailData">
          <!-- 上方分数卡片 -->
          <view class="detail-top">
            <view
              class="score-card total-card"
              :class="'level-' + getScoreLevel(detailData.total_score)">
              <text class="score-card-label">总成绩</text>
              <text class="score-card-num">{{ detailData.total_score }}</text>
            </view>
            <view class="score-card" v-if="detailData.final_exam_score !== ''">
              <text class="score-card-label">期末成绩</text>
              <text class="score-card-num exam-color">{{
                detailData.final_exam_score
              }}</text>
            </view>
            <view class="score-card" v-if="detailData.lab_score !== ''">
              <text class="score-card-label">实验成绩</text>
              <text class="score-card-num lab-color">{{
                detailData.lab_score
              }}</text>
            </view>
            <view class="score-card" v-if="detailData.regular_score !== ''">
              <text class="score-card-label">平时成绩</text>
              <text class="score-card-num regular-color">{{
                detailData.regular_score
              }}</text>
            </view>
          </view>

          <!-- 下方占比柱状图 -->
          <view class="detail-bottom">
            <text class="ratio-title">成绩构成占比</text>

            <view class="bar-row" v-if="detailData.final_exam_ratio">
              <view class="bar-label">
                <text>期末考核 {{ detailData.final_exam_ratio }}</text>
                <text
                  >得分{{ detailData.final_exam_score }}，加权{{
                    weightedScore(
                      detailData.final_exam_score,
                      detailData.final_exam_ratio,
                    )
                  }}分</text
                >
              </view>
              <view class="bar-wrap">
                <view
                  class="bar-fill exam-bar"
                  :style="{
                    width: ratioPercent(detailData.final_exam_ratio),
                  }"></view>
              </view>
            </view>

            <view
              class="bar-row"
              v-if="detailData.lab_ratio && detailData.lab_ratio !== '0%'">
              <view class="bar-label">
                <text>实验实训 {{ detailData.lab_ratio }}</text>
                <text
                  >得分{{ detailData.lab_score }}，加权{{
                    weightedScore(detailData.lab_score, detailData.lab_ratio)
                  }}分</text
                >
              </view>
              <view class="bar-wrap">
                <view
                  class="bar-fill lab-bar"
                  :style="{ width: ratioPercent(detailData.lab_ratio) }"></view>
              </view>
            </view>

            <view class="bar-row" v-if="detailData.regular_ratio">
              <view class="bar-label">
                <text>平时分 {{ detailData.regular_ratio }}</text>
                <text
                  >得分{{ detailData.regular_score }}，加权{{
                    weightedScore(
                      detailData.regular_score,
                      detailData.regular_ratio,
                    )
                  }}分</text
                >
              </view>
              <view class="bar-wrap">
                <view
                  class="bar-fill regular-bar"
                  :style="{
                    width: ratioPercent(detailData.regular_ratio),
                  }"></view>
              </view>
            </view>

            <view class="bar-total">
              <text
                >总分 =
                {{
                  weightedScore(
                    detailData.final_exam_score,
                    detailData.final_exam_ratio,
                  )
                }}
                <text
                  v-if="detailData.lab_ratio && detailData.lab_ratio !== '0%'">
                  +
                  {{
                    weightedScore(detailData.lab_score, detailData.lab_ratio)
                  }}</text
                >
                +
                {{
                  weightedScore(
                    detailData.regular_score,
                    detailData.regular_ratio,
                  )
                }}
                = {{ detailData.total_score }}</text
              >
            </view>
          </view>
        </block>

        <view class="detail-error" v-else-if="detailError">
          <text>{{ detailError }}</text>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from "vue";
import { onPullDownRefresh } from "@dcloudio/uni-app";
import NavBar from "@/components/business/NavBar.vue";
import Skeleton from "@/components/business/Skeleton.vue";
import { usePageRoute } from "@/composables/usePageRoute";
import { jwxtApi } from "@/api";
import { ROUTES } from "@/constants";
import type { JwxtGrade, JwxtGradeDetail } from "@/api/types";
import { getCurrentSemester, getSemesterList } from "@/utils/semester";
import { useThemeStore } from "@/stores/theme";

const themeStore = useThemeStore();
usePageRoute(ROUTES.JWXT_GRADES);

// 成绩明细状态
const showDetailModal = ref(false);
const detailLoading = ref(false);
const detailData = ref<JwxtGradeDetail | null>(null);
const detailError = ref("");
const detailCourseName = ref("");

const loading = ref(false);
const showSemesterPicker = ref(false);
const showTypePicker = ref(false);
const gradeList = ref<JwxtGrade[]>([]);
const courseName = ref("");

// 学期选项（默认当前学期）
const currentSem = getCurrentSemester();
const semesterOptions = [
  { value: "", label: "全部学期" },
  ...getSemesterList(8).map((sem) => ({ value: sem, label: sem })),
];
const currentSemester = ref(currentSem.current);
const currentSemesterName = ref(currentSem.current);

// 课程类型选项
const courseTypes = [
  { value: "", label: "全部类型" },
  { value: "01", label: "公共课" },
  { value: "02", label: "公共基础课" },
  { value: "03", label: "专业基础课" },
  { value: "04", label: "专业课" },
  { value: "05", label: "专业选修课" },
  { value: "06", label: "公共选修课" },
  { value: "07", label: "选修课" },
  { value: "08", label: "方向必修课" },
  { value: "09", label: "方向限选课" },
  { value: "10", label: "必修课" },
  { value: "11", label: "任选课" },
  { value: "12", label: "方向选修课" },
  { value: "13", label: "限选课" },
  { value: "15", label: "专业限选课" },
  { value: "16", label: "通识教育" },
  { value: "17", label: "学科大类平台课" },
  { value: "18", label: "集中性实践教学环节" },
  { value: "99", label: "其它" },
];
const currentType = ref("");
const currentTypeName = ref("全部类型");

function getScoreLevel(score: string) {
  const scoreStr = score.trim();
  // 五级分制成绩
  if (scoreStr.startsWith("优")) return "excellent";
  if (scoreStr.startsWith("良")) return "good";
  if (scoreStr.startsWith("中")) return "medium";
  if (scoreStr.startsWith("及格")) return "pass";
  if (scoreStr.startsWith("不及格")) return "fail";

  const num = parseFloat(score);
  if (isNaN(num)) return "unknown";
  if (num >= 90) return "excellent";
  if (num >= 80) return "good";
  if (num >= 70) return "medium";
  if (num >= 60) return "pass";
  return "fail";
}

function getScoreLabel(score: string) {
  const scoreStr = score.trim();
  // 五级分制成绩
  if (scoreStr.startsWith("优")) return "优秀";
  if (scoreStr.startsWith("良")) return "良好";
  if (scoreStr.startsWith("中")) return "中等";
  if (scoreStr.startsWith("及格")) return "及格";
  if (scoreStr.startsWith("不及格")) return "不及格";

  const num = parseFloat(score);
  if (isNaN(num)) return "";
  if (num >= 90) return "优秀";
  if (num >= 80) return "良好";
  if (num >= 70) return "中等";
  if (num >= 60) return "及格";
  return "不及格";
}

/** GPA → 百分制成绩区间映射 */
const GPA_RANGE_MAP: [number, string][] = [
  [4.35, "96-100"],
  [4.0, "90-95"],
  [3.65, "85-89"],
  [3.2, "80-84"],
  [2.7, "75-79"],
  [2.15, "70-74"],
  [0.9, "60-69"],
  [-Infinity, "<60"],
];

function getRangeFromGPA(gpa: string): string | null {
  const g = parseFloat(gpa);
  if (isNaN(g)) return null;
  for (const [threshold, range] of GPA_RANGE_MAP) {
    if (g >= threshold) return range;
  }
  return null;
}

function displayScore(item: JwxtGrade): string {
  const score = item.score?.trim();
  // 分数为空或"未评教"时，根据绩点显示成绩区间
  if (!score || score === "未评教") {
    if (item.gpa) {
      const range = getRangeFromGPA(item.gpa);
      if (range) return range;
    }
  }
  return score;
}

function selectSemester(sem: { value: string; label: string }) {
  currentSemester.value = sem.value;
  currentSemesterName.value = sem.label;
  showSemesterPicker.value = false;
  fetchGrades();
}

function selectType(type: { value: string; label: string }) {
  currentType.value = type.value;
  currentTypeName.value = type.label;
  showTypePicker.value = false;
  fetchGrades();
}

function handleSearch() {
  fetchGrades();
}

function goBind() {
  uni.navigateTo({ url: ROUTES.USER_BIND });
}

async function fetchGrades() {
  loading.value = true;
  try {
    const res = await jwxtApi.getGrades({
      semester: currentSemester.value || undefined,
      course: courseName.value || undefined,
      type: currentType.value || undefined,
    });
    gradeList.value = res || [];
  } catch (error) {
    gradeList.value = [];
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  fetchGrades();
});

// 下拉刷新
onPullDownRefresh(() => {
  fetchGrades().finally(() => {
    uni.stopPullDownRefresh();
  });
});

// 解析比例字符串 "60%" → 数值 60
function parseRatio(ratio: string): number {
  return parseFloat(ratio.replace("%", "")) || 0;
}

// 计算加权分：得分 × 比例
function weightedScore(score: string, ratio: string): string {
  const s = parseFloat(score);
  const r = parseRatio(ratio);
  if (isNaN(s) || !r) return "0";
  return ((s * r) / 100).toFixed(1);
}

// 比例转百分数字符串，用于条状图宽度
function ratioPercent(ratio: string): string {
  return ratio || "0%";
}

// 查询成绩明细
async function showDetail(item: JwxtGrade) {
  if (!item.jx0404id || !item.cj0708id) {
    uni.showToast({ title: "暂无详细成绩数据", icon: "none" });
    return;
  }

  showDetailModal.value = true;
  detailLoading.value = true;
  detailData.value = null;
  detailError.value = "";
  detailCourseName.value = item.course_name;

  try {
    const res = await jwxtApi.getGradeDetail({
      jx0404id: item.jx0404id,
      cj0708id: item.cj0708id,
      zcj: item.zcj || "",
    });
    detailData.value = res;
  } catch (error: any) {
    detailError.value = error?.message || "查询失败";
  } finally {
    detailLoading.value = false;
  }
}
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

/* 筛选区域 */
.filter-section {
  padding: 0 $spacing-sm;
  margin: $spacing-md 0 $spacing-sm;
}

/* 搜索栏 */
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

/* 筛选行（并排） */
.filter-row {
  display: flex;
  gap: $spacing-xs;
}

/* 筛选栏 */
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
}

/* 成绩列表 */
.grade-list {
  padding: 0 $spacing-sm;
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

        .meta-item {
          font-size: $font-size-xs;
          color: $wool-medium;
        }

        .meta-dot {
          margin: 0 6rpx;
          color: $wool-light;
        }
      }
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
}

/* 加载状态 */
.loading-state {
  @include fabric-card;
  margin: 0 $spacing-sm;
  padding: $spacing-xl;
  text-align: center;

  .loading-spinner {
    width: 60rpx;
    height: 60rpx;
    margin: 0 auto $spacing-md;
    border: 4rpx solid $linen-sand;
    border-top-color: $terracotta;
    border-radius: 50%;
    animation: spin 0.8s linear infinite;
  }

  .loading-text {
    font-size: $font-size-sm;
    color: $wool-medium;
  }
}

/* 空状态 */
.empty-state {
  @include fabric-card;
  margin: 0 $spacing-sm;
  padding: $spacing-xl;
  text-align: center;

  .empty-icon {
    font-size: 80rpx;
    margin-bottom: $spacing-md;
  }

  .empty-title {
    display: block;
    font-size: $font-size-md;
    font-weight: 600;
    color: $charcoal;
    margin-bottom: $spacing-xs;
  }

  .empty-btn {
    margin-top: $spacing-md;
    @include stitched-button($terracotta, $linen-white);
  }
}

/* 选择器弹窗 */
.picker-modal {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba($charcoal, 0.4);
  z-index: 100;
  display: flex;
  align-items: flex-end;

  .picker-content {
    width: 100%;
    max-height: 70vh;
    @include linen-texture($linen-white);
    border-radius: 24rpx 24rpx 0 0;
    overflow: hidden;

    .picker-header {
      display: flex;
      align-items: center;
      justify-content: space-between;
      padding: $spacing-md;
      border-bottom: 2rpx solid $linen-sand;

      .picker-title {
        font-size: $font-size-md;
        font-weight: 600;
        color: $charcoal;
      }

      .picker-close {
        width: 48rpx;
        height: 48rpx;
        display: flex;
        align-items: center;
        justify-content: center;
        font-size: $font-size-base;
        color: $wool-medium;
      }
    }

    .picker-list {
      padding: $spacing-sm;

      &.scrollable {
        max-height: 50vh;
      }

      .picker-item {
        padding: $spacing-md;
        font-size: $font-size-base;
        color: $charcoal;
        border-radius: 12rpx;
        margin-bottom: $spacing-xs;

        &.active {
          @include linen-texture(rgba($terracotta, 0.1));
          color: $terracotta;
          font-weight: 600;
        }
      }
    }
  }
}

/* 成绩明细弹窗 */
.detail-modal {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba($charcoal, 0.4);
  z-index: 200;
  display: flex;
  align-items: center;
  justify-content: center;

  .detail-content {
    width: 620rpx;
    @include linen-texture($linen-white);
    border-radius: 24rpx;
    overflow: hidden;

    .detail-header {
      display: flex;
      align-items: center;
      justify-content: space-between;
      padding: $spacing-md $spacing-lg;
      border-bottom: 2rpx solid $linen-sand;

      .detail-title {
        flex: 1;
        font-size: $font-size-md;
        font-weight: 600;
        color: $charcoal;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
        margin-right: $spacing-sm;
      }

      .detail-close {
        width: 48rpx;
        height: 48rpx;
        display: flex;
        align-items: center;
        justify-content: center;
        font-size: $font-size-base;
        color: $wool-medium;
      }
    }

    .detail-loading {
      padding: $spacing-xl;
      text-align: center;

      .loading-spinner {
        width: 48rpx;
        height: 48rpx;
        margin: 0 auto $spacing-sm;
        border: 4rpx solid $linen-sand;
        border-top-color: $terracotta;
        border-radius: 50%;
        animation: spin 0.8s linear infinite;
      }

      .detail-loading-text {
        font-size: $font-size-sm;
        color: $wool-medium;
      }
    }

    /* 上方分数卡片 */
    .detail-top {
      padding: $spacing-lg;
      display: flex;
      flex-wrap: wrap;
      justify-content: center;
      gap: $spacing-sm;

      .score-card {
        flex: 0 0 auto;
        min-width: 120rpx;
        padding: $spacing-md $spacing-sm;
        @include linen-texture(rgba($charcoal, 0.03));
        border-radius: 12rpx;
        text-align: center;

        &.total-card {
          @include linen-texture(rgba($indigo-light, 0.2));

          &.level-excellent {
            @include linen-texture(rgba($sage, 0.15));
          }
          &.level-good {
            @include linen-texture(rgba($indigo, 0.12));
          }
          &.level-medium {
            @include linen-texture(rgba($warning, 0.12));
          }
          &.level-pass {
            @include linen-texture(rgba($indigo-light, 0.15));
          }
          &.level-fail {
            @include linen-texture(rgba($error, 0.12));
          }
        }

        .score-card-label {
          display: block;
          font-size: $font-size-xs;
          color: $wool-medium;
          margin-bottom: $spacing-xs;
        }

        .score-card-num {
          display: block;
          font-size: 40rpx;
          font-weight: 700;
          color: $charcoal;

          &.exam-color {
            color: #2563eb;
          }
          &.lab-color {
            color: #10b981;
          }
          &.regular-color {
            color: #d97706;
          }
        }

        &.total-card .score-card-num {
          &.level-excellent {
            color: $sage;
          }
          &.level-good {
            color: $indigo;
          }
          &.level-medium {
            color: $warning;
          }
          &.level-pass {
            color: $indigo;
          }
          &.level-fail {
            color: $error;
          }
        }
      }
    }

    /* 下方占比柱状图 */
    .detail-bottom {
      padding: 0 $spacing-lg $spacing-lg;

      .ratio-title {
        display: block;
        font-size: $font-size-sm;
        font-weight: 600;
        color: $charcoal;
        margin-bottom: $spacing-md;
      }

      .bar-row {
        margin-bottom: $spacing-md;

        .bar-label {
          display: flex;
          justify-content: space-between;
          margin-bottom: 6rpx;

          text {
            font-size: $font-size-xs;
            color: $wool-medium;
          }
        }

        .bar-wrap {
          width: 100%;
          height: 20rpx;
          background: $linen-sand;
          border-radius: 10rpx;
          overflow: hidden;

          .bar-fill {
            height: 100%;
            border-radius: 10rpx;
            transition: width 0.3s ease;

            &.exam-bar {
              background: #2563eb;
            }
            &.lab-bar {
              background: #10b981;
            }
            &.regular-bar {
              background: #d97706;
            }
          }
        }
      }

      .bar-total {
        margin-top: $spacing-md;
        padding-top: $spacing-md;
        border-top: 2rpx dashed $linen-sand;

        text {
          font-size: $font-size-xs;
          color: $wool-medium;
          line-height: 1.6;
        }
      }
    }

    .detail-error {
      padding: $spacing-xl;
      text-align: center;
      font-size: $font-size-sm;
      color: $error;
    }
  }
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}
</style>
