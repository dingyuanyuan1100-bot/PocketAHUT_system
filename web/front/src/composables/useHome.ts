import { onUnload } from "@dcloudio/uni-app";
import { ref } from "vue";

import { notificationApi } from "@/api";
import { ROUTES } from "@/constants";

import type { LatestNotification } from "@/api/notification";

const NOTIFICATION_CACHE_KEY = "notification_cache";
const NOTIFICATION_TS_KEY = "notification_timestamp";
const READ_NOTIFICATION_KEY = "read_notification_id";

export function useHome() {
  // 导航跳转（带登录检测 + 延迟防抖）
  let navigateTimer: ReturnType<typeof setTimeout> | null = null;

  onUnload(() => {
    if (navigateTimer) {
      clearTimeout(navigateTimer);
    }
  });

  function navigateTo(path: string, isLoggedIn: boolean) {
    if (!isLoggedIn) {
      uni.showToast({ title: "请先登录", icon: "none" });
      navigateTimer = setTimeout(() => {
        uni.navigateTo({ url: ROUTES.LOGIN });
      }, 1000);
      return;
    }
    uni.navigateTo({ url: path });
  }

  // 通知弹窗
  const showNotification = ref(false);
  const latestNotification = ref<LatestNotification | null>(null);

  async function checkNotification() {
    try {
      const ts = (uni.getStorageSync(NOTIFICATION_TS_KEY) as string) || "";
      const n = await notificationApi.getLatest(ts || undefined);

      if (n) {
        uni.setStorageSync(NOTIFICATION_CACHE_KEY, n);
        uni.setStorageSync(NOTIFICATION_TS_KEY, n.created_at);

        const readId = uni.getStorageSync(READ_NOTIFICATION_KEY);
        if (readId === n.id) {
          return;
        }

        latestNotification.value = n;
        showNotification.value = true;
      } else {
        const cached = uni.getStorageSync(
          NOTIFICATION_CACHE_KEY,
        ) as LatestNotification | null;
        if (!cached) {
          return;
        }

        const readId = uni.getStorageSync(READ_NOTIFICATION_KEY);
        if (readId === cached.id) {
          return;
        }

        latestNotification.value = cached;
        showNotification.value = true;
      }
    } catch {
      // 静默失败，不影响首页加载
    }
  }

  function ignoreNotification() {
    showNotification.value = false;
  }

  function readNotification() {
    if (latestNotification.value) {
      uni.setStorageSync(READ_NOTIFICATION_KEY, latestNotification.value.id);
    }
    showNotification.value = false;
  }

  return {
    showNotification,
    latestNotification,
    navigateTo,
    checkNotification,
    ignoreNotification,
    readNotification,
  };
}
