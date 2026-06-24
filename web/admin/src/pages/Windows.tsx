import { motion } from "framer-motion";
import { useCallback, useEffect, useState } from "react";

import {
  createWindow,
  deleteWindow,
  fetchWindows,
  type WindowPayload,
  updateWindow,
  type WindowRow,
} from "../api";
import DataTable, { type Column } from "../components/DataTable";

const campusOptions = [
  { value: 1, label: "本部" },
  { value: 2, label: "东区" },
];
const campusLabel = (id: number) =>
  campusOptions.find((o) => o.value === id)?.label || "-";

const cafeteriaOptions = [
  { value: 1, label: "一食堂", campus: 1 },
  { value: 2, label: "二食堂", campus: 1 },
  { value: 3, label: "三食堂", campus: 1 },
  { value: 4, label: "四食堂", campus: 1 },
  { value: 6, label: "六食堂", campus: 2 },
  { value: 7, label: "七食堂", campus: 2 },
  { value: 81, label: "八食堂一楼", campus: 2 },
  { value: 82, label: "八食堂二楼", campus: 2 },
  { value: 91, label: "九食堂一楼", campus: 2 },
  { value: 92, label: "九食堂二楼", campus: 2 },
  { value: 10, label: "东苑", campus: 2 },
  { value: 111, label: "西苑一楼", campus: 2 },
  { value: 112, label: "西苑二楼", campus: 2 },
  { value: 12, label: "风味食堂", campus: 2 },
];
const cafeLabel = (id: number) =>
  cafeteriaOptions.find((o) => o.value === id)?.label || "-";

