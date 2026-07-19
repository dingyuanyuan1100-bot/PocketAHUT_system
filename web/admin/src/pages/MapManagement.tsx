import { useEffect, useMemo, useState } from 'react'
import toast from 'react-hot-toast'
import * as XLSX from 'xlsx'

import {
  deleteMapCategory, deleteMapPlace,
  fetchMapCategories, fetchMapPlace, fetchMapPlaces,
  importMapPlaces, saveMapCategory, saveMapPlace,
  type GeoPoint, type MapCategory, type MapPlace, type MapPlaceSummary,
} from '../api'
import CampusCoordinateCanvas from '../components/CampusCoordinateCanvas'

type Tab = 'categories' | 'places'

const emptyCategory: Partial<MapCategory> = { name: '', icon: 'map-pin', color: '#C4785A', sort_order: 0, status: 'draft' }
const emptyPlace: Partial<MapPlace> = { campus_id: 0, category_id: 0, name: '', aliases: [], description: '', latitude: 0, longitude: 0, sort_order: 0, status: 'draft', image_url: '' }

const inputClass = 'w-full rounded-xl border border-[#dee2e6] bg-white px-3 py-2 text-sm outline-none focus:border-[#FF7FAC]'
const buttonClass = 'rounded-xl px-4 py-2 text-sm font-medium transition-colors'

// 硬编码的两个校区
const CAMPUSES = [
  { id: 1, code: 'xiushan', name: '秀山校区', center_latitude: 31.674392, center_longitude: 118.553549, boundary: [{ latitude: 31.668664, longitude: 118.546935 }, { latitude: 31.668664, longitude: 118.560163 }, { latitude: 31.680119, longitude: 118.560163 }, { latitude: 31.680119, longitude: 118.546935 }], overlay_url: '/static/campus-map/xiushan-campus-overlay.jpg', overlay_bounds: { southwest: { latitude: 31.668664, longitude: 118.546935 }, northeast: { latitude: 31.680119, longitude: 118.560163 } }, overlay_opacity: 0.82, sort_order: 10, status: 'published' as const },
  { id: 2, code: 'jiashan', name: '佳山校区', center_latitude: 31.6910259, center_longitude: 118.5148082, boundary: [{ latitude: 31.687947, longitude: 118.5099828 }, { latitude: 31.687947, longitude: 118.5196337 }, { latitude: 31.6941047, longitude: 118.5196337 }, { latitude: 31.6941047, longitude: 118.5099828 }], overlay_url: '/static/campus-map/jiashan-campus-overlay.jpg', overlay_bounds: { southwest: { latitude: 31.687947, longitude: 118.5099828 }, northeast: { latitude: 31.6941047, longitude: 118.5196337 } }, overlay_opacity: 0.88, sort_order: 20, status: 'published' as const },
]

function NumberInput({ value, onChange, placeholder }: { value?: number; onChange: (value: number) => void; placeholder?: string }) {
  return <input className={inputClass} type="number" step="any" value={value ?? 0} placeholder={placeholder} onChange={(e) => onChange(Number(e.target.value))} />
}

