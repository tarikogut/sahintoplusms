import api from './api'
import type { Wallet, WalletTransaction, PaginatedResponse } from '@/types'

interface TransferParams {
  to_account_id: number
  credit_type: 'sms' | 'red_sms'
  amount: number
  description: string
}

interface TopUpParams {
  account_id: number
  credit_type: 'sms' | 'red_sms'
  amount: number
  description: string
}

interface TransactionListParams {
  page?: number
  limit?: number
  credit_type?: string
  status?: string
  from_account_id?: number
  to_account_id?: number
  start_date?: string
  end_date?: string
}

export const walletService = {
  getBalance: async (accountId?: number): Promise<Wallet> => {
    const url = accountId ? `/wallet?account_id=${accountId}` : '/wallet'
    const { data } = await api.get<{ data: Wallet }>(url)
    return data.data
  },

  transfer: async (params: TransferParams): Promise<WalletTransaction> => {
    const { data } = await api.post<{ data: WalletTransaction }>('/wallet/transfer', params)
    return data.data
  },

  topUp: async (params: TopUpParams): Promise<WalletTransaction> => {
    const { data } = await api.post<{ data: WalletTransaction }>('/wallet/topup', params)
    return data.data
  },

  getTransactions: async (params?: TransactionListParams): Promise<PaginatedResponse<WalletTransaction>> => {
    const { data } = await api.get('/wallet/transactions', { params })
    return data
  },

  getTransactionById: async (id: number): Promise<WalletTransaction> => {
    const { data } = await api.get<{ data: WalletTransaction }>(`/wallet/transactions/${id}`)
    return data.data
  },
}
