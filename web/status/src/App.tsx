import { useEffect, useState, useCallback } from "react";

interface HourlyBucket {
  hour: number;
  request_count: number;
  success_count: number;
  avg_latency_ms: number;
}

interface HourlyPath {
  path: string;
  note?: string;
  request_count: number;
  success_count: number;
  error_count: number;
  avg_latency_ms: number;
  success_rate: number;
  status: "ok" | "warning" | "error";
  hourly_buckets: HourlyBucket[];
}

interface HourlySummary {
  total_count: number;
  ok_count: number;
  warning_count: number;
  error_count: number;
  paths: HourlyPath[];
}

function healthColor(rate: number): string {
  if (rate >= 95) return "bg-emerald-500";
  if (rate >= 80) return "bg-amber-500";
  return "bg-red-500";
}

function healthDotColor(rate: number): string {
  if (rate >= 95) return "bg-emerald-500";
  if (rate >= 80) return "bg-amber-500";
  return "bg-red-500";
}

function statusLabel(s: string) {
  if (s === "ok") return { text: "正常", cls: "bg-emerald-100 text-emerald-700" };
  if (s === "warning") return { text: "警告", cls: "bg-amber-100 text-amber-700" };
  return { text: "异常", cls: "bg-red-100 text-red-700" };
}

function formatNumber(n: number) {
  return n.toLocaleString();
}

function formatHour(ts: number): string {
  const d = new Date(ts * 1000);
  return `${String(d.getMonth() + 1).padStart(2, "0")}/${String(d.getDate()).padStart(2, "0")} ${String(d.getHours()).padStart(2, "0")}:00`;
}

