import { useQuery } from '@tanstack/react-query'
import {
  Wallet,
  CreditCard,
  MessageSquare,
  Calendar,
  CheckCircle,
  Clock,
  XCircle,
} from 'lucide-react'
import { AreaChart, Area, BarChart, Bar, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer, Legend } from 'recharts'
import { PageHeader } from '@/components/shared/PageHeader'
import { StatsCard } from '@/components/shared/StatsCard'
import { DataTable, Column } from '@/components/shared/DataTable'
import { DashboardSkeleton } from '@/components/shared/LoadingSkeleton'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { walletService } from '@/services/wallet'
import { smsService } from '@/services/sms'
import { reportService } from '@/services/reports'
import { formatNumber, formatDateTime } from '@/utils/formatters'
import type { DashboardStats, SMSMessage } from '@/types'

const monthlyData = [
  { month: 'Oca', gonderilen: 4000, teslim: 3800 },
  { month: 'Şub', gonderilen: 3000, teslim: 2800 },
  { month: 'Mar', gonderilen: 5000, teslim: 4700 },
  { month: 'Nis', gonderilen: 4500, teslim: 4200 },
  { month: 'May', gonderilen: 6000, teslim: 5600 },
  { month: 'Haz', gonderilen: 5500, teslim: 5100 },
  { month: 'Tem', gonderilen: 7000, teslim: 6500 },
]

const dailyData = [
  { day: 'Pzt', gonderilen: 820, teslim: 790, basarisiz: 30 },
  { day: 'Sal', gonderilen: 932, teslim: 901, basarisiz: 31 },
  { day: 'Çar', gonderilen: 901, teslim: 875, basarisiz: 26 },
  { day: 'Per', gonderilen: 1134, teslim: 1100, basarisiz: 34 },
  { day: 'Cum', gonderilen: 1290, teslim: 1250, basarisiz: 40 },
  { day: 'Cmt', gonderilen: 1330, teslim: 1290, basarisiz: 40 },
  { day: 'Paz', gonderilen: 1120, teslim: 1080, basarisiz: 40 },
]

const statusMap: Record<string, { label: string; variant: 'default' | 'success' | 'warning' | 'destructive' }> = {
  sent: { label: 'Gönderildi', variant: 'success' },
  delivered: { label: 'Teslim Edildi', variant: 'success' },
  pending: { label: 'Bekliyor', variant: 'warning' },
  failed: { label: 'Başarısız', variant: 'destructive' },
  scheduled: { label: 'Zamanlanmış', variant: 'default' },
  cancelled: { label: 'İptal', variant: 'secondary' },
}

