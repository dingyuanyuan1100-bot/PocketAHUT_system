import { motion } from "framer-motion";
import { useCallback, useEffect, useRef, useState } from "react";

import {
  batchCreateDishes,
  createDish,
  deleteDish,
  fetchDishCategories,
  fetchDishes,
  fetchWindows,
  updateDish,
  type BatchDishItem,
  type DishCategoryRow,
  type DishPayload,
  type DishRow,
  type WindowRow,
} from "../api";
import DataTable, { type Column } from "../components/DataTable";

const campusOptions = [
  { value: 1, label: "本部" },
  { value: 2, label: "东区" },
];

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

export default function Dishes() {
  const [data, setData] = useState<DishRow[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(true);
  const [keyword, setKeyword] = useState("");
  const [categories, setCategories] = useState<DishCategoryRow[]>([]);
  const [filterCategory, setFilterCategory] = useState<number | undefined>(
    undefined,
  );
  const [filterCampus, setFilterCampus] = useState<number | undefined>(
    undefined,
  );
  const [filterCafeteria, setFilterCafeteria] = useState<number | undefined>(
    undefined,
  );
  const [showModal, setShowModal] = useState(false);
  const [editItem, setEditItem] = useState<DishRow | null>(null);
  const [form, setForm] = useState<DishPayload>({
    campus_id: 0,
    cafeteria_id: 0,
    window_id: 0,
    category_id: 0,
    name: "",
    price: 0,
    origin_price: 0,
    status: 1,
    tags: "",
  });
  // 新增弹窗：按食堂实时查询窗口
  const [createWindows, setCreateWindows] = useState<WindowRow[]>([]);
  const [createWindowsLoading, setCreateWindowsLoading] = useState(false);

  const [showBatchModal, setShowBatchModal] = useState(false);
  const [batchCampusId, setBatchCampusId] = useState(0);
  const [batchCafeteriaId, setBatchCafeteriaId] = useState(0);
  const [batchWindowId, setBatchWindowId] = useState(0);
  const [batchDefaultCat, setBatchDefaultCat] = useState(0);
  // 批量导入弹窗：按食堂实时查询窗口
  const [batchWindows, setBatchWindows] = useState<WindowRow[]>([]);
  const [batchWindowsLoading, setBatchWindowsLoading] = useState(false);

  const [batchRows, setBatchRows] = useState<BatchDishItem[]>([]);
  const [batchPasteText, setBatchPasteText] = useState("");
  const [batchImporting, setBatchImporting] = useState(false);
  const [batchError, setBatchError] = useState("");
  const pasteRef = useRef<HTMLTextAreaElement>(null);
  const pageSize = 20;

  // 校区联动过滤食堂选项
  const filteredCafeterias = form.campus_id
    ? cafeteriaOptions.filter((c) => c.campus === form.campus_id)
    : cafeteriaOptions;

  const listFilteredCafeterias = filterCampus
    ? cafeteriaOptions.filter((c) => c.campus === filterCampus)
    : cafeteriaOptions;

  const batchFilteredCafeterias = batchCampusId
    ? cafeteriaOptions.filter((c) => c.campus === batchCampusId)
    : cafeteriaOptions;

  // 按食堂 ID 查询窗口
  const fetchWindowsByCafeteria = async (
    cafeteriaId: number,
    mode: "create" | "batch",
  ) => {
    if (!cafeteriaId) {
      if (mode === "create") {
        setCreateWindows([]);
      } else {
        setBatchWindows([]);
      }
      return;
    }
    if (mode === "create") {
      setCreateWindowsLoading(true);
    } else {
      setBatchWindowsLoading(true);
    }
    try {
      const res = await fetchWindows(1, 200, { cafeteria_id: cafeteriaId });
      if (mode === "create") {
        setCreateWindows(res.rows);
      } else {
        setBatchWindows(res.rows);
      }
    } catch {
      if (mode === "create") {
        setCreateWindows([]);
      } else {
        setBatchWindows([]);
      }
    } finally {
      if (mode === "create") {
        setCreateWindowsLoading(false);
      } else {
        setBatchWindowsLoading(false);
      }
    }
  };

  useEffect(() => {
    fetchDishCategories().then(setCategories);
  }, []);

  const load = useCallback(() => {
    setLoading(true);
    fetchDishes(page, pageSize, {
      category_id: filterCategory,
      campus_id: filterCampus,
      cafeteria_id: filterCafeteria,
      keyword: keyword || undefined,
    })
      .then((res) => {
        setData(res.rows);
        setTotal(res.total);
      })
      .finally(() => setLoading(false));
  }, [filterCampus, filterCafeteria, filterCategory, keyword, page, pageSize]);

  useEffect(() => {
    load();
  }, [load]);

  const catMap = Object.fromEntries(categories.map((c) => [c.id, c.name]));

  const openCreate = () => {
    setEditItem(null);
    setForm({
      campus_id: 0,
      cafeteria_id: 0,
      window_id: 0,
      category_id: 0,
      name: "",
      price: 0,
      origin_price: 0,
      status: 1,
      tags: "",
    });
    setCreateWindows([]);
    setShowModal(true);
  };

  const openEdit = (item: DishRow) => {
    setEditItem(item);
    // 根据 cafeteria_name 反查食堂 ID
    const cafe = cafeteriaOptions.find((c) => c.label === item.cafeteria_name);
    const cafeId = cafe?.value || 0;
    const campusId = cafe?.campus || 0;
    setForm({
      campus_id: campusId,
      cafeteria_id: cafeId,
      window_id: item.window_id,
      category_id: item.category_id,
      name: item.name,
      price: item.price,
      origin_price: item.origin_price,
      status: item.status,
      tags: item.tags || "",
    });
    if (cafeId > 0) {
      fetchWindowsByCafeteria(cafeId, "create");
    } else {
      setCreateWindows([]);
    }
    setShowModal(true);
  };

  const handleSave = async () => {
    if (!form.name.trim() || !form.window_id || !form.category_id) {
      return;
    }
    if (editItem) {
      await updateDish(editItem.id, form);
    } else {
      await createDish(form);
    }
    setShowModal(false);
    load();
  };

  const handleDelete = async (id: number) => {
    if (!confirm("确定删除？")) {
      return;
    }
    await deleteDish(id);
    load();
  };

  // ---------- 批量导入 ----------

  const openBatchImport = () => {
    setBatchCampusId(0);
    setBatchCafeteriaId(0);
    setBatchWindowId(0);
    setBatchDefaultCat(0);
    setBatchRows([
      { category_id: 0, name: "", price: 0, origin_price: 0, tags: "" },
    ]);
    setBatchPasteText("");
    setBatchError("");
    setBatchWindows([]);
    setShowBatchModal(true);
  };

  const addBatchRow = () => {
    setBatchRows([
      ...batchRows,
      {
        category_id: batchDefaultCat,
        name: "",
        price: 0,
        origin_price: 0,
        tags: "",
      },
    ]);
  };

  const removeBatchRow = (idx: number) => {
    if (batchRows.length <= 1) {
      return;
    }
    setBatchRows(batchRows.filter((_, i) => i !== idx));
  };

  const updateBatchRow = (
    idx: number,
    field: keyof BatchDishItem,
    value: string | number,
  ) => {
    const updated = [...batchRows];
    updated[idx] = { ...updated[idx], [field]: value };
    setBatchRows(updated);
  };

  const parsePasteText = () => {
    const lines = batchPasteText
      .trim()
      .split("\n")
      .filter((l) => l.trim());
    if (lines.length === 0) {
      return;
    }

    const parsed: BatchDishItem[] = [];
    for (const line of lines) {
      const parts = line.split("|").map((s) => s.trim());
      if (parts.length < 2) {
        continue;
      }
      const name = parts[0];
      const price = parseFloat(parts[1]);
      if (!name || isNaN(price)) {
        continue;
      }

      // 尝试按名称匹配分类
      let catId = batchDefaultCat;
      if (parts[3]) {
        const matched = categories.find((c) => c.name === parts[3]);
        if (matched) {
          catId = matched.id;
        }
      }

      parsed.push({
        name,
        price,
        origin_price: parts[2] ? parseFloat(parts[2]) || 0 : 0,
        category_id: catId,
        tags: parts[4] || "",
      });
    }

    if (parsed.length === 0) {
      setBatchError("未能解析出有效菜品数据，请检查格式");
      return;
    }

    setBatchRows(parsed);
    setBatchError("");
    setBatchPasteText("");
  };

  const handleBatchImport = async () => {
    setBatchError("");
    if (!batchWindowId) {
      setBatchError("请先选择窗口");
      return;
    }

    // 过滤无效行
    const valid = batchRows.filter((r) => r.name.trim() && r.price > 0);
    if (valid.length === 0) {
      setBatchError("请至少填写一条有效的菜品（名称+价格）");
      return;
    }

    // 给未选分类的行用默认分类
    const final = valid.map((r) => ({
      ...r,
      category_id: r.category_id || batchDefaultCat,
    }));

    setBatchImporting(true);
    try {
      const result = await batchCreateDishes(batchWindowId, final);
      setShowBatchModal(false);
      load();
      alert(`成功导入 ${result.imported} 条菜品`);
    } catch (e: unknown) {
      const message =
        typeof e === "object" && e !== null && "response" in e
          ? (e as { response?: { data?: { message?: string } } }).response?.data
              ?.message
          : undefined;
      const fallback = e instanceof Error ? e.message : "导入失败";
      setBatchError(message || fallback);
    } finally {
      setBatchImporting(false);
    }
  };

  const columns: Column<DishRow>[] = [
    {
      key: "id",
      label: "ID",
      className: "text-[#adb5bd] w-12 hidden sm:table-cell",
    },
    { key: "name", label: "菜品名称" },
    {
      key: "cafeteria_name",
      label: "食堂",
      className: "hidden sm:table-cell text-xs text-[#6c757d]",
    },
    {
      key: "window_name",
      label: "档口",
      className: "hidden sm:table-cell text-xs text-[#6c757d]",
    },
    {
      key: "category_name",
      label: "分类",
      render: (row) => (
        <span className="text-xs">
          {row.category_name || catMap[row.category_id] || "-"}
        </span>
      ),
    },
    {
      key: "price",
      label: "售价",
      className: "text-right",
      render: (row) => (
        <span className="font-mono text-xs">¥{row.price.toFixed(2)}</span>
      ),
    },
    {
      key: "origin_price",
      label: "原价",
      className: "text-right hidden sm:table-cell",
      render: (row) => (
        <span
          className={`font-mono text-xs ${row.origin_price > row.price ? "text-[#dc3545] line-through" : "text-[#6c757d]"}`}
        >
          ¥{row.origin_price.toFixed(2)}
        </span>
      ),
    },
    {
      key: "tags",
      label: "标签",
      className:
        "hidden lg:table-cell text-xs text-[#6c757d] max-w-[120px] truncate",
    },
    {
      key: "status",
      label: "状态",
      render: (row) => (
        <span
          className={`inline-block px-2 py-0.5 rounded text-xs font-medium ${row.status ? "text-[#20c997] bg-[#20c997]/10" : "text-[#dc3545] bg-[#dc3545]/10"}`}
        >
          {row.status ? "在售" : "下架"}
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
            菜品管理
          </h2>
          <p className="text-xs sm:text-sm text-[#6c757d] mt-0.5">
            管理食堂菜品信息与售价
          </p>
        </div>
        <div className="flex gap-2">
          <button
            onClick={openBatchImport}
            className="px-3 py-1.5 bg-[#6f42c1] text-white text-sm rounded-lg hover:bg-[#5a32a3] transition-colors"
          >
            批量导入
          </button>
          <button
            onClick={openCreate}
            className="px-3 py-1.5 bg-[#FF7FAC] text-white text-sm rounded-lg hover:bg-[#F33B7C] transition-colors"
          >
            新增
          </button>
        </div>
      </div>
      <div className="rounded-2xl bg-white border border-[#e9ecef] p-4 sm:p-6">
        <div className="flex flex-wrap items-center gap-3 mb-4">
          <input
            placeholder="搜索菜品名称"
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
                setFilterCafeteria(undefined);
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
          <div className="relative w-full sm:w-36">
            <select
              value={filterCafeteria ?? ""}
              onChange={(e) => {
                setFilterCafeteria(
                  e.target.value === "" ? undefined : Number(e.target.value),
                );
                setPage(1);
              }}
              className="w-full appearance-none px-3 py-1.5 pr-8 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm text-[#212529] outline-none focus:border-[#FF7FAC] focus:ring-2 focus:ring-[#FF7FAC]/20 transition-all cursor-pointer"
            >
              <option value="">全部食堂</option>
              {listFilteredCafeterias.map((o) => (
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
          <select
            value={filterCategory ?? ""}
            onChange={(e) => {
              setFilterCategory(
                e.target.value === "" ? undefined : Number(e.target.value),
              );
              setPage(1);
            }}
            className="w-full sm:w-32 px-3 py-1.5 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm outline-none focus:border-[#FF7FAC] transition-all"
          >
            <option value="">全部分类</option>
            {categories.map((c) => (
              <option key={c.id} value={c.id}>
                {c.name}
              </option>
            ))}
          </select>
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
            className="bg-white rounded-2xl p-6 w-full max-w-md mx-4 shadow-xl h-[90vh] overflow-y-auto"
            onClick={(e) => e.stopPropagation()}
          >
            <h3 className="text-lg font-bold text-[#212529] mb-4">
              {editItem ? "编辑菜品" : "新增菜品"}
            </h3>
            <div className="space-y-3">
              {/* 校区 + 食堂 联动筛选 */}
              <div className="grid grid-cols-2 gap-3">
                <div className="relative">
                  <select
                    value={form.campus_id}
                    onChange={(e) => {
                      const c = Number(e.target.value);
                      setForm({
                        ...form,
                        campus_id: c,
                        cafeteria_id: 0,
                        window_id: 0,
                      });
                      setCreateWindows([]);
                    }}
                    className="w-full appearance-none px-3 py-2 pr-8 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm text-[#212529] outline-none focus:border-[#FF7FAC] transition-all cursor-pointer"
                  >
                    <option value={0}>全部校区</option>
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
                    onChange={(e) => {
                      const cafeId = Number(e.target.value);
                      setForm({ ...form, cafeteria_id: cafeId, window_id: 0 });
                      if (cafeId > 0) {
                        fetchWindowsByCafeteria(cafeId, "create");
                      } else {
                        setCreateWindows([]);
                      }
                    }}
                    className="w-full appearance-none px-3 py-2 pr-8 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm text-[#212529] outline-none focus:border-[#FF7FAC] transition-all cursor-pointer"
                  >
                    <option value={0}>请选择食堂</option>
                    {filteredCafeterias.map((o) => (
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
              <select
                value={form.window_id}
                onChange={(e) =>
                  setForm({ ...form, window_id: Number(e.target.value) })
                }
                className="w-full px-3 py-2 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm outline-none focus:border-[#FF7FAC] transition-all"
              >
                <option value={0}>
                  {createWindowsLoading
                    ? "加载中..."
                    : createWindows.length
                      ? "选择窗口"
                      : "请先在上方选择食堂"}
                </option>
                {createWindows.map((w) => (
                  <option key={w.id} value={w.id}>
                    {w.name}
                  </option>
                ))}
              </select>
              <select
                value={form.category_id}
                onChange={(e) =>
                  setForm({ ...form, category_id: Number(e.target.value) })
                }
                className="w-full px-3 py-2 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm outline-none focus:border-[#FF7FAC] transition-all"
              >
                <option value={0}>选择分类</option>
                {categories.map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.name}
                  </option>
                ))}
              </select>
              <input
                placeholder="菜品名称"
                value={form.name}
                onChange={(e) => setForm({ ...form, name: e.target.value })}
                className="w-full px-3 py-2 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm outline-none focus:border-[#FF7FAC] transition-all"
              />
              <div className="grid grid-cols-2 gap-3">
                <input
                  placeholder="售价"
                  type="number"
                  step="0.01"
                  value={form.price || ""}
                  onChange={(e) =>
                    setForm({ ...form, price: Number(e.target.value) })
                  }
                  className="w-full px-3 py-2 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm outline-none focus:border-[#FF7FAC] transition-all"
                />
                <input
                  placeholder="原价"
                  type="number"
                  step="0.01"
                  value={form.origin_price || ""}
                  onChange={(e) =>
                    setForm({ ...form, origin_price: Number(e.target.value) })
                  }
                  className="w-full px-3 py-2 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm outline-none focus:border-[#FF7FAC] transition-all"
                />
              </div>
              <input
                placeholder="标签（逗号分隔，如: 辣,招牌）"
                value={form.tags}
                onChange={(e) => setForm({ ...form, tags: e.target.value })}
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
                在售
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

      {/* 批量导入弹窗 */}
      {showBatchModal && (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center bg-black/30 backdrop-blur-sm"
          onClick={() => setShowBatchModal(false)}
        >
          <div
            className="bg-white rounded-2xl p-6 w-full max-w-3xl mx-4 shadow-xl max-h-[90vh] overflow-y-auto"
            onClick={(e) => e.stopPropagation()}
          >
            <h3 className="text-lg font-bold text-[#212529] mb-4">
              批量导入菜品
            </h3>
            <p className="text-xs text-[#6c757d] mb-4">
              同一窗口下的菜品一次批量添加，减少重复选择操作
            </p>

            {/* 校区 + 食堂 + 窗口 联动 */}
            <div className="flex items-center gap-4 mb-4">
              <div className="w-36">
                <label className="text-xs text-[#6c757d] mb-1 block">
                  校区
                </label>
                <div className="relative">
                  <select
                    value={batchCampusId}
                    onChange={(e) => {
                      const c = Number(e.target.value);
                      setBatchCampusId(c);
                      setBatchCafeteriaId(0);
                      setBatchWindowId(0);
                      setBatchWindows([]);
                    }}
                    className="w-full appearance-none px-3 py-2 pr-8 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm text-[#212529] outline-none focus:border-[#6f42c1] transition-all cursor-pointer"
                  >
                    <option value={0}>全部校区</option>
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
              <div className="w-40">
                <label className="text-xs text-[#6c757d] mb-1 block">
                  食堂
                </label>
                <div className="relative">
                  <select
                    value={batchCafeteriaId}
                    onChange={(e) => {
                      const cafeId = Number(e.target.value);
                      setBatchCafeteriaId(cafeId);
                      setBatchWindowId(0);
                      if (cafeId > 0) {
                        fetchWindowsByCafeteria(cafeId, "batch");
                      } else {
                        setBatchWindows([]);
                      }
                    }}
                    className="w-full appearance-none px-3 py-2 pr-8 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm text-[#212529] outline-none focus:border-[#6f42c1] transition-all cursor-pointer"
                  >
                    <option value={0}>请选择食堂</option>
                    {batchFilteredCafeterias.map((o) => (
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
              <div className="flex-1">
                <label className="text-xs text-[#6c757d] mb-1 block">
                  目标窗口
                </label>
                <select
                  value={batchWindowId}
                  onChange={(e) => setBatchWindowId(Number(e.target.value))}
                  className="w-full px-3 py-2 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm outline-none focus:border-[#6f42c1] transition-all"
                >
                  <option value={0}>
                    {batchWindowsLoading
                      ? "加载中..."
                      : batchWindows.length
                        ? "选择窗口"
                        : "请先在上方选择食堂"}
                  </option>
                  {batchWindows.map((w) => (
                    <option key={w.id} value={w.id}>
                      {w.name}
                    </option>
                  ))}
                </select>
              </div>
              <div className="w-36">
                <label className="text-xs text-[#6c757d] mb-1 block">
                  默认分类
                </label>
                <select
                  value={batchDefaultCat}
                  onChange={(e) => setBatchDefaultCat(Number(e.target.value))}
                  className="w-full px-3 py-2 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm outline-none focus:border-[#6f42c1] transition-all"
                >
                  <option value={0}>不指定</option>
                  {categories.map((c) => (
                    <option key={c.id} value={c.id}>
                      {c.name}
                    </option>
                  ))}
                </select>
              </div>
            </div>

            {/* 表格批量编辑 */}
            <div className="mb-3 overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b border-[#e9ecef]">
                    <th className="text-left text-xs text-[#6c757d] py-2 pr-2 w-8">
                      #
                    </th>
                    <th className="text-left text-xs text-[#6c757d] py-2 pr-2 min-w-[140px]">
                      菜品名 <span className="text-red-400">*</span>
                    </th>
                    <th className="text-left text-xs text-[#6c757d] py-2 pr-2 w-28">
                      分类
                    </th>
                    <th className="text-left text-xs text-[#6c757d] py-2 pr-2 w-20">
                      售价 <span className="text-red-400">*</span>
                    </th>
                    <th className="text-left text-xs text-[#6c757d] py-2 pr-2 w-20">
                      原价
                    </th>
                    <th className="text-left text-xs text-[#6c757d] py-2 pr-2 min-w-[100px]">
                      标签
                    </th>
                    <th className="w-8"></th>
                  </tr>
                </thead>
                <tbody>
                  {batchRows.map((row, i) => (
                    <tr key={i} className="border-b border-[#f1f3f5]">
                      <td className="py-1.5 pr-2 text-xs text-[#adb5bd]">
                        {i + 1}
                      </td>
                      <td className="py-1.5 pr-2">
                        <input
                          value={row.name}
                          onChange={(e) =>
                            updateBatchRow(i, "name", e.target.value)
                          }
                          placeholder="菜品名"
                          className="w-full px-2 py-1.5 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm outline-none focus:border-[#6f42c1] transition-all"
                        />
                      </td>
                      <td className="py-1.5 pr-2">
                        <select
                          value={row.category_id}
                          onChange={(e) =>
                            updateBatchRow(
                              i,
                              "category_id",
                              Number(e.target.value),
                            )
                          }
                          className="w-full px-2 py-1.5 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm outline-none focus:border-[#6f42c1] transition-all"
                        >
                          <option value={0}>默认</option>
                          {categories.map((c) => (
                            <option key={c.id} value={c.id}>
                              {c.name}
                            </option>
                          ))}
                        </select>
                      </td>
                      <td className="py-1.5 pr-2">
                        <input
                          type="number"
                          step="0.01"
                          min="0"
                          value={row.price || ""}
                          onChange={(e) =>
                            updateBatchRow(
                              i,
                              "price",
                              parseFloat(e.target.value) || 0,
                            )
                          }
                          placeholder="0.00"
                          className="w-full px-2 py-1.5 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm outline-none focus:border-[#6f42c1] transition-all font-mono"
                        />
                      </td>
                      <td className="py-1.5 pr-2">
                        <input
                          type="number"
                          step="0.01"
                          min="0"
                          value={row.origin_price || ""}
                          onChange={(e) =>
                            updateBatchRow(
                              i,
                              "origin_price",
                              parseFloat(e.target.value) || 0,
                            )
                          }
                          placeholder="0.00"
                          className="w-full px-2 py-1.5 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm outline-none focus:border-[#6f42c1] transition-all font-mono"
                        />
                      </td>
                      <td className="py-1.5 pr-2">
                        <input
                          value={row.tags}
                          onChange={(e) =>
                            updateBatchRow(i, "tags", e.target.value)
                          }
                          placeholder="辣,招牌"
                          className="w-full px-2 py-1.5 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm outline-none focus:border-[#6f42c1] transition-all"
                        />
                      </td>
                      <td className="py-1.5">
                        {batchRows.length > 1 && (
                          <button
                            onClick={() => removeBatchRow(i)}
                            className="text-[#dc3545] hover:text-[#a71d2a] text-lg leading-none"
                          >
                            &times;
                          </button>
                        )}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>

            <div className="flex items-center gap-3 mb-4">
              <button
                onClick={addBatchRow}
                className="px-3 py-1.5 text-xs border border-dashed border-[#ced4da] text-[#6c757d] rounded-lg hover:border-[#6f42c1] hover:text-[#6f42c1] transition-all"
              >
                + 添加行
              </button>
            </div>

            {/* 粘贴批量文本 */}
            <details className="mb-4">
              <summary className="text-xs text-[#6c757d] cursor-pointer hover:text-[#6f42c1] select-none">
                粘贴批量文本快速填充
              </summary>
              <div className="mt-2 flex gap-2">
                <textarea
                  ref={pasteRef}
                  value={batchPasteText}
                  onChange={(e) => setBatchPasteText(e.target.value)}
                  placeholder={
                    "每行一条，用 | 分隔:\n菜品名|售价|原价|分类名称|标签\n\n鱼香肉丝|12|10|荤菜|辣,招牌\n宫保鸡丁|15|12|荤菜|辣\n番茄鸡蛋|8|6|素菜"
                  }
                  rows={5}
                  className="flex-1 px-3 py-2 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm font-mono outline-none focus:border-[#6f42c1] transition-all resize-none"
                />
                <button
                  onClick={parsePasteText}
                  className="self-end px-3 py-1.5 text-xs bg-[#f1f3f5] text-[#495057] rounded-lg hover:bg-[#e9ecef] transition-colors h-fit whitespace-nowrap"
                >
                  解析并填充
                </button>
              </div>
            </details>

            {/* 错误提示 */}
            {batchError && (
              <div className="mb-3 px-3 py-2 bg-[#fff5f5] border border-[#ffc9c9] rounded-lg text-xs text-[#e03131]">
                {batchError}
              </div>
            )}

            <div className="flex justify-between items-center mt-4 pt-4 border-t border-[#e9ecef]">
              <span className="text-xs text-[#6c757d]">
                共 {batchRows.length} 条菜品
              </span>
              <div className="flex gap-3">
                <button
                  onClick={() => setShowBatchModal(false)}
                  className="px-4 py-2 text-sm text-[#6c757d] hover:bg-[#f1f3f5] rounded-lg transition-colors"
                >
                  取消
                </button>
                <button
                  onClick={handleBatchImport}
                  disabled={batchImporting}
                  className="px-4 py-2 text-sm bg-[#6f42c1] text-white rounded-lg hover:bg-[#5a32a3] disabled:opacity-50 transition-colors"
                >
                  {batchImporting ? "导入中..." : "批量导入"}
                </button>
              </div>
            </div>
          </div>
        </div>
      )}
    </motion.div>
  );
}
