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
.icon { display: inline-flex; align-items: center; justify-content: center; }
.icon-sm { font-size: 24rpx; }
.icon-md { font-size: 36rpx; }
.icon-lg { font-size: 48rpx; }
.icon-xl { font-size: 60rpx; }

/* Lucide 字体直接渲染（替代 ::before 伪元素，解决小程序兼容性） */
.lucide-icon {
  font-family: 'lucide' !important;
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
}

/* ==================== 全局 CSS 自定义属性（默认主题：陶土暖棕） ==================== */
page {
  --page-bg: #F5F1EB;
  --card-bg: #FAF8F5;
  --card-bg-alt: #EDE8DF;
  --border-bg: #E0D8CA;
  --terracotta: #C4785A;
  --terracotta-light: #D99B7D;
  --terracotta-dark: #A65D42;
  --terracotta-rgb: 196, 120, 90;
  --sage: #8B9A7D;
  --sage-light: #A8B59C;
  --sage-rgb: 139, 154, 125;
  --indigo: #5B6B8C;
  --indigo-light: #7D8DA8;
  --indigo-rgb: 91, 107, 140;
  --success: #8B9A7D;
  --warning: #D4A55A;
  --error: #C4725A;
  --info: #7D8DA8;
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
