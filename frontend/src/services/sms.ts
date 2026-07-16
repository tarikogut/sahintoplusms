import api from './api'
import type { SMSMessage, SMSBatch, PaginatedResponse, SMSEstimate } from '@/types'

interface SendSMSParams {
  sender_id: string
  recipient: string
  message: string
  is_flash?: boolean
  scheduled_at?: string
}

interface BulkSMSParams {
  sender_id: string
  recipients: string[]
  message: string
  name?: string
  scheduled_at?: string
}

interface SMSListParams {
  page?: number
  limit?: number
  status?: string
  sender_id?: string
  recipient?: string
  batch_id?: number
  start_date?: string
  end_date?: string
}

interface EstimateParams {
  message: string
  recipient_count: number
}

export const smsService = {
  send: async (params: SendSMSParams): Promise<SMSMessage> => {
    const { data } = await api.post<SMSMessage>('/sms/send', params)
    return data
  },

  bulk: async (params: BulkSMSParams): Promise<SMSBatch> => {
    const { data } = await api.post<SMSBatch>('/sms/bulk', params)
    return data
  },

  uploadExcel: async (file: File, senderId: string, message: string, name?: string): Promise<SMSBatch> => {
    const formData = new FormData()
    formData.append('file', file)
    formData.append('sender_id', senderId)
    formData.append('message', message)
    if (name) formData.append('name', name)
    const { data } = await api.post<SMSBatch>('/sms/upload/excel', formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
    })
    return data
  },

  uploadCSV: async (file: File, senderId: string, message: string, name?: string): Promise<SMSBatch> => {
    const formData = new FormData()
    formData.append('file', file)
    formData.append('sender_id', senderId)
    formData.append('message', message)
    if (name) formData.append('name', name)
    const { data } = await api.post<SMSBatch>('/sms/upload/csv', formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
    })
    return data
  },

  list: async (params?: SMSListParams): Promise<PaginatedResponse<SMSMessage>> => {
    const { data } = await api.get<PaginatedResponse<SMSMessage>>('/sms', { params })
    return data
  },

  getById: async (id: number): Promise<SMSMessage> => {
    const { data } = await api.get<SMSMessage>(`/sms/${id}`)
    return data
  },

  retry: async (id: number): Promise<SMSMessage> => {
    const { data } = await api.post<SMSMessage>(`/sms/${id}/retry`)
    return data
  },

  cancel: async (id: number): Promise<SMSMessage> => {
    const { data } = await api.post<SMSMessage>(`/sms/${id}/cancel`)
    return data
  },

  estimate: async (params: EstimateParams): Promise<SMSEstimate> => {
    const { data } = await api.post<SMSEstimate>('/sms/estimate', params)
    return data
  },

  getBatches: async (params?: { page?: number; limit?: number }): Promise<PaginatedResponse<SMSBatch>> => {
    const { data } = await api.get<PaginatedResponse<SMSBatch>>('/sms/batches', { params })
    return data
  },

  getBatchById: async (id: number): Promise<SMSBatch> => {
    const { data } = await api.get<SMSBatch>(`/sms/batches/${id}`)
    return data
  },

  cancelBatch: async (id: number): Promise<SMSBatch> => {
    const { data } = await api.post<SMSBatch>(`/sms/batches/${id}/cancel`)
    return data
  },
}
