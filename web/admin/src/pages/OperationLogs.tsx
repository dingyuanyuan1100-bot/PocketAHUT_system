import { motion } from "framer-motion";
import { useEffect, useState } from "react";

import { fetchOperationLogs, type OperationLogRow } from "../api";
import DataTable, { type Column } from "../components/DataTable";

const typeLabels: Record<number, string> = {
  1: "用户",
  2: "晚寝",
  3: "教务",
  4: "VPN",
  5: "电费",
  6: "空教室",
  7: "洗衣",
  8: "新闻",
};

export default function OperationLogs() {
  const [data, setData] = useState<OperationLogRow[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [loading, setLoading] = useState(true)
  const [filterUser, setFilterUser] = useState('')
  const [filterAction, setFilterAction] = useState('')
  const [filterSuccess, setFilterSuccess] = useState<number | undefined>(undefined)
  const [filterType, setFilterType] = useState<number | undefined>(undefined)
  const pageSize = 20

  useEffect(() => {
    setLoading(true);
    fetchOperationLogs({
      page,
      size: pageSize,
      user_id: filterUser || undefined,
      action: filterAction || undefined,
      success: filterSuccess,
      type: filterType,
    })
      .then((res) => {
        setData(res.rows);
        setTotal(res.total);
      })
      .finally(() => setLoading(false))
  }, [page, filterUser, filterAction, filterSuccess, filterType])

  const columns: Column<OperationLogRow>[] = [
    {
      key: "id",
      label: "ID",
      className: "text-[#adb5bd] w-12 hidden sm:table-cell",
    },
    { key: "username", label: "用户" },
    { key: "action", label: "操作", className: "font-mono text-xs" },
    {
      key: "type",
      label: "子系统",
      className: "hidden sm:table-cell",
      render: (row) => (
        <span className="text-xs text-[#6c757d]">
          {typeLabels[row.type] || "-"}
        </span>
      ),
    },
    {
      key: "success",
      label: "状态",
      render: (row) => (
        <span
          className={`inline-block px-2 py-0.5 rounded text-xs font-medium ${
            row.success
              ? "text-[#20c997] bg-[#20c997]/10"
              : "text-[#dc3545] bg-[#dc3545]/10"
          }`}
        >
          {row.success ? "成功" : "失败"}
        </span>
      ),
    },
    {
      key: "ip",
      label: "IP",
      className: "font-mono text-xs hidden lg:table-cell",
    },
    {
      key: "error_message",
      label: "错误",
      className: "hidden lg:table-cell",
      render: (row) => (
        <span className="text-xs text-[#6c757d] max-w-[120px] truncate block">
          {row.error_message || "-"}
        </span>
      ),
    },
    {
      key: "created_at",
      label: "时间",
      className: "hidden sm:table-cell",
      render: (row) => {
        const d = new Date(row.created_at);
        return (
          <span className="text-xs text-[#6c757d] whitespace-nowrap">
            {d.toLocaleString("zh-CN")}
          </span>
        );
      },
    },
  ];

  return (
    <motion.div initial={{ opacity: 0 }} animate={{ opacity: 1 }}>
      <div className="mb-4 sm:mb-6">
        <h2 className="text-lg sm:text-xl font-bold text-[#212529]">
          操作日志
        </h2>
        <p className="text-xs sm:text-sm text-[#6c757d] mt-0.5">
          用户关键操作记录
        </p>
      </div>
      <div className="rounded-2xl bg-white border border-[#e9ecef] p-4 sm:p-6">
        <div className="flex flex-col sm:flex-row items-start sm:items-center gap-3 mb-4 flex-wrap">
          <input
            placeholder="筛选用户 ID"
            value={filterUser}
            onChange={(e) => {
              setFilterUser(e.target.value);
              setPage(1);
            }}
            className="w-full sm:w-48 px-3 py-1.5 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm text-[#212529] placeholder-[#adb5bd] outline-none focus:border-[#FF7FAC] focus:ring-2 focus:ring-[#FF7FAC]/20 transition-all"
          />
          <input
            placeholder="筛选操作标识"
            value={filterAction}
            onChange={(e) => {
              setFilterAction(e.target.value);
              setPage(1);
            }}
            className="w-full sm:w-48 px-3 py-1.5 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm text-[#212529] placeholder-[#adb5bd] outline-none focus:border-[#FF7FAC] focus:ring-2 focus:ring-[#FF7FAC]/20 transition-all"
          />
          <div className="relative w-full sm:w-28">
            <select
              value={filterSuccess ?? ''}
              onChange={(e) => { setFilterSuccess(e.target.value === '' ? undefined : Number(e.target.value)); setPage(1) }}
              className="w-full appearance-none px-3 py-1.5 pr-8 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm text-[#212529] outline-none focus:border-[#FF7FAC] focus:ring-2 focus:ring-[#FF7FAC]/20 transition-all cursor-pointer"
            >
              <option value="">全部状态</option>
              <option value="1">成功</option>
              <option value="0">失败</option>
            </select>
            <svg className="pointer-events-none absolute right-2.5 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-[#adb5bd]" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 9l-7 7-7-7" /></svg>
          </div>
          <div className="relative w-full sm:w-28">
            <select
              value={filterType ?? ''}
              onChange={(e) => { setFilterType(e.target.value === '' ? undefined : Number(e.target.value)); setPage(1) }}
              className="w-full appearance-none px-3 py-1.5 pr-8 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm text-[#212529] outline-none focus:border-[#FF7FAC] focus:ring-2 focus:ring-[#FF7FAC]/20 transition-all cursor-pointer"
            >
              <option value="">全部子系统</option>
              <option value="1">用户</option>
              <option value="2">晚寝</option>
              <option value="3">教务</option>
              <option value="4">VPN</option>
              <option value="5">电费</option>
              <option value="6">空教室</option>
              <option value="7">洗衣</option>
              <option value="8">新闻</option>
            </select>
            <svg className="pointer-events-none absolute right-2.5 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-[#adb5bd]" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 9l-7 7-7-7" /></svg>
          </div>
          {(filterUser || filterAction || filterSuccess !== undefined || filterType !== undefined) && (
            <button
              onClick={() => { setFilterUser(''); setFilterAction(''); setFilterSuccess(undefined); setFilterType(undefined); setPage(1) }}
              className="text-xs text-[#adb5bd] hover:text-[#6c757d] transition-colors"
            >
              清除筛选
            </button>
          )}
        </div>
        <div className="-mx-4 sm:mx-0">
          <DataTable
            columns={columns}
            rows={data}
            page={page}
            total={total}
            pageSize={pageSize}
            onPageChange={setPage}
            loading={loading}
          />
        </div>
      </div>
    </motion.div>
  );
}
