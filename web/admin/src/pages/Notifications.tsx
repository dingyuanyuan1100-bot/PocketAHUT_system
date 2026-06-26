import { motion } from "framer-motion";
import { useEffect, useState } from "react";
import {
  createNotification,
  deleteNotification,
  fetchNotifications,
  updateNotification,
  type NotificationRow,
} from "../api";
import DataTable, { type Column } from "../components/DataTable";

export default function Notifications() {
  const [data, setData] = useState<NotificationRow[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(true);
  const [statusFilter, setStatusFilter] = useState("");
  const [showModal, setShowModal] = useState(false);
  const [editItem, setEditItem] = useState<NotificationRow | null>(null);
  const [form, setForm] = useState({ title: "", content: "", status: "draft" });
  const pageSize = 20;

  const load = () => {
    setLoading(true);
    fetchNotifications(page, pageSize, statusFilter || undefined)
      .then((res) => {
        setData(res.rows);
        setTotal(res.total);
      })
      .finally(() => setLoading(false));
  };

  useEffect(() => {
    load();
  }, [page, statusFilter]);

  const openCreate = () => {
    setEditItem(null);
    setForm({ title: "", content: "", status: "draft" });
    setShowModal(true);
  };

  const openEdit = (item: NotificationRow) => {
    setEditItem(item);
    setForm({ title: item.title, content: item.content, status: item.status });
    setShowModal(true);
  };

  const handleSave = async () => {
    if (!form.title.trim() || !form.content.trim()) return;
    if (editItem) {
      await updateNotification(editItem.id, form);
    } else {
      await createNotification(form);
    }
    setShowModal(false);
    load();
  };

  const handleDelete = async (id: number) => {
    if (!confirm("确定删除？")) return;
    await deleteNotification(id);
    load();
  };

  const statusBadge = (status: string) => {
    if (status === "published") {
      return (
        <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-medium bg-[#d1fae5] text-[#065f46]">
          <span className="w-1.5 h-1.5 rounded-full bg-[#059669]"></span>
          已发布
        </span>
      );
    }
    return (
      <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-medium bg-[#fef3c7] text-[#92400e]">
        <span className="w-1.5 h-1.5 rounded-full bg-[#d97706]"></span>
        草稿
      </span>
    );
  };

  const columns: Column<NotificationRow>[] = [
    {
      key: "id",
      label: "ID",
      className: "text-[#adb5bd] w-12 hidden sm:table-cell",
    },
    { key: "title", label: "标题", className: "font-medium" },
    {
      key: "status",
      label: "状态",
      render: (row) => statusBadge(row.status),
    },
    {
      key: "created_at",
      label: "创建时间",
      className: "text-xs text-[#6c757d] hidden md:table-cell",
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
            通知管理
          </h2>
          <p className="text-xs sm:text-sm text-[#6c757d] mt-0.5">
            管理系统通知公告，发布后将在小程序首页弹窗展示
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
        <div className="flex items-center gap-3 mb-4">
          <select
            value={statusFilter}
            onChange={(e) => {
              setStatusFilter(e.target.value);
              setPage(1);
            }}
            className="w-32 px-3 py-1.5 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm outline-none focus:border-[#FF7FAC] focus:ring-2 focus:ring-[#FF7FAC]/20 transition-all"
          >
            <option value="">全部状态</option>
            <option value="draft">草稿</option>
            <option value="published">已发布</option>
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
            className="bg-white rounded-2xl p-6 w-full max-w-lg mx-4 shadow-xl"
            onClick={(e) => e.stopPropagation()}
          >
            <h3 className="text-lg font-bold text-[#212529] mb-4">
              {editItem ? "编辑通知" : "新增通知"}
            </h3>
            <div className="space-y-3">
              <input
                placeholder="通知标题"
                value={form.title}
                onChange={(e) => setForm({ ...form, title: e.target.value })}
                className="w-full px-3 py-2 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm outline-none focus:border-[#FF7FAC] transition-all"
              />
              <textarea
                placeholder="通知内容"
                value={form.content}
                onChange={(e) => setForm({ ...form, content: e.target.value })}
                rows={4}
                className="w-full px-3 py-2 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm outline-none focus:border-[#FF7FAC] transition-all resize-none"
              />
              <div className="flex items-center gap-4">
                <label className="flex items-center gap-2 cursor-pointer">
                  <input
                    type="radio"
                    name="status"
                    value="draft"
                    checked={form.status === "draft"}
                    onChange={() => setForm({ ...form, status: "draft" })}
                    className="text-[#FF7FAC] accent-[#FF7FAC]"
                  />
                  <span className="text-sm text-[#6c757d]">草稿</span>
                </label>
                <label className="flex items-center gap-2 cursor-pointer">
                  <input
                    type="radio"
                    name="status"
                    value="published"
                    checked={form.status === "published"}
                    onChange={() => setForm({ ...form, status: "published" })}
                    className="text-[#FF7FAC] accent-[#FF7FAC]"
                  />
                  <span className="text-sm text-[#6c757d]">立即发布</span>
                </label>
              </div>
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
