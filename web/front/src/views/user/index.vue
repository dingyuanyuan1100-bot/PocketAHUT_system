<template>
  <page-meta :page-style="themeStore.pageStyle"></page-meta>
  <view class="page">
    <!-- 用户信息卡片 -->
    <view class="user-header" @click="handleHeaderClick">
      <view class="header-texture"></view>
      <view class="header-content">
        <view class="avatar-section">
          <view class="avatar-wrapper">
            <image
              v-if="avatarSrc"
              class="avatar"
              :src="avatarSrc"
              mode="aspectFill"
              lazy-load />
            <view v-else class="avatar avatar-placeholder">
              <text class="placeholder-text">{{
                displayName.charAt(0).toUpperCase()
              }}</text>
            </view>
          </view>
          <view class="user-info">
            <text class="name">{{ displayName }}</text>
            <view class="user-tags">
              <view class="tag">
                <text
                  >学号：{{ userStore.userInfo?.student_id || "未绑定" }}</text
                >
              </view>
            </view>
          </view>
          <view class="edit-hint">
            <text class="edit-icon icon icon-pencil"></text>
          </view>
        </view>
      </view>
    </view>

    <!-- 设置弹窗 -->
    <view
      class="modal-overlay"
      v-if="showSettings"
      @click="showSettings = false">
      <view class="modal-card" @click.stop>
        <view class="modal-header">
          <text class="modal-title">个人设置</text>
          <view class="modal-stitch"></view>
        </view>
        <view class="modal-body">
          <view class="form-item">
            <text class="form-label">用户名</text>
            <input
              class="form-input"
              v-model="usernameLocal"
              placeholder="输入新的用户名"
              type="text"
              maxlength="20" />
          </view>
          <view class="form-item">
            <text class="form-label">QQ号</text>
            <input
              class="form-input"
              v-model="qqNumber"
              placeholder="输入QQ号设置头像"
              type="number"
              maxlength="20" />
            <text class="form-desc">保存后将自动使用QQ头像</text>
          </view>
          <view class="section-divider"></view>
          <view class="form-item" v-if="userStore.userInfo?.has_password">
            <text class="form-label">当前密码</text>
            <input
              class="form-input"
              v-model="oldPassword"
              placeholder="输入当前密码"
              type="password" />
          </view>
          <view class="form-item">
            <text class="form-label">{{ userStore.userInfo?.has_password ? '新密码' : '设置密码' }}</text>
            <input
              class="form-input"
              v-model="newPassword"
              :placeholder="userStore.userInfo?.has_password ? '输入新密码' : '设置密码（至少6位）'"
              type="password" />
          </view>
          <view class="form-item">
            <text class="form-label">确认密码</text>
            <input
              class="form-input"
              v-model="confirmPassword"
              placeholder="再次输入密码"
              type="password" />
          </view>
          <view class="form-tip" v-if="!userStore.userInfo?.has_password">
            <text class="tip-text">设置密码后可使用用户名+密码登录</text>
          </view>
        </view>
        <view class="modal-footer">
          <button
            class="btn-cancel"
            @click="showSettings = false"
            :disabled="saving">
            取消
          </button>
          <button class="btn-save" @click="saveSettings" :disabled="saving">
            {{ saving ? "保存中..." : "保存" }}
          </button>
        </view>
      </view>
    </view>

    <!-- 功能菜单 -->
    <view class="section">
      <view class="section-header">
        <text class="section-title">账号管理</text>
        <view class="stitch-line"></view>
      </view>

      <view class="menu-list">
        <view class="menu-item" @click="navigateTo(ROUTES.USER_BIND)">
          <view class="menu-icon-wrap menu-icon-terracotta">
            <text class="menu-icon icon icon-link"></text>
          </view>
          <view class="menu-content">
            <text class="menu-label">绑定账号</text>
            <text class="menu-desc">绑定教务系统、宿舍系统账号</text>
          </view>
          <view class="menu-arrow">
            <text>›</text>
          </view>
        </view>
        <view class="menu-item" @click="navigateTo(ROUTES.ELECTRICITY_BIND)">
          <view class="menu-icon-wrap menu-icon-sage">
            <text class="menu-icon icon icon-home"></text>
          </view>
          <view class="menu-content">
            <text class="menu-label">宿舍绑定</text>
            <text class="menu-desc">绑定宿舍后可查询电费、洗衣机</text>
          </view>
          <view class="menu-arrow">
            <text>›</text>
          </view>
        </view>
      </view>
    </view>

    <view class="section">
      <view class="section-header">
        <text class="section-title">其他</text>
        <view class="stitch-line"></view>
      </view>

      <view class="menu-list">
        <view class="menu-item" @click="navigateTo(ROUTES.USER_THEME)">
          <view class="menu-icon-wrap menu-icon-sage">
            <text class="menu-icon icon icon-palette"></text>
          </view>
          <view class="menu-content">
            <text class="menu-label">主题设置</text>
            <text class="menu-desc">切换界面色系，自定义外观</text>
          </view>
          <view class="menu-arrow">
            <text>›</text>
          </view>
        </view>
        <view class="menu-item" @click="showFeedbackModal = true">
          <view class="menu-icon-wrap menu-icon-indigo">
            <text class="menu-icon icon icon-message-circle"></text>
          </view>
          <view class="menu-content">
            <text class="menu-label">意见反馈</text>
            <text class="menu-desc">加入用户群，帮助我们做得更好</text>
          </view>
          <view class="menu-arrow">
            <text>›</text>
          </view>
        </view>
        <view class="menu-item" @click="navigateTo(ROUTES.USER_ABOUT)">
          <view class="menu-icon-wrap menu-icon-sage">
            <text class="menu-icon icon icon-info"></text>
          </view>
          <view class="menu-content">
            <text class="menu-label">关于我们</text>
            <text class="menu-desc">版本信息与使用说明</text>
          </view>
          <view class="menu-arrow">
            <text>›</text>
          </view>
        </view>
      </view>
    </view>

    <!-- 意见反馈弹窗 -->
    <view
      class="feedback-modal"
      v-if="showFeedbackModal"
      @click="showFeedbackModal = false">
      <view class="feedback-content" @click.stop>
        <view class="feedback-header">
          <text class="feedback-title">意见反馈</text>
          <view class="feedback-close" @click="showFeedbackModal = false"
            ><text class="icon icon-x"></text></view
          >
        </view>
        <view class="feedback-body">
          <image
            class="qrcode-img"
            src="https://s3.bmp.ovh/2026/06/17/yhMDUv09.webp"
            mode="aspectFit"
            lazy-load />
          <text class="feedback-hint">扫码加入 QQ 群反馈问题或提出建议</text>
        </view>
      </view>
    </view>

    <!-- 退出登录 -->
    <view class="logout-section" v-if="userStore.isLoggedIn">
      <button class="logout-btn" @click="handleLogout">
        <text>退出登录</text>
      </button>
    </view>

    <!-- 底部版本信息 -->
    <view class="footer">
      <view class="footer-stitch"></view>
      <text class="footer-text">校园服务 v1.0.0</text>
      <text class="footer-text">Made with love</text>
    </view>
  </view>
  <TabBar />
