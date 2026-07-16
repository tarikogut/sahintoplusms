import { useState } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { Eye, RefreshCw, X, Calendar } from 'lucide-react'
import { PageHeader } from '@/components/shared/PageHeader'
import { DataTable, Column } from '@/components/shared/DataTable'
import { SearchInput } from '@/components/shared/SearchInput'
import { TableSkeleton } from '@/components/shared/LoadingSkeleton'
import { Button } from '@/components/ui/button'
import { Select } from '@/components/ui/select'
import { Input } from '@/components/ui/input'
import { Badge } from '@/components/ui/badge'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
  DialogFooter,
} from '@/components/ui/dialog'
import { smsService } from '@/services/sms'
import { formatDateTime, truncate } from '@/utils/formatters'
import type { SMSMessage } from '@/types'

const statusOptions = [
  { value: '', label: 'Tüm Durumlar' },
  { value: 'sent', label: 'Gönderildi' },
  { value: 'delivered', label: 'Teslim Edildi' },
  { value: 'pending', label: 'Bekliyor' },
  { value: 'failed', label: 'Başarısız' },
  { value: 'scheduled', label: 'Zamanlanmış' },
  { value: 'cancelled', label: 'İptal' },
]

const statusMap: Record<string, { label: string; variant: 'default' | 'success' | 'warning' | 'destructive' | 'secondary' }> = {
  sent: { label: 'Gönderildi', variant: 'success' },
  delivered: { label: 'Teslim Edildi', variant: 'success' },
  pending: { label: 'Bekliyor', variant: 'warning' },
  failed: { label: 'Başarısız', variant: 'destructive' },
  scheduled: { label: 'Zamanlanmış', variant: 'default' },
  cancelled: { label: 'İptal', variant: 'secondary' },
}

