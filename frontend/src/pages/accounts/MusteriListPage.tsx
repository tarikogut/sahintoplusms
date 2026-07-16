import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { accountService } from '@/services/accounts'
import type { Account } from '@/types'
import { PageHeader } from '@/components/shared/PageHeader'
import { DataTable, type Column } from '@/components/shared/DataTable'
import { SearchInput } from '@/components/shared/SearchInput'
import { ConfirmDialog } from '@/components/shared/ConfirmDialog'
import { TableSkeleton } from '@/components/shared/LoadingSkeleton'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Select } from '@/components/ui/select'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog'
import { toast } from '@/components/ui/toast'
import { Pencil, Trash2, Eye } from 'lucide-react'
import { useNavigate } from 'react-router-dom'

const statusOptions = [
  { value: '', label: 'Tüm Durumlar' },
  { value: 'active', label: 'Aktif' },
  { value: 'passive', label: 'Pasif' },
]

const initialFormData: Partial<Account> = {
  company_name: '',
  company_code: '',
  tax_number: '',
  tax_office: '',
  authorized_person: '',
  phone: '',
  mobile: '',
  email: '',
  address: '',
  city: '',
  district: '',
}

export default function MusteriListPage() {
  const queryClient = useQueryClient()
  const navigate = useNavigate()
  const [search, setSearch] = useState('')
  const [statusFilter, setStatusFilter] = useState('')
  const [page, setPage] = useState(1)
  const [dialogOpen, setDialogOpen] = useState(false)
  const [editingAccount, setEditingAccount] = useState<Account | null>(null)
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false)
  const [deletingId, setDeletingId] = useState<number | null>(null)
  const [formData, setFormData] = useState<Partial<Account>>(initialFormData)

  const { data, isLoading } = useQuery({
    queryKey: ['musteriler', search, statusFilter, page],
    queryFn: () =>
      accountService.list({
        page,
        limit: 10,
        search,
        status: statusFilter,
        account_type: 'MUSTERI',
      }),
  })

  const createMutation = useMutation({
    mutationFn: accountService.create,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['musteriler'] })
      toast.success('Müşteri başarıyla oluşturuldu')
      setDialogOpen(false)
      setFormData(initialFormData)
    },
    onError: () => toast.error('Müşteri oluşturulurken bir hata oluştu'),
  })

  const updateMutation = useMutation({
    mutationFn: ({ id, data }: { id: number; data: Partial<Account> }) =>
      accountService.update(id, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['musteriler'] })
      toast.success('Müşteri başarıyla güncellendi')
      setDialogOpen(false)
      setEditingAccount(null)
      setFormData(initialFormData)
    },
    onError: () => toast.error('Müşteri güncellenirken bir hata oluştu'),
  })

  const deleteMutation = useMutation({
    mutationFn: accountService.delete,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['musteriler'] })
      toast.success('Müşteri başarıyla silindi')
      setDeleteDialogOpen(false)
      setDeletingId(null)
    },
    onError: () => toast.error('Müşteri silinirken bir hata oluştu'),
  })

  const handleOpenCreate = () => {
    setEditingAccount(null)
    setFormData(initialFormData)
    setDialogOpen(true)
  }

  const handleOpenEdit = (account: Account) => {
    setEditingAccount(account)
    setFormData({
      company_name: account.company_name,
      company_code: account.company_code,
      tax_number: account.tax_number,
      tax_office: account.tax_office,
      authorized_person: account.authorized_person,
      phone: account.phone,
      mobile: account.mobile,
      email: account.email,
      address: account.address,
      city: account.city,
      district: account.district,
    })
    setDialogOpen(true)
  }

  const handleSubmit = () => {
    if (editingAccount) {
      updateMutation.mutate({ id: editingAccount.id, data: formData })
    } else {
      createMutation.mutate({ ...formData, account_type: 'MUSTERI' })
    }
  }

  const columns: Column<Record<string, unknown>>[] = [
    { key: 'company_name', header: 'Şirket Adı' },
    { key: 'company_code', header: 'Kod' },
    { key: 'tax_number', header: 'Vergi No' },
    { key: 'authorized_person', header: 'Yetkili' },
    { key: 'phone', header: 'Telefon' },
    { key: 'email', header: 'E-posta' },
    { key: 'city', header: 'Şehir' },
    {
      key: 'status',
      header: 'Durum',
      render: (item) => (
        <Badge variant={item.status === 'active' ? 'success' : 'secondary'}>
          {item.status === 'active' ? 'Aktif' : 'Pasif'}
        </Badge>
      ),
    },
    {
      key: 'actions',
      header: 'İşlemler',
      render: (item) => {
        const account = item as unknown as Account
        return (
          <div className="flex items-center gap-1">
            <Button
              variant="ghost"
              size="icon"
              onClick={(e) => {
                e.stopPropagation()
                navigate(`/accounts/${account.id}`)
              }}
            >
              <Eye className="h-4 w-4" />
            </Button>
            <Button
              variant="ghost"
              size="icon"
              onClick={(e) => {
                e.stopPropagation()
                handleOpenEdit(account)
              }}
            >
              <Pencil className="h-4 w-4" />
            </Button>
            <Button
              variant="ghost"
              size="icon"
              onClick={(e) => {
                e.stopPropagation()
                setDeletingId(account.id)
                setDeleteDialogOpen(true)
              }}
            >
              <Trash2 className="h-4 w-4 text-red-500" />
            </Button>
          </div>
        )
      },
    },
  ]

  const updateField = (field: string, value: string) => {
    setFormData((prev) => ({ ...prev, [field]: value }))
  }

  return (
    <div className="space-y-6">
      <PageHeader
        title="Müşteriler"
        description="Müşteri hesaplarını yönetin"
        action={{ label: 'Yeni Müşteri', onClick: handleOpenCreate }}
      />

      <div className="flex items-center gap-4">
        <SearchInput
          value={search}
          onChange={setSearch}
          placeholder="Müşteri ara..."
          className="max-w-sm"
        />
        <Select
          options={statusOptions}
          value={statusFilter}
          onChange={(e) => setStatusFilter(e.target.value)}
          className="w-40"
        />
      </div>

      {isLoading ? (
        <TableSkeleton rows={5} columns={8} />
      ) : (
        <DataTable
          columns={columns}
          data={(data?.data ?? []) as unknown as Record<string, unknown>[]}
          currentPage={data?.page}
          totalPages={data?.total_pages}
          onPageChange={setPage}
          emptyTitle="Müşteri bulunamadı"
          emptyDescription="Henüz müşteri eklenmemiş"
          keyExtractor={(item) => (item as unknown as Account).id}
        />
      )}

      <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
        <DialogContent onClose={() => setDialogOpen(false)}>
          <DialogHeader>
            <DialogTitle>
              {editingAccount ? 'Müşteri Düzenle' : 'Yeni Müşteri Oluştur'}
            </DialogTitle>
          </DialogHeader>
          <div className="grid grid-cols-2 gap-4 py-4">
            <Input
              label="Şirket Adı"
              value={formData.company_name ?? ''}
              onChange={(e) => updateField('company_name', e.target.value)}
            />
            <Input
              label="Şirket Kodu"
              value={formData.company_code ?? ''}
              onChange={(e) => updateField('company_code', e.target.value)}
            />
            <Input
              label="Vergi Numarası"
              value={formData.tax_number ?? ''}
              onChange={(e) => updateField('tax_number', e.target.value)}
            />
            <Input
              label="Vergi Dairesi"
              value={formData.tax_office ?? ''}
              onChange={(e) => updateField('tax_office', e.target.value)}
            />
            <Input
              label="Yetkili Kişi"
              value={formData.authorized_person ?? ''}
              onChange={(e) => updateField('authorized_person', e.target.value)}
            />
            <Input
              label="Telefon"
              value={formData.phone ?? ''}
              onChange={(e) => updateField('phone', e.target.value)}
            />
            <Input
              label="Cep Telefonu"
              value={formData.mobile ?? ''}
              onChange={(e) => updateField('mobile', e.target.value)}
            />
            <Input
              label="E-posta"
              type="email"
              value={formData.email ?? ''}
              onChange={(e) => updateField('email', e.target.value)}
            />
            <Input
              label="Şehir"
              value={formData.city ?? ''}
              onChange={(e) => updateField('city', e.target.value)}
            />
            <Input
              label="İlçe"
              value={formData.district ?? ''}
              onChange={(e) => updateField('district', e.target.value)}
            />
            <div className="col-span-2">
              <Input
                label="Adres"
                value={formData.address ?? ''}
                onChange={(e) => updateField('address', e.target.value)}
              />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setDialogOpen(false)}>
              İptal
            </Button>
            <Button
              onClick={handleSubmit}
              disabled={createMutation.isPending || updateMutation.isPending}
            >
              {createMutation.isPending || updateMutation.isPending
                ? 'Kaydediliyor...'
                : editingAccount
                  ? 'Güncelle'
                  : 'Oluştur'}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <ConfirmDialog
        open={deleteDialogOpen}
        onOpenChange={setDeleteDialogOpen}
        title="Müşteri Sil"
        description="Bu müşteriyi silmek istediğinizden emin misiniz? Bu işlem geri alınamaz."
        confirmLabel="Sil"
        onConfirm={() => deletingId && deleteMutation.mutate(deletingId)}
        isLoading={deleteMutation.isPending}
      />
    </div>
  )
}
