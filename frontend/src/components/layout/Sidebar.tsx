import { useMemo, type ElementType } from 'react'
import { useNavigate, useLocation } from 'react-router-dom'
import { useAuthStore } from '@/store/auth-store'
import { useUIStore } from '@/store/ui-store'
import { cn } from '@/lib/utils'
import {
  LayoutDashboard,
  Building2,
  Users,
  MessageSquare,
  MessagesSquare,
  BookOpen,
  Tag,
  Server,
  Route,
  DollarSign,
  Wallet,
  ArrowLeftRight,
  BarChart3,
  Settings,
  HelpCircle,
  ChevronLeft,
  User,
  FileText,
  Key,
  ClipboardList,
} from 'lucide-react'

interface MenuItem {
  label: string
  icon: ElementType
  path: string
}

const ANABAYI_MENU: MenuItem[] = [
  { label: 'Kontrol Paneli', icon: LayoutDashboard, path: '/dashboard' },
  { label: 'Bayiler', icon: Building2, path: '/accounts/bayiler' },
  { label: 'Müşteriler', icon: Users, path: '/accounts/musteriler' },
  { label: 'SMS', icon: MessageSquare, path: '/sms/send' },
  { label: 'Toplu SMS', icon: MessagesSquare, path: '/sms/bulk' },
  { label: 'Telefon Rehberi', icon: BookOpen, path: '/phonebook/contacts' },
  { label: 'Başlık Yönetimi', icon: Tag, path: '/sender-ids' },
  { label: 'SMS Sağlayıcıları', icon: Server, path: '/providers' },
  { label: 'SMS Rotaları', icon: Route, path: '/sms-routes' },
  { label: 'Fiyatlandırma', icon: DollarSign, path: '/pricing' },
  { label: 'Bakiye Yönetimi', icon: Wallet, path: '/wallet' },
  { label: 'Transfer Geçmişi', icon: ArrowLeftRight, path: '/wallet/transfers' },
  { label: 'Evraklar', icon: ClipboardList, path: '/documents' },
  { label: 'Raporlar', icon: BarChart3, path: '/reports' },
  { label: 'Kullanıcılar', icon: Users, path: '/users' },
  { label: 'Ayarlar', icon: Settings, path: '/settings' },
]

const BAYI_MENU: MenuItem[] = [
  { label: 'Kontrol Paneli', icon: LayoutDashboard, path: '/dashboard' },
  { label: 'Müşteriler', icon: Users, path: '/accounts/musteriler' },
  { label: 'SMS', icon: MessageSquare, path: '/sms/send' },
  { label: 'Toplu SMS', icon: MessagesSquare, path: '/sms/bulk' },
  { label: 'Telefon Rehberi', icon: BookOpen, path: '/phonebook/contacts' },
  { label: 'Şablonlar', icon: FileText, path: '/templates' },
  { label: 'Bakiyeler', icon: Wallet, path: '/wallet' },
  { label: 'Transferler', icon: ArrowLeftRight, path: '/wallet/transfers' },
  { label: 'Evraklar', icon: ClipboardList, path: '/documents' },
  { label: 'API', icon: Key, path: '/api-keys' },
  { label: 'Raporlar', icon: BarChart3, path: '/reports' },
  { label: 'Profil', icon: User, path: '/settings' },
]

const MUSTERI_MENU: MenuItem[] = [
  { label: 'Kontrol Paneli', icon: LayoutDashboard, path: '/dashboard' },
  { label: 'SMS Gönder', icon: MessageSquare, path: '/sms/send' },
  { label: 'Toplu SMS', icon: MessagesSquare, path: '/sms/bulk' },
  { label: 'Telefon Rehberi', icon: BookOpen, path: '/phonebook/contacts' },
  { label: 'Gruplar', icon: Users, path: '/phonebook/groups' },
  { label: 'Şablonlar', icon: FileText, path: '/templates' },
  { label: 'API', icon: Key, path: '/api-keys' },
  { label: 'Raporlar', icon: BarChart3, path: '/reports' },
  { label: 'Bakiyem', icon: Wallet, path: '/wallet' },
  { label: 'Evraklar', icon: ClipboardList, path: '/documents' },
  { label: 'Profil', icon: User, path: '/settings' },
]

interface SidebarProps {
  collapsed?: boolean
}

