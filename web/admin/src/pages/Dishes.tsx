import { useState, useEffect } from 'react'
import { motion } from 'motion/react'
import DataTable, { type Column } from '../components/DataTable'
import { fetchDishes, createDish, updateDish, deleteDish, fetchWindows, fetchDishCategories, type DishRow, type WindowRow, type DishCategoryRow } from '../api'

export default function Dishes() {
  const [data, setData] = useState<DishRow[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [loading, setLoading] = useState(true)
  const [keyword, setKeyword] = useState('')
  const [categories, setCategories] = useState<DishCategoryRow[]>([])
  const [filterCategory, setFilterCategory] = useState<number | undefined>(undefined)
  const [windows, setWindows] = useState<WindowRow[]>([])
  const [showModal, setShowModal] = useState(false)
  const [editItem, setEditItem] = useState<DishRow | null>(null)
  const [form, setForm] = useState({ window_id: 0, category_id: 0, name: '', price: 0, origin_price: 0, status: 1, tags: '' })
  const pageSize = 20

  useEffect(() => { fetchDishCategories().then(setCategories); fetchWindows(1, 200).then((res) => setWindows(res.rows)) }, [])

  const load = () => {
    setLoading(true)
    fetchDishes(page, pageSize, { category_id: filterCategory, keyword: keyword || undefined }).then((res) => {
      setData(res.rows)
      setTotal(res.total)
    }).finally(() => setLoading(false))
  }

  useEffect(() => { load() }, [page, keyword, filterCategory])

  const catMap = Object.fromEntries(categories.map((c) => [c.id, c.name]))

  const openCreate = () => {
    setEditItem(null)
    setForm({ window_id: 0, category_id: 0, name: '', price: 0, origin_price: 0, status: 1, tags: '' })
    setShowModal(true)
  }

  const openEdit = (item: DishRow) => {
    setEditItem(item)
    setForm({ window_id: item.window_id, category_id: item.category_id, name: item.name, price: item.price, origin_price: item.origin_price, status: item.status, tags: item.tags || '' })
    setShowModal(true)
  }

  const handleSave = async () => {
    if (!form.name.trim() || !form.window_id || !form.category_id) return
    if (editItem) {
      await updateDish(editItem.id, form)
    } else {
      await createDish(form)
    }
    setShowModal(false)
    load()
  }

  const handleDelete = async (id: number) => {
    if (!confirm('确定删除？')) return
    await deleteDish(id)
    load()
  }

  const columns: Column<DishRow>[] = [
    { key: 'id', label: 'ID', className: 'text-[#adb5bd] w-12 hidden sm:table-cell' },
    { key: 'name', label: '菜品名称' },
    { key: 'cafeteria_name', label: '食堂', className: 'hidden sm:table-cell text-xs text-[#6c757d]' },
    { key: 'window_name', label: '档口', className: 'hidden sm:table-cell text-xs text-[#6c757d]' },
    { key: 'category_name', label: '分类', render: (row) => <span className="text-xs">{row.category_name || catMap[row.category_id] || '-'}</span> },
    { key: 'price', label: '售价', className: 'text-right', render: (row) => <span className="font-mono text-xs">¥{row.price.toFixed(2)}</span> },
    {
      key: 'origin_price', label: '原价', className: 'text-right hidden sm:table-cell',
      render: (row) => <span className={`font-mono text-xs ${row.origin_price > row.price ? 'text-[#dc3545] line-through' : 'text-[#6c757d]'}`}>¥{row.origin_price.toFixed(2)}</span>,
    },
    { key: 'tags', label: '标签', className: 'hidden lg:table-cell text-xs text-[#6c757d] max-w-[120px] truncate' },
    {
      key: 'status', label: '状态',
      render: (row) => (
        <span className={`inline-block px-2 py-0.5 rounded text-xs font-medium ${row.status ? 'text-[#20c997] bg-[#20c997]/10' : 'text-[#dc3545] bg-[#dc3545]/10'}`}>
          {row.status ? '在售' : '下架'}
        </span>
      ),
    },
    {
      key: 'actions', label: '操作',
      render: (row) => (
        <div className="flex gap-2">
          <button onClick={() => openEdit(row)} className="text-xs text-[#0d6efd] hover:underline">编辑</button>
          <button onClick={() => handleDelete(row.id)} className="text-xs text-[#dc3545] hover:underline">删除</button>
        </div>
      ),
    },
  ]

  return (
    <motion.div initial={{ opacity: 0 }} animate={{ opacity: 1 }}>
      <div className="mb-4 sm:mb-6 flex items-center justify-between">
        <div>
          <h2 className="text-lg sm:text-xl font-bold text-[#212529]">菜品管理</h2>
          <p className="text-xs sm:text-sm text-[#6c757d] mt-0.5">管理食堂菜品信息与售价</p>
        </div>
        <button onClick={openCreate} className="px-3 py-1.5 bg-[#FF7FAC] text-white text-sm rounded-lg hover:bg-[#F33B7C] transition-colors">新增</button>
      </div>
      <div className="rounded-2xl bg-white border border-[#e9ecef] p-4 sm:p-6">
        <div className="flex flex-wrap items-center gap-3 mb-4">
          <input placeholder="搜索菜品名称" value={keyword} onChange={(e) => { setKeyword(e.target.value); setPage(1) }}
            className="w-full sm:w-48 px-3 py-1.5 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm outline-none focus:border-[#FF7FAC] focus:ring-2 focus:ring-[#FF7FAC]/20 transition-all" />
          <select value={filterCategory ?? ''} onChange={(e) => { setFilterCategory(e.target.value === '' ? undefined : Number(e.target.value)); setPage(1) }}
            className="w-full sm:w-36 px-3 py-1.5 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm outline-none focus:border-[#FF7FAC] transition-all">
            <option value="">全部分类</option>
            {categories.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
          </select>
        </div>
        <DataTable columns={columns} rows={data} page={page} total={total} pageSize={pageSize} onPageChange={setPage} loading={loading} />
      </div>

      {showModal && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/30 backdrop-blur-sm" onClick={() => setShowModal(false)}>
          <div className="bg-white rounded-2xl p-6 w-full max-w-md mx-4 shadow-xl h-[90vh] overflow-y-auto" onClick={(e) => e.stopPropagation()}>
            <h3 className="text-lg font-bold text-[#212529] mb-4">{editItem ? '编辑菜品' : '新增菜品'}</h3>
            <div className="space-y-3">
              <select value={form.window_id} onChange={(e) => setForm({ ...form, window_id: Number(e.target.value) })}
                className="w-full px-3 py-2 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm outline-none focus:border-[#FF7FAC] transition-all">
                <option value={0}>选择窗口</option>
                {windows.map((w) => <option key={w.id} value={w.id}>{w.name}</option>)}
              </select>
              <select value={form.category_id} onChange={(e) => setForm({ ...form, category_id: Number(e.target.value) })}
                className="w-full px-3 py-2 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm outline-none focus:border-[#FF7FAC] transition-all">
                <option value={0}>选择分类</option>
                {categories.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
              </select>
              <input placeholder="菜品名称" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })}
                className="w-full px-3 py-2 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm outline-none focus:border-[#FF7FAC] transition-all" />
              <div className="grid grid-cols-2 gap-3">
                <input placeholder="售价" type="number" step="0.01" value={form.price || ''} onChange={(e) => setForm({ ...form, price: Number(e.target.value) })}
                  className="w-full px-3 py-2 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm outline-none focus:border-[#FF7FAC] transition-all" />
                <input placeholder="原价" type="number" step="0.01" value={form.origin_price || ''} onChange={(e) => setForm({ ...form, origin_price: Number(e.target.value) })}
                  className="w-full px-3 py-2 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm outline-none focus:border-[#FF7FAC] transition-all" />
              </div>
              <input placeholder="标签（逗号分隔，如: 辣,招牌）" value={form.tags} onChange={(e) => setForm({ ...form, tags: e.target.value })}
                className="w-full px-3 py-2 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm outline-none focus:border-[#FF7FAC] transition-all" />
              <label className="flex items-center gap-2 text-sm text-[#6c757d]">
                <input type="checkbox" checked={form.status === 1} onChange={(e) => setForm({ ...form, status: e.target.checked ? 1 : 0 })} />
                在售
              </label>
            </div>
            <div className="flex justify-end gap-3 mt-6">
              <button onClick={() => setShowModal(false)} className="px-4 py-2 text-sm text-[#6c757d] hover:bg-[#f1f3f5] rounded-lg transition-colors">取消</button>
              <button onClick={handleSave} className="px-4 py-2 text-sm bg-[#FF7FAC] text-white rounded-lg hover:bg-[#F33B7C] transition-colors">保存</button>
            </div>
          </div>
        </div>
      )}
    </motion.div>
  )
}