export default function SMSHistoryPage() {
  const queryClient = useQueryClient()
  const [page, setPage] = useState(1)
  const [search, setSearch] = useState('')
  const [status, setStatus] = useState('')
  const [startDate, setStartDate] = useState('')
  const [endDate, setEndDate] = useState('')
  const [selectedSMS, setSelectedSMS] = useState<SMSMessage | null>(null)
  const [detailOpen, setDetailOpen] = useState(false)
  const limit = 10

  const { data, isLoading } = useQuery({
    queryKey: ['sms-list', page, search, status, startDate, endDate],
    queryFn: () =>
      smsService.list({
        page,
        limit,
        recipient: search || undefined,
        status: status || undefined,
        start_date: startDate || undefined,
        end_date: endDate || undefined,
      }),
  })

  const handleViewDetail = (sms: SMSMessage) => {
    setSelectedSMS(sms)
    setDetailOpen(true)
  }

  const columns: Column<SMSMessage>[] = [
    {
      key: 'created_at',
      header: 'Tarih',
      render: (item) => (
        <div className="flex items-center gap-2 text-sm">
          <Calendar className="h-4 w-4 text-gray-400" />
          {formatDateTime(item.created_at)}
        </div>
      ),
    },
    {
      key: 'recipient',
      header: 'Alıcı',
      render: (item) => <span className="font-medium">{item.recipient}</span>,
    },
    {
      key: 'message',
      header: 'Mesaj',
      render: (item) => (
        <span className="text-gray-500">{truncate(item.message, 40)}</span>
      ),
    },
    {
      key: 'sender_id',
      header: 'Gönderen',
      render: (item) => <Badge variant="secondary">{item.sender_id}</Badge>,
    },
    {
      key: 'status',
      header: 'Durum',
      render: (item) => {
        const s = statusMap[item.status] || { label: item.status, variant: 'secondary' as const }
        return <Badge variant={s.variant}>{s.label}</Badge>
      },
    },
    {
      key: 'actions',
      header: 'İşlemler',
      render: (item) => (
        <Button variant="ghost" size="icon" onClick={() => handleViewDetail(item)}>
          <Eye className="h-4 w-4" />
        </Button>
      ),
    },
  ]

  return (
    <div className="space-y-6">
      <PageHeader title="SMS Geçmişi" description="Gönderilen SMS'lerin geçmişi" />

      <div className="flex flex-col gap-4 sm:flex-row sm:items-center">
        <SearchInput
          value={search}
          onChange={setSearch}
          placeholder="Numara ara..."
          className="w-full sm:w-64"
        />
        <Select
          options={statusOptions}
          value={status}
          onChange={(e) => {
            setStatus(e.target.value)
            setPage(1)
          }}
          className="w-full sm:w-48"
        />
        <Input
          type="date"
          value={startDate}
          onChange={(e) => {
            setStartDate(e.target.value)
            setPage(1)
          }}
          className="w-full sm:w-44"
        />
        <Input
          type="date"
          value={endDate}
          onChange={(e) => {
            setEndDate(e.target.value)
            setPage(1)
          }}
          className="w-full sm:w-44"
        />
      </div>

      {isLoading ? (
        <TableSkeleton rows={10} columns={6} />
      ) : (
        <DataTable<SMSMessage>
          columns={columns}
          data={(data?.data ?? []) as (SMSMessage & Record<string, unknown>)[]}
          currentPage={data?.page}
          totalPages={data?.total_pages}
          onPageChange={setPage}
          emptyTitle="SMS bulunamadı"
          emptyDescription="Seçilen filtrelerle eşleşen SMS bulunamadı."
          keyExtractor={(item) => item.id}
        />
      )}

      <Dialog open={detailOpen} onOpenChange={setDetailOpen}>
        <DialogContent className="max-w-xl">
          <DialogHeader>
            <DialogTitle>SMS Detayları</DialogTitle>
            <DialogDescription>SMS mesajının detaylı bilgileri</DialogDescription>
          </DialogHeader>
          {selectedSMS && (
            <div className="space-y-4">
              <div className="grid grid-cols-2 gap-4">
                <div>
                  <p className="text-sm text-gray-500">Alıcı</p>
                  <p className="font-medium">{selectedSMS.recipient}</p>
                </div>
                <div>
                  <p className="text-sm text-gray-500">Gönderen</p>
                  <p className="font-medium">{selectedSMS.sender_id}</p>
                </div>
                <div>
                  <p className="text-sm text-gray-500">Durum</p>
                  <Badge variant={statusMap[selectedSMS.status]?.variant || 'secondary'}>
                    {statusMap[selectedSMS.status]?.label || selectedSMS.status}
                  </Badge>
                </div>
                <div>
                  <p className="text-sm text-gray-500">Tarih</p>
                  <p className="font-medium">{formatDateTime(selectedSMS.created_at)}</p>
                </div>
                <div>
                  <p className="text-sm text-gray-500">Bölüm</p>
                  <p className="font-medium">{selectedSMS.parts} SMS</p>
                </div>
                <div>
                  <p className="text-sm text-gray-500">Tür</p>
                  <div className="flex gap-2">
                    {selectedSMS.is_flash && <Badge variant="warning">Flash</Badge>}
                    {selectedSMS.is_unicode && <Badge variant="secondary">Unicode</Badge>}
                  </div>
                </div>
                {selectedSMS.scheduled_at && (
                  <div className="col-span-2">
                    <p className="text-sm text-gray-500">Zamanlanmış</p>
                    <p className="font-medium">{formatDateTime(selectedSMS.scheduled_at)}</p>
                  </div>
                )}
                {selectedSMS.error_message && (
                  <div className="col-span-2">
                    <p className="text-sm text-gray-500">Hata</p>
                    <p className="text-sm text-red-600">{selectedSMS.error_message}</p>
                  </div>
                )}
              </div>
              <div>
                <p className="text-sm text-gray-500 mb-1">Mesaj</p>
                <div className="rounded-lg bg-gray-50 p-4">
                  <p className="whitespace-pre-wrap text-sm">{selectedSMS.message}</p>
                </div>
              </div>
            </div>
          )}
          <DialogFooter>
            <Button variant="outline" onClick={() => setDetailOpen(false)}>
              Kapat
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}
