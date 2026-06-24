import { motion } from "framer-motion";

export interface Column<T> {
  key: string;
  label: string;
  render?: (row: T) => React.ReactNode;
  className?: string;
}

interface Props<T> {
  columns: Column<T>[];
  rows: T[];
  page: number;
  total: number;
  pageSize: number;
  onPageChange: (page: number) => void;
  loading?: boolean;
}

export default function DataTable<T extends Record<string, any>>({
  columns,
  rows,
  page,
  total,
  pageSize,
  onPageChange,
  loading,
}: Props<T>) {
  const totalPages = Math.ceil(total / pageSize);

  if (loading) {
    return (
      <div className="flex items-center justify-center py-16 sm:py-20">
        <div className="w-5 h-5 sm:w-6 sm:h-6 border-2 border-[#FF7FAC]/30 border-t-[#FF7FAC] rounded-full animate-spin" />
      </div>
    );
  }

  if (rows.length === 0) {
    return (
      <div className="text-center py-16 sm:py-20 text-[#adb5bd] text-sm">
        暂无数据
      </div>
    );
  }

  const getPageNumbers = () => {
    const pages: number[] = [];
    if (totalPages <= 5) {
      for (let i = 1; i <= totalPages; i++) {pages.push(i);}
    } else if (page <= 3) {
      for (let i = 1; i <= 5; i++) {pages.push(i);}
    } else if (page >= totalPages - 2) {
      for (let i = totalPages - 4; i <= totalPages; i++) {pages.push(i);}
    } else {
      for (let i = page - 2; i <= page + 2; i++) {pages.push(i);}
    }
    return pages;
  };

  return (
    <div>
      {/* Horizontally scrollable table on mobile */}
      <div className="overflow-x-auto -mx-4 sm:mx-0 px-4 sm:px-0">
        <table className="w-full min-w-[500px] sm:min-w-0">
          <thead>
            <tr className="border-b border-[#e9ecef]">
              {columns.map((col) => (
                <th
                  key={col.key}
                  className={`text-left text-xs font-medium text-[#6c757d] uppercase tracking-wider px-3 py-3 first:pl-0 last:pr-0 ${col.className || ""}`}
                >
                  {col.label}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {rows.map((row, i) => (
              <motion.tr
                key={row.id ?? i}
                initial={{ opacity: 0 }}
                animate={{ opacity: 1 }}
                transition={{ delay: i * 0.02 }}
                className="border-b border-[#e9ecef] hover:bg-[#f8f9fa] transition-colors"
              >
                {columns.map((col) => {
                  const isHidden = col.className?.includes("hidden");
                  return (
                    <td
                      key={col.key}
                      className={`px-3 py-3 text-sm text-[#495057] first:pl-0 last:pr-0 ${col.className || ""}`}
                    >
                      {col.render
                        ? col.render(row)
                        : String(row[col.key] ?? "-")}
                    </td>
                  );
                })}
              </motion.tr>
            ))}
          </tbody>
        </table>
      </div>

      {/* Pagination */}
      {totalPages > 1 && (
        <div className="flex items-center justify-center gap-1 mt-4 sm:mt-5 flex-wrap">
          <button
            disabled={page <= 1}
            onClick={() => onPageChange(page - 1)}
            className="px-2 sm:px-3 py-1.5 rounded-lg text-xs text-[#6c757d] hover:text-[#212529] hover:bg-[#f1f3f5] disabled:opacity-30 disabled:cursor-not-allowed transition-colors"
          >
            上一页
          </button>
          {getPageNumbers().map((p) => (
            <button
              key={p}
              onClick={() => onPageChange(p)}
              className={`w-7 h-7 sm:w-8 sm:h-8 rounded-lg text-xs font-medium transition-all ${
                p === page
                  ? "bg-[#FF7FAC] text-white shadow-sm"
                  : "text-[#6c757d] hover:text-[#212529] hover:bg-[#f1f3f5]"
              }`}
            >
              {p}
            </button>
          ))}
          <button
            disabled={page >= totalPages}
            onClick={() => onPageChange(page + 1)}
            className="px-2 sm:px-3 py-1.5 rounded-lg text-xs text-[#6c757d] hover:text-[#212529] hover:bg-[#f1f3f5] disabled:opacity-30 disabled:cursor-not-allowed transition-colors"
          >
            下一页
          </button>
          <span className="text-xs text-[#adb5bd] ml-1 sm:ml-2">
            共 {total} 条
          </span>
        </div>
      )}
    </div>
  );
}
