<script setup lang="ts">
import { onLaunch, onShow, onHide } from "@dcloudio/uni-app";
import { useUserStore } from "@/stores/user";
import { ROUTES } from "@/constants";

const userStore = useUserStore();

onLaunch(() => {
  console.log("App Launch");

  if (userStore.token) {
    // 不阻塞启动，后台静默校验 token
    // 首页渲染和用户信息获取并行进行
    userStore.init();
    console.log("Token 存在，跳转到首页");
  } else {
    // 未登录，跳转到登录页（登录页会自动尝试微信登录）
    console.log("未登录，跳转登录页");
    uni.reLaunch({ url: ROUTES.LOGIN });
  }
});

onShow(() => {});

onHide(() => {});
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

/* 列表项逐项出现动画 */
.fade-in-item {
  animation: fadeInItem 0.35s ease both;
}

@keyframes fadeInItem {
  from {
    opacity: 0;
    transform: translateY(16rpx);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}
</style>
