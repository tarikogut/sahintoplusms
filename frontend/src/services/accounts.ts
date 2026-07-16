import api from './api'
import type { Account, PaginatedResponse } from '@/types'

interface AccountListParams {
  page?: number
  limit?: number
  search?: string
  account_type?: string
  status?: string
  parent_id?: number
}

export const accountService = {
  list: async (params?: AccountListParams): Promise<PaginatedResponse<Account>> => {
    const { data } = await api.get<PaginatedResponse<Account>>('/accounts', { params })
    return data
  },

  getById: async (id: number): Promise<Account> => {
    const { data } = await api.get<Account>(`/accounts/${id}`)
    return data
  },

  create: async (accountData: Partial<Account>): Promise<Account> => {
    const { data } = await api.post<Account>('/accounts', accountData)
    return data
  },

  update: async (id: number, accountData: Partial<Account>): Promise<Account> => {
    const { data } = await api.put<Account>(`/accounts/${id}`, accountData)
    return data
  },

  delete: async (id: number): Promise<void> => {
    await api.delete(`/accounts/${id}`)
  },

  updateStatus: async (id: number, status: string): Promise<Account> => {
    const { data } = await api.patch<Account>(`/accounts/${id}/status`, { status })
    return data
  },

  getChildren: async (id: number): Promise<Account[]> => {
    const { data } = await api.get<Account[]>(`/accounts/${id}/children`)
    return data
  },
}
