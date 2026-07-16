import api from './api'

interface ReportParams {
  start_date: string
  end_date: string
  account_id?: number
  sender_id?: string
  status?: string
}

interface DailyReport {
  date: string
  sent: number
  delivered: number
  failed: number
  pending: number
  cost: number
}

interface AccountReport {
  account_id: number
  company_name: string
  total_sent: number
  total_delivered: number
  total_failed: number
  total_cost: number
}

interface SenderReport {
  sender_id: string
  total_sent: number
  total_delivered: number
  total_failed: number
  total_cost: number
}

export const reportService = {
  getDailyReport: async (params: ReportParams): Promise<DailyReport[]> => {
    const { data } = await api.get<DailyReport[]>('/reports/daily', { params })
    return data
  },

  getAccountReport: async (params: ReportParams): Promise<AccountReport[]> => {
    const { data } = await api.get<AccountReport[]>('/reports/accounts', { params })
    return data
  },

  getSenderReport: async (params: ReportParams): Promise<SenderReport[]> => {
    const { data } = await api.get<SenderReport[]>('/reports/senders', { params })
    return data
  },

  getSummary: async (params: ReportParams) => {
    const { data } = await api.get('/reports/summary', { params })
    return data
  },

  exportReport: async (params: ReportParams & { format: 'csv' | 'pdf' }): Promise<Blob> => {
    const { data } = await api.get('/reports/export', {
      params,
      responseType: 'blob',
    })
    return data
  },
}