export default function Windows() {
  const [data, setData] = useState<WindowRow[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(true);
  const [keyword, setKeyword] = useState("");
  const [filterCampus, setFilterCampus] = useState<number | undefined>(
    undefined,
  );
  const [showModal, setShowModal] = useState(false);
  const [editItem, setEditItem] = useState<WindowRow | null>(null);
  const [form, setForm] = useState<WindowPayload>({
    campus_id: 1,
    cafeteria_id: 1,
    name: "",
    desc: "",
    status: 1,
  });
  const pageSize = 20;

  const load = useCallback(() => {
    setLoading(true);
    fetchWindows(page, pageSize, {
      campus_id: filterCampus,
      keyword: keyword || undefined,
    })
      .then((res) => {
        setData(res.rows);
        setTotal(res.total);
      })
      .finally(() => setLoading(false));
  }, [filterCampus, keyword, page, pageSize]);

  useEffect(() => {
    load();
  }, [load]);

  const openCreate = () => {
    setEditItem(null);
    setForm({ campus_id: 1, cafeteria_id: 1, name: "", desc: "", status: 1 });
    setShowModal(true);
  };

  const openEdit = (item: WindowRow) => {
    setEditItem(item);
    setForm({
      campus_id: item.campus_id,
      cafeteria_id: item.cafeteria_id,
      name: item.name,
      desc: item.desc || "",
      status: item.status,
    });
    setShowModal(true);
  };

  const handleSave = async () => {
    if (!form.name.trim()) {
      return;
    }
    if (editItem) {
      await updateWindow(editItem.id, form);
    } else {
      await createWindow(form);
    }
    setShowModal(false);
    load();
  };

  const handleDelete = async (id: number) => {
    if (!confirm("确定删除？")) {
      return;
    }
    await deleteWindow(id);
    load();
  };

  const columns: Column<WindowRow>[] = [
    {
      key: "id",
      label: "ID",
      className: "text-[#adb5bd] w-12 hidden sm:table-cell",
    },
    { key: "name", label: "窗口名称" },
    {
      key: "cafeteria_id",
      label: "所属食堂",
      render: (row) => (
        <span className="text-xs">{cafeLabel(row.cafeteria_id)}</span>
      ),
    },
    {
      key: "campus_id",
      label: "校区",
      render: (row) => (
        <span className="text-xs">{campusLabel(row.campus_id)}</span>
      ),
    },
    {
      key: "desc",
      label: "描述",
      className:
        "hidden sm:table-cell text-xs text-[#6c757d] max-w-[200px] truncate",
    },
    {
      key: "status",
      label: "状态",
      render: (row) => (
        <span
          className={`inline-block px-2 py-0.5 rounded text-xs font-medium ${row.status ? "text-[#20c997] bg-[#20c997]/10" : "text-[#dc3545] bg-[#dc3545]/10"}`}
        >
          {row.status ? "营业中" : "已停业"}
        </span>
      ),
    },
    {
      key: "actions",
      label: "操作",
      render: (row) => (
        <div className="flex gap-2">
          <button
            onClick={() => openEdit(row)}
            className="text-xs text-[#0d6efd] hover:underline"
          >
            编辑
          </button>
          <button
            onClick={() => handleDelete(row.id)}
            className="text-xs text-[#dc3545] hover:underline"
          >
            删除
          </button>
        </div>
      ),
    },
  ];

  return (
    <motion.div initial={{ opacity: 0 }} animate={{ opacity: 1 }}>
      <div className="mb-4 sm:mb-6 flex items-center justify-between">
        <div>
          <h2 className="text-lg sm:text-xl font-bold text-[#212529]">
            窗口管理
          </h2>
          <p className="text-xs sm:text-sm text-[#6c757d] mt-0.5">
            管理食堂档口信息与营业状态
          </p>
        </div>
        <button
          onClick={openCreate}
          className="px-3 py-1.5 bg-[#FF7FAC] text-white text-sm rounded-lg hover:bg-[#F33B7C] transition-colors"
        >
          新增
        </button>
      </div>
      <div className="rounded-2xl bg-white border border-[#e9ecef] p-4 sm:p-6">
        <div className="flex flex-wrap items-center gap-3 mb-4">
          <input
            placeholder="搜索窗口名称"
            value={keyword}
            onChange={(e) => {
              setKeyword(e.target.value);
              setPage(1);
            }}
            className="w-full sm:w-48 px-3 py-1.5 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm outline-none focus:border-[#FF7FAC] focus:ring-2 focus:ring-[#FF7FAC]/20 transition-all"
          />
          <div className="relative w-full sm:w-32">
            <select
              value={filterCampus ?? ""}
              onChange={(e) => {
                setFilterCampus(
                  e.target.value === "" ? undefined : Number(e.target.value),
                );
                setPage(1);
              }}
              className="w-full appearance-none px-3 py-1.5 pr-8 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm text-[#212529] outline-none focus:border-[#FF7FAC] focus:ring-2 focus:ring-[#FF7FAC]/20 transition-all cursor-pointer"
            >
              <option value="">全部校区</option>
              {campusOptions.map((o) => (
                <option key={o.value} value={o.value}>
                  {o.label}
                </option>
              ))}
            </select>
            <svg
              className="pointer-events-none absolute right-2.5 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-[#adb5bd]"
              fill="none"
              stroke="currentColor"
              viewBox="0 0 24 24"
            >
              <path
                strokeLinecap="round"
                strokeLinejoin="round"
                strokeWidth={2}
                d="M19 9l-7 7-7-7"
              />
            </svg>
          </div>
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

      {showModal && (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center bg-black/30 backdrop-blur-sm"
          onClick={() => setShowModal(false)}
        >
          <div
            className="bg-white rounded-2xl p-6 w-full max-w-md mx-4 shadow-xl"
            onClick={(e) => e.stopPropagation()}
          >
            <h3 className="text-lg font-bold text-[#212529] mb-4">
              {editItem ? "编辑窗口" : "新增窗口"}
            </h3>
            <div className="space-y-3">
              <div className="relative">
                <select
                  value={form.campus_id}
                  onChange={(e) => {
                    const c = Number(e.target.value);
                    setForm({
                      ...form,
                      campus_id: c,
                      cafeteria_id:
                        cafeteriaOptions.find((o) => o.campus === c)?.value ||
                        1,
                    });
                  }}
                  className="w-full appearance-none px-3 py-2 pr-8 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm text-[#212529] outline-none focus:border-[#FF7FAC] transition-all cursor-pointer"
                >
                  {campusOptions.map((o) => (
                    <option key={o.value} value={o.value}>
                      {o.label}
                    </option>
                  ))}
                </select>
                <svg
                  className="pointer-events-none absolute right-2.5 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-[#adb5bd]"
                  fill="none"
                  stroke="currentColor"
                  viewBox="0 0 24 24"
                >
                  <path
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    strokeWidth={2}
                    d="M19 9l-7 7-7-7"
                  />
                </svg>
              </div>
              <div className="relative">
                <select
                  value={form.cafeteria_id}
                  onChange={(e) =>
                    setForm({ ...form, cafeteria_id: Number(e.target.value) })
                  }
                  className="w-full appearance-none px-3 py-2 pr-8 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm text-[#212529] outline-none focus:border-[#FF7FAC] transition-all cursor-pointer"
                >
                  <option value={0}>选择食堂</option>
                  {cafeteriaOptions
                    .filter((o) => o.campus === form.campus_id)
                    .map((o) => (
                      <option key={o.value} value={o.value}>
                        {o.label}
                      </option>
                    ))}
                </select>
                <svg
                  className="pointer-events-none absolute right-2.5 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-[#adb5bd]"
                  fill="none"
                  stroke="currentColor"
                  viewBox="0 0 24 24"
                >
                  <path
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    strokeWidth={2}
                    d="M19 9l-7 7-7-7"
                  />
                </svg>
              </div>
              <input
                placeholder="窗口名称（如：红烧肉窗口）"
                value={form.name}
                onChange={(e) => setForm({ ...form, name: e.target.value })}
                className="w-full px-3 py-2 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm outline-none focus:border-[#FF7FAC] transition-all"
              />
              <input
                placeholder="描述（可选）"
                value={form.desc}
                onChange={(e) => setForm({ ...form, desc: e.target.value })}
                className="w-full px-3 py-2 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm outline-none focus:border-[#FF7FAC] transition-all"
              />
              <label className="flex items-center gap-2 text-sm text-[#6c757d]">
                <input
                  type="checkbox"
                  checked={form.status === 1}
                  onChange={(e) =>
                    setForm({ ...form, status: e.target.checked ? 1 : 0 })
                  }
                />
                正常营业
              </label>
            </div>
            <div className="flex justify-end gap-3 mt-6">
              <button
                onClick={() => setShowModal(false)}
                className="px-4 py-2 text-sm text-[#6c757d] hover:bg-[#f1f3f5] rounded-lg transition-colors"
              >
                取消
              </button>
              <button
                onClick={handleSave}
                className="px-4 py-2 text-sm bg-[#FF7FAC] text-white rounded-lg hover:bg-[#F33B7C] transition-colors"
              >
                保存
              </button>
            </div>
          </div>
        </div>
      )}
    </motion.div>
  );
}
