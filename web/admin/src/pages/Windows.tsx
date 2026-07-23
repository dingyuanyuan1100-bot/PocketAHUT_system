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
import Modal, { CancelButton, ConfirmButton } from "../components/Modal";
import SelectWithArrow from "../components/SelectWithArrow";
import StatusBadge from "../components/StatusBadge";
import { campusOptions, cafeteriaOptions, campusLabel, cafeLabel, cafeteriasByCampus } from "../constants/campus";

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
        <StatusBadge variant={row.status ? 'success' : 'danger'}>
          {row.status ? "营业中" : "已停业"}
        </StatusBadge>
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
          <SelectWithArrow
            value={filterCampus ?? ""}
            onChange={(e) => {
              setFilterCampus(
                e.target.value === "" ? undefined : Number(e.target.value),
              );
              setPage(1);
            }}
            placeholder="全部校区"
            options={[...campusOptions]}
            className="w-full sm:w-32"
          />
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

      <Modal
        open={showModal}
        onClose={() => setShowModal(false)}
        title={editItem ? "编辑窗口" : "新增窗口"}
        footer={<>
          <CancelButton onClick={() => setShowModal(false)} />
          <ConfirmButton onClick={handleSave}>保存</ConfirmButton>
        </>}
      >
        <div className="space-y-3">
          <SelectWithArrow
            value={form.campus_id}
            onChange={(e) => {
              const c = Number(e.target.value);
              setForm({
                ...form,
                campus_id: c,
                cafeteria_id:
                  cafeteriaOptions.find((o) => o.campus === c)?.value || 1,
              });
            }}
            options={[...campusOptions]}
          />
          <SelectWithArrow
            value={form.cafeteria_id}
            onChange={(e) =>
              setForm({ ...form, cafeteria_id: Number(e.target.value) })
            }
            placeholder="选择食堂"
            options={cafeteriasByCampus(form.campus_id)}
          />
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
      </Modal>
    </motion.div>
  );
}
