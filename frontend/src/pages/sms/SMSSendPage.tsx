import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import {
  Send,
  Save,
  Users,
  BookOpen,
  UsersRound,
  Search,
  Clock,
  Zap,
} from 'lucide-react'
import { PageHeader } from '@/components/shared/PageHeader'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { Select } from '@/components/ui/select'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { smsService } from '@/services/sms'
import { templateService } from '@/services/templates'
import { phonebookService } from '@/services/phonebook'
import { countSMS } from '@/utils/sms-counter'

const sendSchema = z.object({
  recipient_type: z.enum(['numbers', 'phonebook', 'groups']),
  recipients: z.string().min(1, 'Alıcı bilgisi giriniz'),
  message: z.string().min(1, 'Mesaj boş olamaz').max(1600, 'Mesaj çok uzun'),
  template_id: z.string().optional(),
  sender_id: z.string().min(1, 'Gönderici adı giriniz'),
  send_type: z.enum(['now', 'scheduled']),
  scheduled_at: z.string().optional(),
})

type SendFormData = z.infer<typeof sendSchema>

export default function SMSSendPage() {
  const queryClient = useQueryClient()
  const [sendType, setSendType] = useState<'now' | 'scheduled'>('now')

  const {
    register,
    handleSubmit,
    watch,
    setValue,
    formState: { errors },
  } = useForm<SendFormData>({
    resolver: zodResolver(sendSchema),
    defaultValues: {
      recipient_type: 'numbers',
      recipients: '',
      message: '',
      sender_id: '',
      send_type: 'now',
    },
  })

  const message = watch('message')
  const recipientType = watch('recipient_type')
  const smsCount = countSMS(message || '')

  const { data: templates } = useQuery({
    queryKey: ['templates'],
    queryFn: () => templateService.list({ limit: 100 }),
  })

  const { data: contacts } = useQuery({
    queryKey: ['contacts-search'],
    queryFn: () => phonebookService.searchContacts(''),
    enabled: recipientType === 'phonebook',
  })

  const { data: groups } = useQuery({
    queryKey: ['groups'],
    queryFn: () => phonebookService.listGroups({ limit: 100 }),
    enabled: recipientType === 'groups',
  })

  const sendMutation = useMutation({
    mutationFn: smsService.send,
    onSuccess: () => {
      toast.success('SMS başarıyla gönderildi')
      queryClient.invalidateQueries({ queryKey: ['sms-list'] })
    },
    onError: () => {
      toast.error('SMS gönderilirken bir hata oluştu')
    },
  })

  const draftMutation = useMutation({
    mutationFn: smsService.send,
    onSuccess: () => {
      toast.success('Taslak kaydedildi')
    },
    onError: () => {
      toast.error('Taslak kaydedilirken bir hata oluştu')
    },
  })

  const onSubmit = (data: SendFormData) => {
    const recipients = data.recipients
      .split('\n')
      .map((r) => r.trim())
      .filter(Boolean)

    for (const recipient of recipients) {
      sendMutation.mutate({
        sender_id: data.sender_id,
        recipient,
        message: data.message,
        scheduled_at: data.send_type === 'scheduled' ? data.scheduled_at : undefined,
      })
    }
  }

  const handleSaveDraft = () => {
    const data = {
      sender_id: watch('sender_id'),
      recipient: watch('recipients').split('\n')[0] || '',
      message: watch('message'),
    }
    draftMutation.mutate(data)
  }

  const handleTemplateSelect = (templateId: string) => {
    const template = templates?.data.find((t) => t.id === Number(templateId))
    if (template) {
      setValue('message', template.content)
    }
  }

  return (
    <div className="space-y-6">
      <PageHeader title="SMS Gönder" description="Tek SMS veya toplu SMS gönderimi yapın" />

      <form onSubmit={handleSubmit(onSubmit)} className="space-y-6">
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <span className="flex h-6 w-6 items-center justify-center rounded-full bg-purple-100 text-xs font-bold text-purple-700">
                1
              </span>
              Alıcılar
            </CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
              <button
                type="button"
                onClick={() => setValue('recipient_type', 'numbers')}
                className={`flex items-center gap-3 rounded-lg border-2 p-4 text-left transition-colors ${
                  recipientType === 'numbers'
                    ? 'border-purple-500 bg-purple-50'
                    : 'border-gray-200 hover:border-gray-300'
                }`}
              >
                <Users className="h-5 w-5 text-purple-600" />
                <div>
                  <p className="font-medium">Numara Listesi</p>
                  <p className="text-xs text-gray-500">Numaraları yapıştırın</p>
                </div>
              </button>
              <button
                type="button"
                onClick={() => setValue('recipient_type', 'phonebook')}
                className={`flex items-center gap-3 rounded-lg border-2 p-4 text-left transition-colors ${
                  recipientType === 'phonebook'
                    ? 'border-purple-500 bg-purple-50'
                    : 'border-gray-200 hover:border-gray-300'
                }`}
              >
                <BookOpen className="h-5 w-5 text-purple-600" />
                <div>
                  <p className="font-medium">Rehberden Seç</p>
                  <p className="text-xs text-gray-500">Rehberden kişileri seçin</p>
                </div>
              </button>
              <button
                type="button"
                onClick={() => setValue('recipient_type', 'groups')}
                className={`flex items-center gap-3 rounded-lg border-2 p-4 text-left transition-colors ${
                  recipientType === 'groups'
                    ? 'border-purple-500 bg-purple-50'
                    : 'border-gray-200 hover:border-gray-300'
                }`}
              >
                <UsersRound className="h-5 w-5 text-purple-600" />
                <div>
                  <p className="font-medium">Grup Seç</p>
                  <p className="text-xs text-gray-500">Grup seçerek gönderin</p>
                </div>
              </button>
            </div>

            {recipientType === 'numbers' && (
              <div>
                <Label>Telefon Numaraları (Her satıra bir numara)</Label>
                <Textarea
                  {...register('recipients')}
                  placeholder={'05321234567\n05337654321\n05341112233'}
                  rows={6}
                  error={errors.recipients?.message}
                />
              </div>
            )}

            {recipientType === 'phonebook' && (
              <div className="space-y-3">
                <div className="relative">
                  <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-gray-400" />
                  <Input
                    placeholder="Rehberde ara..."
                    className="pl-10"
                    onChange={(e) => {
                      const query = e.target.value
                      if (query.length >= 2) {
                        phonebookService.searchContacts(query)
                      }
                    }}
                  />
                </div>
                {contacts && (
                  <div className="max-h-48 overflow-y-auto rounded-lg border p-2">
                    {contacts.map((contact) => (
                      <label
                        key={contact.id}
                        className="flex items-center gap-2 rounded p-2 hover:bg-gray-50"
                      >
                        <input type="checkbox" className="rounded" />
                        <span className="text-sm">
                          {contact.first_name} {contact.last_name} - {contact.phone}
                        </span>
                      </label>
                    ))}
                  </div>
                )}
              </div>
            )}

            {recipientType === 'groups' && (
              <div>
                <Label>Grup Seç</Label>
                <Select
                  {...register('recipients')}
                  placeholder="Bir grup seçin"
                  options={
                    groups?.data.map((g) => ({
                      value: g.id.toString(),
                      label: `${g.name} (${g.contacts?.length ?? 0} kişi)`,
                    })) || []
                  }
                />
              </div>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <span className="flex h-6 w-6 items-center justify-center rounded-full bg-purple-100 text-xs font-bold text-purple-700">
                2
              </span>
              Mesaj İçeriği
            </CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <div>
              <Label>Şablon (İsteğe bağlı)</Label>
              <Select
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
              <div className="flex items-center justify-between mb-1">
                <Label>Mesaj</Label>
                <div className="flex items-center gap-2">
                  <Badge variant="secondary">
                    {smsCount.charCount}/{smsCount.maxLength}
                  </Badge>
                  <Badge variant={smsCount.parts > 1 ? 'destructive' : 'default'}>
                    {smsCount.parts} SMS
                  </Badge>
                </div>
              </div>
              <Textarea
                {...register('message')}
                placeholder="Mesajınızı yazın..."
                rows={6}
                error={errors.message?.message}
              />
              <div className="mt-1 flex items-center gap-4 text-xs text-gray-500">
                <span>Kodlama: {smsCount.encoding}</span>
                <span>Karakter: {smsCount.charCount}</span>
                <span>Bölüm: {smsCount.parts}</span>
              </div>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <span className="flex h-6 w-6 items-center justify-center rounded-full bg-purple-100 text-xs font-bold text-purple-700">
                3
              </span>
              Gönderim Ayarları
            </CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <div>
              <Input
                {...register('sender_id')}
                label="Gönderici Adı"
                placeholder="ör: SAHINTOPLO"
                error={errors.sender_id?.message}
              />
            </div>
            <div>
              <Label>Gönderim Zamanı</Label>
              <RadioGroup
                value={sendType}
                onValueChange={(value) => {
                  setSendType(value as 'now' | 'scheduled')
                  setValue('send_type', value as 'now' | 'scheduled')
                }}
              >
                <RadioGroupItem value="now" label="Hemen Gönder" />
                <RadioGroupItem value="scheduled" label="Daha Sonra Gönder" />
              </RadioGroup>
            </div>
            {sendType === 'scheduled' && (
              <div>
                <Input
                  type="datetime-local"
                  {...register('scheduled_at')}
                  label="Gönderim Zamanı"
                />
              </div>
            )}
          </CardContent>
        </Card>

        <div className="flex items-center justify-end gap-3">
          <Button
            type="button"
            variant="outline"
            onClick={handleSaveDraft}
            disabled={draftMutation.isPending}
          >
            <Save className="mr-2 h-4 w-4" />
            Taslak Kaydet
          </Button>
          <Button type="submit" disabled={sendMutation.isPending}>
            {sendType === 'scheduled' ? (
              <Clock className="mr-2 h-4 w-4" />
            ) : (
              <Send className="mr-2 h-4 w-4" />
            )}
            {sendMutation.isPending ? 'Gönderiliyor...' : 'Gönder'}
          </Button>
        </div>
      </form>
    </div>
  )
}
