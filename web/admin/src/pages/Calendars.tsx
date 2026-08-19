import { motion } from "framer-motion";
import { useEffect, useState } from "react";
import {
  deleteCalendar,
  fetchCalendars,
  saveCalendar,
  type CalendarRow,
} from "../api";
import DataTable, { type Column } from "../components/DataTable";
import Modal, { CancelButton, ConfirmButton } from "../components/Modal";
import StatusBadge from "../components/StatusBadge";

interface CalendarForm {
  id?: number;
  title: string;
  start_date: string;
  end_date: string;
  sort_order: number;
  status: "draft" | "published";
}

const emptyForm: CalendarForm = {
  title: "",
  start_date: "",
  end_date: "",
  sort_order: 0,
  status: "draft",
};

export default function Calendars() {
  const [data, setData] = useState<CalendarRow[]>([]);
  const [loading, setLoading] = useState(true);
  const [showModal, setShowModal] = useState(false);
  const [editItem, setEditItem] = useState<CalendarRow | null>(null);
  const [form, setForm] = useState<CalendarForm>(emptyForm);

  const load = () => {
    setLoading(true);
    fetchCalendars()
      .then(setData)
      .finally(() => setLoading(false));
  };

  useEffect(() => {
    load();
  }, []);

  const openCreate = () => {
    setEditItem(null);
    setForm(emptyForm);
    setShowModal(true);
  };

  const openEdit = (item: CalendarRow) => {
    setEditItem(item);
    setForm({
      id: item.id,
      title: item.title,
      // 兼容后端旧数据带时区后缀（T00:00:00Z），仅取日期部分
      start_date: item.start_date.slice(0, 10),
      end_date: item.end_date.slice(0, 10),
      sort_order: item.sort_order,
      status: item.status as CalendarForm["status"],
    });
    setShowModal(true);
  };

  const handleSave = async () => {
    if (!form.title.trim() || !form.start_date || !form.end_date) return;
    if (form.end_date < form.start_date) {
      alert("结束日期不能早于开始日期");
      return;
    }
    await saveCalendar(form);
    setShowModal(false);
    load();
  };

  const handleDelete = async (id: number) => {
    if (!confirm("确定删除该活动？")) return;
    await deleteCalendar(id);
    load();
  };

  const statusBadge = (status: string) => {
    if (status === "published") {
      return (
        <StatusBadge variant="success" dot>
          已发布
        </StatusBadge>
      );
    }
    return (
      <StatusBadge variant="warning" dot>
        草稿
      </StatusBadge>
    );
  };

  const columns: Column<CalendarRow>[] = [
    {
      key: "id",
      label: "ID",
      className: "text-[#adb5bd] w-12 hidden sm:table-cell",
    },
    { key: "title", label: "标题", className: "font-medium" },
    {
      key: "start_date",
      label: "开始日期",
      render: (row) => <span className="text-sm">{row.start_date}</span>,
    },
    {
      key: "end_date",
      label: "结束日期",
      render: (row) => (
        <span className="text-sm">
          {row.start_date === row.end_date ? "单日" : row.end_date}
        </span>
      ),
    },
    {
      key: "status",
      label: "状态",
      render: (row) => statusBadge(row.status),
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
    <motion.div
      initial={{ opacity: 0, y: 12 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ duration: 0.25 }}
    >
      <div className="flex items-center justify-between mb-5">
        <div>
          <h2 className="text-lg font-bold text-[#212529]">校历管理</h2>
          <p className="text-xs text-[#6c757d] mt-0.5">
            配置校历活动，前端「校历」页展示已发布活动
          </p>
        </div>
        <button
          onClick={openCreate}
          className="px-4 py-2 text-sm font-medium text-white bg-gradient-to-r from-[#FF7FAC] to-[#F33B7C] rounded-lg hover:opacity-90 transition-opacity"
        >
          + 新增活动
        </button>
      </div>

      <DataTable
        columns={columns}
        rows={data}
        loading={loading}
        page={1}
        total={data.length}
        pageSize={data.length || 1}
        onPageChange={() => {}}
      />

      <Modal
        open={showModal}
        onClose={() => setShowModal(false)}
        title={editItem ? "编辑活动" : "新增活动"}
      >
        <div className="space-y-4">
          <div>
            <label className="block text-xs text-[#6c757d] mb-1">标题</label>
            <input
              value={form.title}
              onChange={(e) => setForm({ ...form, title: e.target.value })}
              placeholder="如：校运动会"
              className="w-full px-3 py-2 text-sm border border-[#dee2e6] rounded-lg focus:outline-none focus:ring-2 focus:ring-[#F33B7C]/30"
            />
          </div>
          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="block text-xs text-[#6c757d] mb-1">
                开始日期
              </label>
              <input
                type="date"
                value={form.start_date}
                onChange={(e) => setForm({ ...form, start_date: e.target.value })}
                className="w-full px-3 py-2 text-sm border border-[#dee2e6] rounded-lg focus:outline-none focus:ring-2 focus:ring-[#F33B7C]/30"
              />
            </div>
            <div>
              <label className="block text-xs text-[#6c757d] mb-1">
                结束日期
              </label>
              <input
                type="date"
                value={form.end_date}
                onChange={(e) => setForm({ ...form, end_date: e.target.value })}
                className="w-full px-3 py-2 text-sm border border-[#dee2e6] rounded-lg focus:outline-none focus:ring-2 focus:ring-[#F33B7C]/30"
              />
            </div>
          </div>
          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="block text-xs text-[#6c757d] mb-1">
                排序
              </label>
              <input
                type="number"
                value={form.sort_order}
                onChange={(e) =>
                  setForm({ ...form, sort_order: Number(e.target.value) || 0 })
                }
                className="w-full px-3 py-2 text-sm border border-[#dee2e6] rounded-lg focus:outline-none focus:ring-2 focus:ring-[#F33B7C]/30"
              />
            </div>
            <div>
              <label className="block text-xs text-[#6c757d] mb-1">状态</label>
              <select
                value={form.status}
                onChange={(e) =>
                  setForm({
                    ...form,
                    status: e.target.value as CalendarForm["status"],
                  })
                }
                className="w-full px-3 py-2 text-sm border border-[#dee2e6] rounded-lg focus:outline-none focus:ring-2 focus:ring-[#F33B7C]/30"
              >
                <option value="draft">草稿</option>
                <option value="published">已发布</option>
              </select>
            </div>
          </div>
        </div>
        <div className="flex justify-end gap-3 mt-6">
          <CancelButton onClick={() => setShowModal(false)}>取消</CancelButton>
          <ConfirmButton onClick={handleSave}>保存</ConfirmButton>
        </div>
      </Modal>
    </motion.div>
  );
}
