import { motion } from "framer-motion";
import { useEffect, useState } from "react";
import { fetchLoginLogs, type LoginLogRow } from "../api";
import DataTable, { type Column } from "../components/DataTable";

const typeLabels: Record<number, string> = {
  1: "密码",
  2: "微信",
  3: "注册",
  4: "VPN",
  5: "教务",
  6: "晚寝",
  7: "电费",
};

export default function LoginLogs() {
  const [data, setData] = useState<LoginLogRow[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(true);
  const [filterUser, setFilterUser] = useState("");
  const pageSize = 20;

  useEffect(() => {
    setLoading(true);
    fetchLoginLogs({ page, size: pageSize, user_id: filterUser || undefined })
      .then((res) => {
        setData(res.rows);
        setTotal(res.total);
      })
      .finally(() => setLoading(false));
  }, [page, filterUser]);

  const columns: Column<LoginLogRow>[] = [
    {
      key: "id",
      label: "ID",
      className: "text-[#adb5bd] w-12 hidden sm:table-cell",
    },
    { key: "username", label: "用户" },
    {
      key: "type",
      label: "类型",
      render: (row) => (
        <span className="text-xs text-[#212529]">
          {typeLabels[row.type] || `-`}
        </span>
      ),
    },
    {
      key: "ip",
      label: "IP",
      className: "font-mono text-xs hidden sm:table-cell",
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
      key: "fail_reason",
      label: "原因",
      className: "hidden lg:table-cell",
      render: (row) => (
        <span className="text-xs text-[#6c757d] max-w-[120px] truncate block">
          {row.fail_reason || "-"}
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
          登录日志
        </h2>
        <p className="text-xs sm:text-sm text-[#6c757d] mt-0.5">
          用户登录成功/失败记录
        </p>
      </div>
      <div className="rounded-2xl bg-white border border-[#e9ecef] p-4 sm:p-6">
        <div className="flex flex-col sm:flex-row items-start sm:items-center gap-3 mb-4">
          <input
            placeholder="筛选用户 ID"
            value={filterUser}
            onChange={(e) => {
              setFilterUser(e.target.value);
              setPage(1);
            }}
            className="w-full sm:w-48 px-3 py-1.5 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm text-[#212529] placeholder-[#adb5bd] outline-none focus:border-[#FF7FAC] focus:ring-2 focus:ring-[#FF7FAC]/20 transition-all"
          />
          {filterUser && (
            <button
              onClick={() => {
                setFilterUser("");
                setPage(1);
              }}
              className="text-xs text-[#adb5bd] hover:text-[#6c757d] transition-colors"
            >
              清除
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
