<script setup lang="ts">
import { onLaunch, onShow, onHide } from "@dcloudio/uni-app";
import { useUserStore } from "@/stores/user";

const userStore = useUserStore();

onLaunch(async () => {
  console.log("App Launch");

  // 检查本地 token 是否有效
  if (userStore.token) {
    try {
      await userStore.init();
      if (userStore.isLoggedIn) {
        console.log("已登录，跳转到首页");
        return;
      }
    } catch (error) {
      console.log("token 验证失败", error);
    }
  }

  // 未登录，跳转到登录页（登录页会自动尝试微信登录）
  console.log("未登录，跳转登录页");
  uni.reLaunch({ url: "/views/login/index" });
});

onShow(() => {
  console.log("App Show");
});

onHide(() => {
  console.log("App Hide");
});
</script>

<style lang="scss">
@import "@/uni.scss";
@import "@/styles/mixins.scss";

/* ==================== Iconfont 图标库 ==================== */
@font-face {
  font-family: 'uicon-iconfont';
  src: url('https://at.alicdn.com/t/font_2225171_8kdcwk4po24.ttf') format('truetype');
}

.iconfont {
  font-family: 'uicon-iconfont' !important;
  font-size: inherit;
  font-style: normal;
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
}

/* ==================== 全局基础样式 ==================== */

page {
  @include linen-texture($linen-cream);
  font-family:
    -apple-system, BlinkMacSystemFont, "Segoe UI", "PingFang SC", sans-serif;
  font-size: $font-size-base;
  color: $charcoal;
  line-height: 1.6;
}

/* 全局容器 */
.container {
  padding: $spacing-md;
}

/* 织物质感页面背景 */
.fabric-page {
  min-height: 100vh;
  @include linen-texture($linen-cream);
  padding: $spacing-md;
}

/* 布料卡片 */
.fabric-card {
  @include fabric-card;
  padding: $spacing-lg;
  margin-bottom: $spacing-md;
}

/* 主按钮 */
.btn-primary {
  @include stitched-button($terracotta, $linen-white);
  width: 100%;
  text-align: center;
}

/* 输入框 */
.fabric-input {
  @include embroidered-input;
  width: 100%;
}

/* 分隔线 */
.divider {
  height: 1rpx;
  background: linear-gradient(
    90deg,
    transparent,
    $wool-light 20%,
    $wool-light 80%,
    transparent
  );
  margin: $spacing-md 0;
}

/* 标题样式 */
.section-title {
  font-size: $font-size-lg;
  font-weight: 700;
  color: $charcoal;
  margin-bottom: $spacing-md;
  letter-spacing: 1rpx;
  position: relative;
  padding-left: $spacing-sm;

  &::before {
    content: "";
    position: absolute;
    left: 0;
    top: 50%;
    transform: translateY(-50%);
    width: 6rpx;
    height: 70%;
    background: $terracotta;
    border-radius: 3rpx;
  }
}

/* 空状态 */
.empty-state {
  text-align: center;
  padding: $spacing-xl * 2;

  .empty-icon {
    font-size: 120rpx;
    opacity: 0.6;
    margin-bottom: $spacing-md;
  }

  .empty-text {
    font-size: $font-size-md;
    color: $wool-medium;
  }
}

/* 安全区域 */
.safe-area-bottom {
  padding-bottom: constant(safe-area-inset-bottom);
  padding-bottom: env(safe-area-inset-bottom);
}

/* ==================== 动画 ==================== */

@keyframes fadeIn {
  from {
    opacity: 0;
    transform: translateY(20rpx);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.fade-in {
  animation: fadeIn 0.3s ease forwards;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

@keyframes slideUp {
  from {
    transform: translateY(100%);
  }
  to {
    transform: translateY(0);
  }
}
</style>
