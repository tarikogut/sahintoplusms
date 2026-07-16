import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { apiKeyService } from '@/services/apikeys'
import type { APIKey } from '@/types'
import { PageHeader } from '@/components/shared/PageHeader'
import { DataTable, type Column } from '@/components/shared/DataTable'
import { ConfirmDialog } from '@/components/shared/ConfirmDialog'
import { TableSkeleton } from '@/components/shared/LoadingSkeleton'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog'
import { toast } from '@/components/ui/toast'
import { Copy, Trash2, Shield, Check } from 'lucide-react'

function formatDate(date: string | null) {
  if (!date) return '-'
  return new Date(date).toLocaleDateString('tr-TR', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

export default function APIKeysPage() {
  const queryClient = useQueryClient()
  const [createDialogOpen, setCreateDialogOpen] = useState(false)
  const [revokeDialogOpen, setRevokeDialogOpen] = useState(false)
  const [revokingId, setRevokingId] = useState<number | null>(null)
  const [newKeyName, setNewKeyName] = useState('')
  const [createdKey, setCreatedKey] = useState<string | null>(null)
  const [copied, setCopied] = useState(false)

  const { data, isLoading } = useQuery({
    queryKey: ['api-keys'],
    queryFn: () => apiKeyService.list({ limit: 20 }),
  })

  const createMutation = useMutation({
    mutationFn: apiKeyService.create,
    onSuccess: (response) => {
      queryClient.invalidateQueries({ queryKey: ['api-keys'] })
      setCreatedKey(response.key)
      toast.success('API anahtarı başarıyla oluşturuldu')
    },
    onError: () => toast.error('API anahtarı oluşturulurken bir hata oluştu'),
  })

  const revokeMutation = useMutation({
    mutationFn: apiKeyService.revoke,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['api-keys'] })
      toast.success('API anahtarı başarıyla iptal edildi')
      setRevokeDialogOpen(false)
      setRevokingId(null)
    },
    onError: () => toast.error('API anahtarı iptal edilirken bir hata oluştu'),
  })

  const handleCreate = () => {
    if (!newKeyName.trim()) {
      toast.error('Lütfen bir anahtar adı girin')
      return
    }
    createMutation.mutate({ name: newKeyName })
  }

  const handleCopy = () => {
    if (createdKey) {
      navigator.clipboard.writeText(createdKey)
      setCopied(true)
      setTimeout(() => setCopied(false), 2000)
    }
  }

  const columns: Column<Record<string, unknown>>[] = [
    { key: 'name', header: 'Anahtar Adı' },
    {
      key: 'key_mask',
      header: 'Anahtar',
      render: () => (
        <span className="font-mono text-sm">****-****-****-****</span>
      ),
    },
    {
      key: 'is_active',
      header: 'Durum',
      render: (item) => (
        <Badge variant={item.is_active ? 'success' : 'destructive'}>
          {item.is_active ? 'Aktif' : 'İptal'}
        </Badge>
      ),
    },
    {
      key: 'last_used_at',
      header: 'Son Kullanım',
      render: (item) => formatDate((item as unknown as APIKey).last_used_at),
    },
    {
      key: 'created_at',
      header: 'Tarih',
      render: (item) => formatDate((item as unknown as APIKey).created_at),
    },
    {
      key: 'actions',
      header: 'İşlemler',
      render: (item) => {
        const key = item as unknown as APIKey
        if (!key.is_active) return <span className="text-sm text-gray-400">-</span>
        return (
          <Button
            variant="ghost"
            size="icon"
            onClick={(e) => {
              e.stopPropagation()
              setRevokingId(key.id)
              setRevokeDialogOpen(true)
            }}
          >
            <Trash2 className="h-4 w-4 text-red-500" />
          </Button>
        )
      },
    },
  ]

  return (
    <div className="space-y-6">
      <PageHeader
        title="API Anahtarları"
        description="API erişim anahtarlarını yönetin"
        action={{
          label: 'Yeni Anahtar Oluştur',
          onClick: () => {
            setNewKeyName('')
            setCreatedKey(null)
            setCreateDialogOpen(true)
          },
        }}
      />

      {isLoading ? (
        <TableSkeleton rows={5} columns={5} />
      ) : (
        <DataTable
          columns={columns}
          data={(data?.data ?? []) as unknown as Record<string, unknown>[]}
          emptyTitle="API anahtarı bulunamadı"
          emptyDescription="Henüz API anahtarı oluşturulmamış"
          keyExtractor={(item) => (item as unknown as APIKey).id}
        />
      )}

      <Dialog open={createDialogOpen} onOpenChange={setCreateDialogOpen}>
        <DialogContent onClose={() => setCreateDialogOpen(false)}>
          <DialogHeader>
            <DialogTitle>
              {createdKey ? 'Anahtar Oluşturuldu' : 'Yeni API Anahtarı'}
            </DialogTitle>
          </DialogHeader>
          {!createdKey ? (
            <div className="space-y-4 py-4">
              <Input
                label="Anahtar Adı"
                value={newKeyName}
                onChange={(e) => setNewKeyName(e.target.value)}
                placeholder="Örn: Production API Key"
              />
              <DialogFooter>
                <Button variant="outline" onClick={() => setCreateDialogOpen(false)}>
                  İptal
                </Button>
                <Button onClick={handleCreate} disabled={createMutation.isPending}>
                  {createMutation.isPending ? 'Oluşturuluyor...' : 'Oluştur'}
                </Button>
              </DialogFooter>
            </div>
          ) : (
            <div className="space-y-4 py-4">
              <div className="rounded-lg border border-yellow-200 bg-yellow-50 p-4">
                <div className="flex items-start gap-3">
                  <Shield className="h-5 w-5 text-yellow-600 mt-0.5" />
                  <div>
                    <p className="text-sm font-medium text-yellow-800">
                      Bu anahtarı bir yerde saklayın!
                    </p>
                    <p className="text-sm text-yellow-700">
                      Bu anahtarı bir daha göremeyeceksiniz.
                    </p>
                  </div>
                </div>
              </div>
              <div className="flex items-center gap-2">
                <Input value={createdKey} readOnly className="font-mono text-sm" />
                <Button variant="outline" size="icon" onClick={handleCopy}>
                  {copied ? <Check className="h-4 w-4 text-green-500" /> : <Copy className="h-4 w-4" />}
                </Button>
              </div>
              <DialogFooter>
                <Button onClick={() => setCreateDialogOpen(false)} className="w-full">
                  Tamam
                </Button>
              </DialogFooter>
            </div>
          )}
        </DialogContent>
      </Dialog>

      <ConfirmDialog
        open={revokeDialogOpen}
        onOpenChange={setRevokeDialogOpen}
        title="API Anahtarını İptal Et"
        description="Bu API anahtarını iptal etmek istediğinizden emin misiniz? Bu işlem geri alınamaz ve anahtarla yapılan tüm istekler başarısız olur."
        confirmLabel="İptal Et"
        onConfirm={() => revokingId && revokeMutation.mutate(revokingId)}
        isLoading={revokeMutation.isPending}
      />
    </div>
  )
}
