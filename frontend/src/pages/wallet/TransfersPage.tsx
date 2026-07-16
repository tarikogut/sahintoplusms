import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { walletService } from '@/services/wallet'
import type { WalletTransaction } from '@/types'
import { PageHeader } from '@/components/shared/PageHeader'
import { DataTable, type Column } from '@/components/shared/DataTable'
import { SearchInput } from '@/components/shared/SearchInput'
import { TableSkeleton } from '@/components/shared/LoadingSkeleton'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Select } from '@/components/ui/select'
import { Badge } from '@/components/ui/badge'
import { Card, CardContent } from '@/components/ui/card'
import { Download } from 'lucide-react'

function formatCurrency(amount: number) {
  return new Intl.NumberFormat('tr-TR', {
    style: 'currency',
    currency: 'TRY',
  }).format(amount)
}

function formatDate(date: string) {
  return new Date(date).toLocaleDateString('tr-TR', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

const creditTypeOptions = [
  { value: '', label: 'Tüm Türler' },
  { value: 'sms', label: 'SMS' },
  { value: 'red_sms', label: 'RED SMS' },
]

const statusOptions = [
  { value: '', label: 'Tüm Durumlar' },
  { value: 'completed', label: 'Tamamlandı' },
  { value: 'pending', label: 'Bekliyor' },
  { value: 'cancelled', label: 'İptal' },
]

export default function TransfersPage() {
  const [page, setPage] = useState(1)
  const [startDate, setStartDate] = useState('')
  const [endDate, setEndDate] = useState('')
  const [creditType, setCreditType] = useState('')
  const [status, setStatus] = useState('')

  const { data, isLoading } = useQuery({
    queryKey: ['transfers', page, startDate, endDate, creditType, status],
    queryFn: () =>
      walletService.getTransactions({
        page,
        limit: 10,
        start_date: startDate || undefined,
        end_date: endDate || undefined,
        credit_type: creditType || undefined,
        status: status || undefined,
      }),
  })

  const columns: Column<Record<string, unknown>>[] = [
    {
      key: 'created_at',
      header: 'Tarih',
      render: (item) => formatDate((item as unknown as WalletTransaction).created_at),
    },
    {
      key: 'from_account',
      header: 'Gönderen',
      render: (item) => {
        const tx = item as unknown as WalletTransaction
        return tx.from_account?.company_name ?? '-'
      },
    },
    {
      key: 'to_account',
      header: 'Alıcı',
      render: (item) => {
        const tx = item as unknown as WalletTransaction
        return tx.to_account?.company_name ?? '-'
      },
    },
    {
      key: 'credit_type',
      header: 'Tür',
      render: (item) => (
        <Badge variant={item.credit_type === 'sms' ? 'default' : 'destructive'}>
          {item.credit_type === 'sms' ? 'SMS' : 'RED SMS'}
        </Badge>
      ),
    },
    {
      key: 'amount',
      header: 'Tutar',
      render: (item) => (
        <span className="font-medium">{formatCurrency(item.amount as number)}</span>
      ),
    },
    {
      key: 'status',
      header: 'Durum',
      render: (item) => {
        const statusMap: Record<string, { label: string; variant: 'success' | 'warning' | 'secondary' }> = {
          completed: { label: 'Tamamlandı', variant: 'success' },
          pending: { label: 'Bekliyor', variant: 'warning' },
          cancelled: { label: 'İptal', variant: 'secondary' },
        }
        const info = statusMap[item.status as string] ?? { label: item.status as string, variant: 'secondary' as const }
        return <Badge variant={info.variant}>{info.label}</Badge>
      },
    },
    {
      key: 'description',
      header: 'Açıklama',
      render: (item) => (
        <span className="max-w-[150px] truncate block text-sm text-gray-500">
          {(item.description as string) || '-'}
        </span>
      ),
    },
  ]

  const handleExport = (format: 'csv' | 'pdf') => {
    const params = new URLSearchParams()
    if (startDate) params.set('start_date', startDate)
    if (endDate) params.set('end_date', endDate)
    if (creditType) params.set('credit_type', creditType)
    if (status) params.set('status', status)
    params.set('format', format)
    window.open(`/api/wallets/transactions/export?${params.toString()}`, '_blank')
  }

  return (
    <div className="space-y-6">
      <PageHeader
        title="Transfer Geçmişi"
        description="Tüm transfer işlemlerini görüntüleyin"
      >
        <Button variant="outline" onClick={() => handleExport('csv')}>
          <Download className="h-4 w-4 mr-2" />
          CSV İndir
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
            <Select
              label="Kredi Türü"
              options={creditTypeOptions}
              value={creditType}
              onChange={(e) => setCreditType(e.target.value)}
              className="w-40"
            />
            <Select
              label="Durum"
              options={statusOptions}
              value={status}
              onChange={(e) => setStatus(e.target.value)}
              className="w-40"
            />
            <Button
              variant="outline"
              onClick={() => {
                setStartDate('')
                setEndDate('')
                setCreditType('')
                setStatus('')
                setPage(1)
              }}
            >
              Temizle
            </Button>
          </div>
        </CardContent>
      </Card>

      {isLoading ? (
        <TableSkeleton rows={5} columns={7} />
      ) : (
        <DataTable
          columns={columns}
          data={(data?.data ?? []) as unknown as Record<string, unknown>[]}
          currentPage={data?.page}
          totalPages={data?.total_pages}
          onPageChange={setPage}
          emptyTitle="Transfer bulunamadı"
          emptyDescription="Seçilen tarih aralığında transfer bulunamadı"
          keyExtractor={(item) => (item as unknown as WalletTransaction).id}
        />
      )}
    </div>
  )
}