function App() {
  const [data, setData] = useState<HourlySummary | null>(null);
  const [lastUpdate, setLastUpdate] = useState("");
  const [countdown, setCountdown] = useState(60);

  const fetchData = useCallback(async () => {
    try {
      const r = await fetch("/api/perf-metrics/hourly");
      if (!r.ok) return;
      const j = await r.json();
      if (j.code === 200 && j.data) {
        setData(j.data);
        const now = new Date();
        setLastUpdate(
          `${String(now.getHours()).padStart(2, "0")}:${String(now.getMinutes()).padStart(2, "0")}:${String(now.getSeconds()).padStart(2, "0")}`
        );
        setCountdown(60);
      }
    } catch {}
  }, []);

  useEffect(() => {
    fetchData();
    const id = setInterval(fetchData, 60_000);
    return () => clearInterval(id);
  }, [fetchData]);

  useEffect(() => {
    const t = setInterval(() => setCountdown((c) => (c > 0 ? c - 1 : 0)), 1000);
    return () => clearInterval(t);
  }, []);

  return (
    <div className="min-h-screen bg-[#f5f6f8]">
      <div className="max-w-[1200px] mx-auto px-4 py-6">
        {/* ===== 标题卡片 ===== */}
        <div className="bg-white rounded-xl border border-gray-200 p-6 mb-6">
          <div className="flex items-center justify-between mb-4">
            <div className="flex items-center gap-3">
              <span className="inline-flex items-center px-3 py-1 rounded-full text-sm font-medium bg-blue-100 text-blue-700">
                {data && data.error_count > 0 ? "异常" : "正常"}
              </span>
              <span className="text-sm text-gray-400">
                近 24 小时 · 自动刷新 {countdown}
              </span>
            </div>
            <button
              onClick={fetchData}
              className="inline-flex items-center gap-2 px-4 py-2 bg-blue-500 text-white rounded-lg text-sm font-medium hover:bg-blue-600 transition"
            >
              <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
              </svg>
              刷新
            </button>
          </div>
          <div className="flex items-center gap-3 mb-3">
            <div className="w-10 h-10 rounded-lg bg-blue-500 flex items-center justify-center">
              <svg className="w-5 h-5 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 19v-6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2a2 2 0 002-2zm0 0V9a2 2 0 012-2h2a2 2 0 012 2v10m-6 0a2 2 0 002 2h2a2 2 0 002-2m0 0V5a2 2 0 012-2h2a2 2 0 012 2v14a2 2 0 01-2 2h-2a2 2 0 01-2-2z" />
              </svg>
            </div>
            <div>
              <h1 className="text-lg font-semibold text-gray-900">接口状态</h1>
              <p className="text-sm text-gray-400">
                实时监控接口可用性与成功率，更新于 {lastUpdate}
              </p>
            </div>
          </div>
          <div className="flex items-center justify-between pt-3 border-t border-gray-100">
            <div className="flex items-center gap-4 text-sm">
              <span className="px-3 py-1 rounded-full border border-emerald-200 text-emerald-700">
                正常 {data?.ok_count ?? 0}
              </span>
              <span className="px-3 py-1 rounded-full border border-amber-200 text-amber-700">
                警告 {data?.warning_count ?? 0}
              </span>
              <span className="px-3 py-1 rounded-full border border-red-200 text-red-700">
                异常 {data?.error_count ?? 0}
              </span>
            </div>
            <div className="text-sm text-gray-500">
              监控接口 <span className="font-semibold">{data?.total_count ?? 0}</span>
              {" · "}
              总请求数{" "}
              <span className="font-semibold">
                {formatNumber(data?.paths?.reduce((s, p) => s + p.request_count, 0) ?? 0)}
              </span>
              {" · "}
              平均成功率{" "}
              <span className="font-semibold">
                {data?.paths && data.paths.length > 0
                  ? (
                      data.paths.reduce((s, p) => s + p.success_rate, 0) / data.paths.length
                    ).toFixed(1) + "%"
                  : "-"}
              </span>
            </div>
          </div>
        </div>

        {/* ===== 接口可用性 ===== */}
        <div className="mb-6">
          <div className="flex items-center justify-between mb-3">
            <div className="flex items-center gap-2">
              <svg className="w-5 h-5 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
              <h2 className="text-base font-semibold text-gray-900">接口可用性</h2>
            </div>
            <div className="flex items-center gap-4 text-xs text-gray-400">
              <span className="flex items-center gap-1.5">
                <span className="w-3 h-3 rounded-sm bg-emerald-500 inline-block" />
                成功率 ≥ 95%
              </span>
              <span className="flex items-center gap-1.5">
                <span className="w-3 h-3 rounded-sm bg-amber-500 inline-block" />
                成功率 80–95%
              </span>
              <span className="flex items-center gap-1.5">
                <span className="w-3 h-3 rounded-sm bg-red-500 inline-block" />
                成功率 &lt; 80%
              </span>
              <span className="flex items-center gap-1.5">
                <span className="w-3 h-3 rounded-sm bg-gray-200 inline-block" />
                无请求
              </span>
            </div>
          </div>

          {/* 接口卡片网格 */}
          {data?.paths && data.paths.length > 0 ? (
            <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
              {data.paths.map((p) => {
                const st = statusLabel(p.status);
                return (
                  <div
                    key={p.path}
                    className="bg-white rounded-xl border border-gray-200 p-5 hover:shadow-sm transition"
                  >
                    {/* 标题行 */}
                    <div className="flex items-center justify-between mb-1">
                      <div className="flex items-center gap-2 min-w-0">
                        {p.note ? (
                          <>
                            <span className="font-semibold text-gray-900 truncate">
                              {p.note}
                            </span>
                            <span className="font-mono text-xs text-gray-400 truncate">
                              {p.path}
                            </span>
                          </>
                        ) : (
                          <span className="font-mono text-sm font-semibold text-gray-900">
                            {p.path}
                          </span>
                        )}
                        <span className={`px-2 py-0.5 rounded text-xs font-medium ${st.cls}`}>
                          {st.text}
                        </span>
                      </div>
                      <span className="text-xl font-bold text-gray-900">
                        {p.success_rate.toFixed(2)}%
                      </span>
                    </div>

                    {/* 指标行 */}
                    <div className="flex items-center gap-4 text-xs text-gray-400 mb-3">
                      <span>请求数 {formatNumber(p.request_count)}</span>
                      <span>
                        平均延迟{" "}
                        {p.avg_latency_ms >= 1000
                          ? (p.avg_latency_ms / 1000).toFixed(1) + "s"
                          : Math.round(p.avg_latency_ms) + "ms"}
                      </span>
                      <span>成功率</span>
                    </div>

                    {/* 趋势条 */}
                    <div className="flex gap-[3px] mb-2">
                      {p.hourly_buckets.map((b, i) => {
                        const color =
                          b.request_count === 0
                            ? "bg-gray-200"
                            : healthColor(
                                b.request_count > 0
                                  ? (b.success_count / b.request_count) * 100
                                  : 0
                              );
                        return (
                          <div
                            key={i}
                            className={`flex-1 h-6 rounded-sm ${color}`}
                            title={`${formatHour(b.hour)}: ${b.request_count} 请求, 成功率 ${
                              b.request_count > 0
                                ? ((b.success_count / b.request_count) * 100).toFixed(1)
                                : 0
                            }%`}
                          />
                        );
                      })}
                    </div>

                    {/* 时间轴 */}
                    <div className="flex items-center justify-between text-[11px] text-gray-400">
                      <span>
                        {p.hourly_buckets.length > 0
                          ? formatHour(p.hourly_buckets[0].hour)
                          : "-"}
                      </span>
                      <span>近 24 小时</span>
                      <span>
                        {p.hourly_buckets.length > 0
                          ? formatHour(p.hourly_buckets[p.hourly_buckets.length - 1].hour)
                          : "-"}
                      </span>
                    </div>
                  </div>
                );
              })}
            </div>
          ) : (
            <div className="bg-white rounded-xl border border-gray-200 p-12 text-center text-gray-400">
              暂无监控数据
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

export default App;
