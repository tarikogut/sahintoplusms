import api from './api'
import type { User } from '@/types'

interface LoginResponse {
  user: User
  token: string
  refresh_token: string
}

interface ForgotPasswordResponse {
  message: string
}

export const authService = {
  login: async (email: string, password: string): Promise<LoginResponse> => {
    const { data } = await api.post<LoginResponse>('/auth/login', { email, password })
    return data
  },

  refreshToken: async (refreshToken: string): Promise<{ token: string }> => {
    const { data } = await api.post<{ token: string }>('/auth/refresh', { refresh_token: refreshToken })
    return data
  },

  logout: async (): Promise<void> => {
    await api.post('/auth/logout')
  },

  forgotPassword: async (email: string): Promise<ForgotPasswordResponse> => {
    const { data } = await api.post<ForgotPasswordResponse>('/auth/forgot-password', { email })
    return data
  },

  resetPassword: async (token: string, password: string): Promise<{ message: string }> => {
    const { data } = await api.post<{ message: string }>('/auth/reset-password', { token, password })
    return data
  },

  changePassword: async (currentPassword: string, newPassword: string): Promise<{ message: string }> => {
    const { data } = await api.post<{ message: string }>('/auth/change-password', {
      current_password: currentPassword,
      new_password: newPassword,
    })
    return data
  },

  getMe: async (): Promise<User> => {
    const { data } = await api.get<User>('/auth/me')
    return data
  },

  enable2FA: async (): Promise<{ qr_code: string; secret: string }> => {
    const { data } = await api.post<{ qr_code: string; secret: string }>('/auth/2fa/enable')
    return data
  },

  verify2FA: async (code: string): Promise<{ backup_codes: string[] }> => {
    const { data } = await api.post<{ backup_codes: string[] }>('/auth/2fa/verify', { code })
    return data
  },

  disable2FA: async (code: string): Promise<{ message: string }> => {
    const { data } = await api.post<{ message: string }>('/auth/2fa/disable', { code })
    return data
  },
}
