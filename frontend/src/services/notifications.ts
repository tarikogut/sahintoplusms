import api from './api'
import type { Notification, PaginatedResponse } from '@/types'

interface NotificationListParams {
  page?: number
  limit?: number
  is_read?: boolean
  type?: string
}

export const notificationService = {
  list: async (params?: NotificationListParams): Promise<PaginatedResponse<Notification>> => {
    const { data } = await api.get<PaginatedResponse<Notification>>('/notifications', { params })
    return data
  },

  markAsRead: async (id: number): Promise<Notification> => {
    const { data } = await api.patch<Notification>(`/notifications/${id}/read`)
    return data
  },

  markAllAsRead: async (): Promise<{ message: string }> => {
    const { data } = await api.post<{ message: string }>('/notifications/read-all')
    return data
  },

  delete: async (id: number): Promise<void> => {
    await api.delete(`/notifications/${id}`)
  },

  getUnreadCount: async (): Promise<{ count: number }> => {
    const { data } = await api.get<{ count: number }>('/notifications/unread-count')
    return data
  },
}
