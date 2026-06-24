<template>
  <page-meta :page-style="themeStore.pageStyle"></page-meta>
  <view class="page" :style="themeStore.rootStyle">
    <NavBar title="绑定账号" />
    <!-- 绑定表单 -->
    <view class="form-card">
      <view class="card-body">
        <!-- 系统选择 -->
        <view class="sys-selector">
          <view
            class="sys-item"
            :class="{ 'sys-item-active': sysIndex === index }"
            v-for="(item, index) in sysOptions"
            :key="item.value"
            @click="sysIndex = index"
          >
            <view class="sys-icon-wrap">
              <text :class="'sys-icon icon icon-' + item.icon"></text>
            </view>
            <text class="sys-label">{{ item.label }}</text>
            <view class="sys-stitch" v-if="sysIndex === index"></view>
          </view>
        </view>

        <view class="divider-stitch"></view>

        <!-- 账号密码 -->
        <view class="form-group">
          <view class="form-item">
            <view class="item-label">
              <text class="label-icon icon icon-user"></text>
              <text class="label-text">账号</text>
            </view>
            <input
              v-model="form.account"
              class="fabric-input"
              type="text"
              placeholder="请输入账号"
              placeholder-class="input-placeholder"
            />
          </view>

          <view class="form-item">
            <view class="item-label">
              <text class="label-icon icon icon-lock"></text>
              <text class="label-text">密码</text>
            </view>
            <input
              v-model="form.password"
              class="fabric-input"
              type="password"
              :placeholder="passwordHint"
              placeholder-class="input-placeholder"
            />
          </view>
        </view>

        <button class="bind-btn" :disabled="loading" @click="handleBind">
          <text v-if="!loading">确认绑定</text>
          <text v-else>绑定中...</text>
        </button>
      </view>
    </view>

    <!-- 已绑定列表 -->
    <view class="bind-section" v-if="bindList.length">
      <view class="section-header">
        <text class="section-title">已绑定系统</text>
        <view class="stitch-decoration"></view>
      </view>

      <view class="bind-list">
        <view class="bind-item" v-for="item in bindList" :key="item.sys_code">
          <view class="bind-texture"></view>
          <view class="bind-content">
            <view class="bind-icon-wrap">
              <text
                :class="'bind-icon icon icon-' + getSysIcon(item.sys_code)"
              ></text>
            </view>
            <view class="bind-info">
              <text class="sys-name">{{ getSysLabel(item.sys_code) }}</text>
              <text class="bind-account">{{ item.username }}</text>
            </view>
            <view class="bind-status">
              <view class="status-dot"></view>
              <text class="status-text">已绑定</text>
            </view>
          </view>
          <view class="unbind-btn" @click="handleUnbind(item.sys_code)">
            <text>解绑</text>
          </view>
        </view>
      </view>
    </view>

    <!-- 使用说明 -->
    <view class="tips-section">
      <view class="tips-card">
        <view class="tips-header">
          <text class="tips-icon icon icon-lightbulb"></text>
          <text class="tips-title">使用说明</text>
        </view>
        <view class="tips-content">
          <text class="tips-item"
            >• 教务系统：查询课表、成绩等，默认密码为 8位生日</text
          >
          <text class="tips-item"
            >• 宿舍系统：晚寝签到功能，默认密码为 Ahgydx@920</text
          >
          <text class="tips-item">• 账号信息仅用于登录验证</text>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from "vue";
import NavBar from "@/components/business/NavBar.vue";
import { usePageRoute } from "@/composables/usePageRoute";
import { userApi } from "@/api";
import type { SysBindItem } from "@/api/types";
import { ROUTES } from "@/constants";
import { useThemeStore } from "@/stores/theme";

const themeStore = useThemeStore();
usePageRoute(ROUTES.USER_BIND);

const loading = ref(false);
const sysIndex = ref(0);
const bindList = ref<SysBindItem[]>([]);

