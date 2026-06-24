<template>
  <page-meta :page-style="themeStore.pageStyle"></page-meta>
  <view class="page" :style="themeStore.rootStyle">
    <NavBar title="绑定宿舍" />
    <!-- 绑定表单 -->
    <view class="form-card">
      <view class="card-header">
        <view class="header-texture"></view>
        <view class="header-content">
          <text class="header-icon icon icon-home"></text>
          <view class="header-text">
            <text class="header-title">绑定宿舍</text>
            <text class="header-desc">绑定后可自动查询电费</text>
          </view>
        </view>
      </view>

      <view class="card-body">
        <!-- 校区选择 -->
        <view class="form-item">
          <view class="item-label">
            <text class="label-icon"
              ><text class="label-icon icon icon-school"></text
            ></text>
            <text class="label-text">校区</text>
          </view>
          <view class="picker-wrapper" @click="showCampusPicker = true">
            <text
              class="picker-value"
              :class="{ 'picker-placeholder': !selectedCampus }">
              {{ selectedCampus?.name || "请选择校区" }}
            </text>
            <text class="picker-arrow">›</text>
          </view>
        </view>

        <!-- 楼栋选择 -->
        <view class="form-item">
          <view class="item-label">
            <text class="label-icon"
              ><text class="label-icon icon icon-building"></text
            ></text>
            <text class="label-text">楼栋</text>
          </view>
          <view class="picker-wrapper" @click="openBuildingPicker">
            <text
              class="picker-value"
              :class="{ 'picker-placeholder': !selectedBuilding }">
              {{ selectedBuilding?.name || "请选择楼栋" }}
            </text>
            <text class="picker-arrow">›</text>
          </view>
        </view>

        <!-- 房间号输入 -->
        <view class="form-item">
          <view class="item-label">
            <text class="label-icon"
              ><text class="label-icon icon icon-door-open"></text
            ></text>
            <text class="label-text">房间号</text>
          </view>
          <input
            v-model="roomNo"
            class="fabric-input"
            type="number"
            placeholder="请输入房间号（如301）"
            placeholder-class="input-placeholder"
            :maxlength="3" />
        </view>

        <!-- 绑定按钮 -->
        <button class="bind-btn" :disabled="loading" @click="handleBind">
          <text v-if="!loading">确认绑定</text>
          <text v-else>绑定中...</text>
        </button>
      </view>

      <!-- 缝线装饰 -->
      <view class="card-stitch-left"></view>
      <view class="card-stitch-right"></view>
    </view>

    <!-- 校区选择器 -->
    <view
      class="picker-popup"
      v-if="showCampusPicker"
      @click="showCampusPicker = false">
      <view class="picker-content" @click.stop>
        <view class="picker-header">
          <text class="picker-title">选择校区</text>
          <text class="picker-close" @click="showCampusPicker = false"
            ><text class="icon icon-x"></text
          ></text>
        </view>
        <view class="picker-list">
          <view
            class="picker-item"
            :class="{ active: selectedCampus?.code === item.code }"
            v-for="item in campusList"
            :key="item.code"
            @click="selectCampus(item)">
            <text class="item-text">{{ item.name }}</text>
            <text class="item-check" v-if="selectedCampus?.code === item.code"
              ><text class="icon icon-check"></text
            ></text>
          </view>
        </view>
      </view>
    </view>

    <!-- 楼栋选择器 -->
    <view
      class="picker-popup"
      v-if="showBuildingPicker"
      @click="showBuildingPicker = false">
      <view class="picker-content" @click.stop>
        <view class="picker-header">
          <text class="picker-title">选择楼栋</text>
          <text class="picker-close" @click="showBuildingPicker = false"
            ><text class="icon icon-x"></text
          ></text>
        </view>
        <scroll-view scroll-y class="picker-scroll">
          <view class="picker-list">
            <view class="picker-loading" v-if="loadingBuildings">
              <text>加载中...</text>
            </view>
            <view
              class="picker-item"
              :class="{ active: selectedBuilding?.id === item.id }"
              v-for="item in buildingList"
              :key="item.id"
              @click="selectBuilding(item)"
              v-else>
              <text class="item-text">{{ item.name }}</text>
              <text class="item-check" v-if="selectedBuilding?.id === item.id"
                ><text class="icon icon-check"></text
              ></text>
            </view>
          </view>
        </scroll-view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from "vue";