export default function DashboardPage() {
  const { data: wallet, isLoading: walletLoading } = useQuery({
    queryKey: ['wallet-balance'],
    queryFn: () => walletService.getBalance(),
  })

  const { data: smsData, isLoading: smsLoading } = useQuery({
    queryKey: ['sms-list-recent'],
    queryFn: () => smsService.list({ page: 1, limit: 5 }),
  })

  const { data: dailyReport, isLoading: reportLoading } = useQuery({
    queryKey: ['daily-report'],
    queryFn: () =>
      reportService.getDailyReport({
        start_date: new Date(Date.now() - 30 * 24 * 60 * 60 * 1000).toISOString().split('T')[0],
        end_date: new Date().toISOString().split('T')[0],
      }),
  })

  const isLoading = walletLoading || smsLoading || reportLoading

  const stats: DashboardStats = {
    sms_balance: wallet?.sms_credit ?? 0,
    red_sms_balance: wallet?.red_sms_credit ?? 0,
    today_sms: 0,
    monthly_sms: 0,
    delivered_sms: 0,
    pending_sms: 0,
    failed_sms: 0,
    revenue: 0,
  }

  const columns: Column<SMSMessage>[] = [
    {
      key: 'recipient',
      header: 'Alıcı',
      render: (item) => <span className="font-medium">{item.recipient}</span>,
    },
    {
      key: 'message',
      header: 'Mesaj',
      render: (item) => (
        <span className="text-gray-500 max-w-[200px] truncate block">{item.message}</span>
      ),
    },
    {
      key: 'status',
      header: 'Durum',
      render: (item) => {
        const status = statusMap[item.status] || { label: item.status, variant: 'secondary' as const }
        return <Badge variant={status.variant}>{status.label}</Badge>
      },
    },
    {
      key: 'created_at',
      header: 'Tarih',
      render: (item) => formatDateTime(item.created_at),
    },
  ]

  if (isLoading) {
    return (
      <div className="space-y-6">
        <PageHeader title="Kontrol Paneli" />
        <DashboardSkeleton />
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <PageHeader title="Kontrol Paneli" />

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <StatsCard
          title="SMS Bakiyesi"
          value={formatNumber(stats.sms_balance)}
          icon={<Wallet className="h-6 w-6" />}
          className="border-l-4 border-l-purple-500"
        />
        <StatsCard
          title="RED SMS Bakiyesi"
          value={formatNumber(stats.red_sms_balance)}
          icon={<CreditCard className="h-6 w-6" />}
          className="border-l-4 border-l-red-500"
        />
        <StatsCard
          title="Bugünkü SMS"
          value={formatNumber(stats.today_sms)}
          icon={<MessageSquare className="h-6 w-6" />}
          className="border-l-4 border-l-blue-500"
        />
        <StatsCard
          title="Aylık SMS"
          value={formatNumber(stats.monthly_sms)}
          icon={<Calendar className="h-6 w-6" />}
          className="border-l-4 border-l-green-500"
        />
      </div>

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
        <StatsCard
          title="Teslim Edilen"
          value={formatNumber(stats.delivered_sms)}
          icon={<CheckCircle className="h-6 w-6" />}
          className="border-l-4 border-l-green-500"
        />
        <StatsCard
          title="Bekleyen"
          value={formatNumber(stats.pending_sms)}
          icon={<Clock className="h-6 w-6" />}
          className="border-l-4 border-l-yellow-500"
        />
        <StatsCard
          title="Başarısız"
          value={formatNumber(stats.failed_sms)}
          icon={<XCircle className="h-6 w-6" />}
          className="border-l-4 border-l-red-500"
        />
      </div>

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle>Aylık Trend</CardTitle>
          </CardHeader>
          <CardContent>
            <ResponsiveContainer width="100%" height={300}>
              <AreaChart data={monthlyData}>
                <CartesianGrid strokeDasharray="3 3" stroke="#f0f0f0" />
                <XAxis dataKey="month" tick={{ fontSize: 12 }} />
                <YAxis tick={{ fontSize: 12 }} />
                <Tooltip />
                <Legend />
                <Area
                  type="monotone"
                  dataKey="gonderilen"
                  stackId="1"
                  stroke="#7c3aed"
                  fill="#7c3aed"
                  fillOpacity={0.1}
                  name="Gönderilen"
                />
                <Area
                  type="monotone"
                  dataKey="teslim"
                  stackId="2"
                  stroke="#22c55e"
                  fill="#22c55e"
                  fillOpacity={0.1}
                  name="Teslim Edilen"
                />
              </AreaChart>
            </ResponsiveContainer>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Günlük İstatistikler</CardTitle>
          </CardHeader>
          <CardContent>
            <ResponsiveContainer width="100%" height={300}>
              <BarChart data={dailyData}>
                <CartesianGrid strokeDasharray="3 3" stroke="#f0f0f0" />
                <XAxis dataKey="day" tick={{ fontSize: 12 }} />
                <YAxis tick={{ fontSize: 12 }} />
                <Tooltip />
                <Legend />
                <Bar dataKey="gonderilen" fill="#7c3aed" name="Gönderilen" radius={[4, 4, 0, 0]} />
                <Bar dataKey="teslim" fill="#22c55e" name="Teslim" radius={[4, 4, 0, 0]} />
                <Bar dataKey="basarisiz" fill="#ef4444" name="Başarısız" radius={[4, 4, 0, 0]} />
              </BarChart>
            </ResponsiveContainer>
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Son İşlemler</CardTitle>
        </CardHeader>
        <CardContent>
          <DataTable<SMSMessage>
            columns={columns}
            data={(smsData?.data ?? []) as (SMSMessage & Record<string, unknown>)[]}
            emptyTitle="Henüz işlem yapılmamış"
            emptyDescription="İlk SMS gönderiminizi yapın."
          />
        </CardContent>
      </Card>
    </div>
  )
}
