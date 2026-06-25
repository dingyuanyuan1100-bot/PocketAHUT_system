import { ref, onMounted } from "vue";
import { dormApi } from "@/api";
import { ROUTES } from "@/constants";
import type { DormTaskInfo } from "@/api/types";

export function useDorm() {
  const loading = ref(false);
  const signLoading = ref(false);
  const taskInfo = ref<DormTaskInfo | null>(null);
  const signed = ref(false);
  const fetchFailed = ref(false);

  async function fetchTask() {
    loading.value = true;
    fetchFailed.value = false;
    try {
      const res = await dormApi.getTask();
      taskInfo.value = res;
    } catch {
      fetchFailed.value = true;
      taskInfo.value = null;
      signed.value = false;
    } finally {
      loading.value = false;
    }
  }

  async function doSign() {
    signLoading.value = true;
    try {
      await dormApi.sign();
      signed.value = true;
      uni.showToast({ title: "签到成功", icon: "success" });
    } finally {
      signLoading.value = false;
    }
  }

  function goBind() {
    uni.navigateTo({ url: ROUTES.USER_BIND });
  }

  function showRecords() {
    uni.showToast({ title: "功能开发中", icon: "none" });
  }

  /** 下拉刷新 */
  function onPullRefresh() {
    fetchTask().finally(() => {
      uni.stopPullDownRefresh();
    });
  }

  onMounted(() => {
    fetchTask();
  });

  return {
    loading,
    signLoading,
    taskInfo,
    signed,
    fetchFailed,
    fetchTask,
    doSign,
    goBind,
    showRecords,
    onPullRefresh,
  };
}
