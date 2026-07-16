import api from './api'
import type { User, PaginatedResponse } from '@/types'

interface UserListParams {
  page?: number
  limit?: number
  search?: string
  role?: string
  status?: string
  account_id?: number
}

export const userService = {
  list: async (params?: UserListParams): Promise<PaginatedResponse<User>> => {
    const { data } = await api.get<PaginatedResponse<User>>('/users', { params })
    return data
  },

  getById: async (id: number): Promise<User> => {
    const { data } = await api.get<User>(`/users/${id}`)
    return data
  },

  create: async (userData: Partial<User> & { password?: string; username?: string; account_id?: number }): Promise<User> => {
    const { data } = await api.post<User>('/users', userData)
    return data
  },

  update: async (id: number, userData: Partial<User>): Promise<User> => {
    const { data } = await api.put<User>(`/users/${id}`, userData)
    return data
  },

  delete: async (id: number): Promise<void> => {
    await api.delete(`/users/${id}`)
  },

  updateStatus: async (id: number, status: string): Promise<User> => {
    const { data } = await api.patch<User>(`/users/${id}/status`, { status })
    return data
  },

  resetPassword: async (id: number): Promise<{ message: string }> => {
    const { data } = await api.post<{ message: string }>(`/users/${id}/reset-password`)
    return data
  },
}
