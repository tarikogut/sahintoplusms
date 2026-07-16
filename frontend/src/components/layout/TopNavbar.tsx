import { useNavigate, useLocation } from 'react-router-dom'
import { useAuthStore } from '@/store/auth-store'
import { useUIStore } from '@/store/ui-store'
import { DropdownMenu, DropdownMenuItem, DropdownMenuSeparator } from '@/components/ui/dropdown-menu'
import { Avatar } from '@/components/ui/avatar'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import {
  Menu,
  Search,
  Bell,
  ChevronRight,
  User,
  Settings,
  LogOut,
} from 'lucide-react'

const ROUTE_LABELS: Record<string, string> = {
  dashboard: 'Kontrol Paneli',
  accounts: 'Hesaplar',
  bayiler: 'Bayiler',
  musteriler: 'Müşteriler',
  users: 'Kullanıcılar',
  sms: 'SMS',
  send: 'SMS Gönder',
  compose: 'SMS Oluştur',
  bulk: 'Toplu SMS',
  history: 'SMS Geçmişi',
  phonebook: 'Telefon Rehberi',
  contacts: 'Kişiler',
  groups: 'Gruplar',
  templates: 'Şablonlar',
  'sender-ids': 'Başlık Yönetimi',
  providers: 'SMS Sağlayıcıları',
  'sms-routes': 'SMS Rotaları',
  pricing: 'Fiyatlandırma',
  wallet: 'Cüzdan',
  transfers: 'Transferler',
  reports: 'Raporlar',
  'api-keys': 'API Anahtarları',
  settings: 'Ayarlar',
  notifications: 'Bildirimler',
}

export default function TopNavbar() {
  const navigate = useNavigate()
  const location = useLocation()
  const user = useAuthStore((s) => s.user)
  const logout = useAuthStore((s) => s.logout)
  const toggleSidebar = useUIStore((s) => s.toggleSidebar)

  const pathSegments = location.pathname.split('/').filter(Boolean)
  const breadcrumbs = pathSegments.map((segment, index) => {
    const path = '/' + pathSegments.slice(0, index + 1).join('/')
    return {
      label: ROUTE_LABELS[segment] || segment,
      path,
      isLast: index === pathSegments.length - 1,
    }
  })

  const initials = user
    ? `${user.first_name?.[0] ?? ''}${user.last_name?.[0] ?? ''}`.toUpperCase()
    : 'U'

  const handleLogout = () => {
    logout()
    navigate('/login')
  }

  return (
    <header className="sticky top-0 z-30 h-16 bg-white border-b border-gray-200 flex items-center px-4 gap-4">
      <Button variant="ghost" size="icon" onClick={toggleSidebar} className="shrink-0">
        <Menu className="h-5 w-5 text-gray-600" />
      </Button>

      <nav className="flex items-center gap-1 text-sm text-gray-500 min-w-0">
        <button
          onClick={() => navigate('/dashboard')}
          className="hover:text-gray-700 transition-colors shrink-0"
        >
          Ana Sayfa
        </button>
        {breadcrumbs.map((crumb) => (
          <span key={crumb.path} className="flex items-center gap-1 min-w-0">
            <ChevronRight className="h-3.5 w-3.5 shrink-0" />
            {crumb.isLast ? (
              <span className="text-gray-900 font-medium truncate">{crumb.label}</span>
            ) : (
              <button
                onClick={() => navigate(crumb.path)}
                className="hover:text-gray-700 transition-colors truncate"
              >
                {crumb.label}
              </button>
            )}
          </span>
        ))}
      </nav>

      <div className="flex-1" />

      <div className="relative hidden md:block w-64">
        <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-gray-400" />
        <input
          type="text"
          placeholder="Ara..."
          className="w-full h-9 pl-9 pr-3 rounded-lg border border-gray-200 bg-gray-50 text-sm focus:outline-none focus:ring-2 focus:ring-purple-500 focus:bg-white transition-colors"
        />
      </div>

      <Button
        variant="ghost"
        size="icon"
        className="relative shrink-0"
        onClick={() => navigate('/notifications')}
      >
        <Bell className="h-5 w-5 text-gray-600" />
        <span className="absolute -top-0.5 -right-0.5 h-4 w-4 rounded-full bg-red-500 text-white text-[10px] font-bold flex items-center justify-center">
          3
        </span>
      </Button>

      <DropdownMenu
        align="right"
        trigger={
          <div className="flex items-center gap-2 cursor-pointer">
            <Avatar className="h-8 w-8" fallback={initials} />
            <div className="hidden lg:block text-left">
              <p className="text-sm font-medium text-gray-900 leading-tight">
                {user?.first_name} {user?.last_name}
              </p>
              <p className="text-xs text-gray-500 leading-tight">{user?.email}</p>
            </div>
          </div>
        }
      >
        <DropdownMenuItem icon={<User className="h-4 w-4" />} onClick={() => navigate('/settings')}>
          Profil
        </DropdownMenuItem>
        <DropdownMenuItem icon={<Settings className="h-4 w-4" />} onClick={() => navigate('/settings')}>
          Ayarlar
        </DropdownMenuItem>
        <DropdownMenuSeparator />
        <DropdownMenuItem icon={<LogOut className="h-4 w-4" />} destructive onClick={handleLogout}>
          Çıkış Yap
        </DropdownMenuItem>
      </DropdownMenu>
    </header>
  )
}
