import { defineStore } from "pinia";
import { computed, ref } from "vue";
import {
  MAIN_TABS,
  getActiveTabByRoute,
  getTabRootRoute,
  isSameRoute,
  normalizeRoute,
  type MainTabKey,
} from "@/router/navigation";

export const useNavigationStore = defineStore("navigation", () => {
  const currentRoute = ref("");

  const activeTab = computed<MainTabKey>(() =>
    getActiveTabByRoute(currentRoute.value),
  );

  function setCurrentRoute(route: string) {
    currentRoute.value = normalizeRoute(route);
  }

  function goMainTab(tabKey: MainTabKey) {
    const targetRoute = getTabRootRoute(tabKey);
    if (!targetRoute) return;
    if (isSameRoute(currentRoute.value, targetRoute)) return;
    uni.reLaunch({ url: targetRoute });
  }

  return {
    tabs: MAIN_TABS,
    currentRoute,
    activeTab,
    setCurrentRoute,
    goMainTab,
  };
});