import { onUnload } from "@dcloudio/uni-app";
import NavBar from "@/components/business/NavBar.vue";
import { dormApi, electricityApi } from "@/api";
import type { DormBuildingItem } from "@/api/types";
import { useThemeStore } from "@/stores/theme";

const themeStore = useThemeStore();

// 定时器句柄，页面卸载时清理
let navigateTimer: ReturnType<typeof setTimeout> | null = null;
onUnload(() => {
  if (navigateTimer) clearTimeout(navigateTimer);
});

const loading = ref(false);
const showCampusPicker = ref(false);
const showBuildingPicker = ref(false);
const loadingBuildings = ref(false);

const roomNo = ref("");
const selectedCampus = ref<{ name: string; code: string } | null>(null);
const selectedBuilding = ref<DormBuildingItem | null>(null);
const buildingList = ref<DormBuildingItem[]>([]);

// 校区列表
const campusList = [
  { name: "本部", code: "OldS" },
  { name: "东区", code: "NewS" },
];

// 选择校区
function selectCampus(item: { name: string; code: string }) {
  selectedCampus.value = item;
  selectedBuilding.value = null; // 清空楼栋选择
  buildingList.value = []; // 清空楼栋列表
  showCampusPicker.value = false;
}

// 打开楼栋选择器（先加载楼栋列表）
async function openBuildingPicker() {
  if (!selectedCampus.value) {
    uni.showToast({ title: "请先选择校区", icon: "none" });
    return;
  }

  showBuildingPicker.value = true;

  // 如果还没有加载楼栋列表，则加载
  if (buildingList.value.length === 0) {
    loadBuildings(selectedCampus.value.code);
  }
}

// 加载楼栋列表
async function loadBuildings(xiaoqu: string) {
  loadingBuildings.value = true;
  try {
    const res = await electricityApi.getBuildings(xiaoqu);
    buildingList.value = res;
  } catch (error) {
    uni.showToast({ title: "获取楼栋列表失败", icon: "none" });
  } finally {
    loadingBuildings.value = false;
  }
}

// 选择楼栋
function selectBuilding(item: DormBuildingItem) {
  selectedBuilding.value = item;
  showBuildingPicker.value = false;
}

// 绑定宿舍
async function handleBind() {
  if (!selectedCampus.value) {
    uni.showToast({ title: "请选择校区", icon: "none" });
    return;
  }

  if (!selectedBuilding.value) {
    uni.showToast({ title: "请选择楼栋", icon: "none" });
    return;
  }

  if (!roomNo.value) {
    uni.showToast({ title: "请输入房间号", icon: "none" });
    return;
  }

  if (roomNo.value.length !== 3) {
    uni.showToast({ title: "房间号需为3位数字", icon: "none" });
    return;
  }

  loading.value = true;
  try {
    await dormApi.bindDorm({
      xiaoqu: selectedCampus.value.code,
      ld_id: selectedBuilding.value.id,
      room_no: roomNo.value,
    });

    uni.showToast({ title: "绑定成功", icon: "success" });
    navigateTimer = setTimeout(() => {
      uni.navigateBack();
    }, 1000);
  } catch (error) {
    // 错误已处理
  } finally {
    loading.value = false;
  }
}

// 获取已有绑定信息
async function loadBinding() {
  try {
    const res = await dormApi.getBinding();
    // 回填已有数据
    const campus = campusList.find((c) => c.code === res.xiaoqu);
    if (campus) {
      selectedCampus.value = campus;
      // 加载对应校区的楼栋列表
      await loadBuildings(res.xiaoqu);
      // 找到对应楼栋
      const building = buildingList.value.find((b) => b.id === res.ld_id);
      if (building) selectedBuilding.value = building;
    }
    roomNo.value = res.room_no;
  } catch (error) {
    // 未绑定，忽略
  }
}

