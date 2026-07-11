import { Suspense, lazy, useState } from 'react'
import { LuMenu } from 'react-icons/lu'

import { clearToken, getToken } from './api'
import PageLoading from './components/PageLoading'
import Sidebar from './components/Sidebar'

const LoginPage = lazy(() => import('./pages/Login'))
const Dashboard = lazy(() => import('./pages/Dashboard'))
const LoginLogs = lazy(() => import('./pages/LoginLogs'))
const OperationLogs = lazy(() => import('./pages/OperationLogs'))
const Windows = lazy(() => import('./pages/Windows'))
const Dishes = lazy(() => import('./pages/Dishes'))
const DishCategories = lazy(() => import('./pages/DishCategories'))
const Synonyms = lazy(() => import('./pages/Synonyms'))
const Notifications = lazy(() => import('./pages/Notifications'))
const Comments = lazy(() => import('./pages/Comments'))
const MapManagement = lazy(() => import('./pages/MapManagement'))
const MapBenchmarks = lazy(() => import('./pages/MapBenchmarks'))
const MapGraphEditor = lazy(() => import('./pages/MapGraphEditor'))

export type PageKey = 'dashboard' | 'login-logs' | 'operation-logs' | 'windows' | 'dishes' | 'dish-categories' | 'synonyms' | 'notifications' | 'comments' | 'map-data' | 'map-benchmarks' | 'map-graph'

const pageTitles: Record<PageKey, string> = {
  dashboard: '监控概览',
  'login-logs': '登录日志',
  'operation-logs': '操作日志',
  windows: '窗口管理',
  dishes: '菜品管理',
  'dish-categories': '菜品分类',
  synonyms: '同义词管理',
  notifications: '通知管理',
  comments: '评论管理',
  'map-data': '校园地图数据',
  'map-benchmarks': '路线基准测试',
  'map-graph': '校内路网',
}

const pageComponents: Record<PageKey, React.LazyExoticComponent<React.ComponentType>> = {
  dashboard: Dashboard,
  'login-logs': LoginLogs,
  'operation-logs': OperationLogs,
  windows: Windows,
  dishes: Dishes,
  'dish-categories': DishCategories,
  synonyms: Synonyms,
  notifications: Notifications,
  comments: Comments,
  'map-data': MapManagement,
  'map-benchmarks': MapBenchmarks,
  'map-graph': MapGraphEditor,
}

export default function App() {
  const [token, setToken] = useState<string | null>(getToken)
  const [page, setPage] = useState<PageKey>('dashboard')
  const [sidebarOpen, setSidebarOpen] = useState(false)

  if (!token) {
    return (
      <Suspense fallback={<PageLoading />}>
        <LoginPage onLogin={(t) => setToken(t)} />
      </Suspense>
    )
  }

  const PageComponent = pageComponents[page]

  return (
    <div className="h-screen flex overflow-hidden bg-[#f8f9fa]">
      {/* Desktop sidebar */}
      <div className="hidden md:flex">
        <Sidebar
          current={page}
          onChange={(p) => setPage(p)}
          onLogout={() => { clearToken(); setToken(null) }}
          onClose={() => {}}
        />
      </div>

      {/* Mobile sidebar overlay */}
      {sidebarOpen && (
        <div className="fixed inset-0 z-50 md:hidden">
          <div className="absolute inset-0 bg-black/30 backdrop-blur-sm" onClick={() => setSidebarOpen(false)} />
          <div className="absolute left-0 top-0 bottom-0 w-64">
            <Sidebar
              current={page}
              onChange={(p) => { setPage(p); setSidebarOpen(false) }}
              onLogout={() => { clearToken(); setToken(null) }}
              onClose={() => setSidebarOpen(false)}
            />
          </div>
        </div>
      )}

      <main className="flex-1 overflow-y-auto min-w-0">
        {/* Mobile top bar */}
        <div className="sticky top-0 z-30 md:hidden bg-white border-b border-[#e9ecef] px-4 py-3 flex items-center gap-3">
          <button
            onClick={() => setSidebarOpen(true)}
            className="p-1.5 rounded-lg hover:bg-[#f1f3f5] text-[#6c757d] transition-colors"
          >
            <LuMenu size={22} />
          </button>
          <h1 className="text-base font-bold bg-gradient-to-r from-[#FF7FAC] to-[#F33B7C] bg-clip-text text-transparent">
            Campus
          </h1>
          <span className="text-xs text-[#adb5bd] ml-auto">{pageTitles[page]}</span>
        </div>

        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-4 sm:py-6">
          <Suspense fallback={<PageLoading />}>
            <PageComponent key={page} />
          </Suspense>
        </div>
      </main>
    </div>
  )
}
