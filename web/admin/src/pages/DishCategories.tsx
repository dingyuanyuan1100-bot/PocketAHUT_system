import { motion } from "framer-motion";
import { useEffect, useState } from "react";

import {
  createDishCategory,
  deleteDishCategory,
  fetchDishCategories,
  type DishCategoryPayload,
  updateDishCategory,
  type DishCategoryRow,
} from "../api";
import DataTable, { type Column } from "../components/DataTable";

export default function DishCategories() {
  const [data, setData] = useState<DishCategoryRow[]>([]);
  const [loading, setLoading] = useState(true);
  const [showModal, setShowModal] = useState(false);
  const [editItem, setEditItem] = useState<DishCategoryRow | null>(null);
  const [form, setForm] = useState<DishCategoryPayload>({ name: "", sort_order: 0 });

  const load = () => {
    setLoading(true);
    fetchDishCategories()
      .then((res) => {
        setData(res);
      })
      .finally(() => setLoading(false));
  };

  useEffect(() => {
    load();
  }, []);

  const openCreate = () => {
    setEditItem(null);
    setForm({ name: "", sort_order: 0 });
    setShowModal(true);
  };

  const openEdit = (item: DishCategoryRow) => {
    setEditItem(item);
    setForm({ name: item.name, sort_order: item.sort_order });
    setShowModal(true);
  };

  const handleSave = async () => {
    if (!form.name.trim()) {return;}
    if (editItem) {
      await updateDishCategory(editItem.id, form);
    } else {
      await createDishCategory(form);
    }
    setShowModal(false);
    load();
  };

  const handleDelete = async (id: number) => {
    if (!confirm("确定删除？")) {return;}
    await deleteDishCategory(id);
    load();
  };

  const columns: Column<DishCategoryRow>[] = [
    {
      key: "id",
      label: "ID",
      className: "text-[#adb5bd] w-12 hidden sm:table-cell",
    },
    { key: "name", label: "分类名称" },
    {
      key: "sort_order",
      label: "排序",
      className: "hidden sm:table-cell",
      render: (row) => (
        <span className="text-xs text-[#6c757d]">{row.sort_order}</span>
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
            菜品分类
          </h2>
          <p className="text-xs sm:text-sm text-[#6c757d] mt-0.5">
            管理菜品分类，新增/编辑/删除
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
        <DataTable
          columns={columns}
          rows={data}
          page={1}
          total={data.length}
          pageSize={100}
          onPageChange={() => {}}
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
              {editItem ? "编辑分类" : "新增分类"}
            </h3>
            <div className="space-y-3">
              <input
                placeholder="分类名称"
                value={form.name}
                onChange={(e) => setForm({ ...form, name: e.target.value })}
                className="w-full px-3 py-2 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm outline-none focus:border-[#FF7FAC] transition-all"
              />
              <input
                placeholder="排序序号（可选）"
                type="number"
                value={form.sort_order}
                onChange={(e) =>
                  setForm({ ...form, sort_order: Number(e.target.value) })
                }
                className="w-full px-3 py-2 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm outline-none focus:border-[#FF7FAC] transition-all"
              />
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
