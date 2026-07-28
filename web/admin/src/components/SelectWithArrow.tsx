import { forwardRef, type SelectHTMLAttributes } from 'react'

interface Option {
  value: string | number
  label: string
}

interface SelectWithArrowProps extends SelectHTMLAttributes<HTMLSelectElement> {
  options: readonly Option[] | Option[]
  placeholder?: string
}

const SelectWithArrow = forwardRef<HTMLSelectElement, SelectWithArrowProps>(
  ({ options, placeholder, className = '', ...props }, ref) => {
    return (
      <div className="relative w-full">
        <select
          ref={ref}
          {...props}
          className={`w-full appearance-none px-3 py-1.5 pr-8 bg-[#f8f9fa] border border-[#e9ecef] rounded-lg text-sm text-[#212529] outline-none focus:border-[#FF7FAC] focus:ring-2 focus:ring-[#FF7FAC]/20 transition-all cursor-pointer ${className}`}
        >
          {placeholder && (
            <option value="">{placeholder}</option>
          )}
          {options.map((opt) => (
            <option key={opt.value} value={opt.value}>
              {opt.label}
            </option>
          ))}
        </select>
        <svg
          className="pointer-events-none absolute right-2.5 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-[#adb5bd]"
          fill="none"
          stroke="currentColor"
          viewBox="0 0 24 24"
        >
          <path
            strokeLinecap="round"
            strokeLinejoin="round"
            strokeWidth={2}
            d="M19 9l-7 7-7-7"
          />
        </svg>
      </div>
    )
  },
)

SelectWithArrow.displayName = 'SelectWithArrow'
export default SelectWithArrow
