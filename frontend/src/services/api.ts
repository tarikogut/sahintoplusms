import axios from 'axios'
import { useAuthStore } from '@/store/auth-store'

const api = axios.create({
  baseURL: '/api/v1',
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json',
  },
})

api.interceptors.request.use(
  (config) => {
    const token = useAuthStore.getState().token
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => Promise.reject(error),
)

api.interceptors.response.use(
  (response) => response,
  async (error) => {
    const originalRequest = error.config

    if (error.response?.status === 401 && !originalRequest._retry) {
      const url = originalRequest?.url || ''
      const isAuthEndpoint = url.includes('/auth/login') || url.includes('/auth/refresh') || url.includes('/auth/forgot-password') || url.includes('/auth/reset-password')
      if (!isAuthEndpoint) {
        originalRequest._retry = true
        useAuthStore.getState().logout()
        window.location.href = '/login'
      }
      return Promise.reject(error)
    }

    const msg = error.response?.data?.message || error.response?.data?.error
    if (msg) {
      return Promise.reject(new Error(msg))
    }

    return Promise.reject(error)
  },
)

export default api
