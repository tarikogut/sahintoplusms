import api from './api'
import type { User } from '@/types'

interface ProfileUpdateParams {
  first_name: string
  last_name: string
  phone: string
  email: string
}

interface NotificationSettings {
  email_notifications: boolean
  sms_notifications: boolean
  delivery_reports: boolean
  low_balance_alerts: boolean
}

export const settingsService = {
  getProfile: async (): Promise<User> => {
    const { data } = await api.get<User>('/settings/profile')
    return data
  },

  updateProfile: async (params: ProfileUpdateParams): Promise<User> => {
    const { data } = await api.put<User>('/settings/profile', params)
    return data
  },

  uploadAvatar: async (file: File): Promise<{ avatar_url: string }> => {
    const formData = new FormData()
    formData.append('avatar', file)
    const { data } = await api.post<{ avatar_url: string }>('/settings/avatar', formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
    })
    return data
  },

  getNotificationSettings: async (): Promise<NotificationSettings> => {
    const { data } = await api.get<NotificationSettings>('/settings/notifications')
    return data
  },

  updateNotificationSettings: async (params: NotificationSettings): Promise<NotificationSettings> => {
    const { data } = await api.put<NotificationSettings>('/settings/notifications', params)
    return data
  },
}
