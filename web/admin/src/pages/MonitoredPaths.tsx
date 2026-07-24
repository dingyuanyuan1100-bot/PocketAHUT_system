import { motion } from "framer-motion";
import { useEffect, useState } from "react";
import { LuPlus, LuTrash2 } from "react-icons/lu";

import {
  fetchMonitoredPaths,
  createMonitoredPath,
  updateMonitoredPath,
  deleteMonitoredPath,
  type MonitoredPathItem,
} from "../api";

export default function MonitoredPaths() {
  const [paths, setPaths] = useState<MonitoredPathItem[]>([])
  const [loading, setLoading] = useState(true)
  const [newPath, setNewPath] = useState('')
  const [newNote, setNewNote] = useState('')
  const [saving, setSaving] = useState(false)

  const load = () => {
    setLoading(true)
    fetchMonitoredPaths()
      .then(setPaths)
      .finally(() => setLoading(false))
  }

  useEffect(() => { load() }, [])

  const handleAdd = async () => {
    if (!newPath.trim()) return
    setSaving(true)
    try {
      await createMonitoredPath({ path: newPath.trim(), note: newNote.trim() })
      setNewPath('')
      setNewNote('')
      load()
    } finally {
      setSaving(false)
    }
  }

  const handleToggle = async (item: MonitoredPathItem, field: 'enabled' | 'visible') => {
    try {
      const payload: Record<string, boolean> = {}
      payload[field] = !item[field]
      await updateMonitoredPath(item.id, { path: item.path, ...payload })
      load()
    } catch { /* ignore */ }
  }

  const handleDelete = async (id: number) => {
    try {
      await deleteMonitoredPath(id)
      load()
    } catch { /* ignore */ }
  }

  return (
    <motion.div initial={{ opacity: 0 }} animate={{ opacity: 1 }}>
      <div className="mb-4 sm:mb-6">
        <h2 className="text-lg sm:text-xl font-bold text-[#212529]">
          性能监控路径管理
        </h2>
        <p className="text-xs sm:text-sm text-[#6c757d] mt-0.5">
          控制哪些 API 路径被采集和展示
        </p>
      </div>

      <div className="rounded-2xl bg-white border border-[#e9ecef] p-4 sm:p-6 space-y-4">
        {/* 添加新路径 */}
        <div className="flex flex-col sm:flex-row gap-2 items-start sm:items-end">
          <div className="flex-1 w-full">
            <label className="block text-xs font-medium text-[#6c757d] mb-1">路径</label>
            <input
              placeholder="/api/electricity/*"
              value={newPath}
              onChange={(e) => setNewPath(e.target.value)}
              className="w-full px-3 py-1.5 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm text-[#212529] placeholder-[#adb5bd] outline-none focus:border-[#FF7FAC] focus:ring-2 focus:ring-[#FF7FAC]/20 transition-all"
            />
          </div>
          <div className="w-full sm:w-48">
            <label className="block text-xs font-medium text-[#6c757d] mb-1">备注</label>
            <input
              placeholder="选填"
              value={newNote}
              onChange={(e) => setNewNote(e.target.value)}
              className="w-full px-3 py-1.5 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm text-[#212529] placeholder-[#adb5bd] outline-none focus:border-[#FF7FAC] focus:ring-2 focus:ring-[#FF7FAC]/20 transition-all"
            />
          </div>
          <button
            onClick={handleAdd}
            disabled={!newPath.trim() || saving}
            className="flex items-center gap-1.5 px-4 py-1.5 rounded-lg bg-[#FF7FAC] text-white text-sm font-medium hover:bg-[#F33B7C] disabled:opacity-50 disabled:cursor-not-allowed transition-all"
          >
            <LuPlus size={16} />
            添加
          </button>
        </div>

        {/* 路径列表 */}
        {loading ? (
          <div className="text-sm text-[#adb5bd] text-center py-8">加载中...</div>
        ) : paths.length === 0 ? (
          <div className="text-sm text-[#adb5bd] text-center py-8">
            暂无受控路径。添加路径后，未匹配的请求将不被采集。
          </div>
        ) : (
          <div className="space-y-2">
            {paths.map((item) => (
              <div
                key={item.id}
                className="flex items-center gap-3 px-4 py-3 rounded-xl bg-[#f8f9fa] border border-[#e9ecef]"
              >
                <span className="flex-1 text-sm font-mono text-[#212529] truncate">
                  {item.path}
                </span>
                {item.note && (
                  <span className="text-xs text-[#adb5bd] hidden sm:inline">{item.note}</span>
                )}
                <label className="flex items-center gap-1.5 text-xs text-[#6c757d] cursor-pointer">
                  <input
                    type="checkbox"
                    checked={item.enabled}
                    onChange={() => handleToggle(item, 'enabled')}
                    className="rounded border-[#ced4da] text-[#FF7FAC] focus:ring-[#FF7FAC]/30"
                  />
                  采集
                </label>
                <label className="flex items-center gap-1.5 text-xs text-[#6c757d] cursor-pointer">
                  <input
                    type="checkbox"
                    checked={item.visible}
                    onChange={() => handleToggle(item, 'visible')}
                    className="rounded border-[#ced4da] text-[#FF7FAC] focus:ring-[#FF7FAC]/30"
                  />
                  展示
                </label>
                <button
                  onClick={() => handleDelete(item.id)}
                  className="p-1.5 rounded-lg text-[#adb5bd] hover:text-[#ef4444] hover:bg-[#fef2f2] transition-all"
                >
                  <LuTrash2 size={16} />
                </button>
              </div>
            ))}
          </div>
        )}
      </div>
    </motion.div>
  );
}
