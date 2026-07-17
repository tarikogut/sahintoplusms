import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import {
  documentsService,
  DOCUMENT_TYPE_LABELS,
  type Document,
  type DocumentStatus,
} from '@/services/documents'
import { useAuthStore } from '@/store/auth-store'
import { PageHeader } from '@/components/shared/PageHeader'
import { DataTable, type Column } from '@/components/shared/DataTable'
import { TableSkeleton } from '@/components/shared/LoadingSkeleton'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { Select } from '@/components/ui/select'
import { Tabs, TabsList, TabsTrigger, TabsContent } from '@/components/ui/tabs'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
  DialogFooter,
} from '@/components/ui/dialog'
import { toast } from '@/components/ui/toast'
import { FileText, PlusCircle, CheckCircle, XCircle, Trash2, Eye } from 'lucide-react'

function formatDate(date: string) {
  return new Date(date).toLocaleDateString('tr-TR', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

const STATUS_CONFIG: Record<DocumentStatus, { label: string; variant: 'warning' | 'success' | 'destructive' }> = {
  PENDING: { label: 'Beklemede', variant: 'warning' },
  APPROVED: { label: 'Onaylandı', variant: 'success' },
  REJECTED: { label: 'Reddedildi', variant: 'destructive' },
}

const DOCUMENT_TYPE_OPTIONS = Object.entries(DOCUMENT_TYPE_LABELS).map(([value, label]) => ({
  value,
  label,
}))

const STATUS_FILTER_OPTIONS = [
  { value: '', label: 'Tüm Durumlar' },
  { value: 'PENDING', label: 'Beklemede' },
  { value: 'APPROVED', label: 'Onaylandı' },
  { value: 'REJECTED', label: 'Reddedildi' },
]

export default function DocumentsPage() {
  const queryClient = useQueryClient()
  const user = useAuthStore((s) => s.user)
  const isAdmin = user?.role === 'owner' || user?.role === 'admin'

  const [activeTab, setActiveTab] = useState(isAdmin ? 'all' : 'my')
  const [statusFilter, setStatusFilter] = useState('')
  const [page, setPage] = useState(1)

  const [createDialogOpen, setCreateDialogOpen] = useState(false)
  const [createTitle, setCreateTitle] = useState('')
  const [createType, setCreateType] = useState('')
  const [createDescription, setCreateDescription] = useState('')
  const [createUrl, setCreateUrl] = useState('')

  const [reviewDialogOpen, setReviewDialogOpen] = useState(false)
  const [reviewDoc, setReviewDoc] = useState<Document | null>(null)
  const [reviewNote, setReviewNote] = useState('')
  const [reviewAction, setReviewAction] = useState<'approve' | 'reject'>('approve')

  const [detailDialogOpen, setDetailDialogOpen] = useState(false)
  const [detailDoc, setDetailDoc] = useState<Document | null>(null)

  const perPage = 20

  const { data: allDocsData, isLoading: allDocsLoading } = useQuery({
    queryKey: ['documents-all', page, statusFilter],
    queryFn: () => documentsService.getAllDocuments(page, perPage, statusFilter || undefined),
    enabled: isAdmin && activeTab === 'all',
  })

  const { data: myDocsData, isLoading: myDocsLoading } = useQuery({
    queryKey: ['documents-my', page, statusFilter],
    queryFn: () => documentsService.getMyDocuments(page, perPage, statusFilter || undefined),
    enabled: activeTab === 'my',
  })

  const docsData = activeTab === 'all' ? allDocsData : myDocsData
  const isLoading = activeTab === 'all' ? allDocsLoading : myDocsLoading

  const documents = docsData?.data ?? []
  const totalPages = docsData?.total_pages ?? 1

  const createMutation = useMutation({
    mutationFn: documentsService.create,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['documents-all'] })
      queryClient.invalidateQueries({ queryKey: ['documents-my'] })
      toast.success('Evrak başarıyla oluşturuldu')
      closeCreateDialog()
    },
    onError: (err: Error) => toast.error(err.message || 'Evrak oluşturulurken bir hata oluştu'),
  })

  const approveMutation = useMutation({
    mutationFn: ({ id, note }: { id: number; note?: string }) =>
      documentsService.approve(id, note),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['documents-all'] })
      queryClient.invalidateQueries({ queryKey: ['documents-my'] })
      toast.success('Evrak onaylandı')
      closeReviewDialog()
    },
    onError: (err: Error) => toast.error(err.message || 'Onaylama sırasında bir hata oluştu'),
  })

  const rejectMutation = useMutation({
    mutationFn: ({ id, note }: { id: number; note?: string }) =>
      documentsService.reject(id, note),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['documents-all'] })
      queryClient.invalidateQueries({ queryKey: ['documents-my'] })
      toast.success('Evrak reddedildi')
      closeReviewDialog()
    },
    onError: (err: Error) => toast.error(err.message || 'Reddetme sırasında bir hata oluştu'),
  })

  const deleteMutation = useMutation({
    mutationFn: documentsService.delete,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['documents-all'] })
      queryClient.invalidateQueries({ queryKey: ['documents-my'] })
      toast.success('Evrak silindi')
    },
    onError: (err: Error) => toast.error(err.message || 'Silme sırasında bir hata oluştu'),
  })

  function closeCreateDialog() {
    setCreateDialogOpen(false)
    setCreateTitle('')
    setCreateType('')
    setCreateDescription('')
    setCreateUrl('')
  }

  function closeReviewDialog() {
    setReviewDialogOpen(false)
    setReviewDoc(null)
    setReviewNote('')
  }

  function handleCreate() {
    if (!createTitle.trim()) {
      toast.error('Lütfen evrak başlığı girin')
      return
    }
    if (!createType) {
      toast.error('Lütfen evrak türü seçin')
      return
    }
    createMutation.mutate({
      title: createTitle.trim(),
      type: createType,
      description: createDescription.trim() || undefined,
      file_url: createUrl.trim() || undefined,
    })
  }

  function handleReview() {
    if (!reviewDoc) return
    if (reviewAction === 'approve') {
      approveMutation.mutate({ id: reviewDoc.id, note: reviewNote.trim() || undefined })
    } else {
      rejectMutation.mutate({ id: reviewDoc.id, note: reviewNote.trim() || undefined })
    }
  }

  function openReviewDialog(doc: Document, action: 'approve' | 'reject') {
    setReviewDoc(doc)
    setReviewAction(action)
    setReviewNote('')
    setReviewDialogOpen(true)
  }

  function openDetailDialog(doc: Document) {
    setDetailDoc(doc)
    setDetailDialogOpen(true)
  }

  function handleDelete(id: number) {
    if (!confirm('Bu evrakı silmek istediğinizden emin misiniz?')) return
    deleteMutation.mutate(id)
  }

  const documentColumns: Column<Record<string, unknown>>[] = [
    ...(isAdmin && activeTab === 'all'
      ? [
          {
            key: 'account_name',
            header: 'Hesap',
            render: (item: Record<string, unknown>) => (
              <span className="font-medium text-gray-900">
                {(item as unknown as Document).account_name}
              </span>
            ),
          },
        ]
      : []),
    ...(isAdmin && activeTab === 'all'
      ? [
          {
            key: 'user_name',
            header: 'Kullanıcı',
          },
        ]
      : []),
    {
      key: 'title',
      header: 'Başlık',
      render: (item: Record<string, unknown>) => (
        <span className="font-medium text-gray-900">
          {(item as unknown as Document).title}
        </span>
      ),
    },
    {
      key: 'type',
      header: 'Tür',
      render: (item: Record<string, unknown>) => (
        <Badge variant="secondary">
          {DOCUMENT_TYPE_LABELS[(item as unknown as Document).type] || (item as unknown as Document).type}
        </Badge>
      ),
    },
    {
      key: 'status',
      header: 'Durum',
      render: (item: Record<string, unknown>) => {
        const doc = item as unknown as Document
        const config = STATUS_CONFIG[doc.status]
        return <Badge variant={config.variant}>{config.label}</Badge>
      },
    },
    {
      key: 'created_at',
      header: 'Tarih',
      render: (item: Record<string, unknown>) => (
        <span className="text-sm text-gray-500">
          {formatDate((item as unknown as Document).created_at)}
        </span>
      ),
    },
    {
      key: 'actions',
      header: '',
      className: 'text-right',
      render: (item: Record<string, unknown>) => {
        const doc = item as unknown as Document
        return (
          <div className="flex items-center justify-end gap-1">
            <Button
              variant="ghost"
              size="icon"
              onClick={(e) => {
                e.stopPropagation()
                openDetailDialog(doc)
              }}
              title="Detay"
            >
              <Eye className="h-4 w-4 text-gray-500" />
            </Button>
            {isAdmin && doc.status === 'PENDING' && (
              <>
                <Button
                  variant="ghost"
                  size="icon"
                  onClick={(e) => {
                    e.stopPropagation()
                    openReviewDialog(doc, 'approve')
                  }}
                  title="Onayla"
                >
                  <CheckCircle className="h-4 w-4 text-green-600" />
                </Button>
                <Button
                  variant="ghost"
                  size="icon"
                  onClick={(e) => {
                    e.stopPropagation()
                    openReviewDialog(doc, 'reject')
                  }}
                  title="Reddet"
                >
                  <XCircle className="h-4 w-4 text-red-600" />
                </Button>
              </>
            )}
            {!isAdmin && doc.status === 'PENDING' && (
              <Button
                variant="ghost"
                size="icon"
                onClick={(e) => {
                  e.stopPropagation()
                  handleDelete(doc.id)
                }}
                title="Sil"
              >
                <Trash2 className="h-4 w-4 text-red-500" />
              </Button>
            )}
          </div>
        )
      },
    },
  ]

  return (
    <div className="space-y-6">
      <PageHeader
        title="Evraklar"
        description="Evraklarınızı yönetin ve takip edin"
        action={
          activeTab === 'my'
            ? {
                label: 'Yeni Evrak',
                onClick: () => setCreateDialogOpen(true),
              }
            : undefined
        }
      />

      <Tabs value={activeTab} onValueChange={(v) => { setActiveTab(v); setPage(1); setStatusFilter('') }}>
        <TabsList>
          {isAdmin && <TabsTrigger triggerValue="all">Tüm Evraklar</TabsTrigger>}
          <TabsTrigger triggerValue="my">Benim Evraklarım</TabsTrigger>
        </TabsList>

        <TabsContent contentValue="all" value={activeTab}>
          <Card>
            <CardHeader>
              <div className="flex items-center justify-between">
                <CardTitle className="flex items-center gap-2">
                  <FileText className="h-5 w-5 text-purple-600" />
                  Tüm Evraklar
                </CardTitle>
                <div className="flex items-center gap-3">
                  <Select
                    options={STATUS_FILTER_OPTIONS}
                    value={statusFilter}
                    onChange={(e) => {
                      setStatusFilter(e.target.value)
                      setPage(1)
                    }}
                    className="w-40"
                  />
                </div>
              </div>
            </CardHeader>
            <CardContent>
              {allDocsLoading ? (
                <TableSkeleton rows={8} columns={6} />
              ) : (
                <DataTable
                  columns={documentColumns}
                  data={documents as unknown as Record<string, unknown>[]}
                  currentPage={page}
                  totalPages={totalPages}
                  onPageChange={setPage}
                  emptyTitle="Evrak bulunamadı"
                  emptyDescription="Henüz evrak eklenmemiş"
                  keyExtractor={(item) => (item as unknown as Document).id}
                  onRowClick={(item) => openDetailDialog(item as unknown as Document)}
                />
              )}
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent contentValue="my" value={activeTab}>
          <Card>
            <CardHeader>
              <div className="flex items-center justify-between">
                <CardTitle className="flex items-center gap-2">
                  <FileText className="h-5 w-5 text-purple-600" />
                  Benim Evraklarım
                </CardTitle>
                <div className="flex items-center gap-3">
                  <Select
                    options={STATUS_FILTER_OPTIONS}
                    value={statusFilter}
                    onChange={(e) => {
                      setStatusFilter(e.target.value)
                      setPage(1)
                    }}
                    className="w-40"
                  />
                </div>
              </div>
            </CardHeader>
            <CardContent>
              {myDocsLoading ? (
                <TableSkeleton rows={8} columns={5} />
              ) : (
                <DataTable
                  columns={documentColumns}
                  data={documents as unknown as Record<string, unknown>[]}
                  currentPage={page}
                  totalPages={totalPages}
                  onPageChange={setPage}
                  emptyTitle="Evrak bulunamadı"
                  emptyDescription="Henüz evrak eklenmemiş. Yeni bir evrak oluşturun."
                  keyExtractor={(item) => (item as unknown as Document).id}
                  onRowClick={(item) => openDetailDialog(item as unknown as Document)}
                />
              )}
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>

      {/* Create Document Dialog */}
      <Dialog open={createDialogOpen} onOpenChange={setCreateDialogOpen}>
        <DialogContent onClose={closeCreateDialog}>
          <DialogHeader>
            <DialogTitle>Yeni Evrak Oluştur</DialogTitle>
            <DialogDescription>
              Yeni bir evrak eklemek için formu doldurun.
            </DialogDescription>
          </DialogHeader>

          <div className="space-y-4 py-2">
            <Input
              label="Evrak Başlığı"
              value={createTitle}
              onChange={(e) => setCreateTitle(e.target.value)}
              placeholder="Örn: Sözleşme 2024"
            />

            <Select
              label="Evrak Türü"
              options={DOCUMENT_TYPE_OPTIONS}
              value={createType}
              onChange={(e) => setCreateType(e.target.value)}
              placeholder="Tür seçin..."
            />

            <Textarea
              label="Açıklama"
              value={createDescription}
              onChange={(e) => setCreateDescription(e.target.value)}
              placeholder="Evrak hakkında açıklama..."
              rows={3}
            />

            <Input
              label="Dosya URL (Opsiyonel)"
              value={createUrl}
              onChange={(e) => setCreateUrl(e.target.value)}
              placeholder="https://..."
            />
          </div>

          <DialogFooter>
            <Button variant="outline" onClick={closeCreateDialog}>
              İptal
            </Button>
            <Button
              onClick={handleCreate}
              disabled={createMutation.isPending}
            >
              {createMutation.isPending ? 'Oluşturuluyor...' : 'Oluştur'}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Review Dialog */}
      <Dialog open={reviewDialogOpen} onOpenChange={setReviewDialogOpen}>
        <DialogContent onClose={closeReviewDialog}>
          <DialogHeader>
            <DialogTitle>
              {reviewAction === 'approve' ? 'Evrak Onayı' : 'Evrak Reddi'}
            </DialogTitle>
            <DialogDescription>
              {reviewDoc?.title} - {reviewDoc && DOCUMENT_TYPE_LABELS[reviewDoc.type]}
            </DialogDescription>
          </DialogHeader>

          <div className="space-y-4 py-2">
            <Textarea
              label={reviewAction === 'approve' ? 'Onay Notu (Opsiyonel)' : 'Red Notu (Opsiyonel)'}
              value={reviewNote}
              onChange={(e) => setReviewNote(e.target.value)}
              placeholder={
                reviewAction === 'approve'
                  ? 'Onay açıklaması...'
                  : 'Red nedeni...'
              }
              rows={3}
            />
          </div>

          <DialogFooter>
            <Button variant="outline" onClick={closeReviewDialog}>
              İptal
            </Button>
            <Button
              variant={reviewAction === 'approve' ? 'default' : 'destructive'}
              onClick={handleReview}
              disabled={approveMutation.isPending || rejectMutation.isPending}
            >
              {(approveMutation.isPending || rejectMutation.isPending)
                ? 'İşleniyor...'
                : reviewAction === 'approve'
                  ? 'Onayla'
                  : 'Reddet'}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Detail Dialog */}
      <Dialog open={detailDialogOpen} onOpenChange={setDetailDialogOpen}>
        <DialogContent onClose={() => setDetailDialogOpen(false)}>
          <DialogHeader>
            <DialogTitle>Evrak Detayı</DialogTitle>
          </DialogHeader>

          {detailDoc && (
            <div className="space-y-4 py-2">
              <div className="grid grid-cols-2 gap-4">
                <div>
                  <p className="text-sm font-medium text-gray-500">Başlık</p>
                  <p className="mt-1 text-sm text-gray-900">{detailDoc.title}</p>
                </div>
                <div>
                  <p className="text-sm font-medium text-gray-500">Tür</p>
                  <Badge variant="secondary" className="mt-1">
                    {DOCUMENT_TYPE_LABELS[detailDoc.type] || detailDoc.type}
                  </Badge>
                </div>
                <div>
                  <p className="text-sm font-medium text-gray-500">Durum</p>
                  <Badge variant={STATUS_CONFIG[detailDoc.status].variant} className="mt-1">
                    {STATUS_CONFIG[detailDoc.status].label}
                  </Badge>
                </div>
                <div>
                  <p className="text-sm font-medium text-gray-500">Oluşturan</p>
                  <p className="mt-1 text-sm text-gray-900">{detailDoc.user_name}</p>
                </div>
                <div>
                  <p className="text-sm font-medium text-gray-500">Hesap</p>
                  <p className="mt-1 text-sm text-gray-900">{detailDoc.account_name}</p>
                </div>
                <div>
                  <p className="text-sm font-medium text-gray-500">Oluşturulma Tarihi</p>
                  <p className="mt-1 text-sm text-gray-900">{formatDate(detailDoc.created_at)}</p>
                </div>
              </div>

              {detailDoc.description && (
                <div>
                  <p className="text-sm font-medium text-gray-500">Açıklama</p>
                  <p className="mt-1 text-sm text-gray-900">{detailDoc.description}</p>
                </div>
              )}

              {detailDoc.file_url && (
                <div>
                  <p className="text-sm font-medium text-gray-500">Dosya</p>
                  <a
                    href={detailDoc.file_url}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="mt-1 inline-flex items-center text-sm text-purple-600 hover:underline"
                  >
                    <FileText className="mr-1 h-4 w-4" />
                    Dosyayı Aç
                  </a>
                </div>
              )}

              {detailDoc.review_note && (
                <div>
                  <p className="text-sm font-medium text-gray-500">İnceleme Notu</p>
                  <p className="mt-1 text-sm text-gray-900">{detailDoc.review_note}</p>
                </div>
              )}

              {detailDoc.reviewed_at && (
                <div>
                  <p className="text-sm font-medium text-gray-500">İnceleme Tarihi</p>
                  <p className="mt-1 text-sm text-gray-900">{formatDate(detailDoc.reviewed_at)}</p>
                </div>
              )}

              {detailDoc.status === 'PENDING' && isAdmin && (
                <div className="flex gap-2 pt-2">
                  <Button
                    className="flex-1 bg-green-600 hover:bg-green-700"
                    onClick={() => {
                      setDetailDialogOpen(false)
                      openReviewDialog(detailDoc, 'approve')
                    }}
                  >
                    <CheckCircle className="mr-2 h-4 w-4" />
                    Onayla
                  </Button>
                  <Button
                    variant="destructive"
                    className="flex-1"
                    onClick={() => {
                      setDetailDialogOpen(false)
                      openReviewDialog(detailDoc, 'reject')
                    }}
                  >
                    <XCircle className="mr-2 h-4 w-4" />
                    Reddet
                  </Button>
                </div>
              )}
            </div>
          )}

          <DialogFooter>
            <Button variant="outline" onClick={() => setDetailDialogOpen(false)}>
              Kapat
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}
