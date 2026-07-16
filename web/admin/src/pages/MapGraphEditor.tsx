import { useEffect, useMemo, useState } from 'react'
import toast from 'react-hot-toast'

import {
  deleteGraph, deleteRouteEdge, deleteRouteNode, fetchGraphs, fetchMapCampuses,
  fetchRouteEdges, fetchRouteNodes, publishGraph, saveGraph, saveRouteEdge,
  saveRouteNode, validateGraph,
  type GeoPoint, type GraphVersion, type MapCampus, type RouteEdge, type RouteNode,
} from '../api'
import CampusCoordinateCanvas from '../components/CampusCoordinateCanvas'

const inputClass = 'rounded-xl border border-[#dee2e6] bg-white px-3 py-2 text-sm outline-none focus:border-[#FF7FAC]'
const buttonClass = 'rounded-xl px-3 py-2 text-sm font-medium transition-colors'

export default function MapGraphEditor() {
  const [campuses, setCampuses] = useState<MapCampus[]>([])
  const [campusId, setCampusId] = useState(0)
  const [graphs, setGraphs] = useState<GraphVersion[]>([])
  const [graphId, setGraphId] = useState(0)
  const [nodes, setNodes] = useState<RouteNode[]>([])
  const [edges, setEdges] = useState<RouteEdge[]>([])
  const [selectedNode, setSelectedNode] = useState<number | null>(null)
  const [edgePoints, setEdgePoints] = useState<GeoPoint[]>([])
  const [mode, setMode] = useState<'node' | 'edge'>('node')

  const campus = useMemo(() => campuses.find((item) => item.id === campusId), [campuses, campusId])
  const graph = useMemo(() => graphs.find((item) => item.id === graphId), [graphs, graphId])

  const loadGraphData = async (id: number) => {
    if (!id) { setNodes([]); setEdges([]); return }
    const [nodeRows, edgeRows] = await Promise.all([fetchRouteNodes(id), fetchRouteEdges(id)])
    setNodes(nodeRows); setEdges(edgeRows)
  }
  const loadGraphs = async (id: number) => {
    const rows = await fetchGraphs(id); setGraphs(rows); const next = rows[0]?.id || 0; setGraphId(next); await loadGraphData(next)
  }

  useEffect(() => { void fetchMapCampuses().then(async (items) => { setCampuses(items); const id = items[0]?.id || 0; setCampusId(id); await loadGraphs(id) }).catch(() => toast.error('路网数据加载失败')) }, [])

  const createGraph = async () => {
    const name = window.prompt('路网版本名称', `秀山路网 ${new Date().toLocaleDateString()}`)
    if (!name || !campusId) {return}
    try { const row = await saveGraph({ campus_id: campusId, name }); await loadGraphs(campusId); setGraphId(row.id); toast.success('已创建草稿路网') } catch { toast.error('路网创建失败') }
  }

  const pick = async (point: GeoPoint) => {
    if (!graphId) { toast.error('请先创建路网版本'); return }
    if (mode === 'node') {
      try { await saveRouteNode({ graph_id: graphId, name: `节点${nodes.length + 1}`, kind: 'junction', ...point, enabled: true }); await loadGraphData(graphId) } catch { toast.error('节点创建失败') }
      return
    }
    if (selectedNode === null) { toast('请先在下方节点列表选择道路起点'); return }
    setEdgePoints((prev) => [...prev, point])
  }

  const selectEdgeNode = async (node: RouteNode) => {
    if (mode !== 'edge' || selectedNode === null) {
      setMode('edge')
      setSelectedNode(node.id)
      setEdgePoints([{ latitude: node.latitude, longitude: node.longitude }])
      return
    }
    if (node.id === selectedNode) {
      setEdgePoints([{ latitude: node.latitude, longitude: node.longitude }])
      return
    }
    const from = nodes.find((item) => item.id === selectedNode)
    if (!from) {return}
    const geometry = [...edgePoints, { latitude: node.latitude, longitude: node.longitude }]
    try {
      await saveRouteEdge({ graph_id: graphId, from_node_id: from.id, to_node_id: node.id, geometry, bidirectional: true, enabled: true })
      setSelectedNode(null)
      setEdgePoints([])
      await loadGraphData(graphId)
      toast.success('道路折线已连接')
    } catch { toast.error('道路创建失败') }
  }

  const check = async () => {
    if (!graphId) {return}
    const result = await validateGraph(graphId)
    if (result.valid) {toast.success('路网连通性校验通过')}
    else {toast.error(result.issues.slice(0, 4).join('；'), { duration: 6000 })}
  }
  const publish = async () => { if (!graphId || !window.confirm('发布后生产导航将使用此路网，确认继续？')) {return;} try { await publishGraph(graphId); await loadGraphs(campusId); toast.success('路网已发布') } catch { toast.error('发布失败，请先修复路网问题') } }

  return (
    <div className="space-y-5">
      <div><h1 className="text-2xl font-bold text-[#212529]">校内步行路网</h1><p className="mt-1 text-sm text-[#868e96]">仅在腾讯路线基准测试不通过时启用。先沿完整可步行道路描点，再连线并发布。</p></div>
      <section className="flex flex-wrap items-center gap-3 rounded-2xl bg-white p-4 border border-[#e9ecef]"><select className={inputClass} value={campusId} onChange={(e) => { const id = Number(e.target.value); setCampusId(id); void loadGraphs(id) }}>{campuses.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}</select><select className={inputClass} value={graphId} onChange={(e) => { const id = Number(e.target.value); setGraphId(id); void loadGraphData(id) }}><option value={0}>选择路网版本</option>{graphs.map((item) => <option key={item.id} value={item.id}>{item.name} · {item.status === 'published' ? '已发布' : '草稿'}</option>)}</select><button className={`${buttonClass} bg-[#f1f3f5]`} onClick={() => void createGraph()}>新建版本</button><button className={`${buttonClass} bg-[#f1f3f5]`} onClick={() => void check()}>校验</button><button className={`${buttonClass} bg-[#F33B7C] text-white`} onClick={() => void publish()}>发布</button>{graph && <button className={`${buttonClass} text-red-500`} onClick={() => void deleteGraph(graph.id).then(() => loadGraphs(campusId))}>删除版本</button>}</section>
      <div className="grid gap-5 xl:grid-cols-[1.5fr_1fr]">
        <div className="space-y-3"><CampusCoordinateCanvas campus={campus} onPick={pick} points={nodes.map((node) => ({ point: { latitude: node.latitude, longitude: node.longitude }, color: node.id === selectedNode ? '#F33B7C' : node.kind === 'gate' ? '#2F9E44' : '#5B6B8C', label: node.name }))} lines={[...edges.map((edge) => ({ points: edge.geometry, color: edge.enabled ? '#228BE6' : '#ADB5BD', width: 1 })), ...(edgePoints.length > 1 ? [{ points: edgePoints, color: '#F33B7C', width: 1, dashed: true }] : [])]} /><div className="flex flex-wrap gap-2"><button className={`${buttonClass} ${mode === 'node' ? 'bg-[#FFF0F5] text-[#F33B7C]' : 'bg-[#f1f3f5]'}`} onClick={() => { setMode('node'); setSelectedNode(null); setEdgePoints([]) }}>描绘节点</button><button className={`${buttonClass} ${mode === 'edge' ? 'bg-[#FFF0F5] text-[#F33B7C]' : 'bg-[#f1f3f5]'}`} onClick={() => setMode('edge')}>连接道路</button>{edgePoints.length > 1 && <button className={`${buttonClass} bg-[#f1f3f5]`} onClick={() => setEdgePoints((prev) => prev.slice(0, -1))}>撤销折线点</button>}<span className="self-center text-xs text-[#868e96]">连接模式：节点列表选起点，在图上依次描绘转折点，最后在节点列表选终点。</span></div></div>
        <div className="space-y-4"><section className="rounded-2xl bg-white border border-[#e9ecef] max-h-[420px] overflow-y-auto"><div className="sticky top-0 bg-[#f8f9fa] px-4 py-3 text-sm font-semibold">节点（{nodes.length}）</div>{nodes.map((node) => <div key={node.id} className={`flex items-center gap-2 border-t border-[#f1f3f5] px-4 py-2 text-sm ${node.id === selectedNode ? 'bg-[#FFF0F5]' : ''}`}><button className="flex-1 text-left" onClick={() => void selectEdgeNode(node)}>{node.name || `节点${node.id}`} <span className="text-xs text-[#adb5bd]">{node.latitude.toFixed(6)}, {node.longitude.toFixed(6)}</span></button><select className={inputClass} value={node.kind} onChange={(e) => void saveRouteNode({ ...node, kind: e.target.value }).then(() => loadGraphData(graphId))}><option value="junction">路口</option><option value="gate">校门</option><option value="entrance">建筑入口</option></select><button className="text-red-500" onClick={() => void deleteRouteNode(node.id).then(() => loadGraphData(graphId))}>删</button></div>)}</section><section className="rounded-2xl bg-white border border-[#e9ecef] max-h-[300px] overflow-y-auto"><div className="sticky top-0 bg-[#f8f9fa] px-4 py-3 text-sm font-semibold">道路（{edges.length}）</div>{edges.map((edge) => <div key={edge.id} className="flex items-center gap-2 border-t border-[#f1f3f5] px-4 py-2 text-sm"><span className="flex-1">{edge.from_node_id} → {edge.to_node_id} · {Math.round(edge.length_meters)}m</span><button className={`${buttonClass} bg-[#f1f3f5]`} onClick={() => void saveRouteEdge({ ...edge, bidirectional: !edge.bidirectional }).then(() => loadGraphData(graphId))}>{edge.bidirectional ? '双向' : '单向'}</button><button className={`${buttonClass} ${edge.enabled ? 'bg-emerald-50 text-emerald-700' : 'bg-[#f1f3f5] text-[#868e96]'}`} onClick={() => void saveRouteEdge({ ...edge, enabled: !edge.enabled }).then(() => loadGraphData(graphId))}>{edge.enabled ? '可通行' : '已禁用'}</button><button className="text-red-500" onClick={() => void deleteRouteEdge(edge.id).then(() => loadGraphData(graphId))}>删除</button></div>)}</section></div>
      </div>
    </div>
  )
}
