import { Outlet } from 'react-router-dom'
import Sidebar from '@/components/layout/Sidebar'
import TopNavbar from '@/components/layout/TopNavbar'
import { useUIStore } from '@/store/ui-store'
import { useAuthStore } from '@/store/auth-store'
import { cn } from '@/lib/utils'

export default function DashboardLayout() {
  const sidebarCollapsed = useUIStore((s) => s.sidebarCollapsed)
  const { originalUser, stopImpersonate } = useAuthStore()
  const isImpersonating = !!originalUser

  return (
    <div className="min-h-screen bg-gray-50">
      <Sidebar />
      <div
        className={cn(
          'transition-all duration-300',
          sidebarCollapsed ? 'ml-[72px]' : 'ml-64'
        )}
      >
        {isImpersonating && (
          <div className="bg-amber-500 text-white px-4 py-2 flex items-center justify-between text-sm font-medium">
            <span>
              {originalUser?.first_name} {originalUser?.last_name} hesabından giriş yapıldı
            </span>
            <button
              onClick={stopImpersonate}
              className="underline hover:text-amber-100 transition-colors"
            >
              Admin Hesabına Dön
            </button>
          </div>
        )}
        <TopNavbar />
        <main className="p-6">
          <Outlet />
        </main>
      </div>
    </div>
  )
}
