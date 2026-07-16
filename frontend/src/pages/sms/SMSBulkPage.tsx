import { useState, useCallback } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import {
  Upload,
  FileText,
  Download,
  Trash2,
  Send,
  FileSpreadsheet,
  File,
} from 'lucide-react'
import { PageHeader } from '@/components/shared/PageHeader'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { Select } from '@/components/ui/select'
import { Label } from '@/components/ui/label'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Progress } from '@/components/ui/progress'
import { EmptyState } from '@/components/shared/EmptyState'
import { smsService } from '@/services/sms'
import { templateService } from '@/services/templates'
import { formatNumber } from '@/utils/formatters'

interface UploadedFile {
  file: File
  preview: string[]
  totalNumbers: number
}

export default function SMSBulkPage() {
  const queryClient = useQueryClient()
  const [uploadedFile, setUploadedFile] = useState<UploadedFile | null>(null)
  const [message, setMessage] = useState('')
  const [senderId, setSenderId] = useState('')
  const [batchName, setBatchName] = useState('')

  const { data: templates } = useQuery({
    queryKey: ['templates'],
    queryFn: () => templateService.list({ limit: 100 }),
  })

  const uploadMutation = useMutation({
    mutationFn: ({ file, senderId, message, name }: { file: File; senderId: string; message: string; name?: string }) =>
      smsService.uploadExcel(file, senderId, message, name),
    onSuccess: () => {
      toast.success('Toplu SMS başarıyla gönderildi')
      queryClient.invalidateQueries({ queryKey: ['sms-list'] })
      setUploadedFile(null)
      setMessage('')
      setSenderId('')
      setBatchName('')
    },
    onError: () => {
      toast.error('Toplu SMS gönderilirken bir hata oluştu')
    },
  })

  const handleDrop = useCallback((e: React.DragEvent) => {
    e.preventDefault()
    const file = e.dataTransfer.files[0]
    if (file) processFile(file)
  }, [])

  const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0]
    if (file) processFile(file)
  }

  const processFile = (file: File) => {
    const validTypes = [
      'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
      'text/csv',
      'application/csv',
    ]
    if (!validTypes.includes(file.type) && !file.name.endsWith('.xlsx') && !file.name.endsWith('.csv')) {
      toast.error('Sadece .xlsx ve .csv dosyaları kabul edilmektedir')
      return
    }

    const reader = new FileReader()
    reader.onload = (event) => {
      const text = event.target?.result as string
      const lines = text.split('\n').filter((line) => line.trim())
      const preview = lines.slice(0, 10)
      setUploadedFile({
        file,
        preview,
        totalNumbers: lines.length,
      })
    }
    reader.readAsText(file)
  }

  const handleSend = () => {
    if (!uploadedFile || !senderId || !message) {
      toast.error('Lütfen tüm alanları doldurun')
      return
    }

    const ext = uploadedFile.file.name.split('.').pop()
    const uploadFn = ext === 'csv' ? smsService.uploadCSV : smsService.uploadExcel

    uploadMutation.mutate({
      file: uploadedFile.file,
      senderId,
      message,
      name: batchName || undefined,
    })
  }

  const handleTemplateSelect = (templateId: string) => {
    const template = templates?.data.find((t) => t.id === Number(templateId))
    if (template) {
      setMessage(template.content)
    }
  }

  return (
    <div className="space-y-6">
      <PageHeader title="Toplu SMS" description="Excel veya CSV dosyası ile toplu SMS gönderin" />

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Upload className="h-5 w-5" />
              Dosya Yükle
            </CardTitle>
          </CardHeader>
          <CardContent>
            {uploadedFile ? (
              <div className="space-y-4">
                <div className="flex items-center justify-between rounded-lg border border-green-200 bg-green-50 p-4">
                  <div className="flex items-center gap-3">
                    <FileSpreadsheet className="h-8 w-8 text-green-600" />
                    <div>
                      <p className="font-medium text-green-900">{uploadedFile.file.name}</p>
                      <p className="text-sm text-green-700">
                        {formatNumber(uploadedFile.totalNumbers)} numara yüklendi
                      </p>
                    </div>
                  </div>
                  <Button
                    variant="ghost"
                    size="icon"
                    onClick={() => setUploadedFile(null)}
                  >
                    <Trash2 className="h-4 w-4 text-red-500" />
                  </Button>
                </div>
                <div>
                  <Label className="text-sm font-medium">Numara Önizleme (İlk 10)</Label>
                  <div className="mt-2 max-h-48 overflow-y-auto rounded-lg border p-3">
                    {uploadedFile.preview.map((num, idx) => (
                      <div
                        key={idx}
                        className="flex items-center gap-2 border-b border-gray-100 py-1 text-sm last:border-0"
                      >
                        <span className="text-gray-400">{idx + 1}.</span>
                        <span>{num.trim()}</span>
                      </div>
                    ))}
                  </div>
                </div>
              </div>
            ) : (
              <div
                onDrop={handleDrop}
                onDragOver={(e) => e.preventDefault()}
                className="flex flex-col items-center justify-center rounded-lg border-2 border-dashed border-gray-300 py-12 text-center transition-colors hover:border-purple-400 hover:bg-purple-50"
              >
                <Upload className="mb-4 h-12 w-12 text-gray-400" />
                <p className="text-lg font-medium text-gray-700">
                  Dosyayı sürükle ve bırak
                </p>
                <p className="mt-1 text-sm text-gray-500">
                  veya
                </p>
                <label className="mt-2 cursor-pointer">
                  <input
                    type="file"
                    accept=".xlsx,.csv"
                    className="hidden"
                    onChange={handleFileChange}
                  />
                  <span className="inline-flex items-center gap-2 rounded-lg bg-purple-600 px-4 py-2 text-sm font-medium text-white hover:bg-purple-700">
                    <File className="h-4 w-4" />
                    Dosya Seç
                  </span>
                </label>
                <p className="mt-3 text-xs text-gray-400">
                  Desteklenen formatlar: .xlsx, .csv
                </p>
              </div>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Mesaj ve Ayarlar</CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <div>
              <Select
                label="Şablon (İsteğe bağlı)"
                placeholder="Bir şablon seçin"
                options={
                  templates?.data.map((t) => ({
                    value: t.id.toString(),
                    label: t.name,
                  })) || []
                }
                onChange={(e) => handleTemplateSelect(e.target.value)}
              />
            </div>
            <div>
              <Textarea
                label="Mesaj"
                value={message}
                onChange={(e) => setMessage(e.target.value)}
                placeholder="Mesajınızı yazın..."
                rows={6}
              />
            </div>
            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
              <Input
                label="Gönderici Adı"
                value={senderId}
                onChange={(e) => setSenderId(e.target.value)}
                placeholder="ör: SAHINTOPLO"
              />
              <Input
                label="Parti Adı (İsteğe bağlı)"
                value={batchName}
                onChange={(e) => setBatchName(e.target.value)}
                placeholder="ör: Kampanya 2024"
              />
            </div>
          </CardContent>
        </Card>
      </div>

      <div className="flex justify-end">
        <Button
          onClick={handleSend}
          disabled={!uploadedFile || !senderId || !message || uploadMutation.isPending}
          size="lg"
        >
          {uploadMutation.isPending ? (
            <>
              <div className="mr-2 h-4 w-4 animate-spin rounded-full border-2 border-white border-t-transparent" />
              Gönderiliyor...
            </>
          ) : (
            <>
              <Send className="mr-2 h-4 w-4" />
              Toplu Gönder
            </>
          )}
        </Button>
      </div>
    </div>
  )
}
