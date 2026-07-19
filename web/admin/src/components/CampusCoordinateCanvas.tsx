import type { GeoPoint } from '../api'
import type { MouseEvent } from 'react'

interface MapCampus {
  id: number; code: string; name: string; center_latitude: number; center_longitude: number
  boundary: GeoPoint[]; overlay_url: string; overlay_bounds: { southwest: GeoPoint; northeast: GeoPoint }
  overlay_opacity: number; sort_order: number; status: string
}

interface LineLayer { points: GeoPoint[]; color: string; width?: number; dashed?: boolean }
interface PointLayer { point: GeoPoint; color?: string; label?: string }

interface Props {
  campus?: Partial<MapCampus>
  lines?: LineLayer[]
  points?: PointLayer[]
  onPick?: (point: GeoPoint) => void
  className?: string
}

function validBounds(campus?: Partial<MapCampus>) {
  const b = campus?.overlay_bounds
  return Boolean(b && b.northeast.latitude > b.southwest.latitude && b.northeast.longitude > b.southwest.longitude)
}

export default function CampusCoordinateCanvas({ campus, lines = [], points = [], onPick, className = '' }: Props) {
  const bounds = campus?.overlay_bounds

  const toPercent = (point: GeoPoint) => {
    if (!bounds || !validBounds(campus)) {return { x: 50, y: 50 }}
    return {
      x: ((point.longitude - bounds.southwest.longitude) / (bounds.northeast.longitude - bounds.southwest.longitude)) * 100,
      y: ((bounds.northeast.latitude - point.latitude) / (bounds.northeast.latitude - bounds.southwest.latitude)) * 100,
    }
  }

  const pick = (event: MouseEvent<HTMLDivElement>) => {
    if (!onPick || !bounds || !validBounds(campus)) {return}
    const rect = event.currentTarget.getBoundingClientRect()
    const x = Math.min(1, Math.max(0, (event.clientX - rect.left) / rect.width))
    const y = Math.min(1, Math.max(0, (event.clientY - rect.top) / rect.height))
    onPick({
      longitude: bounds.southwest.longitude + x * (bounds.northeast.longitude - bounds.southwest.longitude),
      latitude: bounds.northeast.latitude - y * (bounds.northeast.latitude - bounds.southwest.latitude),
    })
  }

  return (
    <div
      onClick={pick}
      className={`relative overflow-hidden rounded-2xl border border-[#e9ecef] bg-[#f8f9fa] select-none ${onPick ? 'cursor-crosshair' : ''} ${className}`}
      style={{ aspectRatio: '4 / 3' }}
    >
      {campus?.overlay_url ? (
        <img src={campus.overlay_url} alt={`${campus.name || '校区'}校园图`} className="absolute inset-0 h-full w-full object-fill" style={{ opacity: campus.overlay_opacity ?? 0.8 }} draggable={false} />
      ) : (
        <div className="absolute inset-0 opacity-60" style={{ backgroundImage: 'linear-gradient(#dee2e6 1px, transparent 1px), linear-gradient(90deg, #dee2e6 1px, transparent 1px)', backgroundSize: '32px 32px' }} />
      )}
      <svg className="absolute inset-0 h-full w-full pointer-events-none" viewBox="0 0 100 100" preserveAspectRatio="none">
        {lines.map((line, index) => {
          const d = line.points.map((point, pointIndex) => {
            const p = toPercent(point)
            return `${pointIndex === 0 ? 'M' : 'L'} ${p.x} ${p.y}`
          }).join(' ')
          return <path key={index} d={d} fill="none" stroke={line.color} strokeWidth={line.width ?? 0.8} strokeDasharray={line.dashed ? '2 1.5' : undefined} vectorEffect="non-scaling-stroke" />
        })}
      </svg>
      {points.map((item, index) => {
        const p = toPercent(item.point)
        return (
          <div key={index} className="absolute -translate-x-1/2 -translate-y-1/2 pointer-events-none" style={{ left: `${p.x}%`, top: `${p.y}%` }}>
            <div className="h-3.5 w-3.5 rounded-full border-2 border-white shadow" style={{ background: item.color ?? '#F33B7C' }} />
            {item.label && <span className="absolute left-4 top-1/2 -translate-y-1/2 whitespace-nowrap rounded bg-white/90 px-1.5 py-0.5 text-[10px] text-[#495057] shadow-sm">{item.label}</span>}
          </div>
        )
      })}
      {!validBounds(campus) && (
        <div className="absolute inset-0 flex items-center justify-center bg-white/80 px-6 text-center text-sm text-[#868e96]">
          请先在校区管理中配置校园图西南角和东北角坐标
        </div>
      )}
    </div>
  )
}
