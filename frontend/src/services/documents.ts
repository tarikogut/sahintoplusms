import api from './api'

export type DocumentStatus = 'PENDING' | 'APPROVED' | 'REJECTED'

export type DocumentType = 'CONTRACT' | 'INVOICE' | 'ID_CARD' | 'TAX_DOCUMENT' | 'OTHER'

export interface Document {
  id: number
  account_id: number
  account_name: string
  user_id: number
  user_name: string
  title: string
  type: string
  description: string
  file_url: string
  status: DocumentStatus
  review_note: string
  reviewed_by: number | null
  reviewed_at: string | null
  created_at: string
  updated_at: string
}

export interface PaginatedDocumentsResponse {
  success: boolean
  data: Document[]
  total: number
  page: number
  per_page: number
  total_pages: number
}

export const DOCUMENT_TYPE_LABELS: Record<string, string> = {
  CONTRACT: 'Sözleşme',
  INVOICE: 'Fatura',
  ID_CARD: 'Kimlik Kartı',
  TAX_DOCUMENT: 'Vergi Belgesi',
  OTHER: 'Diğer',
}

export const documentsService = {
  create: async (data: {
    title: string
    type: string
    description?: string
    file_url?: string
  }) => {
    const response = await api.post('/documents', data)
    const body = response.data
    return body.data || body
  },

  getMyDocuments: async (page = 1, perPage = 20, status?: string) => {
    const params = new URLSearchParams({
      page: String(page),
      per_page: String(perPage),
    })
    if (status) params.append('status', status)
    const response = await api.get(`/documents/my?${params}`)
    const body = response.data
    return body.data || body
  },

  getAllDocuments: async (page = 1, perPage = 20, status?: string) => {
    const params = new URLSearchParams({
      page: String(page),
      per_page: String(perPage),
    })
    if (status) params.append('status', status)
    const response = await api.get(`/documents/all?${params}`)
    const body = response.data
    return body.data || body
  },

  approve: async (id: number, note?: string) => {
    const response = await api.post(`/documents/${id}/approve`, { note })
    const body = response.data
    return body.data || body
  },

  reject: async (id: number, note?: string) => {
    const response = await api.post(`/documents/${id}/reject`, { note })
    const body = response.data
    return body.data || body
  },

  delete: async (id: number) => {
    const response = await api.delete(`/documents/${id}`)
    const body = response.data
    return body.data || body
  },

  getPendingCount: async () => {
    const response = await api.get('/documents/pending-count')
    const body = response.data
    return body.data || body
  },
}
