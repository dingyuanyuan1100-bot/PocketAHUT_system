import { motion } from "framer-motion";
import { useEffect, useState } from "react";

import { fetchOperationLogs, type OperationLogRow } from "../api";
import DataTable, { type Column } from "../components/DataTable";
import SelectWithArrow from "../components/SelectWithArrow";
import StatusBadge from "../components/StatusBadge";
import { operationTypeLabels } from "../constants/logs";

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
          {operationTypeLabels[row.type] || "-"}
        </span>
      ),
    },
    {
      key: "success",
      label: "状态",
      render: (row) => (
        <StatusBadge variant={row.success ? 'success' : 'danger'}>
          {row.success ? "成功" : "失败"}
        </StatusBadge>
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
          <SelectWithArrow
            value={filterSuccess ?? ''}
            onChange={(e) => { setFilterSuccess(e.target.value === '' ? undefined : Number(e.target.value)); setPage(1) }}
            placeholder="全部状态"
            options={[{ value: '1', label: '成功' }, { value: '0', label: '失败' }]}
            className="w-full sm:w-28"
          />
          <SelectWithArrow
            value={filterType ?? ''}
            onChange={(e) => { setFilterType(e.target.value === '' ? undefined : Number(e.target.value)); setPage(1) }}
            placeholder="全部子系统"
            options={Object.entries(operationTypeLabels).map(([value, label]) => ({ value, label }))}
            className="w-full sm:w-28"
          />
          {(filterUser || filterAction || filterSuccess !== undefined || filterType !== undefined) && (
            <button
              onClick={() => { setFilterUser(''); setFilterAction(''); setFilterSuccess(undefined); setFilterType(undefined); setPage(1) }}
              className="text-xs text-[#adb5bd] hover:text-[#6c757d] transition-colors"
            >
              清除筛选
            </button>
          )}
        </div>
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
    </motion.div>
  );
}
