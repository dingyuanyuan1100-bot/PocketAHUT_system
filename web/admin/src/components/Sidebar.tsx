import clsx from 'clsx'
import { motion, AnimatePresence } from 'framer-motion'
import { useState } from 'react'
import {
  LuFileText,
  LuScrollText,
  LuLogOut,
  LuX,
  LuChevronDown,
  LuStore,
  LuLayoutPanelTop,
  LuUtensils,
  LuTags,
  LuLogIn,
  LuLayoutDashboard,
  LuBell,
  LuMessageSquare,
  LuMap,
  LuActivity,
  LuCalendarDays,
} from 'react-icons/lu'

import type { PageKey } from '../App'

interface Props {
  current: PageKey
  onChange: (page: PageKey) => void
  onLogout: () => void
  onClose: () => void
}

interface NavItem {
  key: PageKey
  label: string
  icon: React.ReactNode
}

interface NavGroup {
  label: string
  icon: React.ReactNode
  children: NavItem[]
}

const topItems: NavItem[] = [
  { key: 'dashboard', label: '监控概览', icon: <LuLayoutDashboard size={20} /> },
  { key: 'calendar', label: '校历管理', icon: <LuCalendarDays size={20} /> },
  { key: 'notifications', label: '通知管理', icon: <LuBell size={20} /> },
  { key: 'comments', label: '评论管理', icon: <LuMessageSquare size={20} /> },
]

const groups: NavGroup[] = [
  {
    label: '校园地图',
    icon: <LuMap size={20} />,
    children: [
      { key: 'map-data', label: '校区与地点', icon: <LuMap size={20} /> },
    ],
  },
  {
    label: '窗口管理',
    icon: <LuStore size={20} />,
    children: [
      { key: 'windows', label: '窗口', icon: <LuLayoutPanelTop size={20} /> },
      { key: 'dishes', label: '菜品', icon: <LuUtensils size={20} /> },
      { key: 'dish-categories', label: '菜品分类', icon: <LuTags size={20} /> },
    ],
  },
  {
    label: '性能监控',
    icon: <LuActivity size={20} />,
    children: [
      { key: 'monitored-paths', label: '路径管理', icon: <LuActivity size={20} /> },
    ],
  },
  {
    label: '日志',
    icon: <LuScrollText size={20} />,
    children: [
      { key: 'login-logs', label: '登录日志', icon: <LuLogIn size={20} /> },
      { key: 'operation-logs', label: '操作日志', icon: <LuFileText size={20} /> },
    ],
  },
]

const bottomItems: NavItem[] = []

function isGroupActive(group: NavGroup, current: PageKey) {
  return group.children.some((child) => child.key === current)
}

export default function Sidebar({ current, onChange, onLogout, onClose }: Props) {
  const [expanded, setExpanded] = useState<string[]>(() => {
    // auto-expand groups whose child is active
    return groups.filter((g) => isGroupActive(g, current)).map((g) => g.label)
  })

  const toggleGroup = (label: string) => {
    setExpanded((prev) =>
      prev.includes(label) ? prev.filter((l) => l !== label) : [...prev, label],
    )
  }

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
      <nav className="flex-1 px-3 py-4 overflow-y-auto">
        <div className="space-y-0.5">
          {/* Top-level items */}
          {topItems.map((item) => (
            <NavButton key={item.key} item={item} current={current} onClick={onChange} />
          ))}

          {/* Grouped items */}
          {groups.map((group) => {
            const active = isGroupActive(group, current)
            const isExpanded = expanded.includes(group.label)
            return (
              <div key={group.label} className="pt-4 first:pt-0">
                <button
                  onClick={() => toggleGroup(group.label)}
                  className={clsx(
                    'w-full flex items-center gap-3 px-3 py-2 rounded-lg text-xs font-medium tracking-wider transition-all duration-200',
                    active
                      ? 'text-[#F33B7C]'
                      : 'text-[#adb5bd] hover:text-[#6c757d]',
                  )}
                >
                  <span className="flex-shrink-0">{group.icon}</span>
                  <span className="flex-1 text-left">{group.label}</span>
                  <motion.span
                    animate={{ rotate: isExpanded ? 0 : -90 }}
                    transition={{ duration: 0.2 }}
                    className="flex-shrink-0"
                  >
                    <LuChevronDown size={14} />
                  </motion.span>
                </button>
                <AnimatePresence initial={false}>
                  {isExpanded && (
                    <motion.div
                      key="content"
                      initial={{ height: 0, opacity: 0 }}
                      animate={{ height: 'auto', opacity: 1 }}
                      exit={{ height: 0, opacity: 0 }}
                      transition={{ duration: 0.2, ease: 'easeInOut' }}
                      className="overflow-hidden"
                    >
                      <div className="pl-2 mt-0.5 space-y-0.5 border-l-2 border-[#e9ecef] ml-[18px]">
                        {group.children.map((child) => (
                          <NavButton key={child.key} item={child} current={current} onClick={onChange} />
                        ))}
                      </div>
                    </motion.div>
                  )}
                </AnimatePresence>
              </div>
            )
          })}

          {/* Bottom-level items */}
          <div className="pt-4">
            {bottomItems.map((item) => (
              <NavButton key={item.key} item={item} current={current} onClick={onChange} />
            ))}
          </div>
        </div>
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

// ---- Sub-component ----

function NavButton({ item, current, onClick }: { item: NavItem; current: PageKey; onClick: (key: PageKey) => void }) {
  const isActive = current === item.key
  return (
    <button
      onClick={() => onClick(item.key)}
      className={clsx(
        'w-full flex items-center gap-3 px-3 py-2 rounded-xl text-sm transition-all duration-200',
        isActive
          ? 'bg-[#FFF0F5] text-[#F33B7C] font-medium'
          : 'text-[#6c757d] hover:text-[#212529] hover:bg-[#f1f3f5]',
      )}
    >
      <span className={clsx(isActive && 'text-[#F33B7C]')}>
        {item.icon}
      </span>
      <span>{item.label}</span>
      {isActive && (
        <motion.div
          layoutId="active-indicator"
          className="ml-auto w-1.5 h-1.5 rounded-full bg-[#FF7FAC]"
        />
      )}
    </button>
  )
}
