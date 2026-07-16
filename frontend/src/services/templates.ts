import api from './api'
import type { SMSTemplate, PaginatedResponse } from '@/types'

interface TemplateListParams {
  page?: number
  limit?: number
  search?: string
}

export const templateService = {
  list: async (params?: TemplateListParams): Promise<PaginatedResponse<SMSTemplate>> => {
    const { data } = await api.get<PaginatedResponse<SMSTemplate>>('/templates', { params })
    return data
  },

  getById: async (id: number): Promise<SMSTemplate> => {
    const { data } = await api.get<SMSTemplate>(`/templates/${id}`)
    return data
  },

  create: async (templateData: Partial<SMSTemplate>): Promise<SMSTemplate> => {
    const { data } = await api.post<SMSTemplate>('/templates', templateData)
    return data
  },

  update: async (id: number, templateData: Partial<SMSTemplate>): Promise<SMSTemplate> => {
    const { data } = await api.put<SMSTemplate>(`/templates/${id}`, templateData)
    return data
  },

  delete: async (id: number): Promise<void> => {
    await api.delete(`/templates/${id}`)
  },
}
