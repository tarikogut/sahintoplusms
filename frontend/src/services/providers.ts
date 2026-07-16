import api from './api'
import type { SMSProvider, PaginatedResponse } from '@/types'

interface ProviderListParams {
  page?: number
  limit?: number
  search?: string
}

export const providerService = {
  list: async (params?: ProviderListParams): Promise<PaginatedResponse<SMSProvider>> => {
    const { data } = await api.get<PaginatedResponse<SMSProvider>>('/providers', { params })
    return data
  },

  getById: async (id: number): Promise<SMSProvider> => {
    const { data } = await api.get<SMSProvider>(`/providers/${id}`)
    return data
  },

  create: async (providerData: Partial<SMSProvider>): Promise<SMSProvider> => {
    const { data } = await api.post<SMSProvider>('/providers', providerData)
    return data
  },

  update: async (id: number, providerData: Partial<SMSProvider>): Promise<SMSProvider> => {
    const { data } = await api.put<SMSProvider>(`/providers/${id}`, providerData)
    return data
  },

  delete: async (id: number): Promise<void> => {
    await api.delete(`/providers/${id}`)
  },

  toggleStatus: async (id: number): Promise<SMSProvider> => {
    const { data } = await api.patch<SMSProvider>(`/providers/${id}/toggle`)
    return data
  },

  testConnection: async (id: number): Promise<{ success: boolean; message: string }> => {
    const { data } = await api.post<{ success: boolean; message: string }>(`/providers/${id}/test`)
    return data
  },
}
