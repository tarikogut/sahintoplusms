import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { userService } from '@/services/users'
import type { User } from '@/types'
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
import { Pencil, Trash2, UserPlus } from 'lucide-react'

const roleOptions = [
  { value: 'owner', label: 'Sahip' },
  { value: 'admin', label: 'Yönetici' },
  { value: 'operator', label: 'Operatör' },
  { value: 'readonly', label: 'Salt Okunur' },
]

const statusFilterOptions = [
  { value: '', label: 'Tüm Durumlar' },
  { value: 'active', label: 'Aktif' },
  { value: 'passive', label: 'Pasif' },
]

const roleBadgeMap: Record<string, 'default' | 'secondary' | 'destructive' | 'success' | 'warning'> = {
  owner: 'default',
  admin: 'secondary',
  operator: 'success',
  readonly: 'warning',
}

const roleLabelMap: Record<string, string> = {
  owner: 'Sahip',
  admin: 'Yönetici',
  operator: 'Operatör',
  readonly: 'Salt Okunur',
}

interface UserFormData {
  email: string
  password: string
  first_name: string
  last_name: string
  phone: string
  role: string
}

const initialFormData: UserFormData = {
  email: '',
  password: '',
  first_name: '',
  last_name: '',
  phone: '',
  role: 'operator',
}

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

