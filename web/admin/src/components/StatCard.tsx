import { motion } from "framer-motion";

interface Props {
  label: string;
  value: string | number;
  icon: React.ReactNode;
  color?: string;
}

export default function StatCard({
  label,
  value,
  icon,
  color = "text-[#F33B7C]",
}: Props) {
  return (
    <motion.div
      initial={{ opacity: 0, y: 16 }}
      animate={{ opacity: 1, y: 0 }}
      className="rounded-xl sm:rounded-2xl bg-white border border-[#e9ecef] p-4 sm:p-5 hover:shadow-sm hover:border-[#FFCDD9] transition-all"
    >
      <div className="flex items-start justify-between">
        <div className="min-w-0">
          <p className="text-[10px] sm:text-xs text-[#6c757d] font-medium uppercase tracking-wider truncate">
            {label}
          </p>
          <p className={`text-xl sm:text-3xl font-bold mt-1 ${color}`}>
            {value}
          </p>
        </div>
        <div
          className={`p-2 sm:p-2.5 rounded-xl bg-[#FFF0F5] flex-shrink-0 ${color}`}
        >
          {icon}
        </div>
      </div>
    </motion.div>
  );
}
