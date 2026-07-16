import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import {
  Plus,
  Pencil,
  Trash2,
  Upload,
  Download,
  Users,
} from 'lucide-react'
import { PageHeader } from '@/components/shared/PageHeader'
import { DataTable, Column } from '@/components/shared/DataTable'
import { SearchInput } from '@/components/shared/SearchInput'
import { ConfirmDialog } from '@/components/shared/ConfirmDialog'
import { TableSkeleton } from '@/components/shared/LoadingSkeleton'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Select } from '@/components/ui/select'
import { Badge } from '@/components/ui/badge'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog'
import { Label } from '@/components/ui/label'
import { phonebookService } from '@/services/phonebook'
import { contactSchema } from '@/utils/validators'
import { formatPhone } from '@/utils/formatters'
import type { Contact } from '@/types'

const contactFormSchema = contactSchema
type ContactFormData = z.infer<typeof contactFormSchema>

export default function ContactsPage() {
  const queryClient = useQueryClient()
  const [page, setPage] = useState(1)
  const [search, setSearch] = useState('')
  const [groupId, setGroupId] = useState('')
  const [dialogOpen, setDialogOpen] = useState(false)
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false)
  const [selectedContact, setSelectedContact] = useState<Contact | null>(null)
  const [importFile, setImportFile] = useState<File | null>(null)
  const limit = 10

  const {
    register,
    handleSubmit,
    reset,
    setValue,
    formState: { errors },
  } = useForm<ContactFormData>({
    resolver: zodResolver(contactFormSchema),
  })

  const { data: contacts, isLoading } = useQuery({
    queryKey: ['contacts', page, search, groupId],
    queryFn: () =>
      phonebookService.listContacts({
        page,
        limit,
        search: search || undefined,
        group_id: groupId ? Number(groupId) : undefined,
      }),
  })

  const { data: groups } = useQuery({
    queryKey: ['groups-list'],
    queryFn: () => phonebookService.listGroups({ limit: 100 }),
  })

  const createMutation = useMutation({
    mutationFn: phonebookService.createContact,
    onSuccess: () => {
      toast.success('Kişi başarıyla eklendi')
      queryClient.invalidateQueries({ queryKey: ['contacts'] })
      setDialogOpen(false)
      reset()
    },
    onError: () => {
      toast.error('Kişi eklenirken bir hata oluştu')
    },
  })

  const updateMutation = useMutation({
    mutationFn: ({ id, data }: { id: number; data: Partial<Contact> }) =>
      phonebookService.updateContact(id, data),
    onSuccess: () => {
      toast.success('Kişi başarıyla güncellendi')
      queryClient.invalidateQueries({ queryKey: ['contacts'] })
      setDialogOpen(false)
      setSelectedContact(null)
      reset()
    },
    onError: () => {
      toast.error('Kişi güncellenirken bir hata oluştu')
    },
  })

  const deleteMutation = useMutation({
    mutationFn: phonebookService.deleteContact,
    onSuccess: () => {
      toast.success('Kişi başarıyla silindi')
      queryClient.invalidateQueries({ queryKey: ['contacts'] })
      setDeleteDialogOpen(false)
      setSelectedContact(null)
    },
    onError: () => {
      toast.error('Kişi silinirken bir hata oluştu')
    },
  })

  const importMutation = useMutation({
    mutationFn: phonebookService.importContacts,
    onSuccess: (data) => {
      toast.success(`${data.imported} kişi içe aktarıldı, ${data.skipped} atlandı`)
      queryClient.invalidateQueries({ queryKey: ['contacts'] })
      setImportFile(null)
    },
    onError: () => {
      toast.error('İçe aktarma sırasında bir hata oluştu')
    },
  })

  const handleExport = async () => {
    try {
      const blob = await phonebookService.exportContacts({
        group_id: groupId ? Number(groupId) : undefined,
      })
      const url = window.URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = `rehber-${new Date().toISOString().split('T')[0]}.csv`
      a.click()
      window.URL.revokeObjectURL(url)
    } catch {
      toast.error('Dışa aktarma sırasında bir hata oluştu')
    }
  }

  const handleEdit = (contact: Contact) => {
    setSelectedContact(contact)
    setValue('first_name', contact.first_name)
    setValue('last_name', contact.last_name)
    setValue('phone', contact.phone)
    setValue('email', contact.email || '')
    setValue('tags', contact.tags || '')
    setDialogOpen(true)
  }

  const handleDelete = (contact: Contact) => {
    setSelectedContact(contact)
    setDeleteDialogOpen(true)
  }

  const onSubmit = (data: ContactFormData) => {
    if (selectedContact) {
      updateMutation.mutate({ id: selectedContact.id, data })
    } else {
      createMutation.mutate(data)
    }
  }

  const handleImport = () => {
    if (importFile) {
      importMutation.mutate({ file: importFile })
    }
  }

  const columns: Column<Contact>[] = [
    {
      key: 'first_name',
      header: 'Ad',
      render: (item) => <span className="font-medium">{item.first_name}</span>,
    },
    {
      key: 'last_name',
      header: 'Soyad',
      render: (item) => item.last_name,
    },
    {
      key: 'phone',
      header: 'Telefon',
      render: (item) => formatPhone(item.phone),
    },
    {
      key: 'email',
      header: 'E-posta',
      render: (item) => item.email || '-',
    },
    {
      key: 'tags',
      header: 'Etiketler',
      render: (item) =>
        item.tags ? (
          <div className="flex flex-wrap gap-1">
            {item.tags.split(',').map((tag, i) => (
              <Badge key={i} variant="secondary">
                {tag.trim()}
              </Badge>
            ))}
          </div>
        ) : (
          '-'
        ),
    },
    {
      key: 'actions',
      header: 'İşlemler',
      render: (item) => (
        <div className="flex items-center gap-1">
          <Button variant="ghost" size="icon" onClick={() => handleEdit(item)}>
            <Pencil className="h-4 w-4" />
          </Button>
          <Button variant="ghost" size="icon" onClick={() => handleDelete(item)}>
            <Trash2 className="h-4 w-4 text-red-500" />
          </Button>
        </div>
      ),
    },
  ]

  return (
    <div className="space-y-6">
      <PageHeader title="Telefon Rehberi" description="Kişilerinizi yönetin">
        <Button variant="outline" onClick={handleExport}>
          <Download className="mr-2 h-4 w-4" />
          Dışa Aktar
        </Button>
        <label className="cursor-pointer">
          <input
            type="file"
            accept=".xlsx,.csv"
            className="hidden"
            onChange={(e) => {
              const file = e.target.files?.[0]
              if (file) {
                setImportFile(file)
                importMutation.mutate({ file })
              }
            }}
          />
          <Button variant="outline" asChild>
            <span>
              <Upload className="mr-2 h-4 w-4" />
              İçe Aktar
            </span>
          </Button>
        </label>
        <Button
          onClick={() => {
            setSelectedContact(null)
            reset()
            setDialogOpen(true)
          }}
        >
          <Plus className="mr-2 h-4 w-4" />
          Yeni Kişi
        </Button>
      </PageHeader>

      <div className="flex flex-col gap-4 sm:flex-row sm:items-center">
        <SearchInput
          value={search}
          onChange={setSearch}
          placeholder="Kişi ara..."
          className="w-full sm:w-64"
        />
        <Select
          options={[
            { value: '', label: 'Tüm Gruplar' },
            ...(groups?.data.map((g) => ({
              value: g.id.toString(),
              label: g.name,
            })) || []),
          ]}
          value={groupId}
          onChange={(e) => {
            setGroupId(e.target.value)
            setPage(1)
          }}
          className="w-full sm:w-48"
        />
      </div>

      {isLoading ? (
        <TableSkeleton rows={10} columns={6} />
      ) : (
        <DataTable<Contact>
          columns={columns}
          data={(contacts?.data ?? []) as (Contact & Record<string, unknown>)[]}
          currentPage={contacts?.page}
          totalPages={contacts?.total_pages}
          onPageChange={setPage}
          emptyTitle="Kişi bulunamadı"
          emptyDescription="Henüz kişi eklenmemiş veya filtrelerle eşleşen kişi bulunamadı."
          keyExtractor={(item) => item.id}
        />
      )}

      <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>
              {selectedContact ? 'Kişi Düzenle' : 'Yeni Kişi Ekle'}
            </DialogTitle>
          </DialogHeader>
          <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
            <div className="grid grid-cols-2 gap-4">
              <Input
                {...register('first_name')}
                label="Ad"
                placeholder="Ad"
                error={errors.first_name?.message}
              />
              <Input
                {...register('last_name')}
                label="Soyad"
                placeholder="Soyad"
                error={errors.last_name?.message}
              />
            </div>
            <Input
              {...register('phone')}
              label="Telefon"
              placeholder="05321234567"
              error={errors.phone?.message}
            />
            <Input
              {...register('email')}
              label="E-posta"
              placeholder="ornek@email.com"
              error={errors.email?.message}
            />
            <Input
              {...register('tags')}
              label="Etiketler (virgülle ayırın)"
              placeholder="müşteri, vip"
            />
            <DialogFooter>
              <Button
                type="button"
                variant="outline"
                onClick={() => {
                  setDialogOpen(false)
                  setSelectedContact(null)
                  reset()
                }}
              >
                İptal
              </Button>
              <Button type="submit" disabled={createMutation.isPending || updateMutation.isPending}>
                {createMutation.isPending || updateMutation.isPending
                  ? 'Kaydediliyor...'
                  : 'Kaydet'}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      <ConfirmDialog
        open={deleteDialogOpen}
        onOpenChange={setDeleteDialogOpen}
        title="Kişiyi Sil"
        description={`${selectedContact?.first_name} ${selectedContact?.last_name} silinecek. Bu işlem geri alınamaz.`}
        confirmLabel="Sil"
        onConfirm={() => {
          if (selectedContact) {
            deleteMutation.mutate(selectedContact.id)
          }
        }}
        isLoading={deleteMutation.isPending}
      />
    </div>
  )
}
