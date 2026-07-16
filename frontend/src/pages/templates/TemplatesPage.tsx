import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { Plus, Pencil, Trash2, FileText } from 'lucide-react'
import { PageHeader } from '@/components/shared/PageHeader'
import { DataTable, Column } from '@/components/shared/DataTable'
import { ConfirmDialog } from '@/components/shared/ConfirmDialog'
import { TableSkeleton } from '@/components/shared/LoadingSkeleton'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { Badge } from '@/components/ui/badge'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog'
import { templateService } from '@/services/templates'
import { templateSchema } from '@/utils/validators'
import { formatDate, truncate } from '@/utils/formatters'
import type { SMSTemplate } from '@/types'

type TemplateFormData = z.infer<typeof templateSchema>

export default function TemplatesPage() {
  const queryClient = useQueryClient()
  const [page, setPage] = useState(1)
  const [dialogOpen, setDialogOpen] = useState(false)
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false)
  const [selectedTemplate, setSelectedTemplate] = useState<SMSTemplate | null>(null)
  const limit = 10

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors },
  } = useForm<TemplateFormData>({
    resolver: zodResolver(templateSchema),
  })

  const { data: templates, isLoading } = useQuery({
    queryKey: ['templates', page],
    queryFn: () => templateService.list({ page, limit }),
  })

  const createMutation = useMutation({
    mutationFn: templateService.create,
    onSuccess: () => {
      toast.success('Şablon başarıyla oluşturuldu')
      queryClient.invalidateQueries({ queryKey: ['templates'] })
      setDialogOpen(false)
      reset()
    },
    onError: () => {
      toast.error('Şablon oluşturulurken bir hata oluştu')
    },
  })

  const updateMutation = useMutation({
    mutationFn: ({ id, data }: { id: number; data: Partial<SMSTemplate> }) =>
      templateService.update(id, data),
    onSuccess: () => {
      toast.success('Şablon başarıyla güncellendi')
      queryClient.invalidateQueries({ queryKey: ['templates'] })
      setDialogOpen(false)
      setSelectedTemplate(null)
      reset()
    },
    onError: () => {
      toast.error('Şablon güncellenirken bir hata oluştu')
    },
  })

  const deleteMutation = useMutation({
    mutationFn: templateService.delete,
    onSuccess: () => {
      toast.success('Şablon başarıyla silindi')
      queryClient.invalidateQueries({ queryKey: ['templates'] })
      setDeleteDialogOpen(false)
      setSelectedTemplate(null)
    },
    onError: () => {
      toast.error('Şablon silinirken bir hata oluştu')
    },
  })

  const handleEdit = (template: SMSTemplate) => {
    setSelectedTemplate(template)
    reset({
      name: template.name,
      content: template.content,
      variables: template.variables || '',
    })
    setDialogOpen(true)
  }

  const handleDelete = (template: SMSTemplate) => {
    setSelectedTemplate(template)
    setDeleteDialogOpen(true)
  }

  const onSubmit = (data: TemplateFormData) => {
    if (selectedTemplate) {
      updateMutation.mutate({ id: selectedTemplate.id, data })
    } else {
      createMutation.mutate(data)
    }
  }

  const columns: Column<SMSTemplate>[] = [
    {
      key: 'name',
      header: 'Ad',
      render: (item) => (
        <div className="flex items-center gap-2">
          <FileText className="h-4 w-4 text-purple-500" />
          <span className="font-medium">{item.name}</span>
        </div>
      ),
    },
    {
      key: 'content',
      header: 'İçerik',
      render: (item) => (
        <span className="text-gray-500">{truncate(item.content, 50)}</span>
      ),
    },
    {
      key: 'variables',
      header: 'Değişkenler',
      render: (item) =>
        item.variables ? (
          <div className="flex flex-wrap gap-1">
            {item.variables.split(',').map((v, i) => (
              <Badge key={i} variant="secondary">
                {v.trim()}
              </Badge>
            ))}
          </div>
        ) : (
          <span className="text-gray-400">-</span>
        ),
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
      <PageHeader title="Şablonlar" description="SMS şablonlarını yönetin">
        <Button
          onClick={() => {
            setSelectedTemplate(null)
            reset()
            setDialogOpen(true)
          }}
        >
          <Plus className="mr-2 h-4 w-4" />
          Yeni Şablon
        </Button>
      </PageHeader>

      {isLoading ? (
        <TableSkeleton rows={10} columns={5} />
      ) : (
        <DataTable<SMSTemplate>
          columns={columns}
          data={(templates?.data ?? []) as (SMSTemplate & Record<string, unknown>)[]}
          currentPage={templates?.page}
          totalPages={templates?.total_pages}
          onPageChange={setPage}
          emptyTitle="Şablon bulunamadı"
          emptyDescription="Henüz şablon oluşturulmamış."
          keyExtractor={(item) => item.id}
        />
      )}

      <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
        <DialogContent className="max-w-xl">
          <DialogHeader>
            <DialogTitle>
              {selectedTemplate ? 'Şablon Düzenle' : 'Yeni Şablon Oluştur'}
            </DialogTitle>
          </DialogHeader>
          <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
            <Input
              {...register('name')}
              label="Şablon Adı"
              placeholder="ör: Hoş Geldiniz"
              error={errors.name?.message}
            />
            <Textarea
              {...register('content')}
              label="İçerik"
              placeholder="Merhaba {isim}, hoş geldiniz!"
              rows={6}
              error={errors.content?.message}
            />
            <Input
              {...register('variables')}
              label="Değişkenler (virgülle ayırın)"
              placeholder="isim, tarih, tutar"
            />
            <DialogFooter>
              <Button
                type="button"
                variant="outline"
                onClick={() => {
                  setDialogOpen(false)
                  setSelectedTemplate(null)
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
        title="Şablonu Sil"
        description={`"${selectedTemplate?.name}" şablonu silinecek. Bu işlem geri alınamaz.`}
        confirmLabel="Sil"
        onConfirm={() => {
          if (selectedTemplate) {
            deleteMutation.mutate(selectedTemplate.id)
          }
        }}
        isLoading={deleteMutation.isPending}
      />
    </div>
  )
}
