import { motion } from "framer-motion";
import { useEffect, useState } from "react";
import {
  LuActivity,
  LuCalendarDays,
  LuChartBarBig,
  LuGlobe,
  LuUsers,
} from "react-icons/lu";
import {
  Bar,
  BarChart,
  CartesianGrid,
  Line,
  LineChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";

import {
  fetchHotIPs,
  fetchSummary,
  type DailyCount,
  type HotIPRow,
  type SummaryData,
} from "../api";
import DataTable, { type Column } from "../components/DataTable";
import StatCard from "../components/StatCard";

export default function Dashboard() {
  const [summary, setSummary] = useState<SummaryData | null>(null);
  const [hotIPs, setHotIPs] = useState<HotIPRow[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    Promise.all([fetchSummary(), fetchHotIPs()])
      .then(([s, h]) => {
        setSummary(s);
        setHotIPs(h);
      })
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

  const hourlyData = summary.hourly.map((v, i) => ({
    hour: `${String(i).padStart(2, "0")}:00`,
    count: v,
  }));

  // 周趋势数据：将日期简化为 MM/DD
  const weeklyData = (summary.weekly_requests || []).map((d: DailyCount) => ({
    date: d.date.slice(5),
    count: d.count,
  }));

  const topPathColumns: Column<{ path: string; count: number }>[] = [
    { key: "path", label: "接口路径", className: "font-mono text-xs" },
    { key: "count", label: "调用次数", className: "text-right" },
  ];

  const hotIPColumns: Column<HotIPRow>[] = [
    { key: "ip", label: "IP", className: "font-mono" },
    { key: "requests", label: "请求数", className: "text-right" },
    {
      key: "threshold",
      label: "阈值",
      className: "text-right text-[#6c757d] hidden sm:table-cell",
    },
    {
      key: "risk",
      label: "风险",
      render: (row) => {
        const map: Record<string, { color: string; label: string }> = {
          high: { color: "text-[#dc3545] bg-[#dc3545]/10", label: "高危" },
          medium: { color: "text-[#fd7e14] bg-[#fd7e14]/10", label: "中危" },
          low: { color: "text-[#20c997] bg-[#20c997]/10", label: "低危" },
        };
        const style = map[row.risk] || {
          color: "text-[#6c757d] bg-[#f1f3f5]",
          label: row.risk,
        };
        return (
          <span
            className={`inline-block px-2 py-0.5 rounded text-xs font-medium ${style.color}`}
          >
            {style.label}
          </span>
        );
      },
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
        <p className="text-sm text-[#6c757d] mt-0.5">系统运行状态与请求统计</p>
      </div>

      {/* Stats grid: 2 cols on mobile, 4 on desktop */}
      <div className="grid grid-cols-2 lg:grid-cols-4 gap-3 sm:gap-4">
        <StatCard
          label="今日请求数"
          value={summary.today_requests}
          icon={<LuActivity size={18} />}
          color="text-[#F33B7C]"
        />
        <StatCard
          label="活跃用户"
          value={summary.today_users}
          icon={<LuUsers size={18} />}
          color="text-[#0d6efd]"
        />
        <StatCard
          label="活跃 IP"
          value={summary.today_ips}
          icon={<LuGlobe size={18} />}
          color="text-[#20c997]"
        />
        <StatCard
          label="今日峰值"
          value={Math.max(...summary.hourly)}
          icon={<LuChartBarBig size={18} />}
          color="text-[#fd7e14]"
        />
      </div>

      {/* Weekly trend chart */}
      <div className="rounded-2xl bg-white border border-[#e9ecef] p-4 sm:p-6">
        <div className="flex items-center gap-2 mb-4 sm:mb-6">
          <LuCalendarDays size={16} className="text-[#6c757d]" />
          <h3 className="text-sm font-semibold text-[#212529]">
            近 7 日请求趋势
          </h3>
        </div>
        <div className="h-48 sm:h-64">
          <ResponsiveContainer width="100%" height="100%">
            <LineChart
              data={weeklyData}
              margin={{ top: 8, right: 8, bottom: 0, left: -20 }}
            >
              <CartesianGrid strokeDasharray="3 3" stroke="#f1f3f5" />
              <XAxis
                dataKey="date"
                tick={{ fill: "#6c757d", fontSize: 11 }}
                axisLine={false}
                tickLine={false}
              />
              <YAxis
                tick={{ fill: "#6c757d", fontSize: 11 }}
                axisLine={false}
                tickLine={false}
                width={35}
              />
              <Tooltip
                contentStyle={{
                  background: "#fff",
                  border: "1px solid #e9ecef",
                  borderRadius: "12px",
                  color: "#212529",
                  fontSize: "13px",
                  boxShadow: "0 4px 12px rgba(0,0,0,0.08)",
                }}
              />
              <Line
                type="monotone"
                dataKey="count"
                stroke="#0d6efd"
                strokeWidth={2}
                dot={{ fill: "#0d6efd", r: 3, strokeWidth: 0 }}
                activeDot={{
                  r: 5,
                  fill: "#0d6efd",
                  stroke: "#fff",
                  strokeWidth: 2,
                }}
              />
            </LineChart>
          </ResponsiveContainer>
        </div>
      </div>

      {/* Hourly chart */}
      <div className="rounded-2xl bg-white border border-[#e9ecef] p-4 sm:p-6">
        <h3 className="text-sm font-semibold text-[#212529] mb-4 sm:mb-6">
          时段分布
        </h3>
        <div className="h-48 sm:h-64">
          <ResponsiveContainer width="100%" height="100%">
            <BarChart data={hourlyData} barCategoryGap="20%">
              <CartesianGrid strokeDasharray="3 3" stroke="#f1f3f5" />
              <XAxis
                dataKey="hour"
                tick={{ fill: "#6c757d", fontSize: 11 }}
                axisLine={false}
                tickLine={false}
                interval="preserveStartEnd"
              />
              <YAxis
                tick={{ fill: "#6c757d", fontSize: 11 }}
                axisLine={false}
                tickLine={false}
                width={35}
              />
              <Tooltip
                contentStyle={{
                  background: "#fff",
                  border: "1px solid #e9ecef",
                  borderRadius: "12px",
                  color: "#212529",
                  fontSize: "13px",
                  boxShadow: "0 4px 12px rgba(0,0,0,0.08)",
                }}
                cursor={{ fill: "rgba(255,127,172,0.08)" }}
              />
              <Bar
                dataKey="count"
                fill="#FF7FAC"
                radius={[4, 4, 0, 0]}
                maxBarSize={24}
              />
            </BarChart>
          </ResponsiveContainer>
        </div>
      </div>

      {/* Two column: stack on mobile */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4 sm:gap-6">
        <div className="rounded-2xl bg-white border border-[#e9ecef] p-4 sm:p-6">
          <h3 className="text-sm font-semibold text-[#212529] mb-4">
            调用最多的接口
          </h3>
          <div className="-mx-4 sm:mx-0">
            <DataTable
              columns={topPathColumns}
              rows={summary.top_paths}
              page={1}
              total={summary.top_paths.length}
              pageSize={10}
              onPageChange={() => {}}
            />
          </div>
        </div>

        <div className="rounded-2xl bg-white border border-[#e9ecef] p-4 sm:p-6">
          <div className="flex items-center justify-between mb-4">
            <h3 className="text-sm font-semibold text-[#212529]">
              高频 IP 检测
            </h3>
            {hotIPs.length > 0 && (
              <span className="text-xs text-[#fd7e14] bg-[#fd7e14]/10 px-2 py-0.5 rounded-full">
                {hotIPs.length} 个异常
              </span>
            )}
          </div>
          <div className="-mx-4 sm:mx-0">
            {hotIPs.length > 0 ? (
              <DataTable
                columns={hotIPColumns}
                rows={hotIPs}
                page={1}
                total={hotIPs.length}
                pageSize={10}
                onPageChange={() => {}}
              />
            ) : (
              <div className="text-center py-12 text-[#adb5bd] text-sm">
                暂无高频访问
              </div>
            )}
          </div>
        </div>
      </div>
    </motion.div>
  );
}
