import api from './api'
import type { SenderID, PaginatedResponse } from '@/types'

interface SenderIDListParams {
  page?: number
  limit?: number
  search?: string
  status?: string
}

export const senderIDService = {
  list: async (params?: SenderIDListParams): Promise<PaginatedResponse<SenderID>> => {
    const { data } = await api.get<PaginatedResponse<SenderID>>('/sender-ids', { params })
    return data
  },

  getById: async (id: number): Promise<SenderID> => {
    const { data } = await api.get<SenderID>(`/sender-ids/${id}`)
    return data
  },

  create: async (senderData: Partial<SenderID>): Promise<SenderID> => {
    const { data } = await api.post<SenderID>('/sender-ids', senderData)
    return data
  },

  update: async (id: number, senderData: Partial<SenderID>): Promise<SenderID> => {
    const { data } = await api.put<SenderID>(`/sender-ids/${id}`, senderData)
    return data
  },

  delete: async (id: number): Promise<void> => {
    await api.delete(`/sender-ids/${id}`)
  },
}
