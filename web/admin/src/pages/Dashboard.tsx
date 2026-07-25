import { motion } from "framer-motion";
import { useEffect, useState } from "react";
import {
  LuActivity,
  LuCircleAlert,
  LuCircleCheck,
  LuClock,
} from "react-icons/lu";

import {
  fetchPerfSummary,
  type PathSummary,
  type PerfSummaryData,
} from "../api";
import DataTable, { type Column } from "../components/DataTable";

function statusBadge(successRate: number) {
  if (successRate >= 95) {
    return { label: "健康", class: "bg-emerald-100 text-emerald-700" };
  }
  if (successRate >= 80) {
    return { label: "警告", class: "bg-amber-100 text-amber-700" };
  }
  return { label: "异常", class: "bg-red-100 text-red-700" };
}

export default function Dashboard() {
  const [summary, setSummary] = useState<PerfSummaryData | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    fetchPerfSummary()
      .then((s) => setSummary(s))
      .finally(() => setLoading(false));
  }, []);

  if (loading) {
    return (
      <div className="flex items-center justify-center min-h-[60vh]">
        <div className="w-6 h-6 border-2 border-[#FF7FAC]/30 border-t-[#FF7FAC] rounded-full animate-spin" />
      </div>
    );
  }

  if (!summary) {return null;}

  const pathColumns: Column<PathSummary>[] = [
    {
      key: "name",
      label: "接口路径",
      className: "font-mono text-xs max-w-[300px] truncate",
    },
    {
      key: "module",
      label: "模块",
      className: "text-xs text-[#6c757d]",
      render: (r) => r.module || "-",
    },
    {
      key: "request_count",
      label: "请求数",
      className: "text-right",
      render: (r) => r.request_count.toLocaleString(),
    },
    {
      key: "success_rate",
      label: "成功率",
      className: "text-right",
      render: (r) => {
        const badge = statusBadge(r.success_rate);
        return (
          <span className={`inline-block px-2 py-0.5 rounded-full text-xs font-medium ${badge.class}`}>
            {r.success_rate.toFixed(1)}%
          </span>
        );
      },
    },
    {
      key: "avg_latency_ms",
      label: "平均延时",
      className: "text-right font-mono text-xs",
      render: (r) => `${r.avg_latency_ms}ms`,
    },
  ];

  return (
    <motion.div
      initial={{ opacity: 0 }}
      animate={{ opacity: 1 }}
      className="space-y-4 sm:space-y-6"
    >
      <div className="hidden sm:block">
        <h2 className="text-xl font-bold text-[#212529]">监控概览</h2>
        <p className="text-sm text-[#6c757d] mt-0.5">近 24 小时系统性能</p>
      </div>

      {/* Stats grid */}
      <div className="grid grid-cols-2 lg:grid-cols-4 gap-3 sm:gap-4">
        <div className="rounded-2xl bg-white border border-[#e9ecef] p-4 sm:p-5">
          <div className="flex items-center gap-2 text-[#6c757d] text-xs mb-2">
            <LuActivity size={14} className="text-[#F33B7C]" />
            总请求数
          </div>
          <div className="text-2xl sm:text-3xl font-bold text-[#212529]">
            {summary.total_requests.toLocaleString()}
          </div>
        </div>
        <div className="rounded-2xl bg-white border border-[#e9ecef] p-4 sm:p-5">
          <div className="flex items-center gap-2 text-[#6c757d] text-xs mb-2">
            <LuCircleCheck size={14} className="text-emerald-500" />
            成功率
          </div>
          <div className="text-2xl sm:text-3xl font-bold text-emerald-600">
            {summary.success_rate.toFixed(1)}%
          </div>
        </div>
        <div className="rounded-2xl bg-white border border-[#e9ecef] p-4 sm:p-5">
          <div className="flex items-center gap-2 text-[#6c757d] text-xs mb-2">
            <LuCircleAlert size={14} className="text-red-500" />
            错误率
          </div>
          <div className="text-2xl sm:text-3xl font-bold text-red-500">
            {summary.error_rate.toFixed(1)}%
          </div>
        </div>
        <div className="rounded-2xl bg-white border border-[#e9ecef] p-4 sm:p-5">
          <div className="flex items-center gap-2 text-[#6c757d] text-xs mb-2">
            <LuClock size={14} className="text-[#fd7e14]" />
            平均延时
          </div>
          <div className="text-2xl sm:text-3xl font-bold text-[#212529]">
            {summary.avg_latency_ms}
            <span className="text-sm font-normal text-[#6c757d] ml-1">ms</span>
          </div>
        </div>
      </div>

      {/* Path health summary */}
      <div className="grid grid-cols-3 gap-3 sm:gap-4">
        <div className="rounded-2xl bg-white border border-[#e9ecef] p-4 text-center">
          <div className="text-xs text-[#6c757d] mb-1">监控路径</div>
          <div className="text-xl font-bold text-[#212529]">{summary.paths.length}</div>
        </div>
        <div className="rounded-2xl bg-white border border-[#e9ecef] p-4 text-center">
          <div className="text-xs text-[#6c757d] mb-1">错误率 ≥ 20%</div>
          <div className="text-xl font-bold text-red-500">
            {summary.paths.filter((p) => p.success_rate < 80).length}
          </div>
        </div>
        <div className="rounded-2xl bg-white border border-[#e9ecef] p-4 text-center">
          <div className="text-xs text-[#6c757d] mb-1">良好 (≥95%)</div>
          <div className="text-xl font-bold text-emerald-600">
            {summary.paths.filter((p) => p.success_rate >= 95).length}
          </div>
        </div>
      </div>

      {/* Paths table */}
      <div className="rounded-2xl bg-white border border-[#e9ecef] p-4 sm:p-6">
        <h3 className="text-sm font-semibold text-[#212529] mb-4">
          接口详情
        </h3>
        <DataTable
          columns={pathColumns}
          rows={summary.paths}
          page={1}
          total={summary.paths.length}
          pageSize={50}
          onPageChange={() => {}}
        />
      </div>
    </motion.div>
  );
}