export default function UsersPage() {
  const queryClient = useQueryClient()
  const [search, setSearch] = useState('')
  const [statusFilter, setStatusFilter] = useState('')
  const [page, setPage] = useState(1)
  const [dialogOpen, setDialogOpen] = useState(false)
  const [editingUser, setEditingUser] = useState<User | null>(null)
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false)
  const [deletingId, setDeletingId] = useState<number | null>(null)
  const [formData, setFormData] = useState<UserFormData>(initialFormData)

  const { data, isLoading } = useQuery({
    queryKey: ['users', search, statusFilter, page],
    queryFn: () =>
      userService.list({
        page,
        limit: 10,
        search,
        status: statusFilter,
      }),
  })

  const createMutation = useMutation({
    mutationFn: (data: Partial<User> & { password?: string }) => userService.create(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['users'] })
      toast.success('Kullanıcı başarıyla oluşturuldu')
      setDialogOpen(false)
      setFormData(initialFormData)
    },
    onError: () => toast.error('Kullanıcı oluşturulurken bir hata oluştu'),
  })

  const updateMutation = useMutation({
    mutationFn: ({ id, data }: { id: number; data: Partial<User> }) =>
      userService.update(id, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['users'] })
      toast.success('Kullanıcı başarıyla güncellendi')
      setDialogOpen(false)
      setEditingUser(null)
      setFormData(initialFormData)
    },
    onError: () => toast.error('Kullanıcı güncellenirken bir hata oluştu'),
  })

  const deleteMutation = useMutation({
    mutationFn: userService.delete,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['users'] })
      toast.success('Kullanıcı başarıyla silindi')
      setDeleteDialogOpen(false)
      setDeletingId(null)
    },
    onError: () => toast.error('Kullanıcı silinirken bir hata oluştu'),
  })

  const handleOpenCreate = () => {
    setEditingUser(null)
    setFormData(initialFormData)
    setDialogOpen(true)
  }

  const handleOpenEdit = (user: User) => {
    setEditingUser(user)
    setFormData({
      email: user.email,
      password: '',
      first_name: user.first_name,
      last_name: user.last_name,
      phone: user.phone,
      role: user.role,
    })
    setDialogOpen(true)
  }

  const handleSubmit = () => {
    if (editingUser) {
      const updateData: Partial<User> = {
        first_name: formData.first_name,
        last_name: formData.last_name,
        phone: formData.phone,
        role: formData.role as User['role'],
      }
      updateMutation.mutate({ id: editingUser.id, data: updateData })
    } else {
      createMutation.mutate({
        email: formData.email,
        password: formData.password,
        first_name: formData.first_name,
        last_name: formData.last_name,
        phone: formData.phone,
        role: formData.role,
      })
    }
  }

  const columns: Column<Record<string, unknown>>[] = [
    {
      key: 'first_name',
      header: 'Ad Soyad',
      render: (item) => (
        <span className="font-medium">
          {item.first_name} {item.last_name}
        </span>
      ),
    },
    { key: 'email', header: 'E-posta' },
    {
      key: 'role',
      header: 'Rol',
      render: (item) => (
        <Badge variant={roleBadgeMap[item.role as string] ?? 'secondary'}>
          {roleLabelMap[item.role as string] ?? item.role as string}
        </Badge>
      ),
    },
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
      key: 'last_login_at',
      header: 'Son Giriş',
      render: (item) => formatDate((item as unknown as User).last_login_at),
    },
    {
      key: 'actions',
      header: 'İşlemler',
      render: (item) => {
        const user = item as unknown as User
        return (
          <div className="flex items-center gap-1">
            <Button
              variant="ghost"
              size="icon"
              onClick={(e) => {
                e.stopPropagation()
                handleOpenEdit(user)
              }}
            >
              <Pencil className="h-4 w-4" />
            </Button>
            <Button
              variant="ghost"
              size="icon"
              onClick={(e) => {
                e.stopPropagation()
                setDeletingId(user.id)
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
        title="Kullanıcılar"
        description="Sistem kullanıcılarını yönetin"
        action={{ label: 'Yeni Kullanıcı', onClick: handleOpenCreate }}
      />

      <div className="flex items-center gap-4">
        <SearchInput
          value={search}
          onChange={setSearch}
          placeholder="Kullanıcı ara..."
          className="max-w-sm"
        />
        <Select
          options={statusFilterOptions}
          value={statusFilter}
          onChange={(e) => setStatusFilter(e.target.value)}
          className="w-40"
        />
      </div>

      {isLoading ? (
        <TableSkeleton rows={5} columns={6} />
      ) : (
        <DataTable
          columns={columns}
          data={(data?.data ?? []) as unknown as Record<string, unknown>[]}
          currentPage={data?.page}
          totalPages={data?.total_pages}
          onPageChange={setPage}
          emptyTitle="Kullanıcı bulunamadı"
          emptyDescription="Henüz kullanıcı eklenmemiş"
          keyExtractor={(item) => (item as unknown as User).id}
        />
      )}

      <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
        <DialogContent onClose={() => setDialogOpen(false)}>
          <DialogHeader>
            <DialogTitle>
              {editingUser ? 'Kullanıcı Düzenle' : 'Yeni Kullanıcı Oluştur'}
            </DialogTitle>
          </DialogHeader>
          <div className="space-y-4 py-4">
            <div className="grid grid-cols-2 gap-4">
              <Input
                label="Ad"
                value={formData.first_name}
                onChange={(e) => updateField('first_name', e.target.value)}
              />
              <Input
                label="Soyad"
                value={formData.last_name}
                onChange={(e) => updateField('last_name', e.target.value)}
              />
            </div>
            <Input
              label="E-posta"
              type="email"
              value={formData.email}
              onChange={(e) => updateField('email', e.target.value)}
              disabled={!!editingUser}
            />
            {!editingUser && (
              <Input
                label="Şifre"
                type="password"
                value={formData.password}
                onChange={(e) => updateField('password', e.target.value)}
              />
            )}
            <Input
              label="Telefon"
              value={formData.phone}
              onChange={(e) => updateField('phone', e.target.value)}
            />
            <Select
              label="Rol"
              options={roleOptions}
              value={formData.role}
              onChange={(e) => updateField('role', e.target.value)}
            />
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
                : editingUser
                  ? 'Güncelle'
                  : 'Oluştur'}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <ConfirmDialog
        open={deleteDialogOpen}
        onOpenChange={setDeleteDialogOpen}
        title="Kullanıcı Sil"
        description="Bu kullanıcıyı silmek istediğinizden emin misiniz? Bu işlem geri alınamaz."
        confirmLabel="Sil"
        onConfirm={() => deletingId && deleteMutation.mutate(deletingId)}
        isLoading={deleteMutation.isPending}
      />
    </div>
  )
}
