import { defineStore } from "pinia";
import { ref, computed } from "vue";
import { userApi, tokenManager } from "@/api";
import type { UserVO } from "@/api/types";

export const useUserStore = defineStore("user", () => {
  // 状态
  const token = ref<string | null>(tokenManager.get());
  const userInfo = ref<UserVO | null>(null);

  // 计算属性
  const isLoggedIn = computed(() => !!token.value);

  // 登录
  async function login(username: string, password: string) {
    const res = await userApi.login({ username, password });
    token.value = res.token;
    userInfo.value = res.user_info;
    tokenManager.set(res.token);
    return res;
  }

  // 注册
  async function register(username: string, password: string) {
    const res = await userApi.register({ username, password });
    return res;
  }

  // 登出
  async function logout() {
    try {
      await userApi.logout();
    } finally {
      token.value = null;
      userInfo.value = null;
      tokenManager.remove();
    }
  }

  // 获取用户信息
  async function fetchUserInfo() {
    const res = await userApi.getInfo();
    userInfo.value = res;
    return res;
  }

  // 初始化 - 检查登录状态
  async function init() {
    if (token.value) {
      try {
        await fetchUserInfo();
      } catch {
        // token 失效
        token.value = null;
        userInfo.value = null;
        tokenManager.remove();
      }
    }
  }

  return {
    token,
    userInfo,
    isLoggedIn,
    login,
    register,
    logout,
    fetchUserInfo,
    init,
  };
});
