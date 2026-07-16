import api from './api'
import type { User } from '@/types'

interface LoginResponse {
  user: User
  access_token: string
  refresh_token: string
  expires_in: number
}

interface ForgotPasswordResponse {
  message: string
}

export const authService = {
  login: async (identifier: string, password: string): Promise<LoginResponse> => {
    const response = await api.post('/auth/login', { identifier, password })
    const body = response.data
    return body.data || body
  },

  refreshToken: async (refreshToken: string): Promise<{ token: string }> => {
    const response = await api.post('/auth/refresh', { refresh_token: refreshToken })
    const body = response.data
    return body.data || body
  },

  logout: async (): Promise<void> => {
    await api.post('/auth/logout')
  },

  forgotPassword: async (email: string): Promise<ForgotPasswordResponse> => {
    const response = await api.post('/auth/forgot-password', { email })
    const body = response.data
    return body.data || body
  },

  resetPassword: async (token: string, password: string): Promise<{ message: string }> => {
    const response = await api.post('/auth/reset-password', { token, password })
    const body = response.data
    return body.data || body
  },

  changePassword: async (currentPassword: string, newPassword: string): Promise<{ message: string }> => {
    const response = await api.post('/auth/change-password', {
      current_password: currentPassword,
      new_password: newPassword,
    })
    const body = response.data
    return body.data || body
  },

  getMe: async (): Promise<User> => {
    const response = await api.get('/auth/me')
    const body = response.data
    return body.data || body
  },

  enable2FA: async (): Promise<{ qr_code: string; secret: string }> => {
    const response = await api.post('/auth/2fa/enable')
    const body = response.data
    return body.data || body
  },

  verify2FA: async (code: string): Promise<{ backup_codes: string[] }> => {
    const response = await api.post('/auth/2fa/verify', { code })
    const body = response.data
    return body.data || body
  },

  disable2FA: async (code: string): Promise<{ message: string }> => {
    const response = await api.post('/auth/2fa/disable', { code })
    const body = response.data
    return body.data || body
  },

  actAs: async (userId: number): Promise<LoginResponse> => {
    const response = await api.post('/auth/act-as', { user_id: userId })
    const body = response.data
    return body.data || body
  },
}
