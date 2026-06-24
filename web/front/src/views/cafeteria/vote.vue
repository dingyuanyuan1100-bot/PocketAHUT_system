<template>
  <page-meta :page-style="themeStore.pageStyle"></page-meta>
  <view class="page" :style="themeStore.rootStyle">
    <NavBar title="窗口打分" />

    <view class="header-tip">
      <text class="tip-text">每组 10 分分配给两个窗口，拖动滑块或直接填写</text>
    </view>

    <view class="loading-box" v-if="loading"
      ><text class="loading-text">加载任务中...</text></view
    >

    <view class="task-list" v-else>
      <view
        class="task-card"
        v-for="task in tasks"
        :key="task.id"
        :class="{ done: task.status === 1 }">
        <view class="task-pair">
          <view class="name-row">
            <view class="window-name left">{{ task.left_name }}</view>
            <view class="vs-badge">
              <text class="vs-text">VS</text>
            </view>
            <view class="window-name right">{{ task.right_name }}</view>
          </view>
          <view class="score-row">
            <view class="window-box left">
              <text class="score-label">得分</text>
              <input
                v-model="task.score_left"
                class="score-input"
                type="number"
                min="0"
                max="10"
                :disabled="task.status === 1"
                @input="onScoreInput(task, 'left')" />
            </view>
            <text class="sum-text"
              >{{
                (task.score_left >= 0 ? task.score_left : 0) +
                (task.score_right >= 0 ? task.score_right : 0)
              }}/10</text
            >
            <view class="window-box right">
              <text class="score-label">得分</text>
              <input
                v-model="task.score_right"
                class="score-input"
                type="number"
                min="0"
                max="10"
                :disabled="task.status === 1"
                @input="onScoreInput(task, 'right')" />
            </view>
          </view>
        </view>
        <view class="task-status" v-if="task.status === 1"
          ><text class="icon icon-check-circle"></text> 已提交</view
        >
      </view>

      <button class="submit-btn" @click="doSubmit" :disabled="submitting">
        <text>{{ submitting ? "提交中..." : "提交已填打分" }}</text>
      </button>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref } from "vue";
import { onShow } from "@dcloudio/uni-app";
import NavBar from "@/components/business/NavBar.vue";
import { voteApi, type VoteTaskVO } from "@/api/cafeteria";
import { useThemeStore } from "@/stores/theme";

const themeStore = useThemeStore();
const tasks = ref<VoteTaskVO[]>([]);
const loading = ref(true);
const submitting = ref(false);

onShow(async () => {
  await loadTasks();
});

async function loadTasks() {
  loading.value = true;
  try {
    const res = await voteApi.getTasks();
    tasks.value = res.map((t) => ({
      ...t,
      score_left: t.score_left === -1 ? 0 : t.score_left,
      score_right: t.score_right === -1 ? 0 : t.score_right,
    }));
  } finally {
    loading.value = false;
  }
}

function onScoreInput(task: VoteTaskVO, side: "left" | "right") {
  let left = Number(task.score_left) || 0;
  let right = Number(task.score_right) || 0;
  if (left < 0) left = 0;
  if (left > 10) left = 10;
  if (right < 0) right = 0;
  if (right > 10) right = 10;
  if (side === "left" && left + right > 10) {
    right = 10 - left;
    task.score_right = right;
  }
  if (side === "right" && left + right > 10) {
    left = 10 - right;
    task.score_left = left;
  }
  task.score_left = left;
  task.score_right = right;
}

async function doSubmit() {
  const toSubmit = tasks.value.filter(
    (t) => t.status === 0 && (t.score_left > 0 || t.score_right > 0),
  );
  if (toSubmit.length === 0) {
    uni.showToast({ title: "没有可提交的打分", icon: "none" });
    return;
  }
  for (const t of toSubmit) {
    if (t.score_left + t.score_right !== 10) {
      uni.showToast({
        title: `${t.left_name} vs ${t.right_name} 之和需等于10`,
        icon: "none",
      });
      return;
    }
  }
  submitting.value = true;
  try {
    await voteApi.submit({
      tasks: toSubmit.map((t) => ({
        task_id: t.id,
        score_left: t.score_left,
        score_right: t.score_right,
      })),
    });
    uni.showToast({ title: "提交成功", icon: "success" });
    await loadTasks();
  } finally {
    submitting.value = false;
  }
}
</script>

<style lang="scss" scoped>
@import "@/uni.scss";
@import "@/styles/mixins.scss";
.page {
  min-height: 100vh;
  @include linen-texture($linen-cream);
  padding-bottom: 40rpx;
}
.header-tip {
  padding: 20rpx 32rpx 0;
}
.tip-text {
  font-size: 24rpx;
  color: #999;
}
.task-list {
  padding: 16rpx 32rpx;
}
.task-card {
  @include linen-texture($linen-white);
  border-radius: 20rpx;
  padding: 24rpx;
  margin-bottom: 20rpx;
  box-shadow: 0 2rpx 12rpx rgba(0, 0, 0, 0.04);
}
.task-card.done {
  opacity: 0.6;
}
.task-pair {
  display: flex;
  flex-direction: column;
  gap: 16rpx;
}
.name-row {
  display: flex;
  align-items: center;
  gap: 12rpx;
}
.window-name {
  flex: 1;
  font-size: 28rpx;
  font-weight: 600;
  color: #2c2c2c;
  word-break: break-word;
  line-height: 1.4;
}
.window-name.left {
  text-align: left;
}
.window-name.right {
  text-align: right;
}
.vs-badge {
  flex-shrink: 0;
  padding: 4rpx 0;
}
.vs-text {
  font-size: 24rpx;
  font-weight: 700;
  color: #ccc;
}
.score-row {
  display: flex;
  align-items: center;
  gap: 12rpx;
}
.window-box {
  flex: 1;
  display: flex;
  align-items: center;
  gap: 8rpx;
}
.window-box.left {
  justify-content: flex-start;
}
.window-box.right {
  justify-content: flex-end;
}
.score-label {
  font-size: 22rpx;
  color: #999;
  flex-shrink: 0;
}
.score-input {
  width: 100rpx;
  height: 64rpx;
  background: $linen-cream;
  border-radius: 12rpx;
  text-align: center;
  font-size: 36rpx;
  font-weight: 700;
  color: $terracotta;
  flex-shrink: 0;
}
.sum-text {
  flex-shrink: 0;
  font-size: 22rpx;
  color: #999;
}
.task-status {
  text-align: center;
  padding-top: 12rpx;
  font-size: 24rpx;
  color: #20c997;
}
.submit-btn {
  width: 100%;
  background: $terracotta;
  color: #fff;
  padding: 24rpx 0;
  border-radius: 16rpx;
  font-size: 30rpx;
  font-weight: 600;
  margin-top: 20rpx;
  border: none;
}
.submit-btn[disabled] {
  opacity: 0.5;
}
.loading-box {
  padding: 80rpx 0;
  text-align: center;
}
.loading-text {
  font-size: 26rpx;
  color: #999;
}
</style>
