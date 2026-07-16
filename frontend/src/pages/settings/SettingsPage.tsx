import { useState, useEffect } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { settingsService } from '@/services/settings'
import { PageHeader } from '@/components/shared/PageHeader'
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import { Separator } from '@/components/ui/separator'
import { toast } from '@/components/ui/toast'
import { Save, Bell, Mail, MessageSquare, AlertTriangle } from 'lucide-react'

export default function SettingsPage() {
  const queryClient = useQueryClient()
  const [profileForm, setProfileForm] = useState({
    first_name: '',
    last_name: '',
    phone: '',
    email: '',
  })
  const [notifForm, setNotifForm] = useState({
    email_notifications: false,
    sms_notifications: false,
    delivery_reports: false,
    low_balance_alerts: false,
  })

  const { data: profile } = useQuery({
    queryKey: ['profile'],
    queryFn: settingsService.getProfile,
  })

  const { data: notifSettings } = useQuery({
    queryKey: ['notification-settings'],
    queryFn: settingsService.getNotificationSettings,
  })

  useEffect(() => {
    if (profile) {
      setProfileForm({
        first_name: profile.first_name,
        last_name: profile.last_name,
        phone: profile.phone,
        email: profile.email,
      })
    }
  }, [profile])

  useEffect(() => {
    if (notifSettings) {
      setNotifForm(notifSettings)
    }
  }, [notifSettings])

  const updateProfileMutation = useMutation({
    mutationFn: settingsService.updateProfile,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['profile'] })
      toast.success('Profil başarıyla güncellendi')
    },
    onError: () => toast.error('Profil güncellenirken bir hata oluştu'),
  })

  const updateNotifMutation = useMutation({
    mutationFn: settingsService.updateNotificationSettings,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['notification-settings'] })
      toast.success('Bildirim ayarları güncellendi')
    },
    onError: () => toast.error('Bildirim ayarları güncellenirken bir hata oluştu'),
  })

  return (
    <div className="space-y-6">
      <PageHeader title="Ayarlar" description="Hesap ve bildirim ayarlarını yönetin" />

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Save className="h-5 w-5" />
              Genel Ayarlar
            </CardTitle>
            <CardDescription>Profil bilgilerinizi güncelleyin</CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="grid grid-cols-2 gap-4">
              <Input
                label="Ad"
                value={profileForm.first_name}
                onChange={(e) =>
                  setProfileForm((prev) => ({ ...prev, first_name: e.target.value }))
                }
              />
              <Input
                label="Soyad"
                value={profileForm.last_name}
                onChange={(e) =>
                  setProfileForm((prev) => ({ ...prev, last_name: e.target.value }))
                }
              />
            </div>
            <Input
              label="E-posta"
              type="email"
              value={profileForm.email}
              onChange={(e) =>
                setProfileForm((prev) => ({ ...prev, email: e.target.value }))
              }
            />
            <Input
              label="Telefon"
              value={profileForm.phone}
              onChange={(e) =>
                setProfileForm((prev) => ({ ...prev, phone: e.target.value }))
              }
            />
            <Separator />
            <Button
              onClick={() => updateProfileMutation.mutate(profileForm)}
              disabled={updateProfileMutation.isPending}
            >
              {updateProfileMutation.isPending ? 'Kaydediliyor...' : 'Kaydet'}
            </Button>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Bell className="h-5 w-5" />
              SMS Ayarları
            </CardTitle>
            <CardDescription>Bildirim tercihlerinizi yönetin</CardDescription>
          </CardHeader>
          <CardContent className="space-y-6">
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-3">
                <div className="rounded-lg bg-blue-50 p-2">
                  <Mail className="h-5 w-5 text-blue-600" />
                </div>
                <div>
                  <p className="font-medium">E-posta Bildirimleri</p>
                  <p className="text-sm text-gray-500">Önemli olaylar için e-posta alın</p>
                </div>
              </div>
              <Switch
                checked={notifForm.email_notifications}
                onCheckedChange={(checked) =>
                  setNotifForm((prev) => ({ ...prev, email_notifications: checked }))
                }
              />
            </div>
            <Separator />
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-3">
                <div className="rounded-lg bg-green-50 p-2">
                  <MessageSquare className="h-5 w-5 text-green-600" />
                </div>
                <div>
                  <p className="font-medium">SMS Bildirimleri</p>
                  <p className="text-sm text-gray-500">Durum değişiklikleri için SMS alın</p>
                </div>
              </div>
              <Switch
                checked={notifForm.sms_notifications}
                onCheckedChange={(checked) =>
                  setNotifForm((prev) => ({ ...prev, sms_notifications: checked }))
                }
              />
            </div>
            <Separator />
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-3">
                <div className="rounded-lg bg-purple-50 p-2">
                  <Bell className="h-5 w-5 text-purple-600" />
                </div>
                <div>
                  <p className="font-medium">Teslimat Raporları</p>
                  <p className="text-sm text-gray-500">SMS teslimat durumlarını bildir</p>
                </div>
              </div>
              <Switch
                checked={notifForm.delivery_reports}
                onCheckedChange={(checked) =>
                  setNotifForm((prev) => ({ ...prev, delivery_reports: checked }))
                }
              />
            </div>
            <Separator />
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-3">
                <div className="rounded-lg bg-yellow-50 p-2">
                  <AlertTriangle className="h-5 w-5 text-yellow-600" />
                </div>
                <div>
                  <p className="font-medium">Düşük Bakiye Uyarıları</p>
                  <p className="text-sm text-gray-500">Bakiye düşük olduğunda uyarı alın</p>
                </div>
              </div>
              <Switch
                checked={notifForm.low_balance_alerts}
                onCheckedChange={(checked) =>
                  setNotifForm((prev) => ({ ...prev, low_balance_alerts: checked }))
                }
              />
            </div>
            <Separator />
            <Button
              onClick={() => updateNotifMutation.mutate(notifForm)}
              disabled={updateNotifMutation.isPending}
            >
              {updateNotifMutation.isPending ? 'Kaydediliyor...' : 'Kaydet'}
            </Button>
          </CardContent>
        </Card>
      </div>
    </div>
  )
}