export default function MapManagement() {
  const [tab, setTab] = useState<Tab>('categories')
  const [categories, setCategories] = useState<MapCategory[]>([])
  const [places, setPlaces] = useState<MapPlaceSummary[]>([])
  const [categoryForm, setCategoryForm] = useState<Partial<MapCategory>>(emptyCategory)
  const [placeForm, setPlaceForm] = useState<Partial<MapPlace>>(emptyPlace)
  const [pickTarget, setPickTarget] = useState<'place'>('place')
  const [importPreview, setImportPreview] = useState<MapPlace[]>([])
  const [importFileName, setImportFileName] = useState('')
  const [loading, setLoading] = useState(false)

  const selectedCampus = useMemo(() => CAMPUSES.find((c) => c.id === Number(placeForm.campus_id)), [placeForm.campus_id])

  const loadBase = async () => {
    const categoryRows = await fetchMapCategories()
    setCategories(categoryRows)
    setPlaceForm((prev) => ({ ...prev, campus_id: prev.campus_id || CAMPUSES[0]?.id || 0, category_id: prev.category_id || categoryRows[0]?.id || 0 }))
  }

  const loadPlaces = async () => {
    const response = await fetchMapPlaces(1, 200)
    setPlaces(response.rows)
  }

  useEffect(() => { void Promise.all([loadBase(), loadPlaces()]).catch(() => toast.error('校园地图数据加载失败')) }, [])

  const saveCategory = async () => {
    try { setLoading(true); await saveMapCategory(categoryForm); toast.success('分类已保存'); setCategoryForm(emptyCategory); await loadBase() } catch { toast.error('分类保存失败') } finally { setLoading(false) }
  }
  const savePlace = async () => {
    try { setLoading(true); await saveMapPlace(placeForm); toast.success('地点已保存'); setPlaceForm({ ...emptyPlace, campus_id: CAMPUSES[0]?.id || 0, category_id: categories[0]?.id || 0 }); await loadPlaces() } catch { toast.error('地点保存失败，请检查校区、分类和坐标') } finally { setLoading(false) }
  }

  const editPlace = async (id: number) => {
    try { setPlaceForm(await fetchMapPlace(id)); setTab('places') } catch { toast.error('地点详情加载失败') }
  }

  const pickPoint = (point: GeoPoint) => {
    setPlaceForm((prev) => ({ ...prev, latitude: point.latitude, longitude: point.longitude }))
  }

  const importSheet = async (file?: File) => {
    if (!file) {return}
    try {
      const workbook = XLSX.read(await file.arrayBuffer(), { type: 'array' })
      const rows = XLSX.utils.sheet_to_json<Record<string, unknown>>(workbook.Sheets[workbook.SheetNames[0]], { defval: '' })
      const categoryByName = new Map(categories.map((c) => [c.name, c.id]))
      const normalized: MapPlace[] = rows.map((row, index) => {
        const campusID = Number(row.campus_id || CAMPUSES.find((c) => c.code === String(row.campus_code || row['校区编码']))?.id || 0)
        const categoryID = Number(row.category_id || categoryByName.get(String(row.category_name || row['分类'])) || 0)
        const name = String(row.name || row['地点名称'] || '').trim()
        if (!campusID || !categoryID || !name) {throw new Error(`第 ${index + 2} 行缺少有效校区、分类或地点名称`)}
        const latitude = Number(row.latitude || row['纬度'] || 0)
        const longitude = Number(row.longitude || row['经度'] || 0)
        const status = String(row.status || row['状态'] || 'draft')
        if (!Number.isFinite(latitude) || !Number.isFinite(longitude)) {throw new Error(`第 ${index + 2} 行坐标格式无效`)}
        if (status !== 'draft' && status !== 'published') {throw new Error(`第 ${index + 2} 行状态只能是 draft 或 published`)}
        return { id: 0, campus_id: campusID, category_id: categoryID, name, aliases: String(row.aliases || row['别名'] || '').split(/[、,，|]/).map((v) => v.trim()).filter(Boolean), description: String(row.description || row['简介'] || ''), latitude, longitude, view_count: 0, sort_order: Number(row.sort_order || row['排序'] || 0), status, image_url: '' }
      })
      if (normalized.length === 0) {throw new Error('表格中没有可导入的地点')}
      setImportPreview(normalized)
      setImportFileName(file.name)
      toast.success(`已解析 ${normalized.length} 条地点，请核对预览后确认导入`)
    } catch (error) { toast.error(error instanceof Error ? error.message : '表格解析失败') }
  }

  const confirmImport = async () => {
    if (importPreview.length === 0) {return}
    try {
      setLoading(true)
      const imported = await importMapPlaces(importPreview)
      toast.success(`成功导入 ${imported} 条地点`)
      setImportPreview([])
      setImportFileName('')
      await loadPlaces()
    } catch { toast.error('导入失败，数据库未写入任何地点') } finally { setLoading(false) }
  }

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div><h1 className="text-2xl font-bold text-[#212529]">校园地图数据</h1><p className="mt-1 text-sm text-[#868e96]">维护分类和地点数据。校区信息已固定，无需配置。</p></div>
        <div className="flex rounded-xl bg-white p-1 shadow-sm border border-[#e9ecef]">
          {([['categories', '分类'], ['places', '地点']] as const).map(([key, label]) => <button key={key} onClick={() => setTab(key)} className={`rounded-lg px-4 py-2 text-sm ${tab === key ? 'bg-[#FFF0F5] text-[#F33B7C] font-medium' : 'text-[#6c757d]'}`}>{label}</button>)}
        </div>
      </div>

      {tab === 'categories' && (
        <div className="grid gap-5 lg:grid-cols-[380px_1fr]">
          <section className="rounded-2xl bg-white p-5 border border-[#e9ecef] space-y-3"><h2 className="font-semibold">分类信息</h2><input className={inputClass} placeholder="分类名称" value={categoryForm.name || ''} onChange={(e) => setCategoryForm({ ...categoryForm, name: e.target.value })} /><div className="grid grid-cols-2 gap-3"><input className={inputClass} placeholder="图标名" value={categoryForm.icon || ''} onChange={(e) => setCategoryForm({ ...categoryForm, icon: e.target.value })} /><input className={inputClass} type="color" value={categoryForm.color || '#C4785A'} onChange={(e) => setCategoryForm({ ...categoryForm, color: e.target.value })} /></div><div className="grid grid-cols-2 gap-3"><NumberInput value={categoryForm.sort_order} onChange={(v) => setCategoryForm({ ...categoryForm, sort_order: v })} /><select className={inputClass} value={categoryForm.status} onChange={(e) => setCategoryForm({ ...categoryForm, status: e.target.value as PublishStatus })}><option value="draft">草稿</option><option value="published">发布</option></select></div><button className={`${buttonClass} bg-[#F33B7C] text-white`} onClick={() => void saveCategory()}>保存分类</button></section>
          <section className="rounded-2xl bg-white border border-[#e9ecef] divide-y divide-[#f1f3f5]">{categories.map((category) => <div key={category.id} className="flex items-center gap-3 p-4"><span className="h-3 w-3 rounded-full" style={{ background: category.color }} /><span className="flex-1 font-medium">{category.name}</span><span className="text-xs text-[#868e96]">{category.status === 'published' ? '已发布' : '草稿'}</span><button className={`${buttonClass} bg-[#f1f3f5]`} onClick={() => setCategoryForm(category)}>编辑</button><button className={`${buttonClass} text-red-500`} onClick={() => void deleteMapCategory(category.id).then(loadBase)}>删除</button></div>)}</section>
        </div>
      )}

      {tab === 'places' && (
        <div className="space-y-5">
          <section className="rounded-2xl bg-white p-4 border border-[#e9ecef] space-y-3">
            <div className="flex flex-wrap items-center gap-3"><span className="text-sm text-[#6c757d]">从模板导入地点基础信息：</span><input type="file" accept=".xlsx,.xls,.csv" className="text-sm" onChange={(e) => void importSheet(e.target.files?.[0])} /><span className="text-xs text-[#adb5bd]">解析仅生成预览，不会直接写入数据库</span></div>
            {importPreview.length > 0 && <div className="rounded-xl border border-[#ffe0eb] bg-[#fff8fb] p-3 space-y-3"><div className="flex flex-wrap items-center justify-between gap-2"><div className="text-sm"><span className="font-semibold">导入预览</span><span className="ml-2 text-[#868e96]">{importFileName} · 共 {importPreview.length} 条</span></div><div className="flex gap-2"><button disabled={loading} className={`${buttonClass} bg-[#F33B7C] text-white`} onClick={() => void confirmImport()}>确认写入</button><button className={`${buttonClass} bg-white text-[#6c757d]`} onClick={() => { setImportPreview([]); setImportFileName('') }}>取消</button></div></div><div className="overflow-x-auto"><table className="min-w-full text-left text-xs"><thead className="text-[#868e96]"><tr><th className="px-2 py-1">校区</th><th className="px-2 py-1">分类</th><th className="px-2 py-1">地点</th><th className="px-2 py-1">别名</th><th className="px-2 py-1">坐标</th><th className="px-2 py-1">状态</th></tr></thead><tbody>{importPreview.slice(0, 20).map((row, index) => <tr key={`${row.name}-${index}`} className="border-t border-[#f4dce5]"><td className="px-2 py-1">{CAMPUSES.find((item) => item.id === row.campus_id)?.name}</td><td className="px-2 py-1">{categories.find((item) => item.id === row.category_id)?.name}</td><td className="px-2 py-1 font-medium">{row.name}</td><td className="px-2 py-1">{row.aliases.join('、') || '—'}</td><td className="px-2 py-1">{row.latitude || row.longitude ? `${row.latitude.toFixed(6)}, ${row.longitude.toFixed(6)}` : '待后台选点'}</td><td className="px-2 py-1">{row.status}</td></tr>)}</tbody></table></div>{importPreview.length > 20 && <p className="text-xs text-[#868e96]">当前显示前 20 条，确认后将写入全部 {importPreview.length} 条。</p>}</div>}
          </section>
          <div className="grid gap-5 xl:grid-cols-[1fr_1fr]">
            <section className="rounded-2xl bg-white p-5 border border-[#e9ecef] space-y-3">
              <h2 className="font-semibold">{placeForm.id ? '编辑地点' : '新增地点'}</h2>
              <div className="grid grid-cols-2 gap-3"><select className={inputClass} value={placeForm.campus_id} onChange={(e) => setPlaceForm({ ...placeForm, campus_id: Number(e.target.value) })}><option value={0}>选择校区</option>{CAMPUSES.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}</select><select className={inputClass} value={placeForm.category_id} onChange={(e) => setPlaceForm({ ...placeForm, category_id: Number(e.target.value) })}><option value={0}>选择分类</option>{categories.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}</select></div>
              <input className={inputClass} placeholder="地点名称" value={placeForm.name || ''} onChange={(e) => setPlaceForm({ ...placeForm, name: e.target.value })} /><input className={inputClass} placeholder="别名，用顿号或逗号分隔" value={(placeForm.aliases || []).join('、')} onChange={(e) => setPlaceForm({ ...placeForm, aliases: e.target.value.split(/[、,，]/).map((v) => v.trim()).filter(Boolean) })} /><textarea className={`${inputClass} min-h-24`} placeholder="地点简介" value={placeForm.description || ''} onChange={(e) => setPlaceForm({ ...placeForm, description: e.target.value })} />
              <div className="grid grid-cols-2 gap-3"><NumberInput value={placeForm.latitude} onChange={(v) => setPlaceForm({ ...placeForm, latitude: v })} /><NumberInput value={placeForm.longitude} onChange={(v) => setPlaceForm({ ...placeForm, longitude: v })} /></div>
              <div className="flex flex-wrap gap-2"><button className={`${buttonClass} ${pickTarget === 'place' ? 'bg-[#FFF0F5] text-[#F33B7C]' : 'bg-[#f1f3f5]'}`} onClick={() => setPickTarget('place')}>地图点选主标记</button></div>
              <input className={inputClass} placeholder="地点图片 URL" value={placeForm.image_url || ''} onChange={(e) => setPlaceForm({ ...placeForm, image_url: e.target.value })} />
              {placeForm.image_url && <div className="flex items-center gap-2"><img src={placeForm.image_url} className="h-12 w-16 rounded object-cover" /><button className="text-sm text-red-500" onClick={() => setPlaceForm({ ...placeForm, image_url: '' })}>清除</button></div>}
              <div className="grid grid-cols-2 gap-3"><NumberInput value={placeForm.sort_order} onChange={(v) => setPlaceForm({ ...placeForm, sort_order: v })} /><select className={inputClass} value={placeForm.status} onChange={(e) => setPlaceForm({ ...placeForm, status: e.target.value as 'draft' | 'published' })}><option value="draft">草稿</option><option value="published">发布</option></select></div>
              <div className="flex gap-2"><button className={`${buttonClass} bg-[#F33B7C] text-white`} onClick={() => void savePlace()}>保存地点</button><button className={`${buttonClass} bg-[#f1f3f5]`} onClick={() => setPlaceForm({ ...emptyPlace, campus_id: CAMPUSES[0]?.id || 0, category_id: categories[0]?.id || 0 })}>新建</button></div>
            </section>
            <div className="space-y-3"><CampusCoordinateCanvas campus={selectedCampus} onPick={pickPoint} points={[...(placeForm.latitude && placeForm.longitude ? [{ point: { latitude: placeForm.latitude, longitude: placeForm.longitude }, label: placeForm.name || '地点' }] : [])]} /><p className="text-xs text-[#868e96]">在地图上点击选择坐标</p></div>
          </div>
          <section className="rounded-2xl bg-white border border-[#e9ecef] overflow-hidden"><div className="grid grid-cols-[1.4fr_1fr_1fr_auto] gap-3 bg-[#f8f9fa] px-4 py-3 text-xs font-medium text-[#868e96]"><span>地点</span><span>校区 / 分类</span><span>状态 / 浏览</span><span>操作</span></div>{places.map((place) => <div key={place.id} className="grid grid-cols-[1.4fr_1fr_1fr_auto] items-center gap-3 border-t border-[#f1f3f5] px-4 py-3 text-sm"><span className="font-medium">{place.name}</span><span className="text-[#6c757d]">{CAMPUSES.find((c) => c.id === place.campus_id)?.name} / {place.category_name || categories.find((c) => c.id === place.category_id)?.name}</span><span className="text-[#868e96]">{place.status === 'published' ? '已发布' : '草稿'} · {place.view_count || 0}</span><div className="flex"><button className={`${buttonClass} bg-[#f1f3f5]`} onClick={() => void editPlace(place.id)}>编辑</button><button className={`${buttonClass} text-red-500`} onClick={() => void deleteMapPlace(place.id).then(loadPlaces)}>删除</button></div></div>)}</section>
        </div>
      )}
    </div>
  )
}

type PublishStatus = 'draft' | 'published'