</template>

<script setup lang="ts">
import { ref, computed } from "vue";
import { onShow, onUnload } from "@dcloudio/uni-app";
import { useUserStore } from "@/stores/user";
import { useThemeStore } from "@/stores/theme";
import { ROUTES } from "@/constants";
import { userApi } from "@/api";
import TabBar from "@/components/business/TabBar.vue";

const userStore = useUserStore();
const themeStore = useThemeStore();

/** 从服务端加载 QQ 号 */
const qqNumber = ref(userStore.userInfo?.qq_number || "");
/** 用户名 */
const usernameLocal = ref(userStore.userInfo?.username || "");
/** 密码（修改用） */
const oldPassword = ref("");
const newPassword = ref("");
const confirmPassword = ref("");

const showSettings = ref(false);
const showFeedbackModal = ref(false);
const saving = ref(false);

// 存储所有定时器 ID，用于页面卸载时统一清理
const timers: ReturnType<typeof setTimeout>[] = []

/** QQ 头像 URL */
function qqAvatar(qq: string): string {
  if (!qq) return "";
  return `https://q1.qlogo.cn/g?b=qq&nk=${qq}&s=100`;
}

/** 实际显示的头像 — 优先 QQ 头像，其次用户头像字段 */
const avatarSrc = computed(() => {
  const qq = qqNumber.value;
  if (qq) return qqAvatar(qq);
  // TypesUserVO 类型中无 avatar 字段，通过类型断言获取
  return (userStore.userInfo as any)?.avatar || "";
});

/** 实际显示的昵称 */
const displayName = computed(() => {
  return userStore.userInfo?.username || "未登录";
});

