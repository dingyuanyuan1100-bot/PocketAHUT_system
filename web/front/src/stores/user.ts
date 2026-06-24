import { defineStore } from "pinia";
import { ref, computed } from "vue";
import { userApi, tokenManager } from "@/api";
import type { UserVO, WeChatLoginResponse } from "@/api/types";

export const useUserStore = defineStore("user", () => {
  // 状态
  const token = ref<string | null>(tokenManager.get());
  const userInfo = ref<UserVO | null>(null);
  const isNewUser = ref(false);

  // 计算属性
  const isLoggedIn = computed(() => !!token.value);

  // 登录
  async function login(username: string, password: string) {
    const res = await userApi.login({ username, password });
    token.value = res.token ?? null;
    userInfo.value = (res.user_info as UserVO) ?? null;
    if (res.token) tokenManager.set(res.token);
    return res;
  }

  // 微信登录
  async function wechatLogin(code: string): Promise<WeChatLoginResponse> {
    const res = await userApi.wechatLogin({ code });
    token.value = res.token ?? null;
    userInfo.value = (res.user_info as UserVO) ?? null;
    isNewUser.value = res.is_new ?? false;
    if (res.token) tokenManager.set(res.token);
    return res;
  }

  // 绑定微信
  async function wechatBind(code: string) {
    await userApi.wechatBind({ code });
    // 更新用户信息
    if (userInfo.value) {
      await fetchUserInfo();
    }
  }

  // 注册
  async function register(
    username: string,
    password: string,
    email: string,
    verifyCode: string,
  ) {
    const res = await userApi.register({
      username,
      password,
      email,
      verify_code: verifyCode,
    });
    return res;
  }

  // 发送注册邮箱验证码
  async function sendRegisterVerificationCode(email: string) {
    return userApi.sendRegisterVerificationCode({ email });
  }

  // 登出
  async function logout() {
    try {
      await userApi.logout();
    } finally {
      token.value = null;
      userInfo.value = null;
      isNewUser.value = false;
      tokenManager.remove();
    }
  }

  // 获取用户信息
  async function fetchUserInfo() {
    const res = await userApi.getInfo();
    userInfo.value = res as UserVO;
    return res;
  }

  // 初始化状态
  const initializing = ref(false)
  const initialized = ref(false)

  // 初始化 - 检查登录状态（可并发调用，不会重复执行）
  async function init(force = false) {
    if (!token.value) return
    if (initialized.value && !force) return
    if (initializing.value) return

    initializing.value = true
    try {
      await fetchUserInfo()
      initialized.value = true
    } catch {
      // token 失效
      token.value = null
      userInfo.value = null
      tokenManager.remove()
    } finally {
      initializing.value = false
    }
  }

  return {
    token,
    userInfo,
    isNewUser,
    isLoggedIn,
    initializing,
    initialized,
    login,
    wechatLogin,
    wechatBind,
    register,
    sendRegisterVerificationCode,
    logout,
    fetchUserInfo,
    init,
  };
});
