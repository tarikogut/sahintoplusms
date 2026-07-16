import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { walletService } from '@/services/wallet'
import { accountService } from '@/services/accounts'
import type { WalletTransaction } from '@/types'
import { PageHeader } from '@/components/shared/PageHeader'
import { DataTable, type Column } from '@/components/shared/DataTable'
import { StatsCard } from '@/components/shared/StatsCard'
import { TableSkeleton, StatsCardSkeleton } from '@/components/shared/LoadingSkeleton'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { toast } from '@/components/ui/toast'
import { Wallet, CreditCard, Send, ArrowRight, PlusCircle } from 'lucide-react'

function formatCurrency(amount: number) {
  return new Intl.NumberFormat('tr-TR', {
    style: 'currency',
    currency: 'TRY',
  }).format(amount)
}

function formatDate(date: string) {
  return new Date(date).toLocaleDateString('tr-TR', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

export default function WalletPage() {
  const queryClient = useQueryClient()
  const [creditType, setCreditType] = useState<'sms' | 'red_sms'>('sms')
  const [amount, setAmount] = useState('')
  const [description, setDescription] = useState('')
  const [searchQuery, setSearchQuery] = useState('')
  const [selectedAccountId, setSelectedAccountId] = useState<number | null>(null)

  const { data: wallet, isLoading: walletLoading } = useQuery({
    queryKey: ['wallet-balance'],
    queryFn: () => walletService.getBalance(),
  })

  const { data: accounts } = useQuery({
    queryKey: ['accounts-search', searchQuery],
    queryFn: () => accountService.list({ search: searchQuery, limit: 10 }),
    enabled: searchQuery.length >= 2,
  })

  const { data: transactions, isLoading: txLoading } = useQuery({
    queryKey: ['recent-transactions'],
    queryFn: () => walletService.getTransactions({ limit: 10 }),
  })

  const transferMutation = useMutation({
    mutationFn: walletService.transfer,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['wallet-balance'] })
      queryClient.invalidateQueries({ queryKey: ['recent-transactions'] })
      toast.success('Transfer başarıyla tamamlandı')
      setAmount('')
      setDescription('')
      setSelectedAccountId(null)
      setSearchQuery('')
    },
    onError: () => toast.error('Transfer sırasında bir hata oluştu'),
  })

  const topUpMutation = useMutation({
    mutationFn: walletService.topUp,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['wallet-balance'] })
      queryClient.invalidateQueries({ queryKey: ['recent-transactions'] })
      toast.success('Kredi yükleme başarılı')
      setAmount('')
      setDescription('')
      setSelectedAccountId(null)
      setSearchQuery('')
    },
    onError: () => toast.error('Kredi yükleme sırasında bir hata oluştu'),
  })

  const handleTransfer = () => {
    if (!selectedAccountId) {
      toast.error('Lütfen bir alıcı seçin')
      return
    }
    if (!amount || Number(amount) <= 0) {
      toast.error('Lütfen geçerli bir tutar girin')
      return
    }
    transferMutation.mutate({
      to_account_id: selectedAccountId,
      credit_type: creditType,
      amount: Number(amount),
      description,
    })
  }

  const handleTopUp = () => {
    if (!selectedAccountId) {
      toast.error('Lütfen bir hesap seçin')
      return
    }
    if (!amount || Number(amount) <= 0) {
      toast.error('Lütfen geçerli bir tutar girin')
      return
    }
    topUpMutation.mutate({
      account_id: selectedAccountId,
      credit_type: creditType,
      amount: Number(amount),
      description: description || 'Kredi yükleme',
    })
  }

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
      key: 'description',
      header: 'Açıklama',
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

  return (
    <div className="space-y-6">
      <PageHeader title="Bakiye Yönetimi" description="Bakiye ve transfer işlemlerini yönetin" />

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
        {walletLoading ? (
          <>
            <StatsCardSkeleton />
            <StatsCardSkeleton />
          </>
        ) : (
          <>
            <Card className="border-purple-200 bg-gradient-to-br from-purple-50 to-white">
              <CardContent className="p-6">
                <div className="flex items-center justify-between">
                  <div>
                    <p className="text-sm font-medium text-purple-600">SMS Bakiyesi</p>
                    <p className="mt-1 text-3xl font-bold text-gray-900">
                      {wallet ? formatCurrency(wallet.sms_credit) : '₺0'}
                    </p>
                  </div>
                  <div className="rounded-xl bg-purple-100 p-4">
                    <CreditCard className="h-8 w-8 text-purple-600" />
                  </div>
                </div>
              </CardContent>
            </Card>
            <Card className="border-red-200 bg-gradient-to-br from-red-50 to-white">
              <CardContent className="p-6">
                <div className="flex items-center justify-between">
                  <div>
                    <p className="text-sm font-medium text-red-600">RED SMS Bakiyesi</p>
                    <p className="mt-1 text-3xl font-bold text-gray-900">
                      {wallet ? formatCurrency(wallet.red_sms_credit) : '₺0'}
                    </p>
                  </div>
                  <div className="rounded-xl bg-red-100 p-4">
                    <Wallet className="h-8 w-8 text-red-600" />
                  </div>
                </div>
              </CardContent>
            </Card>
          </>
        )}
      </div>

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <PlusCircle className="h-5 w-5 text-green-600" />
              Kredi Yükle
            </CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <Input
              label="Hesap Ara"
              value={searchQuery}
              onChange={(e) => {
                setSearchQuery(e.target.value)
                setSelectedAccountId(null)
              }}
              placeholder="Şirket adı veya kodu ile arayın..."
            />
            {accounts && accounts.data.length > 0 && !selectedAccountId && (
              <div className="max-h-40 overflow-y-auto rounded-lg border">
                {accounts.data.map((acc) => (
                  <button
                    key={acc.id}
                    className="flex w-full items-center justify-between border-b p-3 text-left hover:bg-gray-50 last:border-0"
                    onClick={() => {
                      setSelectedAccountId(acc.id)
                      setSearchQuery(acc.company_name)
                    }}
                  >
                    <div>
                      <p className="font-medium">{acc.company_name}</p>
                      <p className="text-sm text-gray-500">{acc.company_code}</p>
                    </div>
                    <ArrowRight className="h-4 w-4 text-gray-400" />
                  </button>
                ))}
              </div>
            )}

            <div className="space-y-2">
              <label className="text-sm font-medium text-gray-700">Kredi Türü</label>
              <RadioGroup value={creditType} onValueChange={(v) => setCreditType(v as 'sms' | 'red_sms')}>
                <RadioGroupItem value="sms" label="SMS" />
                <RadioGroupItem value="red_sms" label="RED SMS" />
              </RadioGroup>
            </div>

            <Input
              label="Tutar"
              type="number"
              value={amount}
              onChange={(e) => setAmount(e.target.value)}
              placeholder="0.00"
              min="0"
            />

            <Input
              label="Açıklama"
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              placeholder="Yükleme açıklaması..."
            />

            <Button
              className="w-full bg-green-600 hover:bg-green-700"
              onClick={handleTopUp}
              disabled={topUpMutation.isPending || !selectedAccountId || !amount}
            >
              {topUpMutation.isPending ? 'Yükleniyor...' : 'Kredi Yükle'}
            </Button>
          </CardContent>
        </Card>

        <Card className="lg:col-span-2">
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Send className="h-5 w-5" />
              Hızlı Transfer
            </CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <Input
              label="Alıcı Ara"
              value={searchQuery}
              onChange={(e) => {
                setSearchQuery(e.target.value)
                setSelectedAccountId(null)
              }}
              placeholder="Şirket adı veya kodu ile arayın..."
            />
            {accounts && accounts.data.length > 0 && !selectedAccountId && (
              <div className="max-h-40 overflow-y-auto rounded-lg border">
                {accounts.data.map((acc) => (
                  <button
                    key={acc.id}
                    className="flex w-full items-center justify-between border-b p-3 text-left hover:bg-gray-50 last:border-0"
                    onClick={() => {
                      setSelectedAccountId(acc.id)
                      setSearchQuery(acc.company_name)
                    }}
                  >
                    <div>
                      <p className="font-medium">{acc.company_name}</p>
                      <p className="text-sm text-gray-500">{acc.company_code}</p>
                    </div>
                    <ArrowRight className="h-4 w-4 text-gray-400" />
                  </button>
                ))}
              </div>
            )}

            <div className="space-y-2">
              <label className="text-sm font-medium text-gray-700">Kredi Türü</label>
              <RadioGroup value={creditType} onValueChange={(v) => setCreditType(v as 'sms' | 'red_sms')}>
                <RadioGroupItem value="sms" label="SMS" />
                <RadioGroupItem value="red_sms" label="RED SMS" />
              </RadioGroup>
            </div>

            <Input
              label="Tutar"
              type="number"
              value={amount}
              onChange={(e) => setAmount(e.target.value)}
              placeholder="0.00"
              min="0"
            />

            <Input
              label="Açıklama"
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              placeholder="Transfer açıklaması..."
            />

            <Button
              className="w-full"
              onClick={handleTransfer}
              disabled={transferMutation.isPending || !selectedAccountId || !amount}
            >
              {transferMutation.isPending ? 'Transfer ediliyor...' : 'Transfer Yap'}
            </Button>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Son İşlemler</CardTitle>
          </CardHeader>
          <CardContent>
            {txLoading ? (
              <TableSkeleton rows={5} columns={4} />
            ) : (
              <DataTable
                columns={transactionColumns}
                data={(transactions?.data ?? []) as unknown as Record<string, unknown>[]}
                emptyTitle="İşlem bulunamadı"
                emptyDescription="Henüz işlem yapılmamış"
                keyExtractor={(item) => (item as unknown as WalletTransaction).id}
              />
            )}
          </CardContent>
        </Card>
      </div>
    </div>
  )
}
