import { motion } from "framer-motion";
import { useState } from "react";
import toast from "react-hot-toast";
import { IoKeyOutline } from "react-icons/io5";

import { setToken } from "../api";

interface Props {
  onLogin: (token: string) => void;
}

export default function LoginPage({ onLogin }: Props) {
  const [value, setValue] = useState("");
  const [loading, setLoading] = useState(false);

  const handleSubmit = async () => {
    if (!value.trim()) {
      toast.error("请输入管理后台密钥");
      return;
    }
    setLoading(true);
    try {
      const res = await fetch("/admin/stats/login-logs?page=1&size=1", {
        headers: { Authorization: `Bearer ${value.trim()}` },
      });
      const data = await res.json();
      if (data.code === 401) {
        toast.error("密钥无效");
        return;
      }
      setToken(value.trim(), true);
      onLogin(value.trim());
    } catch {
      setToken(value.trim(), true);
      onLogin(value.trim());
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen flex items-center justify-center bg-[#f8f9fa] px-4 py-8">
      <motion.div
        initial={{ opacity: 0, y: 24, scale: 0.96 }}
        animate={{ opacity: 1, y: 0, scale: 1 }}
        transition={{
          duration: 0.4,
          type: "spring",
          stiffness: 120,
          damping: 20,
        }}
        className="w-full max-w-sm"
      >
        <div className="rounded-2xl bg-white border border-[#e9ecef] p-6 sm:p-8 shadow-sm">
          <div className="text-center mb-6 sm:mb-8">
            <div className="inline-flex items-center justify-center w-12 h-12 sm:w-14 sm:h-14 rounded-2xl bg-[#FFF0F5] text-[#FF7FAC] mb-3 sm:mb-4">
              <IoKeyOutline size={24} className="sm:w-7 sm:h-7" />
            </div>
            <h2 className="text-lg sm:text-xl font-bold text-[#212529]">
              管理后台
            </h2>
            <p className="text-xs sm:text-sm text-[#6c757d] mt-1">
              请输入配置文件中设置的 admin_secret
            </p>
          </div>

          <div className="space-y-4">
            <input
              type="password"
              value={value}
              onChange={(e) => setValue(e.target.value)}
              onKeyDown={(e) => e.key === "Enter" && handleSubmit()}
              placeholder="请输入管理密钥"
              className="w-full px-4 py-2.5 sm:py-3 bg-[#f8f9fa] border border-[#e9ecef] rounded-xl text-sm text-[#212529] placeholder-[#adb5bd] outline-none focus:border-[#FF7FAC] focus:ring-2 focus:ring-[#FF7FAC]/20 transition-all"
              autoFocus
            />

            <button
              onClick={handleSubmit}
              disabled={loading}
              className="w-full py-2.5 sm:py-3 rounded-xl bg-[#FF7FAC] text-white text-sm font-semibold hover:bg-[#F33B7C] transition-all active:scale-[0.98] disabled:opacity-50"
            >
              {loading ? "验证中..." : "登 录"}
            </button>
          </div>

          <p className="text-center text-xs text-[#adb5bd] mt-6">
            密钥在 configs/config.toml 的 [auth] 中设置
          </p>
        </div>
      </motion.div>
    </div>
  );
}
