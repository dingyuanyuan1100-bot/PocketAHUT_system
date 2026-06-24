<script setup lang="ts">
import { onLaunch, onShow, onHide } from "@dcloudio/uni-app";
import { useUserStore } from "@/stores/user";
import { useThemeStore, applyThemeToPage } from "@/stores/theme";
import { ROUTES } from "@/constants";

const userStore = useUserStore();
const themeStore = useThemeStore();

onLaunch(() => {
  console.log("App Launch");

  // 初始化主题：将存储的主题 CSS 变量应用在 page 上
  applyThemeToPage(themeStore.theme);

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

/* ==================== Lucide 图标库 ==================== */
@import "@/styles/lucide.css";

/* Lucide 图标额外辅助类 */
.icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
}
.icon-sm {
  font-size: 24rpx;
}
.icon-md {
  font-size: 36rpx;
}
.icon-lg {
  font-size: 48rpx;
}
.icon-xl {
  font-size: 60rpx;
}

/* Lucide 字体直接渲染（替代 ::before 伪元素，解决小程序兼容性） */
.lucide-icon {
  font-family: "lucide" !important;
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
}

/* ==================== 全局 CSS 自定义属性（默认主题：陶土暖棕，小程序兜底） ==================== */
page {
  --page-bg: #f5f1eb;
  --card-bg: #faf8f5;
  --card-bg-alt: #ede8df;
  --border-bg: #e0d8ca;
  --terracotta: #c4785a;
  --terracotta-light: #d99b7d;
  --terracotta-dark: #a65d42;
  --terracotta-rgb: 196, 120, 90;
  --sage: #8b9a7d;
  --sage-light: #a8b59c;
  --sage-rgb: 139, 154, 125;
  --indigo: #5b6b8c;
  --indigo-light: #7d8da8;
  --indigo-rgb: 91, 107, 140;
  --success: #8b9a7d;
  --warning: #d4a55a;
  --error: #c4725a;
  --info: #7d8da8;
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
