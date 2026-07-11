import { useEffect, useMemo, useState } from 'react'
import toast from 'react-hot-toast'
import * as XLSX from 'xlsx'

import {
  deleteMapCampus, deleteMapCategory, deleteMapPlace,
  fetchMapCampuses, fetchMapCategories, fetchMapPlace, fetchMapPlaces,
  importMapPlaces, saveMapCampus, saveMapCategory, saveMapPlace, uploadMapImage,
  type GeoPoint, type MapCampus, type MapCategory, type MapEntrance, type MapPlace, type MapPlaceSummary,
} from '../api'
import CampusCoordinateCanvas from '../components/CampusCoordinateCanvas'

type Tab = 'campuses' | 'categories' | 'places'

const emptyBounds = { southwest: { latitude: 0, longitude: 0 }, northeast: { latitude: 0, longitude: 0 } }
const emptyCampus: Partial<MapCampus> = { code: '', name: '', center_latitude: 0, center_longitude: 0, boundary: [], overlay_url: '', overlay_bounds: emptyBounds, overlay_opacity: 0.8, sort_order: 0, status: 'draft' }
const emptyCategory: Partial<MapCategory> = { name: '', icon: 'map-pin', color: '#C4785A', sort_order: 0, status: 'draft' }
const emptyPlace: Partial<MapPlace> = { campus_id: 0, category_id: 0, name: '', aliases: [], description: '', latitude: 0, longitude: 0, sort_order: 0, status: 'draft', entrances: [], images: [] }

const inputClass = 'w-full rounded-xl border border-[#dee2e6] bg-white px-3 py-2 text-sm outline-none focus:border-[#FF7FAC]'
const buttonClass = 'rounded-xl px-4 py-2 text-sm font-medium transition-colors'

function NumberInput({ value, onChange, placeholder }: { value?: number; onChange: (value: number) => void; placeholder?: string }) {
  return <input className={inputClass} type="number" step="any" value={value ?? 0} placeholder={placeholder} onChange={(e) => onChange(Number(e.target.value))} />
}

