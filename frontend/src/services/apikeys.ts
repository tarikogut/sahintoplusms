import api from './api'
import type { APIKey, PaginatedResponse } from '@/types'

interface APIKeyListParams {
  page?: number
  limit?: number
}

interface CreateAPIKeyParams {
  name: string
  expires_at?: string
}

interface APIKeyCreateResponse extends APIKey {
  key: string
}

export const apiKeyService = {
  list: async (params?: APIKeyListParams): Promise<PaginatedResponse<APIKey>> => {
    const { data } = await api.get<PaginatedResponse<APIKey>>('/api-keys', { params })
    return data
  },

  create: async (params: CreateAPIKeyParams): Promise<APIKeyCreateResponse> => {
    const { data } = await api.post<APIKeyCreateResponse>('/api-keys', params)
    return data
  },

  revoke: async (id: number): Promise<void> => {
    await api.delete(`/api-keys/${id}`)
  },

  toggleStatus: async (id: number): Promise<APIKey> => {
    const { data } = await api.patch<APIKey>(`/api-keys/${id}/toggle`)
    return data
  },
}