async function saveSettings() {
  saving.value = true;
  try {
    // 更新用户名
    if (usernameLocal.value && usernameLocal.value !== userStore.userInfo?.username) {
      const user = await userApi.updateProfile({ username: usernameLocal.value });
      if (userStore.userInfo) {
        (userStore.userInfo as any).username = user.username || usernameLocal.value;
      }
    }

    // 更新 QQ 号
    if (qqNumber.value !== (userStore.userInfo?.qq_number || "")) {
      await userApi.updateProfile({ qq_number: qqNumber.value });
      if (userStore.userInfo) {
        (userStore.userInfo as any).qq_number = qqNumber.value;
      }
    }

    // 修改/设置密码
    if (newPassword.value) {
      if (newPassword.value.length < 6) {
        uni.showToast({ title: "密码至少6位", icon: "none" });
        saving.value = false;
        return;
      }
      if (newPassword.value !== confirmPassword.value) {
        uni.showToast({ title: "两次密码不一致", icon: "none" });
        saving.value = false;
        return;
      }
      if (userStore.userInfo?.has_password && !oldPassword.value) {
        uni.showToast({ title: "请输入当前密码", icon: "none" });
        saving.value = false;
        return;
      }
      await userApi.changePassword({
        old_password: oldPassword.value || undefined,
        new_password: newPassword.value,
      });
    }

    // 清空密码字段
    oldPassword.value = "";
    newPassword.value = "";
    confirmPassword.value = "";
    showSettings.value = false;
    uni.showToast({ title: "已保存", icon: "success" });
  } catch (e: any) {
    uni.showToast({ title: e?.message || "保存失败", icon: "none" });
  } finally {
    saving.value = false;
  }
}

onShow(() => {
  // 同步服务端数据到本地 ref
  qqNumber.value = userStore.userInfo?.qq_number || "";
  usernameLocal.value = userStore.userInfo?.username || "";

  if (!userStore.isLoggedIn) {
    uni.reLaunch({ url: ROUTES.LOGIN });
  }
});

// 页面卸载时清理所有定时器
onUnload(() => {
  timers.forEach(clearTimeout)
  timers.length = 0
})

function handleHeaderClick() {
  if (!userStore.isLoggedIn) {
    uni.navigateTo({ url: ROUTES.LOGIN });
  } else {
    showSettings.value = true;
  }
}

function navigateTo(path: string) {
  uni.navigateTo({ url: path });
}

async function handleLogout() {
  uni.showModal({
    title: "退出登录",
    content: "确定要退出登录吗？",
    confirmText: "确定",
    confirmColor: "#C4785A",
    success: async (res) => {
      if (res.confirm) {
        await userStore.logout();
        // 重置本地状态
        qqNumber.value = "";
        usernameLocal.value = "";
        uni.reLaunch({ url: ROUTES.LOGIN });
      }
    },
  });
}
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

          text {
            font-size: $font-size-xs;
          }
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

    .edit-icon {
      font-size: 28rpx;
      color: $wool-medium;
    }
  }

  .user-header:active .edit-hint {
    opacity: 1;
  }
}

/* 弹窗遮罩 */
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.4);
  z-index: 1000;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: $spacing-md;
}

.modal-card {
  width: 100%;
  max-width: 560rpx;
  @include fabric-card;
  padding: $spacing-lg;
  animation: fadeIn 0.2s ease;

  .modal-header {
    display: flex;
    align-items: center;
    gap: $spacing-sm;
    margin-bottom: $spacing-lg;

    .modal-title {
      font-size: $font-size-lg;
      font-weight: 700;
      color: $charcoal;
    }

    .modal-stitch {
      flex: 1;
      height: 2rpx;
      background: linear-gradient(90deg, $wool-light 0%, transparent 100%);
    }
  }

  .modal-body {
    .form-item {
      margin-bottom: $spacing-lg;

      .form-label {
        display: block;
        font-size: $font-size-sm;
        font-weight: 600;
        color: $charcoal;
        margin-bottom: $spacing-xs;
      }

      .form-input {
        width: 100%;
        height: 80rpx;
        line-height: 80rpx;
        background: $linen-white;
        border: 2rpx solid $wool-light;
        border-radius: 12rpx;
        padding: 0 20rpx;
        font-size: $font-size-base;
        color: $charcoal;
        box-sizing: border-box;
      }

      .form-desc {
        display: block;
        font-size: 20rpx;
        color: $wool-medium;
        margin-top: $spacing-xs;
      }
    }

    .form-tip {
      background: rgba($sage, 0.08);
      border-radius: 8rpx;
      padding: 12rpx 16rpx;
      margin-top: $spacing-md;

      .tip-text {
        font-size: 22rpx;
        color: $sage;
        line-height: 1.5;
      }
    }

    .section-divider {
      height: 2rpx;
      background: $wool-light;
      margin: $spacing-md 0 $spacing-lg;
      opacity: 0.5;
    }
  }

  .modal-footer {
    display: flex;
    gap: $spacing-md;
    margin-top: $spacing-lg;

    .btn-cancel {
      flex: 1;
      @include stitched-button($wool-light, $charcoal);
    }

    .btn-save {
      flex: 1;
      @include stitched-button($terracotta, $linen-white);
    }
  }
}

