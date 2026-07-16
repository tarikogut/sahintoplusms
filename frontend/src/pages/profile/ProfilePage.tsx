import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { settingsService } from '@/services/settings'
import { authService } from '@/services/auth'
import { useAuthStore } from '@/store/auth-store'
import { PageHeader } from '@/components/shared/PageHeader'
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Avatar } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'
import { Separator } from '@/components/ui/separator'
import { toast } from '@/components/ui/toast'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog'
import { User, Lock, Shield, QrCode, Copy, Check } from 'lucide-react'

const roleLabelMap: Record<string, string> = {
  owner: 'Sahip',
  admin: 'Yönetici',
  operator: 'Operatör',
  readonly: 'Salt Okunur',
}

export default function ProfilePage() {
  const queryClient = useQueryClient()
  const { user, updateUser } = useAuthStore()
  const [profileForm, setProfileForm] = useState({
    first_name: '',
    last_name: '',
    phone: '',
    email: '',
  })
  const [passwordForm, setPasswordForm] = useState({
    old_password: '',
    new_password: '',
    confirm_password: '',
  })
  const [twoFADialogOpen, setTwoFADialogOpen] = useState(false)
  const [qrCode, setQrCode] = useState('')
  const [twoFACode, setTwoFACode] = useState('')
  const [backupCodes, setBackupCodes] = useState<string[]>([])
  const [copied, setCopied] = useState(false)

  const { data: profile, isLoading } = useQuery({
    queryKey: ['profile'],
    queryFn: settingsService.getProfile,
  })

  const updateProfileMutation = useMutation({
    mutationFn: settingsService.updateProfile,
    onSuccess: (data) => {
      queryClient.invalidateQueries({ queryKey: ['profile'] })
      updateUser(data)
      toast.success('Profil başarıyla güncellendi')
    },
    onError: () => toast.error('Profil güncellenirken bir hata oluştu'),
  })

  const changePasswordMutation = useMutation({
    mutationFn: ({ currentPassword, newPassword }: { currentPassword: string; newPassword: string }) =>
      authService.changePassword(currentPassword, newPassword),
    onSuccess: () => {
      toast.success('Şifre başarıyla değiştirildi')
      setPasswordForm({ old_password: '', new_password: '', confirm_password: '' })
    },
    onError: () => toast.error('Şifre değiştirilirken bir hata oluştu'),
  })

  const enable2FAMutation = useMutation({
    mutationFn: authService.enable2FA,
    onSuccess: (data) => {
      setQrCode(data.qr_code)
      setTwoFADialogOpen(true)
    },
    onError: () => toast.error('2FA etkinleştirilirken bir hata oluştu'),
  })

  const verify2FAMutation = useMutation({
    mutationFn: authService.verify2FA,
    onSuccess: (data) => {
      setBackupCodes(data.backup_codes)
      queryClient.invalidateQueries({ queryKey: ['profile'] })
      toast.success('2FA başarıyla etkinleştirildi')
    },
    onError: () => toast.error('2FA doğrulanırken bir hata oluştu'),
  })

  const disable2FAMutation = useMutation({
    mutationFn: authService.disable2FA,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['profile'] })
      toast.success('2FA başarıyla devre dışı bırakıldı')
    },
    onError: () => toast.error('2FA devre dışı bırakılırken bir hata oluştu'),
  })

  const handleProfileSave = () => {
    updateProfileMutation.mutate(profileForm)
  }

  const handlePasswordChange = () => {
    if (passwordForm.new_password !== passwordForm.confirm_password) {
      toast.error('Şifreler eşleşmiyor')
      return
    }
    if (passwordForm.new_password.length < 6) {
      toast.error('Şifre en az 6 karakter olmalı')
      return
    }
    changePasswordMutation.mutate({
      currentPassword: passwordForm.old_password,
      newPassword: passwordForm.new_password,
    })
  }

  const handleVerify2FA = () => {
    if (twoFACode.length !== 6) {
      toast.error('Lütfen 6 haneli doğrulama kodunu girin')
      return
    }
    verify2FAMutation.mutate(twoFACode)
  }

  const handleCopyBackupCodes = () => {
    navigator.clipboard.writeText(backupCodes.join('\n'))
    setCopied(true)
    setTimeout(() => setCopied(false), 2000)
  }

  const getInitials = (firstName: string, lastName: string) => {
    return `${firstName.charAt(0)}${lastName.charAt(0)}`.toUpperCase()
  }

  if (isLoading || !profile) {
    return (
      <div className="space-y-6">
        <PageHeader title="Profilim" />
        <div className="h-48 animate-pulse rounded-xl bg-gray-100" />
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <PageHeader title="Profilim" description="Profil bilgilerinizi yönetin" />

      <Card>
        <CardContent className="p-6">
          <div className="flex items-center gap-6">
            <Avatar
              size="lg"
              fallback={getInitials(profile.first_name, profile.last_name)}
              className="h-20 w-20 text-2xl"
            />
            <div className="space-y-1">
              <h2 className="text-2xl font-bold text-gray-900">
                {profile.first_name} {profile.last_name}
              </h2>
              <p className="text-gray-500">{profile.email}</p>
              <Badge variant="secondary">
                {roleLabelMap[profile.role] ?? profile.role}
              </Badge>
            </div>
          </div>
        </CardContent>
      </Card>

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <User className="h-5 w-5" />
              Profil Bilgileri
            </CardTitle>
            <CardDescription>Kişisel bilgilerinizi güncelleyin</CardDescription>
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
            <Button
              onClick={handleProfileSave}
              disabled={updateProfileMutation.isPending}
            >
              {updateProfileMutation.isPending ? 'Kaydediliyor...' : 'Kaydet'}
            </Button>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Lock className="h-5 w-5" />
              Şifre Değiştir
            </CardTitle>
            <CardDescription>Güvenliğiniz için şifrenizi düzenli olarak değiştirin</CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <Input
              label="Mevcut Şifre"
              type="password"
              value={passwordForm.old_password}
              onChange={(e) =>
                setPasswordForm((prev) => ({ ...prev, old_password: e.target.value }))
              }
            />
            <Input
              label="Yeni Şifre"
              type="password"
              value={passwordForm.new_password}
              onChange={(e) =>
                setPasswordForm((prev) => ({ ...prev, new_password: e.target.value }))
              }
            />
            <Input
              label="Yeni Şifre (Tekrar)"
              type="password"
              value={passwordForm.confirm_password}
              onChange={(e) =>
                setPasswordForm((prev) => ({ ...prev, confirm_password: e.target.value }))
              }
            />
            <Button
              onClick={handlePasswordChange}
              disabled={changePasswordMutation.isPending}
            >
              {changePasswordMutation.isPending ? 'Değiştiriliyor...' : 'Şifreyi Değiştir'}
            </Button>
          </CardContent>
        </Card>

        <Card className="lg:col-span-2">
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Shield className="h-5 w-5" />
              İki Faktörlü Doğrulama (2FA)
            </CardTitle>
            <CardDescription>
              Hesabınıza ekstra bir güvenlik katmanı ekleyin
            </CardDescription>
          </CardHeader>
          <CardContent>
            {profile.two_fa_enabled ? (
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-3">
                  <div className="rounded-lg bg-green-50 p-2">
                    <Shield className="h-5 w-5 text-green-600" />
                  </div>
                  <div>
                    <p className="font-medium text-green-700">2FA Etkin</p>
                    <p className="text-sm text-gray-500">
                      İki faktörlü doğrulama hesabınız için etkin
                    </p>
                  </div>
                </div>
                <Button
                  variant="destructive"
                  onClick={() => disable2FAMutation.mutate('')}
                  disabled={disable2FAMutation.isPending}
                >
                  Devre Dışı Bırak
                </Button>
              </div>
            ) : (
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-3">
                  <div className="rounded-lg bg-yellow-50 p-2">
                    <Shield className="h-5 w-5 text-yellow-600" />
                  </div>
                  <div>
                    <p className="font-medium">2FA Devre Dışı</p>
                    <p className="text-sm text-gray-500">
                      Hesabınızı korumak için 2FA'yı etkinleştirin
                    </p>
                  </div>
                </div>
                <Button onClick={() => enable2FAMutation.mutate()}>
                  Etkinleştir
                </Button>
              </div>
            )}
          </CardContent>
        </Card>
      </div>

      <Dialog open={twoFADialogOpen} onOpenChange={setTwoFADialogOpen}>
        <DialogContent onClose={() => setTwoFADialogOpen(false)}>
          <DialogHeader>
            <DialogTitle>2FA Etkinleştir</DialogTitle>
          </DialogHeader>
          {backupCodes.length > 0 ? (
            <div className="space-y-4 py-4">
              <div className="rounded-lg border border-green-200 bg-green-50 p-4">
                <p className="text-sm font-medium text-green-800">
                  2FA başarıyla etkinleştirildi!
                </p>
                <p className="mt-1 text-sm text-green-700">
                  Yedek kodlarınızı güvenli bir yerde saklayın.
                </p>
              </div>
              <div className="rounded-lg border bg-gray-50 p-4">
                <p className="mb-2 text-sm font-medium">Yedek Kodlar:</p>
                <div className="grid grid-cols-2 gap-2 font-mono text-sm">
                  {backupCodes.map((code, i) => (
                    <div key={i} className="rounded bg-white px-2 py-1 border">
                      {code}
                    </div>
                  ))}
                </div>
              </div>
              <Button onClick={handleCopyBackupCodes} variant="outline" className="w-full">
                {copied ? <Check className="h-4 w-4 mr-2" /> : <Copy className="h-4 w-4 mr-2" />}
                {copied ? 'Kopyalandı' : 'Kodları Kopyala'}
              </Button>
              <Button onClick={() => setTwoFADialogOpen(false)} className="w-full">
                Tamam
              </Button>
            </div>
          ) : (
            <div className="space-y-4 py-4">
              <p className="text-sm text-gray-500">
                Authenticator uygulamanızla QR kodu tarayın:
              </p>
              {qrCode && (
                <div className="flex justify-center">
                  <img src={qrCode} alt="2FA QR Code" className="h-48 w-48 rounded-lg border" />
                </div>
              )}
              <Input
                label="Doğrulama Kodu"
                value={twoFACode}
                onChange={(e) => setTwoFACode(e.target.value)}
                placeholder="6 haneli kod"
                maxLength={6}
              />
              <DialogFooter>
                <Button variant="outline" onClick={() => setTwoFADialogOpen(false)}>
                  İptal
                </Button>
                <Button onClick={handleVerify2FA} disabled={verify2FAMutation.isPending}>
                  {verify2FAMutation.isPending ? 'Doğrulanıyor...' : 'Doğrula'}
                </Button>
              </DialogFooter>
            </div>
          )}
        </DialogContent>
      </Dialog>
    </div>
  )
}
