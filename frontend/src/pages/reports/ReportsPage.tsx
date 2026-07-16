import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { reportService } from '@/services/reports'
import { PageHeader } from '@/components/shared/PageHeader'
import { StatsCard } from '@/components/shared/StatsCard'
import { StatsCardSkeleton } from '@/components/shared/LoadingSkeleton'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Badge } from '@/components/ui/badge'
import {
  AreaChart,
  Area,
  BarChart,
  Bar,
  PieChart,
  Pie,
  Cell,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  Legend,
  ResponsiveContainer,
} from 'recharts'
import {
  MessageSquare,
  CheckCircle,
  XCircle,
  Clock,
  Download,
  TrendingUp,
} from 'lucide-react'

const COLORS = ['#7c3aed', '#22c55e', '#ef4444', '#f59e0b']

const tabs = [
  { id: 'sms', label: 'SMS Raporları' },
  { id: 'delivery', label: 'Teslimat Raporları' },
  { id: 'balance', label: 'Bakiye Raporları' },
  { id: 'transfer', label: 'Transfer Raporları' },
]

function formatDate(date: string) {
  return new Date(date).toLocaleDateString('tr-TR', {
    day: '2-digit',
    month: '2-digit',
  })
}

export default function ReportsPage() {
  const [activeTab, setActiveTab] = useState('sms')
  const [startDate, setStartDate] = useState(
    new Date(Date.now() - 30 * 24 * 60 * 60 * 1000).toISOString().split('T')[0]
  )
  const [endDate, setEndDate] = useState(new Date().toISOString().split('T')[0])

  const reportParams = {
    start_date: startDate,
    end_date: endDate,
  }

  const { data: dailyReport, isLoading: dailyLoading } = useQuery({
    queryKey: ['daily-report', startDate, endDate],
    queryFn: () => reportService.getDailyReport(reportParams),
  })

  const { data: accountReport, isLoading: accountLoading } = useQuery({
    queryKey: ['account-report', startDate, endDate],
    queryFn: () => reportService.getAccountReport(reportParams),
  })

  const { data: summary, isLoading: summaryLoading } = useQuery({
    queryKey: ['report-summary', startDate, endDate],
    queryFn: () => reportService.getSummary(reportParams),
  })

  const chartData = (dailyReport ?? []).map((d) => ({
    date: formatDate(d.date),
    Gönderilen: d.sent,
    Teslim: d.delivered,
    Başarısız: d.failed,
    Bekleyen: d.pending,
    Maliyet: d.cost,
  }))

  const pieData = [
    { name: 'Teslim Edildi', value: chartData.reduce((s, d) => s + d.Teslim, 0) },
    { name: 'Başarısız', value: chartData.reduce((s, d) => s + d.Başarısız, 0) },
    { name: 'Bekleyen', value: chartData.reduce((s, d) => s + d.Bekleyen, 0) },
  ]

  const handleExport = (format: 'csv' | 'pdf') => {
    reportService.exportReport({ ...reportParams, format }).then((blob) => {
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = `rapor-${startDate}-${endDate}.${format}`
      a.click()
      URL.revokeObjectURL(url)
    })
  }

  return (
    <div className="space-y-6">
      <PageHeader title="Raporlar" description="Detaylı SMS ve teslimat raporları">
        <Button variant="outline" onClick={() => handleExport('csv')}>
          <Download className="h-4 w-4 mr-2" />
          Excel İndir
        </Button>
        <Button variant="outline" onClick={() => handleExport('pdf')}>
          <Download className="h-4 w-4 mr-2" />
          PDF İndir
        </Button>
      </PageHeader>

      <Card>
        <CardContent className="p-4">
          <div className="flex flex-wrap items-end gap-4">
            <Input
              label="Başlangıç Tarihi"
              type="date"
              value={startDate}
              onChange={(e) => setStartDate(e.target.value)}
              className="w-48"
            />
            <Input
              label="Bitiş Tarihi"
              type="date"
              value={endDate}
              onChange={(e) => setEndDate(e.target.value)}
              className="w-48"
            />
          </div>
        </CardContent>
      </Card>

      <div className="flex gap-2 border-b pb-2">
        {tabs.map((tab) => (
          <button
            key={tab.id}
            onClick={() => setActiveTab(tab.id)}
            className={`rounded-lg px-4 py-2 text-sm font-medium transition-colors ${
              activeTab === tab.id
                ? 'bg-purple-600 text-white'
                : 'text-gray-600 hover:bg-gray-100'
            }`}
          >
            {tab.label}
          </button>
        ))}
      </div>

      {summaryLoading ? (
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <StatsCardSkeleton />
          <StatsCardSkeleton />
          <StatsCardSkeleton />
          <StatsCardSkeleton />
        </div>
      ) : (
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <StatsCard
            title="Toplam Gönderilen"
            value={(summary as Record<string, unknown>)?.total_sent ?? 0}
            icon={<MessageSquare className="h-6 w-6" />}
          />
          <StatsCard
            title="Teslim Edilen"
            value={(summary as Record<string, unknown>)?.total_delivered ?? 0}
            icon={<CheckCircle className="h-6 w-6" />}
          />
          <StatsCard
            title="Başarısız"
            value={(summary as Record<string, unknown>)?.total_failed ?? 0}
            icon={<XCircle className="h-6 w-6" />}
          />
          <StatsCard
            title="Toplam Maliyet"
            value={`₺${(summary as Record<string, unknown>)?.total_cost ?? 0}`}
            icon={<TrendingUp className="h-6 w-6" />}
          />
        </div>
      )}

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
        {activeTab === 'sms' && (
          <>
            <Card>
              <CardHeader>
                <CardTitle>Günlük SMS Grafiği</CardTitle>
              </CardHeader>
              <CardContent>
                {dailyLoading ? (
                  <div className="h-64 animate-pulse rounded bg-gray-100" />
                ) : (
                  <ResponsiveContainer width="100%" height={300}>
                    <AreaChart data={chartData}>
                      <CartesianGrid strokeDasharray="3 3" stroke="#f0f0f0" />
                      <XAxis dataKey="date" tick={{ fontSize: 12 }} />
                      <YAxis tick={{ fontSize: 12 }} />
                      <Tooltip />
                      <Legend />
                      <Area type="monotone" dataKey="Gönderilen" stroke="#7c3aed" fill="#7c3aed33" />
                      <Area type="monotone" dataKey="Teslim" stroke="#22c55e" fill="#22c55e33" />
                      <Area type="monotone" dataKey="Başarısız" stroke="#ef4444" fill="#ef444433" />
                    </AreaChart>
                  </ResponsiveContainer>
                )}
              </CardContent>
            </Card>

            <Card>
              <CardHeader>
                <CardTitle>Durum Dağılımı</CardTitle>
              </CardHeader>
              <CardContent>
                {dailyLoading ? (
                  <div className="h-64 animate-pulse rounded bg-gray-100" />
                ) : (
                  <ResponsiveContainer width="100%" height={300}>
                    <PieChart>
                      <Pie
                        data={pieData}
                        cx="50%"
                        cy="50%"
                        outerRadius={100}
                        dataKey="value"
                        label={({ name, percent }) => `${name} (%${(percent * 100).toFixed(0)})`}
                      >
                        {pieData.map((_, index) => (
                          <Cell key={`cell-${index}`} fill={COLORS[index % COLORS.length]} />
                        ))}
                      </Pie>
                      <Tooltip />
                    </PieChart>
                  </ResponsiveContainer>
                )}
              </CardContent>
            </Card>
          </>
        )}

        {activeTab === 'delivery' && (
          <>
            <Card>
              <CardHeader>
                <CardTitle>Teslimat Grafiği</CardTitle>
              </CardHeader>
              <CardContent>
                {dailyLoading ? (
                  <div className="h-64 animate-pulse rounded bg-gray-100" />
                ) : (
                  <ResponsiveContainer width="100%" height={300}>
                    <BarChart data={chartData}>
                      <CartesianGrid strokeDasharray="3 3" stroke="#f0f0f0" />
                      <XAxis dataKey="date" tick={{ fontSize: 12 }} />
                      <YAxis tick={{ fontSize: 12 }} />
                      <Tooltip />
                      <Legend />
                      <Bar dataKey="Teslim" fill="#22c55e" radius={[4, 4, 0, 0]} />
                      <Bar dataKey="Başarısız" fill="#ef4444" radius={[4, 4, 0, 0]} />
                    </BarChart>
                  </ResponsiveContainer>
                )}
              </CardContent>
            </Card>

            <Card>
              <CardHeader>
                <CardTitle>Hesap Bazlı Rapor</CardTitle>
              </CardHeader>
              <CardContent>
                {accountLoading ? (
                  <div className="h-64 animate-pulse rounded bg-gray-100" />
                ) : (
                  <ResponsiveContainer width="100%" height={300}>
                    <BarChart data={(accountReport ?? []).slice(0, 10)}>
                      <CartesianGrid strokeDasharray="3 3" stroke="#f0f0f0" />
                      <XAxis dataKey="company_name" tick={{ fontSize: 10 }} />
                      <YAxis tick={{ fontSize: 12 }} />
                      <Tooltip />
                      <Legend />
                      <Bar dataKey="total_sent" name="Gönderilen" fill="#7c3aed" radius={[4, 4, 0, 0]} />
                      <Bar dataKey="total_delivered" name="Teslim" fill="#22c55e" radius={[4, 4, 0, 0]} />
                    </BarChart>
                  </ResponsiveContainer>
                )}
              </CardContent>
            </Card>
          </>
        )}

        {activeTab === 'balance' && (
          <Card className="lg:col-span-2">
            <CardHeader>
              <CardTitle>Bakiye Grafiği</CardTitle>
            </CardHeader>
            <CardContent>
              {dailyLoading ? (
                <div className="h-64 animate-pulse rounded bg-gray-100" />
              ) : (
                <ResponsiveContainer width="100%" height={300}>
                  <AreaChart data={chartData}>
                    <CartesianGrid strokeDasharray="3 3" stroke="#f0f0f0" />
                    <XAxis dataKey="date" tick={{ fontSize: 12 }} />
                    <YAxis tick={{ fontSize: 12 }} />
                    <Tooltip formatter={(value: number) => `₺${value}`} />
                    <Area type="monotone" dataKey="Maliyet" stroke="#f59e0b" fill="#f59e0b33" />
                  </AreaChart>
                </ResponsiveContainer>
              )}
            </CardContent>
          </Card>
        )}

        {activeTab === 'transfer' && (
          <Card className="lg:col-span-2">
            <CardHeader>
              <CardTitle>Transfer Grafiği</CardTitle>
            </CardHeader>
            <CardContent>
              {dailyLoading ? (
                <div className="h-64 animate-pulse rounded bg-gray-100" />
              ) : (
                <ResponsiveContainer width="100%" height={300}>
                  <BarChart data={chartData}>
                    <CartesianGrid strokeDasharray="3 3" stroke="#f0f0f0" />
                    <XAxis dataKey="date" tick={{ fontSize: 12 }} />
                    <YAxis tick={{ fontSize: 12 }} />
                    <Tooltip />
                    <Legend />
                    <Bar dataKey="Gönderilen" fill="#7c3aed" radius={[4, 4, 0, 0]} />
                  </BarChart>
                </ResponsiveContainer>
              )}
            </CardContent>
          </Card>
        )}
      </div>
    </div>
  )
}
