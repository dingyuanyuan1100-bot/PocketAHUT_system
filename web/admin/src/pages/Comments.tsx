import { useCallback, useEffect, useState } from 'react'
import { LuCheck, LuX, LuTrash2, LuRefreshCw } from 'react-icons/lu'

import {
  approveComment,
  deleteComment,
  fetchComments as apiFetchComments,
  type CommentRow,
} from '../api'
import DataTable, { type Column } from '../components/DataTable'
import StatusBadge from '../components/StatusBadge'

const PAGE_SIZE = 20

type TabKey = 'pending' | 'approved' | 'rejected' | 'all'

const tabs: { key: TabKey; label: string }[] = [
  { key: 'pending', label: '待审核' },
  { key: 'approved', label: '已通过' },
  { key: 'rejected', label: '已拒绝' },
  { key: 'all', label: '全部' },
]

const statusFilterMap: Record<TabKey, number | undefined> = {
  pending: 0,
  approved: 1,
  rejected: -1,
  all: undefined,
}

export default function Comments() {
  const [tab, setTab] = useState<TabKey>('pending')
  const [rows, setRows] = useState<CommentRow[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [loading, setLoading] = useState(false)
  const [operating, setOperating] = useState<number | null>(null)

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const status = statusFilterMap[tab]
      const res = await apiFetchComments(page, PAGE_SIZE, status)
      setRows(res.rows)
      setTotal(res.total)
    } finally {
      setLoading(false)
    }
  }, [tab, page])

  useEffect(() => {
    load()
  }, [load])

  const handleApprove = async (windowId: number, id: number, status: number) => {
    setOperating(id)
    try {
      await approveComment(windowId, id, status)
      load()
    } finally {
      setOperating(null)
    }
  }

  const handleDelete = async (windowId: number, id: number) => {
    if (!confirm('确定删除该评论？')) {
      return
    }
    setOperating(id)
    try {
      await deleteComment(windowId, id)
      load()
    } finally {
      setOperating(null)
    }
  }

  const columns: Column<CommentRow>[] = [
    {
      key: 'id',
      label: 'ID',
      className: 'w-16',
      render: (row) => (
        <span className="text-xs text-[#6c757d] font-mono">{row.id}</span>
      ),
    },
    {
      key: 'username',
      label: '用户',
      className: 'w-24',
      render: (row) => (
        <span className="text-sm text-[#212529]">{row.username}</span>
      ),
    },
    {
      key: 'content',
      label: '评论内容',
      render: (row) => (
        <p className="text-sm text-[#212529] line-clamp-2">{row.content}</p>
      ),
    },
    {
      key: 'info',
      label: '关联窗口',
      className: 'w-40',
      render: (row) => (
        <span className="text-xs text-[#6c757d]">
          {row.campus_name ?? ''} · {row.canteen_name ?? ''} · {row.window_name ?? ''}
        </span>
      ),
    },
    {
      key: 'status',
      label: '状态',
      className: 'w-20',
      render: (row) => {
        if (row.status === 0) {
          return <StatusBadge variant="warning">待审核</StatusBadge>
        }
        if (row.status === 1) {
          return <StatusBadge variant="success">已通过</StatusBadge>
        }
        return <StatusBadge variant="danger">已拒绝</StatusBadge>
      },
    },
    {
      key: 'created_at',
      label: '时间',
      className: 'w-36',
      render: (row) => (
        <span className="text-xs text-[#6c757d]">{row.created_at}</span>
      ),
    },
    {
      key: 'actions',
      label: '操作',
      className: 'w-28',
      render: (row) => (
        <div className="flex items-center gap-1">
          {row.status === 0 && (
            <>
              <button
                onClick={() => handleApprove(row.window_id, row.id, 1)}
                disabled={operating === row.id}
                className="p-1.5 rounded-lg text-green-600 hover:bg-green-50 disabled:opacity-40 transition-colors"
                title="通过"
              >
                <LuCheck size={16} />
              </button>
              <button
                onClick={() => handleApprove(row.window_id, row.id, -1)}
                disabled={operating === row.id}
                className="p-1.5 rounded-lg text-red-500 hover:bg-red-50 disabled:opacity-40 transition-colors"
                title="拒绝"
              >
                <LuX size={16} />
              </button>
            </>
          )}
          <button
            onClick={() => handleDelete(row.window_id, row.id)}
            disabled={operating === row.id}
            className="p-1.5 rounded-lg text-[#6c757d] hover:text-red-500 hover:bg-red-50 disabled:opacity-40 transition-colors"
            title="删除"
          >
            <LuTrash2 size={16} />
          </button>
        </div>
      ),
    },
  ]

  return (
    <div>
      <div className="flex items-center justify-between mb-4">
        <h2 className="text-lg font-bold text-[#212529]">评论管理</h2>
        <button
          onClick={load}
          className="flex items-center gap-1.5 text-sm text-[#6c757d] hover:text-[#212529] px-3 py-1.5 rounded-lg hover:bg-[#f1f3f5] transition-colors"
        >
          <LuRefreshCw size={16} />
          刷新
        </button>
      </div>

      {/* Tabs */}
      <div className="flex gap-1 mb-4 bg-[#f1f3f5] rounded-xl p-1 w-fit">
        {tabs.map((t) => (
          <button
            key={t.key}
            onClick={() => { setTab(t.key); setPage(1) }}
            className={`px-4 py-1.5 rounded-lg text-sm font-medium transition-all duration-200 ${
              tab === t.key
                ? 'bg-white text-[#F33B7C] shadow-sm'
                : 'text-[#6c757d] hover:text-[#212529]'
            }`}
          >
            {t.label}
          </button>
        ))}
      </div>

      <DataTable<CommentRow>
        columns={columns}
        rows={rows}
        loading={loading}
        page={page}
        pageSize={PAGE_SIZE}
        total={total}
        onPageChange={setPage}
      />
    </div>
  )
}
