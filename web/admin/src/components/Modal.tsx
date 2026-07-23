import { motion, AnimatePresence } from 'framer-motion'
import { type ReactNode } from 'react'

interface ModalProps {
  open: boolean
  onClose: () => void
  title: string
  children: ReactNode
  footer?: ReactNode
  maxWidth?: 'sm' | 'md' | 'lg' | 'xl'
  closeOnOverlay?: boolean
}

const maxWidthMap: Record<string, string> = {
  sm: 'max-w-sm',
  md: 'max-w-md',
  lg: 'max-w-lg',
  xl: 'max-w-xl',
}

export default function Modal({
  open,
  onClose,
  title,
  children,
  footer,
  maxWidth = 'md',
  closeOnOverlay = true,
}: ModalProps) {
  return (
    <AnimatePresence>
      {open && (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center bg-black/30 backdrop-blur-sm p-4"
          onClick={() => closeOnOverlay && onClose()}
        >
          <motion.div
            initial={{ opacity: 0, scale: 0.95 }}
            animate={{ opacity: 1, scale: 1 }}
            exit={{ opacity: 0, scale: 0.95 }}
            transition={{ duration: 0.15 }}
            className={`bg-white rounded-2xl p-6 w-full ${maxWidthMap[maxWidth]} shadow-xl max-h-[90vh] overflow-y-auto`}
            onClick={(e) => e.stopPropagation()}
          >
            <h3 className="text-lg font-bold text-[#212529] mb-4">
              {title}
            </h3>
            {children}
            {footer && (
              <div className="flex justify-end gap-3 mt-6">
                {footer}
              </div>
            )}
          </motion.div>
        </div>
      )}
    </AnimatePresence>
  )
}

/** 确认按钮（粉色） */
export function ConfirmButton({
  children,
  ...props
}: JSX.IntrinsicElements['button']) {
  return (
    <button
      {...props}
      className="px-4 py-2 text-sm bg-[#FF7FAC] text-white rounded-lg hover:bg-[#F33B7C] transition-colors disabled:opacity-50"
    >
      {children}
    </button>
  )
}

/** 取消按钮 */
export function CancelButton({
  children = '取消',
  ...props
}: JSX.IntrinsicElements['button']) {
  return (
    <button
      {...props}
      className="px-4 py-2 text-sm text-[#6c757d] hover:bg-[#f1f3f5] rounded-lg transition-colors"
    >
      {children}
    </button>
  )
}