/* 区块 */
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

    &:last-child {
      border-bottom: none;
    }

    &:active {
      background: rgba(0, 0, 0, 0.02);
    }

    .menu-icon-wrap {
      width: 72rpx;
      height: 72rpx;
      border-radius: 16rpx;
      display: flex;
      align-items: center;
      justify-content: center;
      margin-right: $spacing-md;
      position: relative;

      .menu-icon {
        font-size: 32rpx;
      }

      &.menu-icon-terracotta {
        @include linen-texture;
        background-color: #{'rgba(var(--terracotta-rgb, 196, 120, 90), 0.15)'};
        border: 1rpx solid #{'rgba(var(--terracotta-rgb, 196, 120, 90), 0.2)'};
      }

      &.menu-icon-sage {
        @include linen-texture;
        background-color: #{'rgba(var(--sage-rgb, 139, 154, 125), 0.15)'};
        border: 1rpx solid #{'rgba(var(--sage-rgb, 139, 154, 125), 0.2)'};
      }

      &.menu-icon-indigo {
        @include linen-texture;
        background-color: #{'rgba(var(--indigo-rgb, 91, 107, 140), 0.15)'};
        border: 1rpx solid #{'rgba(var(--indigo-rgb, 91, 107, 140), 0.2)'};
      }
    }

    .menu-content {
      flex: 1;

      .menu-label {
        display: block;
        font-size: $font-size-base;
        font-weight: 600;
        color: $charcoal;
        margin-bottom: 4rpx;
      }

      .menu-desc {
        font-size: $font-size-xs;
        color: $wool-medium;
      }
    }

    .menu-arrow {
      width: 40rpx;
      height: 40rpx;
      @include linen-texture($linen-beige);
      border-radius: 50%;
      display: flex;
      align-items: center;
      justify-content: center;

      text {
        font-size: 28rpx;
        color: $wool-medium;
      }
    }
  }
}

/* 退出登录 */
.logout-section {
  margin: $spacing-xl $spacing-md;

  .logout-btn {
    @include stitched-button($error, $linen-white);
    width: 100%;
  }
}

/* 意见反馈弹窗 */
.feedback-modal {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba($charcoal, 0.4);
  z-index: 1000;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: $spacing-md;

  .feedback-content {
    width: 520rpx;
    @include linen-texture($linen-white);
    border-radius: 24rpx;
    overflow: hidden;

    .feedback-header {
      display: flex;
      align-items: center;
      justify-content: space-between;
      padding: $spacing-md $spacing-lg;
      border-bottom: 2rpx solid $linen-sand;

      .feedback-title {
        font-size: $font-size-md;
        font-weight: 600;
        color: $charcoal;
      }

      .feedback-close {
        width: 48rpx;
        height: 48rpx;
        display: flex;
        align-items: center;
        justify-content: center;
        font-size: $font-size-base;
        color: $wool-medium;
      }
    }

    .feedback-body {
      padding: $spacing-lg;
      text-align: center;

      .qrcode-img {
        width: 360rpx;
        height: 360rpx;
        border-radius: 16rpx;
        @include linen-texture($linen-beige);
        margin-bottom: $spacing-md;
      }

      .feedback-hint {
        display: block;
        font-size: $font-size-sm;
        color: $wool-medium;
      }
    }
  }
}

/* 底部 */
.footer {
  text-align: center;
  padding: $spacing-lg 0;

  .footer-stitch {
    width: 120rpx;
    height: 4rpx;
    background: $wool-light;
    margin: 0 auto $spacing-md;
    border-radius: 2rpx;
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
      left: -6rpx;
    }

    &::after {
      right: -6rpx;
    }
  }

  .footer-text {
    display: block;
    font-size: $font-size-xs;
    color: $wool-medium;
    line-height: 2;
  }
}
</style>
