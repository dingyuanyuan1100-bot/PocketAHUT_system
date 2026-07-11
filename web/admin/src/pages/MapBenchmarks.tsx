import { useEffect, useMemo, useState } from 'react'
import toast from 'react-hot-toast'

import {
  deleteBenchmark, fetchBenchmarkReport, fetchBenchmarks, fetchMapCampuses, fetchMapPlaces,
  runBenchmark, saveBenchmark,
  type BenchmarkReport, type GeoPoint, type MapCampus, type MapPlaceSummary, type RouteBenchmark,
} from '../api'
import CampusCoordinateCanvas from '../components/CampusCoordinateCanvas'

const inputClass = 'w-full rounded-xl border border-[#dee2e6] bg-white px-3 py-2 text-sm outline-none focus:border-[#FF7FAC]'
const buttonClass = 'rounded-xl px-3 py-2 text-sm font-medium transition-colors'
const emptyBenchmark: Partial<RouteBenchmark> = { campus_id: 0, name: '', from_point: { latitude: 0, longitude: 0 }, to_point: { latitude: 0, longitude: 0 }, expected_path: [], result_path: [], verdict: 'pending', notes: '' }

export default function MapBenchmarks() {
  const [campuses, setCampuses] = useState<MapCampus[]>([])
  const [campusId, setCampusId] = useState(0)
  const [rows, setRows] = useState<RouteBenchmark[]>([])
  const [places, setPlaces] = useState<MapPlaceSummary[]>([])
  const [report, setReport] = useState<BenchmarkReport | null>(null)
  const [form, setForm] = useState<Partial<RouteBenchmark>>(emptyBenchmark)
  const [selected, setSelected] = useState<RouteBenchmark | null>(null)
  const [pick, setPick] = useState<'from' | 'to' | 'expected'>('from')

  const campus = useMemo(() => campuses.find((item) => item.id === campusId), [campuses, campusId])

  const reload = async (id = campusId) => {
    if (!id) {return}
    const [benchmarks, summary, placeResponse] = await Promise.all([fetchBenchmarks(id), fetchBenchmarkReport(id), fetchMapPlaces(1, 500, { campus_id: id })])
    setRows(benchmarks); setReport(summary); setPlaces(placeResponse.rows)
  }

  useEffect(() => { void fetchMapCampuses().then((items) => { setCampuses(items); const id = items[0]?.id || 0; setCampusId(id); setForm({ ...emptyBenchmark, campus_id: id }); return reload(id) }).catch(() => toast.error('路线测试数据加载失败')) }, [])

  const pickPoint = (point: GeoPoint) => setForm((prev) => pick === 'from' ? { ...prev, from_point: point } : pick === 'to' ? { ...prev, to_point: point } : { ...prev, expected_path: [...(prev.expected_path || []), point] })

  const submit = async () => {
    try { await saveBenchmark({ ...form, campus_id: campusId }); toast.success('测试样例已保存'); setForm({ ...emptyBenchmark, campus_id: campusId }); await reload() } catch { toast.error('请填写名称并在图上选择起终点') }
  }

  const execute = async (row: RouteBenchmark) => {
    const toastId = toast.loading(`正在测试：${row.name}`)
    try { const result = await runBenchmark(row.id); setSelected(result); toast.success('腾讯路线已返回，请人工判定', { id: toastId }); await reload() } catch { toast.error('腾讯路线测试失败，请检查后端 Key 与配额', { id: toastId }) }
  }

  const setVerdict = async (row: RouteBenchmark, verdict: RouteBenchmark['verdict']) => {
    try { await saveBenchmark({ ...row, verdict }); await reload(); toast.success('判定已记录') } catch { toast.error('判定保存失败') }
  }

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-end justify-between gap-3"><div><h1 className="text-2xl font-bold text-[#212529]">腾讯路线基准测试</h1><p className="mt-1 text-sm text-[#868e96]">至少 20 条；通过≥18、绕行≤2、不可通行=0 才能启用腾讯路线。</p></div><select className={`${inputClass} max-w-xs`} value={campusId} onChange={(e) => { const id = Number(e.target.value); setCampusId(id); setForm({ ...emptyBenchmark, campus_id: id }); void reload(id) }}>{campuses.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}</select></div>

      {report && <section className="grid grid-cols-2 gap-3 md:grid-cols-5">{[['总样例', report.total], ['通过', report.passed], ['绕行', report.detours], ['不可通行', report.impassable], ['结论', report.accepted ? '可启用腾讯' : '尚未通过']].map(([label, value]) => <div key={label} className={`rounded-2xl border p-4 ${label === '结论' && report.accepted ? 'border-emerald-200 bg-emerald-50' : 'border-[#e9ecef] bg-white'}`}><div className="text-xs text-[#868e96]">{label}</div><div className="mt-1 text-lg font-bold text-[#343a40]">{value}</div></div>)}</section>}

      <div className="grid gap-5 xl:grid-cols-[420px_1fr]">
        <section className="rounded-2xl bg-white p-5 border border-[#e9ecef] space-y-3"><h2 className="font-semibold">新增测试样例</h2><input className={inputClass} placeholder="例如：东门 → 图书馆北门" value={form.name || ''} onChange={(e) => setForm({ ...form, name: e.target.value })} /><div className="grid grid-cols-3 gap-2"><button className={`${buttonClass} ${pick === 'from' ? 'bg-[#FFF0F5] text-[#F33B7C]' : 'bg-[#f1f3f5]'}`} onClick={() => setPick('from')}>点选起点</button><button className={`${buttonClass} ${pick === 'to' ? 'bg-[#FFF0F5] text-[#F33B7C]' : 'bg-[#f1f3f5]'}`} onClick={() => setPick('to')}>点选终点</button><button className={`${buttonClass} ${pick === 'expected' ? 'bg-[#FFF0F5] text-[#F33B7C]' : 'bg-[#f1f3f5]'}`} onClick={() => setPick('expected')}>描绘认可走法</button></div><div className="text-xs text-[#868e96]">起：{form.from_point?.latitude.toFixed(6)}, {form.from_point?.longitude.toFixed(6)}<br />终：{form.to_point?.latitude.toFixed(6)}, {form.to_point?.longitude.toFixed(6)}<br />认可走法：{form.expected_path?.length || 0} 个折线点</div>{(form.expected_path?.length || 0) > 0 && <button className={`${buttonClass} bg-[#f1f3f5]`} onClick={() => setForm({ ...form, expected_path: form.expected_path?.slice(0, -1) })}>撤销认可路线点</button>}<textarea className={`${inputClass} min-h-20`} placeholder="预期走法或验收备注" value={form.notes || ''} onChange={(e) => setForm({ ...form, notes: e.target.value })} /><button className={`${buttonClass} bg-[#F33B7C] text-white`} onClick={() => void submit()}>保存样例</button></section>
        <CampusCoordinateCanvas campus={campus} onPick={pickPoint} points={[...places.flatMap((place) => place.entrances.map((entrance) => ({ point: { latitude: entrance.latitude, longitude: entrance.longitude }, color: '#ADB5BD', label: `${place.name}·${entrance.name}` }))), { point: form.from_point || { latitude: 0, longitude: 0 }, color: '#2F9E44', label: '起点' }, { point: form.to_point || { latitude: 0, longitude: 0 }, color: '#E03131', label: '终点' }]} lines={[...(selected ? [{ points: selected.result_path || [], color: '#228BE6', width: 1.1 }, { points: selected.expected_path || [], color: '#F59F00', dashed: true }] : []), ...((form.expected_path?.length || 0) > 1 ? [{ points: form.expected_path || [], color: '#F59F00', dashed: true }] : [])]} />
      </div>

      <section className="rounded-2xl bg-white border border-[#e9ecef] overflow-hidden"><div className="grid grid-cols-[1.4fr_.8fr_.8fr_1.4fr_auto] gap-3 bg-[#f8f9fa] px-4 py-3 text-xs font-medium text-[#868e96]"><span>样例</span><span>距离</span><span>耗时</span><span>人工判定</span><span>操作</span></div>{rows.map((row) => <div key={row.id} className="grid grid-cols-[1.4fr_.8fr_.8fr_1.4fr_auto] items-center gap-3 border-t border-[#f1f3f5] px-4 py-3 text-sm"><button className="text-left font-medium hover:text-[#F33B7C]" onClick={() => setSelected(row)}>{row.name}</button><span>{row.distance_meters ? `${Math.round(row.distance_meters)}m` : '—'}</span><span>{row.duration_seconds ? `${Math.ceil(row.duration_seconds / 60)}分` : '—'}</span><select className={inputClass} value={row.verdict} onChange={(e) => void setVerdict(row, e.target.value as RouteBenchmark['verdict'])}><option value="pending">待判定</option><option value="passed">通过</option><option value="detour">明显绕行</option><option value="impassable">不可通行</option></select><div className="flex"><button className={`${buttonClass} bg-[#e7f5ff] text-[#1971c2]`} onClick={() => void execute(row)}>运行</button><button className={`${buttonClass} text-red-500`} onClick={() => void deleteBenchmark(row.id).then(() => reload())}>删除</button></div></div>)}</section>
    </div>
  )
}