export default function Sidebar({ collapsed = false }: SidebarProps) {
  const navigate = useNavigate()
  const location = useLocation()
  const user = useAuthStore((s) => s.user)
  const accountType = user?.account?.account_type ?? 'MUSTERI'
  const sidebarCollapsed = useUIStore((s) => s.sidebarCollapsed)

  const isCollapsed = collapsed || sidebarCollapsed

  const menuItems = useMemo(() => {
    switch (accountType) {
      case 'ANABAYI':
        return ANABAYI_MENU
      case 'BAYI':
        return BAYI_MENU
      case 'MUSTERI':
      default:
        return MUSTERI_MENU
    }
  }, [accountType])

  const bottomItems: MenuItem[] = [
    { label: 'Bakiye', icon: Wallet, path: '/wallet' },
    { label: 'Profil', icon: User, path: '/settings' },
  ]

  return (
    <aside
      className={cn(
        'fixed left-0 top-0 z-40 h-screen bg-[#1a1a2e] text-white transition-all duration-300 flex flex-col',
        isCollapsed ? 'w-[72px]' : 'w-64'
      )}
    >
      <div className="flex items-center gap-3 px-4 h-16 border-b border-white/10 shrink-0">
        <div className="w-8 h-8 rounded-lg bg-purple-600 flex items-center justify-center text-white font-bold text-sm shrink-0">
          Y
        </div>
        {!isCollapsed && (
          <span className="text-lg font-semibold tracking-tight">toplusms</span>
        )}
      </div>

      <div className="flex-1 overflow-y-auto py-4 px-2">
        <div className="mb-2 px-3">
          {!isCollapsed && (
            <span className="text-[11px] font-semibold uppercase tracking-wider text-gray-400">
              Ana Menü
            </span>
          )}
        </div>

        <nav className="space-y-1">
          {menuItems.map((item) => {
            const isActive =
              location.pathname === item.path ||
              (item.path !== '/dashboard' && location.pathname.startsWith(item.path))
            return (
              <button
                key={item.path}
                onClick={() => navigate(item.path)}
                className={cn(
                  'flex items-center gap-3 w-full rounded-lg px-3 py-2.5 text-sm font-medium transition-colors',
                  isActive
                    ? 'bg-purple-600/20 text-purple-400'
                    : 'text-gray-300 hover:bg-white/5 hover:text-white'
                )}
                title={isCollapsed ? item.label : undefined}
              >
                <item.icon className={cn('h-5 w-5 shrink-0', isActive ? 'text-purple-400' : 'text-gray-400')} />
                {!isCollapsed && <span>{item.label}</span>}
              </button>
            )
          })}
        </nav>
      </div>

      <div className="border-t border-white/10 px-2 py-3 space-y-1 shrink-0">
        <div className="px-3 mb-1">
          {!isCollapsed && (
            <span className="text-[11px] font-semibold uppercase tracking-wider text-gray-400">
              Kullanıcı
            </span>
          )}
        </div>
        {bottomItems.map((item) => {
          const isActive = location.pathname === item.path
          return (
            <button
              key={item.path}
              onClick={() => navigate(item.path)}
              className={cn(
                'flex items-center gap-3 w-full rounded-lg px-3 py-2.5 text-sm font-medium transition-colors',
                isActive
                  ? 'bg-purple-600/20 text-purple-400'
                  : 'text-gray-300 hover:bg-white/5 hover:text-white'
              )}
              title={isCollapsed ? item.label : undefined}
            >
              <item.icon className={cn('h-5 w-5 shrink-0', isActive ? 'text-purple-400' : 'text-gray-400')} />
              {!isCollapsed && <span>{item.label}</span>}
            </button>
          )
        })}

        {!isCollapsed && (
          <div className="mt-3 mx-1 p-3 rounded-lg bg-purple-600/10 border border-purple-500/20">
            <div className="flex items-center gap-2 mb-1">
              <HelpCircle className="h-4 w-4 text-purple-400 shrink-0" />
              <span className="text-xs font-medium text-purple-300">Yardım</span>
            </div>
            <p className="text-[11px] text-gray-400 leading-relaxed">
              Destek için bize ulaşın
            </p>
          </div>
        )}
      </div>

      <button
        onClick={() => useUIStore.getState().toggleSidebar()}
        className="absolute -right-3 top-20 w-6 h-6 rounded-full bg-gray-700 border border-gray-600 flex items-center justify-center hover:bg-gray-600 transition-colors z-50"
      >
        <ChevronLeft
          className={cn(
            'h-3.5 w-3.5 text-gray-300 transition-transform',
            isCollapsed && 'rotate-180'
          )}
        />
      </button>
    </aside>
  )
}
