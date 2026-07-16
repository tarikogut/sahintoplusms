import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { Plus, Trash2, Tag } from 'lucide-react'
import { PageHeader } from '@/components/shared/PageHeader'
import { DataTable, Column } from '@/components/shared/DataTable'
import { ConfirmDialog } from '@/components/shared/ConfirmDialog'
import { TableSkeleton } from '@/components/shared/LoadingSkeleton'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Badge } from '@/components/ui/badge'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog'
import { Label } from '@/components/ui/label'
import { senderIDService } from '@/services/senderids'
import { formatDate } from '@/utils/formatters'
import type { SenderID } from '@/types'

export default function SenderIDsPage() {
  const queryClient = useQueryClient()
  const [page, setPage] = useState(1)
  const [dialogOpen, setDialogOpen] = useState(false)
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false)
  const [selectedSender, setSelectedSender] = useState<SenderID | null>(null)
  const [senderName, setSenderName] = useState('')
  const [nameError, setNameError] = useState('')
  const limit = 10

  const { data: senderIDs, isLoading } = useQuery({
    queryKey: ['sender-ids', page],
    queryFn: () => senderIDService.list({ page, limit }),
  })

  const createMutation = useMutation({
    mutationFn: senderIDService.create,
    onSuccess: () => {
      toast.success('Başlık başarıyla oluşturuldu. Onay bekleniyor.')
      queryClient.invalidateQueries({ queryKey: ['sender-ids'] })
      setDialogOpen(false)
      setSenderName('')
    },
    onError: () => {
      toast.error('Başlık oluşturulurken bir hata oluştu')
    },
  })

  const deleteMutation = useMutation({
    mutationFn: senderIDService.delete,
    onSuccess: () => {
      toast.success('Başlık başarıyla silindi')
      queryClient.invalidateQueries({ queryKey: ['sender-ids'] })
      setDeleteDialogOpen(false)
      setSelectedSender(null)
    },
    onError: () => {
      toast.error('Başlık silinirken bir hata oluştu')
    },
  })

  const handleCreate = () => {
    if (!senderName.trim()) {
      setNameError('Başlık adı gereklidir')
      return
    }
    if (senderName.length < 3 || senderName.length > 11) {
      setNameError('Başlık 3-11 karakter arasında olmalıdır')
      return
    }
    setNameError('')
    createMutation.mutate({ name: senderName })
  }

  const handleDelete = (sender: SenderID) => {
    setSelectedSender(sender)
    setDeleteDialogOpen(true)
  }

  const statusMap: Record<string, { label: string; variant: 'default' | 'success' | 'warning' | 'destructive' | 'secondary' }> = {
    approved: { label: 'Onaylandı', variant: 'success' },
    pending: { label: 'Beklemede', variant: 'warning' },
    rejected: { label: 'Reddedildi', variant: 'destructive' },
    active: { label: 'Aktif', variant: 'success' },
    inactive: { label: 'Pasif', variant: 'secondary' },
  }

  const columns: Column<SenderID>[] = [
    {
      key: 'name',
      header: 'Başlık',
      render: (item) => (
        <div className="flex items-center gap-2">
          <Tag className="h-4 w-4 text-purple-500" />
          <span className="font-medium">{item.name}</span>
        </div>
      ),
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
      key: 'created_at',
      header: 'Tarih',
      render: (item) => formatDate(item.created_at),
    },
    {
      key: 'actions',
      header: 'İşlemler',
      render: (item) => (
        <div className="flex items-center gap-1">
          <Button variant="ghost" size="icon" onClick={() => handleDelete(item)}>
            <Trash2 className="h-4 w-4 text-red-500" />
          </Button>
        </div>
      ),
    },
  ]

  return (
    <div className="space-y-6">
      <PageHeader title="Başlık Yönetimi" description="SMS gönderim başlıklarını yönetin">
        <Button
          onClick={() => {
            setSenderName('')
            setNameError('')
            setDialogOpen(true)
          }}
        >
          <Plus className="mr-2 h-4 w-4" />
          Yeni Başlık
        </Button>
      </PageHeader>

      {isLoading ? (
        <TableSkeleton rows={10} columns={4} />
      ) : (
        <DataTable<SenderID>
          columns={columns}
          data={(senderIDs?.data ?? []) as (SenderID & Record<string, unknown>)[]}
          currentPage={senderIDs?.page}
          totalPages={senderIDs?.total_pages}
          onPageChange={setPage}
          emptyTitle="Başlık bulunamadı"
          emptyDescription="Henüz başlık oluşturulmamış."
          keyExtractor={(item) => item.id}
        />
      )}

      <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Yeni Başlık Oluştur</DialogTitle>
          </DialogHeader>
          <div className="space-y-4">
            <div>
              <Label>Başlık Adı</Label>
              <Input
                value={senderName}
                onChange={(e) => {
                  setSenderName(e.target.value.toUpperCase())
                  setNameError('')
                }}
                placeholder="ör: SAHINTOPLO"
                maxLength={11}
              />
              {nameError && <p className="mt-1 text-sm text-red-500">{nameError}</p>}
              <p className="mt-1 text-xs text-gray-500">
                3-11 karakter, sadece harf ve rakam. Onay süreci gerektirir.
              </p>
            </div>
            <DialogFooter>
              <Button
                variant="outline"
                onClick={() => {
                  setDialogOpen(false)
                  setSenderName('')
                  setNameError('')
                }}
              >
                İptal
              </Button>
              <Button onClick={handleCreate} disabled={createMutation.isPending}>
                {createMutation.isPending ? 'Oluşturuluyor...' : 'Oluştur'}
              </Button>
            </DialogFooter>
          </div>
        </DialogContent>
      </Dialog>

      <ConfirmDialog
        open={deleteDialogOpen}
        onOpenChange={setDeleteDialogOpen}
        title="Başlığı Sil"
        description={`"${selectedSender?.name}" başlığı silinecek. Bu işlem geri alınamaz.`}
        confirmLabel="Sil"
        onConfirm={() => {
          if (selectedSender) {
            deleteMutation.mutate(selectedSender.id)
          }
        }}
        isLoading={deleteMutation.isPending}
      />
    </div>
  )
}