onMounted(() => {
  loadBinding();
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

/* 表单卡片 */
.form-card {
  @include fabric-card;
  margin: $spacing-md;
  overflow: hidden;
  position: relative;

  .card-header {
    position: relative;

    .header-texture {
      height: 120rpx;
      @include canvas-texture($sage);
      opacity: 0.85;
    }

    .header-content {
      position: relative;
      display: flex;
      align-items: center;
      padding: $spacing-lg;
      padding-top: 40rpx;

      .header-icon {
        font-size: 48rpx;
        margin-right: $spacing-md;
      }

      .header-text {
        .header-title {
          display: block;
          font-size: $font-size-lg;
          font-weight: 700;
          color: $charcoal;
        }

        .header-desc {
          font-size: $font-size-sm;
          color: $wool-medium;
        }
      }
    }
  }

  .card-body {
    padding: $spacing-lg;

    .form-item {
      margin-bottom: $spacing-md;

      .item-label {
        display: flex;
        align-items: center;
        margin-bottom: $spacing-xs;

        .label-icon {
          font-size: 28rpx;
          margin-right: $spacing-xs;
        }

        .label-text {
          font-size: $font-size-sm;
          color: $wool-dark;
          font-weight: 500;
        }
      }

      .picker-wrapper {
        @include embroidered-input;
        display: flex;
        align-items: center;
        justify-content: space-between;
        padding: 16rpx 20rpx;
        box-sizing: border-box;

        .picker-value {
          font-size: $font-size-md;
          color: $charcoal;

          &.picker-placeholder {
            color: $wool-medium;
          }
        }

        .picker-arrow {
          font-size: 32rpx;
          color: $wool-medium;
        }
      }

      .fabric-input {
        @include embroidered-input;
        width: 100%;
        box-sizing: border-box;
        height: 80rpx;
        line-height: normal;
      }

      :deep(.input-placeholder) {
        color: $wool-medium;
      }
    }

    .bind-btn {
      @include stitched-button($sage, $linen-white);
      width: 100%;
      margin-top: $spacing-lg;

      &:disabled {
        opacity: 0.6;
      }
    }
  }

  .card-stitch-left,
  .card-stitch-right {
    position: absolute;
    width: 2rpx;
    top: 24rpx;
    bottom: 24rpx;
    background: repeating-linear-gradient(
      180deg,
      transparent 0,
      transparent 12rpx,
      $wool-light 12rpx,
      $wool-light 24rpx
    );
    opacity: 0.4;
  }

  .card-stitch-left {
    left: 24rpx;
  }

  .card-stitch-right {
    right: 24rpx;
  }
}

/* 选择器弹窗 */
.picker-popup {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  z-index: 100;
  display: flex;
  align-items: flex-end;

  .picker-content {
    width: 100%;
    max-height: 60vh;
    background: $linen-white;
    border-radius: 24rpx 24rpx 0 0;
    overflow: hidden;

    .picker-header {
      display: flex;
      align-items: center;
      justify-content: space-between;
      padding: $spacing-md $spacing-lg;
      border-bottom: 2rpx solid $wool-light;

      .picker-title {
        font-size: $font-size-md;
        font-weight: 600;
        color: $charcoal;
      }

      .picker-close {
        font-size: 28rpx;
        color: $wool-medium;
        padding: $spacing-xs;
      }
    }

    .picker-scroll {
      max-height: 50vh;
    }

    .picker-list {
      padding: $spacing-sm;

      .picker-loading {
        text-align: center;
        padding: $spacing-xl 0;
        color: $wool-medium;
      }

      .picker-item {
        display: flex;
        align-items: center;
        justify-content: space-between;
        padding: $spacing-md $spacing-lg;
        border-radius: 8rpx;
        margin-bottom: $spacing-xs;

        &.active {
          background: rgba($sage, 0.1);

          .item-text {
            color: $sage;
            font-weight: 500;
          }
        }

        .item-text {
          font-size: $font-size-md;
          color: $charcoal;
        }

        .item-check {
          font-size: 24rpx;
          color: $sage;
        }
      }
    }
  }
}
</style>
