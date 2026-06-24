import { motion } from "framer-motion";
import { useCallback, useEffect, useState } from "react";

import {
  createSynonym,
  deleteSynonym,
  fetchSynonyms,
  updateSynonym,
  type SynonymPayload,
  type SynonymRow,
} from "../api";
import DataTable, { type Column } from "../components/DataTable";

export default function Synonyms() {
  const [data, setData] = useState<SynonymRow[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(true);
  const [keyword, setKeyword] = useState("");
  const [showModal, setShowModal] = useState(false);
  const [editItem, setEditItem] = useState<SynonymRow | null>(null);
  const [form, setForm] = useState<SynonymPayload>({ word: "", synonym: "" });
  const pageSize = 20;

  const load = useCallback(() => {
    setLoading(true);
    fetchSynonyms(page, pageSize, keyword || undefined)
      .then((res) => {
        setData(res.rows);
        setTotal(res.total);
      })
      .finally(() => setLoading(false));
  }, [keyword, page, pageSize]);

  useEffect(() => {
    load();
  }, [load]);

  const openCreate = () => {
    setEditItem(null);
    setForm({ word: "", synonym: "" });
    setShowModal(true);
  };

  const openEdit = (item: SynonymRow) => {
    setEditItem(item);
    setForm({ word: item.word, synonym: item.synonym });
    setShowModal(true);
  };

  const handleSave = async () => {
    if (!form.word.trim() || !form.synonym.trim()) {
      return;
    }
    if (editItem) {
      await updateSynonym(editItem.id, form);
    } else {
      await createSynonym(form);
    }
    setShowModal(false);
    load();
  };

  const handleDelete = async (id: number) => {
    if (!confirm("确定删除？")) {
      return;
    }
    await deleteSynonym(id);
    load();
  };

  const columns: Column<SynonymRow>[] = [
    {
      key: "id",
      label: "ID",
      className: "text-[#adb5bd] w-12 hidden sm:table-cell",
    },
    { key: "word", label: "原始词", className: "font-mono text-xs" },
    { key: "synonym", label: "同义词/别名", className: "font-mono text-xs" },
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
            同义词管理
          </h2>
          <p className="text-xs sm:text-sm text-[#6c757d] mt-0.5">
            维护食材别名，提升关键词匹配准确度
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
          <input
            placeholder="搜索原始词或同义词"
            value={keyword}
            onChange={(e) => {
              setKeyword(e.target.value);
              setPage(1);
            }}
            className="w-full sm:w-48 px-3 py-1.5 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm outline-none focus:border-[#FF7FAC] focus:ring-2 focus:ring-[#FF7FAC]/20 transition-all"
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
              {editItem ? "编辑同义词" : "新增同义词"}
            </h3>
            <div className="space-y-3">
              <input
                placeholder="原始词（如：土豆）"
                value={form.word}
                onChange={(e) => setForm({ ...form, word: e.target.value })}
                className="w-full px-3 py-2 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm outline-none focus:border-[#FF7FAC] transition-all"
              />
              <input
                placeholder="同义词（如：马铃薯、洋芋）"
                value={form.synonym}
                onChange={(e) => setForm({ ...form, synonym: e.target.value })}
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
