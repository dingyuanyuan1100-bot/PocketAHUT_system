import { motion } from "framer-motion";

export default function PageLoading() {
  return (
    <div className="flex items-center justify-center min-h-[60vh]">
      <motion.div
        className="w-8 h-8 border-2 border-primary/30 border-t-primary rounded-full"
        animate={{ rotate: 360 }}
        transition={{ duration: 1, repeat: Infinity, ease: "linear" }}
      />
    </div>
  );
}
