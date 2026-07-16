import { useParams } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { accountService } from '@/services/accounts'
import { walletService } from '@/services/wallet'
import { smsService } from '@/services/sms'
import type { Account, User, WalletTransaction, SMSMessage } from '@/types'
import { PageHeader } from '@/components/shared/PageHeader'
import { DataTable, type Column } from '@/components/shared/DataTable'
import { StatsCard } from '@/components/shared/StatsCard'
import { TableSkeleton, StatsCardSkeleton } from '@/components/shared/LoadingSkeleton'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Separator } from '@/components/ui/separator'
import {
  Building2,
  Wallet,
  Users,
  MessageSquare,
  MapPin,
  Phone,
  Mail,
  CreditCard,
} from 'lucide-react'

function formatCurrency(amount: number) {
  return new Intl.NumberFormat('tr-TR', {
    style: 'currency',
    currency: 'TRY',
  }).format(amount)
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

const smsStatusMap: Record<string, { label: string; variant: 'success' | 'destructive' | 'warning' | 'secondary' }> = {
  pending: { label: 'Bekliyor', variant: 'warning' },
  sent: { label: 'Gönderildi', variant: 'secondary' },
  delivered: { label: 'Teslim Edildi', variant: 'success' },
  failed: { label: 'Başarısız', variant: 'destructive' },
}

export default function AccountDetailPage() {
  const { id } = useParams<{ id: string }>()
  const accountId = Number(id)

  const { data: account, isLoading: accountLoading } = useQuery({
    queryKey: ['account', accountId],
    queryFn: () => accountService.getById(accountId),
    enabled: !!accountId,
  })

  const { data: wallet, isLoading: walletLoading } = useQuery({
    queryKey: ['wallet', accountId],
    queryFn: () => walletService.getBalance(accountId),
    enabled: !!accountId,
  })

  const { data: transactions } = useQuery({
    queryKey: ['account-transactions', accountId],
    queryFn: () =>
      walletService.getTransactions({ to_account_id: accountId, limit: 5 }),
    enabled: !!accountId,
  })

  const { data: smsData } = useQuery({
    queryKey: ['account-sms', accountId],
    queryFn: () => smsService.list({ limit: 5 }),
    enabled: !!accountId,
  })

  if (accountLoading) {
    return (
      <div className="space-y-6">
        <PageHeader title="Hesap Detayı" />
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <StatsCardSkeleton />
          <StatsCardSkeleton />
          <StatsCardSkeleton />
          <StatsCardSkeleton />
        </div>
        <TableSkeleton rows={3} columns={5} />
      </div>
    )
  }

  if (!account) {
    return (
      <div className="space-y-6">
        <PageHeader title="Hesap Detayı" />
        <Card>
          <CardContent className="py-12 text-center text-gray-500">
            Hesap bulunamadı
          </CardContent>
        </Card>
      </div>
    )
  }

  const userColumns: Column<Record<string, unknown>>[] = [
    { key: 'first_name', header: 'Ad Soyad', render: (item) => `${item.first_name} ${item.last_name}` },
    { key: 'email', header: 'E-posta' },
    {
      key: 'role',
      header: 'Rol',
      render: (item) => {
        const roleMap: Record<string, string> = {
          owner: 'Sahip',
          admin: 'Yönetici',
          operator: 'Operatör',
          readonly: 'Salt Okunur',
        }
        return <Badge variant="secondary">{roleMap[item.role as string] ?? item.role as string}</Badge>
      },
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
  ]

  const transactionColumns: Column<Record<string, unknown>>[] = [
    {
      key: 'created_at',
      header: 'Tarih',
      render: (item) => formatDate((item as unknown as WalletTransaction).created_at),
    },
    {
      key: 'credit_type',
      header: 'Tür',
      render: (item) => (
        <Badge variant={item.credit_type === 'sms' ? 'default' : 'destructive'}>
          {item.credit_type === 'sms' ? 'SMS' : 'RED SMS'}
        </Badge>
      ),
    },
    {
      key: 'amount',
      header: 'Tutar',
      render: (item) => formatCurrency(item.amount as number),
    },
    {
      key: 'status',
      header: 'Durum',
      render: (item) => (
        <Badge variant={item.status === 'completed' ? 'success' : 'warning'}>
          {item.status === 'completed' ? 'Tamamlandı' : 'Bekliyor'}
        </Badge>
      ),
    },
  ]

  const smsColumns: Column<Record<string, unknown>>[] = [
    { key: 'recipient', header: 'Alıcı' },
    { key: 'message', header: 'Mesaj', render: (item) => (
      <span className="max-w-[200px] truncate block">{item.message as string}</span>
    )},
    {
      key: 'status',
      header: 'Durum',
      render: (item) => {
        const info = smsStatusMap[item.status as string] ?? { label: item.status as string, variant: 'secondary' as const }
        return <Badge variant={info.variant}>{info.label}</Badge>
      },
    },
    {
      key: 'created_at',
      header: 'Tarih',
      render: (item) => formatDate((item as unknown as SMSMessage).created_at),
    },
  ]

  return (
    <div className="space-y-6">
      <PageHeader title="Hesap Detayı" description={account.company_name} />

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <StatsCard
          title="SMS Bakiyesi"
          value={wallet ? formatCurrency(wallet.sms_credit) : '₺0'}
          icon={<MessageSquare className="h-6 w-6" />}
        />
        <StatsCard
          title="RED SMS Bakiyesi"
          value={wallet ? formatCurrency(wallet.red_sms_credit) : '₺0'}
          icon={<Wallet className="h-6 w-6" />}
        />
        <StatsCard
          title="Kullanıcı Sayısı"
          value={account.users?.length ?? 0}
          icon={<Users className="h-6 w-6" />}
        />
        <StatsCard
          title="Hesap Türü"
          value={account.account_type}
          icon={<Building2 className="h-6 w-6" />}
        />
      </div>

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle>Hesap Bilgileri</CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="grid grid-cols-2 gap-4">
              <div>
                <p className="text-sm text-gray-500">Şirket Adı</p>
                <p className="font-medium">{account.company_name}</p>
              </div>
              <div>
                <p className="text-sm text-gray-500">Şirket Kodu</p>
                <p className="font-medium">{account.company_code}</p>
              </div>
              <div>
                <p className="text-sm text-gray-500">Vergi Numarası</p>
                <p className="font-medium">{account.tax_number}</p>
              </div>
              <div>
                <p className="text-sm text-gray-500">Vergi Dairesi</p>
                <p className="font-medium">{account.tax_office}</p>
              </div>
              <div>
                <p className="text-sm text-gray-500">Yetkili Kişi</p>
                <p className="font-medium flex items-center gap-2">
                  <Users className="h-4 w-4 text-gray-400" />
                  {account.authorized_person}
                </p>
              </div>
              <div>
                <p className="text-sm text-gray-500">Durum</p>
                <Badge variant={account.status === 'active' ? 'success' : 'secondary'}>
                  {account.status === 'active' ? 'Aktif' : 'Pasif'}
                </Badge>
              </div>
            </div>
            <Separator />
            <div className="space-y-2">
              <div className="flex items-center gap-2 text-sm">
                <Phone className="h-4 w-4 text-gray-400" />
                <span>{account.phone}</span>
              </div>
              <div className="flex items-center gap-2 text-sm">
                <Phone className="h-4 w-4 text-gray-400" />
                <span>{account.mobile}</span>
              </div>
              <div className="flex items-center gap-2 text-sm">
                <Mail className="h-4 w-4 text-gray-400" />
                <span>{account.email}</span>
              </div>
              <div className="flex items-center gap-2 text-sm">
                <MapPin className="h-4 w-4 text-gray-400" />
                <span>{account.address}, {account.district}, {account.city}</span>
              </div>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Bakiye Özeti</CardTitle>
          </CardHeader>
          <CardContent>
            {walletLoading ? (
              <TableSkeleton rows={2} columns={2} />
            ) : (
              <div className="space-y-4">
                <div className="flex items-center justify-between rounded-lg border p-4">
                  <div className="flex items-center gap-3">
                    <div className="rounded-lg bg-purple-50 p-2">
                      <CreditCard className="h-5 w-5 text-purple-600" />
                    </div>
                    <div>
                      <p className="text-sm text-gray-500">SMS Bakiyesi</p>
                      <p className="text-xl font-bold">{wallet ? formatCurrency(wallet.sms_credit) : '₺0'}</p>
                    </div>
                  </div>
                </div>
                <div className="flex items-center justify-between rounded-lg border p-4">
                  <div className="flex items-center gap-3">
                    <div className="rounded-lg bg-red-50 p-2">
                      <CreditCard className="h-5 w-5 text-red-600" />
                    </div>
                    <div>
                      <p className="text-sm text-gray-500">RED SMS Bakiyesi</p>
                      <p className="text-xl font-bold">{wallet ? formatCurrency(wallet.red_sms_credit) : '₺0'}</p>
                    </div>
                  </div>
                </div>
              </div>
            )}
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Kullanıcılar</CardTitle>
        </CardHeader>
        <CardContent>
          <DataTable
            columns={userColumns}
            data={(account.users ?? []) as unknown as Record<string, unknown>[]}
            emptyTitle="Kullanıcı bulunamadı"
            emptyDescription="Bu hesaba henüz kullanıcı eklenmemiş"
            keyExtractor={(item) => (item as unknown as User).id}
          />
        </CardContent>
      </Card>

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle>Son Transferler</CardTitle>
          </CardHeader>
          <CardContent>
            <DataTable
              columns={transactionColumns}
              data={(transactions?.data ?? []) as unknown as Record<string, unknown>[]}
              emptyTitle="Transfer bulunamadı"
              emptyDescription="Henüz transfer yapılmamış"
              keyExtractor={(item) => (item as unknown as WalletTransaction).id}
            />
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Son SMS'ler</CardTitle>
          </CardHeader>
          <CardContent>
            <DataTable
              columns={smsColumns}
              data={(smsData?.data ?? []) as unknown as Record<string, unknown>[]}
              emptyTitle="SMS bulunamadı"
              emptyDescription="Henüz SMS gönderilmemiş"
              keyExtractor={(item) => (item as unknown as SMSMessage).id}
            />
          </CardContent>
        </Card>
      </div>
    </div>
  )
}
