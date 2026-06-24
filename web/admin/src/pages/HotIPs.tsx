import { motion } from "framer-motion";
import { useEffect, useState } from "react";

import { fetchHotIPs, type HotIPRow } from "../api";
import DataTable, { type Column } from "../components/DataTable";

export default function HotIPs() {
  const [data, setData] = useState<HotIPRow[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    fetchHotIPs()
      .then(setData)
      .finally(() => setLoading(false));
  }, []);

  const columns: Column<HotIPRow>[] = [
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
    <motion.div initial={{ opacity: 0 }} animate={{ opacity: 1 }}>
      <div className="mb-4 sm:mb-6">
        <h2 className="text-lg sm:text-xl font-bold text-[#212529]">
          高频访问检测
        </h2>
        <p className="text-xs sm:text-sm text-[#6c757d] mt-0.5">
          请求频率超过平均值 3 倍的 IP 将被标记
        </p>
      </div>
      <div className="rounded-2xl bg-white border border-[#e9ecef] p-4 sm:p-6">
        <div className="-mx-4 sm:mx-0">
          <DataTable
            columns={columns}
            rows={data}
            page={1}
            total={data.length}
            pageSize={50}
            onPageChange={() => {}}
            loading={loading}
          />
        </div>
      </div>
    </motion.div>
  );
}
