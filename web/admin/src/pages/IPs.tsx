import { motion } from "framer-motion";
import { useEffect, useState } from "react";

import { fetchIPs, type IPStatsRow } from "../api";
import DataTable, { type Column } from "../components/DataTable";

export default function IPs() {
  const [data, setData] = useState<IPStatsRow[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(true);
  const pageSize = 20;

  useEffect(() => {
    setLoading(true);
    fetchIPs(page, pageSize)
      .then((res) => {
        setData(res.rows);
        setTotal(res.total);
      })
      .finally(() => setLoading(false));
  }, [page]);

  const columns: Column<IPStatsRow>[] = [
    { key: "ip", label: "IP", className: "font-mono" },
    { key: "request_count", label: "请求数", className: "text-right" },
    {
      key: "user_ids",
      label: "用户",
      className: "hidden sm:table-cell",
      render: (row) => (
        <div className="flex flex-wrap gap-1">
          {row.user_ids.map((uid) => (
            <span
              key={uid}
              className="inline-block px-1.5 py-0.5 rounded bg-[#f1f3f5] text-[#6c757d] text-[11px]"
            >
              {uid}
            </span>
          ))}
        </div>
      ),
    },
    {
      key: "paths",
      label: "操作的接口",
      className: "hidden lg:table-cell",
      render: (row) => (
        <div className="flex flex-wrap gap-1 max-w-xs">
          {row.paths.slice(0, 5).map((p) => (
            <span
              key={p}
              className="inline-block px-1.5 py-0.5 rounded bg-[#f1f3f5] text-[#6c757d] text-[11px] font-mono truncate max-w-[100px]"
            >
              {p}
            </span>
          ))}
          {row.paths.length > 5 && (
            <span className="text-xs text-[#adb5bd]">
              +{row.paths.length - 5}
            </span>
          )}
        </div>
      ),
    },
    {
      key: "last_request",
      label: "最后请求",
      className: "hidden sm:table-cell",
      render: (row) => {
        const d = new Date(row.last_request);
        return (
          <span className="text-[#6c757d] text-xs">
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
          IP 请求统计
        </h2>
        <p className="text-xs sm:text-sm text-[#6c757d] mt-0.5">
          按 IP 维度统计今日请求量
        </p>
      </div>
      <div className="rounded-2xl bg-white border border-[#e9ecef] p-4 sm:p-6">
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