const sysOptions = [
  { label: "教务系统", value: "jwxt", icon: "book-open" },
  { label: "宿舍系统", value: "dorm", icon: "home" },
];

const form = reactive({
  account: "",
  password: "",
});

const passwordHint = computed(() =>
  sysOptions[sysIndex.value].value === "jwxt"
    ? "默认密码：8位生日"
    : "默认密码：Ahgydx@920",
);

function getSysLabel(sysCode: string) {
  return sysOptions.find((s) => s.value === sysCode)?.label || sysCode;
}

function getSysIcon(sysCode: string) {
  return sysOptions.find((s) => s.value === sysCode)?.icon || "link";
}

async function handleBind() {
  if (!form.account || !form.password) {
    uni.showToast({ title: "请填写完整信息", icon: "none" });
    return;
  }

  loading.value = true;
  try {
    await userApi.bindSystem({
      sys_code: sysOptions[sysIndex.value].value,
      account: form.account,
      password: form.password,
    });
    uni.showToast({ title: "绑定成功", icon: "success" });
    // 重新拉取已绑定列表
    await fetchBindList();
    form.account = "";
    form.password = "";
  } catch (error) {
    // 错误已处理
  } finally {
    loading.value = false;
  }
}

async function handleUnbind(sysCode: string) {
  uni.showModal({
    title: "解绑确认",
    content: "确定要解绑该系统账号吗？",
    confirmText: "解绑",
    confirmColor: "#C4725A",
    success: async (res) => {
      if (res.confirm) {
        try {
          await userApi.unbindSystem({ sys_code: sysCode });
          uni.showToast({ title: "解绑成功", icon: "success" });
          bindList.value = bindList.value.filter(
            (item) => item.sys_code !== sysCode,
          );
        } catch (error) {
          // 错误已处理
        }
      }
    },
  });
}

async function fetchBindList() {
  try {
    bindList.value = await userApi.getSystemList();
  } catch (error) {
    // 忽略错误
  }
}