export default function MapManagement() {
  const [tab, setTab] = useState<Tab>('campuses')
  const [campuses, setCampuses] = useState<MapCampus[]>([])
  const [categories, setCategories] = useState<MapCategory[]>([])
  const [places, setPlaces] = useState<MapPlaceSummary[]>([])
  const [campusForm, setCampusForm] = useState<Partial<MapCampus>>(emptyCampus)
  const [categoryForm, setCategoryForm] = useState<Partial<MapCategory>>(emptyCategory)
  const [placeForm, setPlaceForm] = useState<Partial<MapPlace>>(emptyPlace)
  const [pickTarget, setPickTarget] = useState<'place' | number>('place')
  const [campusPickTarget, setCampusPickTarget] = useState<'center' | 'boundary'>('boundary')
  const [importPreview, setImportPreview] = useState<MapPlace[]>([])
  const [importFileName, setImportFileName] = useState('')
  const [loading, setLoading] = useState(false)

  const selectedCampus = useMemo(() => campuses.find((c) => c.id === Number(placeForm.campus_id)), [campuses, placeForm.campus_id])

  const loadBase = async () => {
    const [campusRows, categoryRows] = await Promise.all([fetchMapCampuses(), fetchMapCategories()])
    setCampuses(campusRows)
    setCategories(categoryRows)
    setPlaceForm((prev) => ({ ...prev, campus_id: prev.campus_id || campusRows[0]?.id || 0, category_id: prev.category_id || categoryRows[0]?.id || 0 }))
  }

  const loadPlaces = async () => {
    const response = await fetchMapPlaces(1, 200)
    setPlaces(response.rows)
  }

  useEffect(() => { void Promise.all([loadBase(), loadPlaces()]).catch(() => toast.error('校园地图数据加载失败')) }, [])

  const saveCampus = async () => {
    try { setLoading(true); await saveMapCampus(campusForm); toast.success('校区已保存'); setCampusForm(emptyCampus); await loadBase() } catch { toast.error('校区保存失败，请检查编码和坐标') } finally { setLoading(false) }
  }
  const saveCategory = async () => {
    try { setLoading(true); await saveMapCategory(categoryForm); toast.success('分类已保存'); setCategoryForm(emptyCategory); await loadBase() } catch { toast.error('分类保存失败') } finally { setLoading(false) }
  }
  const savePlace = async () => {
    try { setLoading(true); await saveMapPlace(placeForm); toast.success('地点已保存'); setPlaceForm({ ...emptyPlace, campus_id: campuses[0]?.id || 0, category_id: categories[0]?.id || 0 }); await loadPlaces() } catch { toast.error('地点保存失败，请检查校区、分类和坐标') } finally { setLoading(false) }
  }

  const editPlace = async (id: number) => {
    try { setPlaceForm(await fetchMapPlace(id)); setTab('places') } catch { toast.error('地点详情加载失败') }
  }

  const addEntrance = () => setPlaceForm((prev) => ({ ...prev, entrances: [...(prev.entrances || []), { name: `入口${(prev.entrances?.length || 0) + 1}`, latitude: prev.latitude || 0, longitude: prev.longitude || 0, is_primary: (prev.entrances?.length || 0) === 0, sort_order: prev.entrances?.length || 0 }] }))
  const updateEntrance = (index: number, patch: Partial<MapEntrance>) => setPlaceForm((prev) => ({ ...prev, entrances: (prev.entrances || []).map((entry, i) => i === index ? { ...entry, ...patch } : patch.is_primary ? { ...entry, is_primary: false } : entry) }))

  const pickPoint = (point: GeoPoint) => {
    if (pickTarget === 'place') {setPlaceForm((prev) => ({ ...prev, latitude: point.latitude, longitude: point.longitude }))}
    else {updateEntrance(pickTarget, { latitude: point.latitude, longitude: point.longitude })}
  }

  const pickCampusPoint = (point: GeoPoint) => {
    if (campusPickTarget === 'center') {
      setCampusForm((prev) => ({ ...prev, center_latitude: point.latitude, center_longitude: point.longitude }))
      return
    }
    setCampusForm((prev) => ({ ...prev, boundary: [...(prev.boundary || []), point] }))
  }

  const uploadOverlay = async (file?: File) => {
    if (!file) {return}
    try { const url = await uploadMapImage(file, 'overlay'); setCampusForm((prev) => ({ ...prev, overlay_url: url })); toast.success('校园图已上传，保存校区后生效') } catch { toast.error('校园图上传失败') }
  }

  const uploadPlaceImage = async (file?: File) => {
    if (!file) {return}
    try { const url = await uploadMapImage(file, 'place'); setPlaceForm((prev) => ({ ...prev, images: [...(prev.images || []), { url, caption: '', sort_order: prev.images?.length || 0 }] })); toast.success('地点图片已上传') } catch { toast.error('地点图片上传失败') }
  }

  const importSheet = async (file?: File) => {
    if (!file) {return}
    try {
      const workbook = XLSX.read(await file.arrayBuffer(), { type: 'array' })
      const rows = XLSX.utils.sheet_to_json<Record<string, unknown>>(workbook.Sheets[workbook.SheetNames[0]], { defval: '' })
      const campusByCode = new Map(campuses.map((c) => [c.code, c.id]))
      const categoryByName = new Map(categories.map((c) => [c.name, c.id]))
      const normalized: MapPlace[] = rows.map((row, index) => {
        const campusID = Number(row.campus_id || campusByCode.get(String(row.campus_code || row['校区编码'])) || 0)
        const categoryID = Number(row.category_id || categoryByName.get(String(row.category_name || row['分类'])) || 0)
        const name = String(row.name || row['地点名称'] || '').trim()
        if (!campusID || !categoryID || !name) {throw new Error(`第 ${index + 2} 行缺少有效校区、分类或地点名称`)}
        const latitude = Number(row.latitude || row['纬度'] || 0)
        const longitude = Number(row.longitude || row['经度'] || 0)
        const status = String(row.status || row['状态'] || 'draft')
        if (!Number.isFinite(latitude) || !Number.isFinite(longitude)) {throw new Error(`第 ${index + 2} 行坐标格式无效`)}
        if (status !== 'draft' && status !== 'published') {throw new Error(`第 ${index + 2} 行状态只能是 draft 或 published`)}
        return { id: 0, campus_id: campusID, category_id: categoryID, name, aliases: String(row.aliases || row['别名'] || '').split(/[、,，|]/).map((v) => v.trim()).filter(Boolean), description: String(row.description || row['简介'] || ''), latitude, longitude, view_count: 0, sort_order: Number(row.sort_order || row['排序'] || 0), status, entrances: [], images: [] }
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
        <div><h1 className="text-2xl font-bold text-[#212529]">校园地图数据</h1><p className="mt-1 text-sm text-[#868e96]">先配置校区与校园图，再维护分类、地点和入口。</p></div>
        <div className="flex rounded-xl bg-white p-1 shadow-sm border border-[#e9ecef]">
          {([['campuses', '校区'], ['categories', '分类'], ['places', '地点']] as const).map(([key, label]) => <button key={key} onClick={() => setTab(key)} className={`rounded-lg px-4 py-2 text-sm ${tab === key ? 'bg-[#FFF0F5] text-[#F33B7C] font-medium' : 'text-[#6c757d]'}`}>{label}</button>)}
        </div>
      </div>

      {tab === 'campuses' && (
        <div className="grid gap-5 xl:grid-cols-[1fr_1.25fr]">
          <section className="rounded-2xl bg-white p-5 border border-[#e9ecef] space-y-4">
            <h2 className="font-semibold">{campusForm.id ? '编辑校区' : '新增校区'}</h2>
            <div className="grid grid-cols-2 gap-3"><input className={inputClass} placeholder="校区编码，如 xiushan" value={campusForm.code || ''} onChange={(e) => setCampusForm({ ...campusForm, code: e.target.value })} /><input className={inputClass} placeholder="校区名称" value={campusForm.name || ''} onChange={(e) => setCampusForm({ ...campusForm, name: e.target.value })} /></div>
            <div className="grid grid-cols-2 gap-3"><NumberInput value={campusForm.center_latitude} onChange={(v) => setCampusForm({ ...campusForm, center_latitude: v })} /><NumberInput value={campusForm.center_longitude} onChange={(v) => setCampusForm({ ...campusForm, center_longitude: v })} /></div>
            <label className="block text-xs text-[#868e96]">上传正北朝上的校园图（JPEG/PNG/WebP，≤20MB）<input className="mt-2 block w-full text-sm" type="file" accept="image/jpeg,image/png,image/webp" onChange={(e) => void uploadOverlay(e.target.files?.[0])} /></label>
            <input className={inputClass} placeholder="或填写校园图 URL" value={campusForm.overlay_url || ''} onChange={(e) => setCampusForm({ ...campusForm, overlay_url: e.target.value })} />
            <p className="text-xs font-medium text-[#6c757d]">校园图范围（西南角 / 东北角）</p>
            <div className="grid grid-cols-2 gap-3"><NumberInput value={campusForm.overlay_bounds?.southwest.latitude} onChange={(v) => setCampusForm({ ...campusForm, overlay_bounds: { ...(campusForm.overlay_bounds || emptyBounds), southwest: { ...(campusForm.overlay_bounds?.southwest || emptyBounds.southwest), latitude: v } } })} /><NumberInput value={campusForm.overlay_bounds?.southwest.longitude} onChange={(v) => setCampusForm({ ...campusForm, overlay_bounds: { ...(campusForm.overlay_bounds || emptyBounds), southwest: { ...(campusForm.overlay_bounds?.southwest || emptyBounds.southwest), longitude: v } } })} /><NumberInput value={campusForm.overlay_bounds?.northeast.latitude} onChange={(v) => setCampusForm({ ...campusForm, overlay_bounds: { ...(campusForm.overlay_bounds || emptyBounds), northeast: { ...(campusForm.overlay_bounds?.northeast || emptyBounds.northeast), latitude: v } } })} /><NumberInput value={campusForm.overlay_bounds?.northeast.longitude} onChange={(v) => setCampusForm({ ...campusForm, overlay_bounds: { ...(campusForm.overlay_bounds || emptyBounds), northeast: { ...(campusForm.overlay_bounds?.northeast || emptyBounds.northeast), longitude: v } } })} /></div>
            <div className="grid grid-cols-3 gap-3"><NumberInput value={campusForm.overlay_opacity} onChange={(v) => setCampusForm({ ...campusForm, overlay_opacity: v })} /><NumberInput value={campusForm.sort_order} onChange={(v) => setCampusForm({ ...campusForm, sort_order: v })} /><select className={inputClass} value={campusForm.status} onChange={(e) => setCampusForm({ ...campusForm, status: e.target.value as 'draft' | 'published' })}><option value="draft">草稿</option><option value="published">发布</option></select></div>
            <div className="flex gap-2"><button disabled={loading} className={`${buttonClass} bg-[#F33B7C] text-white`} onClick={() => void saveCampus()}>保存校区</button><button className={`${buttonClass} bg-[#f1f3f5] text-[#495057]`} onClick={() => setCampusForm(emptyCampus)}>清空</button></div>
          </section>
          <div className="space-y-3">
            <CampusCoordinateCanvas campus={campusForm} onPick={pickCampusPoint} points={[...(campusForm.boundary || []).map((point, index) => ({ point, color: '#5B6B8C', label: `边界${index + 1}` })), ...(campusForm.center_latitude && campusForm.center_longitude ? [{ point: { latitude: campusForm.center_latitude, longitude: campusForm.center_longitude }, color: '#F33B7C', label: '中心点' }] : [])]} lines={(campusForm.boundary?.length || 0) > 1 ? [{ points: [...(campusForm.boundary || []), campusForm.boundary![0]], color: '#F33B7C', width: 1 }] : []} />
            <div className="flex flex-wrap items-center gap-2"><button className={`${buttonClass} ${campusPickTarget === 'boundary' ? 'bg-[#FFF0F5] text-[#F33B7C]' : 'bg-[#f1f3f5]'}`} onClick={() => setCampusPickTarget('boundary')}>绘制边界</button><button className={`${buttonClass} ${campusPickTarget === 'center' ? 'bg-[#FFF0F5] text-[#F33B7C]' : 'bg-[#f1f3f5]'}`} onClick={() => setCampusPickTarget('center')}>设置中心点</button><button className={`${buttonClass} bg-[#f1f3f5]`} onClick={() => setCampusForm((prev) => ({ ...prev, boundary: prev.boundary?.slice(0, -1) || [] }))}>撤销边界点</button><button className={`${buttonClass} text-red-500`} onClick={() => setCampusForm((prev) => ({ ...prev, boundary: [] }))}>清空边界</button><span className="text-xs text-[#868e96]">当前 {campusForm.boundary?.length || 0} 个边界点；发布至少需要 3 个</span></div>
            <section className="space-y-3">{campuses.map((campus) => <div key={campus.id} className="rounded-2xl bg-white p-4 border border-[#e9ecef] flex items-center gap-4"><div className="min-w-0 flex-1"><div className="font-semibold">{campus.name} <span className="text-xs text-[#adb5bd]">{campus.code}</span></div><div className="text-xs text-[#868e96] mt-1">{campus.status === 'published' ? '已发布' : '草稿'} · {campus.center_latitude.toFixed(6)}, {campus.center_longitude.toFixed(6)}</div></div><button className={`${buttonClass} bg-[#f1f3f5]`} onClick={() => setCampusForm(campus)}>编辑</button><button className={`${buttonClass} text-red-500`} onClick={() => void deleteMapCampus(campus.id).then(loadBase)}>删除</button></div>)}</section>
          </div>
        </div>
      )}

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
            {importPreview.length > 0 && <div className="rounded-xl border border-[#ffe0eb] bg-[#fff8fb] p-3 space-y-3"><div className="flex flex-wrap items-center justify-between gap-2"><div className="text-sm"><span className="font-semibold">导入预览</span><span className="ml-2 text-[#868e96]">{importFileName} · 共 {importPreview.length} 条</span></div><div className="flex gap-2"><button disabled={loading} className={`${buttonClass} bg-[#F33B7C] text-white`} onClick={() => void confirmImport()}>确认写入</button><button className={`${buttonClass} bg-white text-[#6c757d]`} onClick={() => { setImportPreview([]); setImportFileName('') }}>取消</button></div></div><div className="overflow-x-auto"><table className="min-w-full text-left text-xs"><thead className="text-[#868e96]"><tr><th className="px-2 py-1">校区</th><th className="px-2 py-1">分类</th><th className="px-2 py-1">地点</th><th className="px-2 py-1">别名</th><th className="px-2 py-1">坐标</th><th className="px-2 py-1">状态</th></tr></thead><tbody>{importPreview.slice(0, 20).map((row, index) => <tr key={`${row.name}-${index}`} className="border-t border-[#f4dce5]"><td className="px-2 py-1">{campuses.find((item) => item.id === row.campus_id)?.name}</td><td className="px-2 py-1">{categories.find((item) => item.id === row.category_id)?.name}</td><td className="px-2 py-1 font-medium">{row.name}</td><td className="px-2 py-1">{row.aliases.join('、') || '—'}</td><td className="px-2 py-1">{row.latitude || row.longitude ? `${row.latitude.toFixed(6)}, ${row.longitude.toFixed(6)}` : '待后台选点'}</td><td className="px-2 py-1">{row.status}</td></tr>)}</tbody></table></div>{importPreview.length > 20 && <p className="text-xs text-[#868e96]">当前显示前 20 条，确认后将写入全部 {importPreview.length} 条。</p>}</div>}
          </section>
          <div className="grid gap-5 xl:grid-cols-[1fr_1fr]">
            <section className="rounded-2xl bg-white p-5 border border-[#e9ecef] space-y-3">
              <h2 className="font-semibold">{placeForm.id ? '编辑地点' : '新增地点'}</h2>
              <div className="grid grid-cols-2 gap-3"><select className={inputClass} value={placeForm.campus_id} onChange={(e) => setPlaceForm({ ...placeForm, campus_id: Number(e.target.value) })}><option value={0}>选择校区</option>{campuses.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}</select><select className={inputClass} value={placeForm.category_id} onChange={(e) => setPlaceForm({ ...placeForm, category_id: Number(e.target.value) })}><option value={0}>选择分类</option>{categories.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}</select></div>
              <input className={inputClass} placeholder="地点名称" value={placeForm.name || ''} onChange={(e) => setPlaceForm({ ...placeForm, name: e.target.value })} /><input className={inputClass} placeholder="别名，用顿号或逗号分隔" value={(placeForm.aliases || []).join('、')} onChange={(e) => setPlaceForm({ ...placeForm, aliases: e.target.value.split(/[、,，]/).map((v) => v.trim()).filter(Boolean) })} /><textarea className={`${inputClass} min-h-24`} placeholder="地点简介" value={placeForm.description || ''} onChange={(e) => setPlaceForm({ ...placeForm, description: e.target.value })} />
              <div className="grid grid-cols-2 gap-3"><NumberInput value={placeForm.latitude} onChange={(v) => setPlaceForm({ ...placeForm, latitude: v })} /><NumberInput value={placeForm.longitude} onChange={(v) => setPlaceForm({ ...placeForm, longitude: v })} /></div>
              <div className="flex flex-wrap gap-2"><button className={`${buttonClass} ${pickTarget === 'place' ? 'bg-[#FFF0F5] text-[#F33B7C]' : 'bg-[#f1f3f5]'}`} onClick={() => setPickTarget('place')}>地图点选主标记</button><button className={`${buttonClass} bg-[#f1f3f5]`} onClick={addEntrance}>添加入口</button><label className={`${buttonClass} bg-[#f1f3f5] cursor-pointer`}>上传地点图<input className="hidden" type="file" accept="image/jpeg,image/png,image/webp" onChange={(e) => void uploadPlaceImage(e.target.files?.[0])} /></label></div>
              {(placeForm.entrances || []).map((entry, index) => <div key={index} className="rounded-xl border border-[#e9ecef] p-3 space-y-2"><div className="flex gap-2"><input className={inputClass} value={entry.name} onChange={(e) => updateEntrance(index, { name: e.target.value })} /><button className={`${buttonClass} ${pickTarget === index ? 'bg-[#FFF0F5] text-[#F33B7C]' : 'bg-[#f1f3f5]'}`} onClick={() => setPickTarget(index)}>点选</button><button className={`${buttonClass} text-red-500`} onClick={() => setPlaceForm((prev) => ({ ...prev, entrances: (prev.entrances || []).filter((_, i) => i !== index) }))}>移除</button></div><div className="grid grid-cols-2 gap-2"><NumberInput value={entry.latitude} onChange={(v) => updateEntrance(index, { latitude: v })} /><NumberInput value={entry.longitude} onChange={(v) => updateEntrance(index, { longitude: v })} /></div><label className="text-xs text-[#6c757d]"><input type="checkbox" checked={entry.is_primary} onChange={() => updateEntrance(index, { is_primary: true })} /> 主入口</label></div>)}
              {(placeForm.images || []).map((image, index) => <div key={index} className="flex items-center gap-2"><img src={image.url} className="h-12 w-16 rounded object-cover" /><input className={inputClass} placeholder="图片说明" value={image.caption} onChange={(e) => setPlaceForm((prev) => ({ ...prev, images: (prev.images || []).map((item, i) => i === index ? { ...item, caption: e.target.value } : item) }))} /><button className="text-sm text-red-500" onClick={() => setPlaceForm((prev) => ({ ...prev, images: (prev.images || []).filter((_, i) => i !== index) }))}>删除</button></div>)}
              <div className="grid grid-cols-2 gap-3"><NumberInput value={placeForm.sort_order} onChange={(v) => setPlaceForm({ ...placeForm, sort_order: v })} /><select className={inputClass} value={placeForm.status} onChange={(e) => setPlaceForm({ ...placeForm, status: e.target.value as 'draft' | 'published' })}><option value="draft">草稿</option><option value="published">发布</option></select></div>
              <div className="flex gap-2"><button className={`${buttonClass} bg-[#F33B7C] text-white`} onClick={() => void savePlace()}>保存地点</button><button className={`${buttonClass} bg-[#f1f3f5]`} onClick={() => setPlaceForm({ ...emptyPlace, campus_id: campuses[0]?.id || 0, category_id: categories[0]?.id || 0 })}>新建</button></div>
            </section>
            <div className="space-y-3"><CampusCoordinateCanvas campus={selectedCampus} onPick={pickPoint} points={[...(placeForm.latitude && placeForm.longitude ? [{ point: { latitude: placeForm.latitude, longitude: placeForm.longitude }, label: placeForm.name || '地点' }] : []), ...(placeForm.entrances || []).map((entry) => ({ point: { latitude: entry.latitude, longitude: entry.longitude }, color: '#5B6B8C', label: entry.name }))]} /><p className="text-xs text-[#868e96]">当前点选目标：{pickTarget === 'place' ? '地点主标记' : placeForm.entrances?.[pickTarget]?.name}</p></div>
          </div>
          <section className="rounded-2xl bg-white border border-[#e9ecef] overflow-hidden"><div className="grid grid-cols-[1.4fr_1fr_1fr_auto] gap-3 bg-[#f8f9fa] px-4 py-3 text-xs font-medium text-[#868e96]"><span>地点</span><span>校区 / 分类</span><span>状态 / 浏览</span><span>操作</span></div>{places.map((place) => <div key={place.id} className="grid grid-cols-[1.4fr_1fr_1fr_auto] items-center gap-3 border-t border-[#f1f3f5] px-4 py-3 text-sm"><span className="font-medium">{place.name}</span><span className="text-[#6c757d]">{campuses.find((c) => c.id === place.campus_id)?.name} / {place.category_name || categories.find((c) => c.id === place.category_id)?.name}</span><span className="text-[#868e96]">{place.status === 'published' ? '已发布' : '草稿'} · {place.view_count || 0}</span><div className="flex"><button className={`${buttonClass} bg-[#f1f3f5]`} onClick={() => void editPlace(place.id)}>编辑</button><button className={`${buttonClass} text-red-500`} onClick={() => void deleteMapPlace(place.id).then(loadPlaces)}>删除</button></div></div>)}</section>
        </div>
      )}
    </div>
  )
}

type PublishStatus = 'draft' | 'published'
