import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { Plus, Pencil, Trash2, Users, FolderOpen } from 'lucide-react'
import { PageHeader } from '@/components/shared/PageHeader'
import { ConfirmDialog } from '@/components/shared/ConfirmDialog'
import { EmptyState } from '@/components/shared/EmptyState'
import { StatsCardSkeleton } from '@/components/shared/LoadingSkeleton'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Card, CardContent } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog'
import { phonebookService } from '@/services/phonebook'
import type { Group } from '@/types'

const groupSchema = z.object({
  name: z.string().min(2, 'Grup adı en az 2 karakter olmalıdır'),
})
type GroupFormData = z.infer<typeof groupSchema>

export default function GroupsPage() {
  const queryClient = useQueryClient()
  const [dialogOpen, setDialogOpen] = useState(false)
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false)
  const [selectedGroup, setSelectedGroup] = useState<Group | null>(null)

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors },
  } = useForm<GroupFormData>({
    resolver: zodResolver(groupSchema),
  })

  const { data: groups, isLoading } = useQuery({
    queryKey: ['groups'],
    queryFn: () => phonebookService.listGroups({ limit: 100 }),
  })

  const createMutation = useMutation({
    mutationFn: phonebookService.createGroup,
    onSuccess: () => {
      toast.success('Grup başarıyla oluşturuldu')
      queryClient.invalidateQueries({ queryKey: ['groups'] })
      setDialogOpen(false)
      reset()
    },
    onError: () => {
      toast.error('Grup oluşturulurken bir hata oluştu')
    },
  })

  const updateMutation = useMutation({
    mutationFn: ({ id, data }: { id: number; data: Partial<Group> }) =>
      phonebookService.updateGroup(id, data),
    onSuccess: () => {
      toast.success('Grup başarıyla güncellendi')
      queryClient.invalidateQueries({ queryKey: ['groups'] })
      setDialogOpen(false)
      setSelectedGroup(null)
      reset()
    },
    onError: () => {
      toast.error('Grup güncellenirken bir hata oluştu')
    },
  })

  const deleteMutation = useMutation({
    mutationFn: phonebookService.deleteGroup,
    onSuccess: () => {
      toast.success('Grup başarıyla silindi')
      queryClient.invalidateQueries({ queryKey: ['groups'] })
      setDeleteDialogOpen(false)
      setSelectedGroup(null)
    },
    onError: () => {
      toast.error('Grup silinirken bir hata oluştu')
    },
  })

  const handleEdit = (group: Group) => {
    setSelectedGroup(group)
    reset({ name: group.name })
    setDialogOpen(true)
  }

  const handleDelete = (group: Group) => {
    setSelectedGroup(group)
    setDeleteDialogOpen(true)
  }

  const onSubmit = (data: GroupFormData) => {
    if (selectedGroup) {
      updateMutation.mutate({ id: selectedGroup.id, data })
    } else {
      createMutation.mutate(data)
    }
  }

  return (
    <div className="space-y-6">
      <PageHeader title="Gruplar" description="Kişi gruplarını yönetin">
        <Button
          onClick={() => {
            setSelectedGroup(null)
            reset()
            setDialogOpen(true)
          }}
        >
          <Plus className="mr-2 h-4 w-4" />
          Yeni Grup
        </Button>
      </PageHeader>

      {isLoading ? (
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {Array.from({ length: 6 }).map((_, i) => (
            <StatsCardSkeleton key={i} />
          ))}
        </div>
      ) : groups?.data.length === 0 ? (
        <EmptyState
          icon={<FolderOpen className="h-8 w-8 text-gray-400" />}
          title="Grup bulunamadı"
          description="Henüz grup oluşturulmamış."
          action={{
            label: 'Yeni Grup Oluştur',
            onClick: () => {
              setSelectedGroup(null)
              reset()
              setDialogOpen(true)
            },
          }}
        />
      ) : (
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {groups?.data.map((group) => (
            <Card key={group.id} className="transition-shadow hover:shadow-md">
              <CardContent className="p-6">
                <div className="flex items-start justify-between">
                  <div className="flex items-center gap-3">
                    <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-purple-100">
                      <Users className="h-5 w-5 text-purple-600" />
                    </div>
                    <div>
                      <h3 className="font-semibold text-gray-900">{group.name}</h3>
                      <p className="text-sm text-gray-500">
                        {group.contacts?.length ?? 0} kişi
                      </p>
                    </div>
                  </div>
                  <div className="flex items-center gap-1">
                    <Button variant="ghost" size="icon" onClick={() => handleEdit(group)}>
                      <Pencil className="h-4 w-4" />
                    </Button>
                    <Button variant="ghost" size="icon" onClick={() => handleDelete(group)}>
                      <Trash2 className="h-4 w-4 text-red-500" />
                    </Button>
                  </div>
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      )}

      <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>
              {selectedGroup ? 'Grup Düzenle' : 'Yeni Grup Oluştur'}
            </DialogTitle>
          </DialogHeader>
          <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
            <Input
              {...register('name')}
              label="Grup Adı"
              placeholder="Grup adı girin"
              error={errors.name?.message}
            />
            <DialogFooter>
              <Button
                type="button"
                variant="outline"
                onClick={() => {
                  setDialogOpen(false)
                  setSelectedGroup(null)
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
        title="Grubu Sil"
        description={`"${selectedGroup?.name}" grubu silinecek. Bu işlem geri alınamaz.`}
        confirmLabel="Sil"
        onConfirm={() => {
          if (selectedGroup) {
            deleteMutation.mutate(selectedGroup.id)
          }
        }}
        isLoading={deleteMutation.isPending}
      />
    </div>
  )
}
