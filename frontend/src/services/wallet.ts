import api from './api'
import type { Wallet, WalletTransaction, PaginatedResponse } from '@/types'

interface TransferParams {
  to_account_id: number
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
    const url = accountId ? `/wallets/${accountId}` : '/wallets/balance'
    const { data } = await api.get<Wallet>(url)
    return data
  },

  transfer: async (params: TransferParams): Promise<WalletTransaction> => {
    const { data } = await api.post<WalletTransaction>('/wallets/transfer', params)
    return data
  },

  getTransactions: async (params?: TransactionListParams): Promise<PaginatedResponse<WalletTransaction>> => {
    const { data } = await api.get<PaginatedResponse<WalletTransaction>>('/wallets/transactions', { params })
    return data
  },

  getTransactionById: async (id: number): Promise<WalletTransaction> => {
    const { data } = await api.get<WalletTransaction>(`/wallets/transactions/${id}`)
    return data
  },
}
