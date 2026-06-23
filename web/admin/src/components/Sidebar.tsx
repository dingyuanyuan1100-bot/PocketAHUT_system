import clsx from "clsx";
import { motion } from "framer-motion";
import {
  LuFileText,
  LuGlobe,
  LuLayoutDashboard,
  LuLogIn,
  LuLogOut,
  LuTriangle,
  LuUsers,
  LuX,
} from "react-icons/lu";
import type { PageKey } from "../App";

interface Props {
  current: PageKey;
  onChange: (page: PageKey) => void;
  onLogout: () => void;
  open: boolean;
  onClose: () => void;
}

const navItems: { key: PageKey; label: string; icon: React.ReactNode }[] = [
  {
    key: "dashboard",
    label: "监控概览",
    icon: <LuLayoutDashboard size={20} />,
  },
  { key: "users", label: "用户统计", icon: <LuUsers size={20} /> },
  { key: "ips", label: "IP 统计", icon: <LuGlobe size={20} /> },
  { key: "hot-ips", label: "高频检测", icon: <LuTriangle size={20} /> },
  { key: "login-logs", label: "登录日志", icon: <LuLogIn size={20} /> },
  { key: "operation-logs", label: "操作日志", icon: <LuFileText size={20} /> },
];

export default function Sidebar({
  current,
  onChange,
  onLogout,
  open,
  onClose,
}: Props) {
  return (
    <aside className="h-full w-64 flex-shrink-0 bg-white border-r border-[#e9ecef] flex flex-col">
      {/* Logo + close (mobile) */}
      <div className="px-5 py-4 border-b border-[#e9ecef] flex items-center justify-between">
        <div>
          <h1 className="text-lg font-bold bg-gradient-to-r from-[#FF7FAC] to-[#F33B7C] bg-clip-text text-transparent">
            Campus
          </h1>
          <p className="text-xs text-[#6c757d] mt-0.5">管理后台</p>
        </div>
        <button
          onClick={onClose}
          className="md:hidden p-1.5 rounded-lg hover:bg-[#f1f3f5] text-[#6c757d] transition-colors"
        >
          <LuX size={20} />
        </button>
      </div>

      {/* Nav */}
      <nav className="flex-1 px-3 py-4 space-y-1 overflow-y-auto">
        {navItems.map((item) => (
          <button
            key={item.key}
            onClick={() => onChange(item.key)}
            className={clsx(
              "w-full flex items-center gap-3 px-3 py-2.5 rounded-xl text-sm transition-all duration-200",
              current === item.key
                ? "bg-[#FFF0F5] text-[#F33B7C] font-medium"
                : "text-[#6c757d] hover:text-[#212529] hover:bg-[#f1f3f5]",
            )}
          >
            <span className={clsx(current === item.key && "text-[#F33B7C]")}>
              {item.icon}
            </span>
            <span>{item.label}</span>
            {current === item.key && (
              <motion.div
                layoutId="active-indicator"
                className="ml-auto w-1.5 h-1.5 rounded-full bg-[#FF7FAC]"
              />
            )}
          </button>
        ))}
      </nav>

      {/* Logout */}
      <div className="px-3 py-3 border-t border-[#e9ecef]">
        <button
          onClick={onLogout}
          className="w-full flex items-center gap-3 px-3 py-2.5 rounded-xl text-sm text-[#adb5bd] hover:text-[#6c757d] hover:bg-[#f1f3f5] transition-all duration-200"
        >
          <LuLogOut size={20} />
          <span>退出登录</span>
        </button>
      </div>
    </aside>
  );
}