onMounted(() => {
  fetchBindList();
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

/* 区块头部 */
.section-header {
  display: flex;
  align-items: center;
  gap: $spacing-sm;
  margin: 0 $spacing-md $spacing-md;

  .section-title {
    font-size: $font-size-md;
    font-weight: 700;
    color: $charcoal;

    &::before {
      display: none;
    }
  }

  .stitch-decoration {
    flex: 1;
    height: 2rpx;
    background: linear-gradient(90deg, $wool-light 0%, transparent 100%);
  }
}

/* 表单卡片 */
.form-card {
  @include fabric-card;
  margin: $spacing-md;
  overflow: hidden;
  position: relative;
  padding: 0;

  .card-header {
    position: relative;

    .header-texture {
      height: 120rpx;
      @include canvas-texture($terracotta);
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

    .sys-selector {
      display: flex;
      gap: $spacing-md;

      .sys-item {
        flex: 1;
        @include linen-texture($linen-white);
        border: 2rpx solid $linen-sand;
        border-radius: 16rpx;
        padding: $spacing-md;
        text-align: center;
        position: relative;
        transition: all $transition-base;

        .sys-icon-wrap {
          width: 64rpx;
          height: 64rpx;
          @include linen-texture($linen-beige);
          border-radius: 50%;
          display: flex;
          align-items: center;
          justify-content: center;
          margin: 0 auto $spacing-sm;

          .sys-icon {
            font-size: 32rpx;
          }
        }

        .sys-label {
          font-size: $font-size-sm;
          color: $wool-dark;
          font-weight: 500;
        }

        &.sys-item-active {
          @include linen-texture(rgba($terracotta, 0.08));
          border-color: $terracotta;

          .sys-icon-wrap {
            @include linen-texture(rgba($terracotta, 0.15));
            border: 2rpx solid $terracotta;
          }

          .sys-label {
            color: $terracotta;
            font-weight: 600;
          }

          .sys-stitch {
            position: absolute;
            bottom: 8rpx;
            left: 50%;
            transform: translateX(-50%);
            width: 40rpx;
            height: 4rpx;
            background: $terracotta;
            border-radius: 2rpx;
          }
        }

        &:active {
          transform: scale(0.98);
        }
      }
    }

    .divider-stitch {
      height: 4rpx;
      background: linear-gradient(
        90deg,
        transparent,
        $wool-light 20%,
        $wool-light 80%,
        transparent
      );
      margin: $spacing-lg 0;
      position: relative;

      &::before,
      &::after {
        content: "";
        position: absolute;
        top: 50%;
        transform: translateY(-50%);
        width: 12rpx;
        height: 12rpx;
        background: $wool-light;
        border-radius: 50%;
      }

      &::before {
        left: 50%;
        margin-left: -60rpx;
      }

      &::after {
        right: 50%;
        margin-right: -60rpx;
      }
    }

    .form-group {
      .form-item {
        margin-bottom: $spacing-md;

        .item-label {
          display: flex;
          align-items: center;
          margin-bottom: $spacing-xs;

          .label-icon {
            font-size: 24rpx;
            margin-right: $spacing-xs;
          }

          .label-text {
            font-size: $font-size-sm;
            color: $wool-dark;
            font-weight: 500;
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
    }

    .bind-btn {
      @include stitched-button($terracotta, $linen-white);
      width: 100%;
      margin-top: $spacing-md;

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

/* 已绑定区块 */
.bind-section {
  margin: 0 $spacing-md $spacing-lg;

  .bind-list {
    .bind-item {
      @include fabric-card;
      padding: 0;
      margin-bottom: $spacing-sm;
      overflow: hidden;
      position: relative;

      .bind-texture {
        height: 60rpx;
        @include canvas-texture($sage);
        opacity: 0.7;
      }

      .bind-content {
        position: relative;
        display: flex;
        align-items: center;
        padding: $spacing-md;
        padding-top: 20rpx;

        .bind-icon-wrap {
          width: 56rpx;
          height: 56rpx;
          @include linen-texture($linen-beige);
          border-radius: 12rpx;
          display: flex;
          align-items: center;
          justify-content: center;
          margin-right: $spacing-md;

          .bind-icon {
            font-size: 28rpx;
          }
        }

        .bind-info {
          flex: 1;

          .sys-name {
            display: block;
            font-size: $font-size-base;
            font-weight: 600;
            color: $charcoal;
            margin-bottom: 4rpx;
          }

          .bind-account {
            font-size: $font-size-sm;
            color: $wool-medium;
          }
        }

        .bind-status {
          display: flex;
          align-items: center;

          .status-dot {
            width: 12rpx;
            height: 12rpx;
            background: $sage;
            border-radius: 50%;
            margin-right: $spacing-xs;
          }

          .status-text {
            font-size: $font-size-xs;
            color: $sage;
          }
        }
      }

      .unbind-btn {
        position: absolute;
        top: $spacing-md;
        right: $spacing-md;
        @include fabric-tag($error, $linen-white);
        padding: 6rpx 16rpx;

        text {
          font-size: $font-size-xs;
        }
      }
    }
  }
}

/* 使用说明 */
.tips-section {
  margin: 0 $spacing-md $spacing-lg;

  .tips-card {
    @include canvas-texture($linen-beige);
    border-radius: 16rpx;
    padding: $spacing-md;
    border: 1rpx solid $linen-sand;

    .tips-header {
      display: flex;
      align-items: center;
      margin-bottom: $spacing-sm;

      .tips-icon {
        font-size: 24rpx;
        margin-right: $spacing-sm;
      }

      .tips-title {
        font-size: $font-size-sm;
        font-weight: 600;
        color: $charcoal;
      }
    }

    .tips-content {
      .tips-item {
        display: block;
        font-size: $font-size-sm;
        color: $wool-dark;
        line-height: 2;
      }
    }
  }
}
</style>
