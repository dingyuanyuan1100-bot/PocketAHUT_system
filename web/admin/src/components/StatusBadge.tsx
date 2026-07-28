import { type ReactNode } from 'react'

type BadgeVariant = 'success' | 'danger' | 'warning' | 'info' | 'default'

const variantStyles: Record<BadgeVariant, { bg: string; text: string; dot: string }> = {
  success: { bg: 'bg-[#20c997]/10', text: 'text-[#20c997]', dot: 'bg-[#20c997]' },
  danger: { bg: 'bg-[#dc3545]/10', text: 'text-[#dc3545]', dot: 'bg-[#dc3545]' },
  warning: { bg: 'bg-[#fef3c7]', text: 'text-[#92400e]', dot: 'bg-[#d97706]' },
  info: { bg: 'bg-[#0d6efd]/10', text: 'text-[#0d6efd]', dot: 'bg-[#0d6efd]' },
  default: { bg: 'bg-[#f1f3f5]', text: 'text-[#6c757d]', dot: 'bg-[#6c757d]' },
}

interface StatusBadgeProps {
  variant?: BadgeVariant
  children: ReactNode
  dot?: boolean
  className?: string
}

export default function StatusBadge({
  variant = 'default',
  children,
  dot = false,
  className = '',
}: StatusBadgeProps) {
  const s = variantStyles[variant]
  return (
    <span
      className={`inline-flex items-center gap-1 px-2 py-0.5 rounded text-xs font-medium ${s.bg} ${s.text} ${className}`}
    >
      {dot && <span className={`w-1.5 h-1.5 rounded-full ${s.dot}`} />}
      {children}
    </span>
  )
}
