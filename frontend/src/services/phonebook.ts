import api from './api'
import type { Contact, Group, PaginatedResponse } from '@/types'

interface ContactListParams {
  page?: number
  limit?: number
  search?: string
  group_id?: number
  tags?: string
}

interface GroupListParams {
  page?: number
  limit?: number
  search?: string
}

interface ImportParams {
  file: File
  group_id?: number
  tags?: string
}

export const phonebookService = {
  listContacts: async (params?: ContactListParams): Promise<PaginatedResponse<Contact>> => {
    const { data } = await api.get<PaginatedResponse<Contact>>('/phonebook/contacts', { params })
    return data
  },

  getContactById: async (id: number): Promise<Contact> => {
    const { data } = await api.get<Contact>(`/phonebook/contacts/${id}`)
    return data
  },

  createContact: async (contactData: Partial<Contact>): Promise<Contact> => {
    const { data } = await api.post<Contact>('/phonebook/contacts', contactData)
    return data
  },

  updateContact: async (id: number, contactData: Partial<Contact>): Promise<Contact> => {
    const { data } = await api.put<Contact>(`/phonebook/contacts/${id}`, contactData)
    return data
  },

  deleteContact: async (id: number): Promise<void> => {
    await api.delete(`/phonebook/contacts/${id}`)
  },

  bulkDeleteContacts: async (ids: number[]): Promise<{ deleted: number }> => {
    const { data } = await api.post<{ deleted: number }>('/phonebook/contacts/bulk-delete', { ids })
    return data
  },

  searchContacts: async (query: string): Promise<Contact[]> => {
    const { data } = await api.get<Contact[]>('/phonebook/contacts/search', { params: { q: query } })
    return data
  },

  importContacts: async (params: ImportParams): Promise<{ imported: number; skipped: number }> => {
    const formData = new FormData()
    formData.append('file', params.file)
    if (params.group_id) formData.append('group_id', String(params.group_id))
    if (params.tags) formData.append('tags', params.tags)
    const { data } = await api.post<{ imported: number; skipped: number }>('/phonebook/contacts/import', formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
    })
    return data
  },

  exportContacts: async (params?: { group_id?: number; tags?: string }): Promise<Blob> => {
    const { data } = await api.get('/phonebook/contacts/export', {
      params,
      responseType: 'blob',
    })
    return data
  },

  listGroups: async (params?: GroupListParams): Promise<PaginatedResponse<Group>> => {
    const { data } = await api.get<PaginatedResponse<Group>>('/phonebook/groups', { params })
    return data
  },

  getGroupById: async (id: number): Promise<Group> => {
    const { data } = await api.get<Group>(`/phonebook/groups/${id}`)
    return data
  },

  createGroup: async (groupData: Partial<Group>): Promise<Group> => {
    const { data } = await api.post<Group>('/phonebook/groups', groupData)
    return data
  },

  updateGroup: async (id: number, groupData: Partial<Group>): Promise<Group> => {
    const { data } = await api.put<Group>(`/phonebook/groups/${id}`, groupData)
    return data
  },

  deleteGroup: async (id: number): Promise<void> => {
    await api.delete(`/phonebook/groups/${id}`)
  },

  addContactsToGroup: async (groupId: number, contactIds: number[]): Promise<Group> => {
    const { data } = await api.post<Group>(`/phonebook/groups/${groupId}/contacts`, { contact_ids: contactIds })
    return data
  },

  removeContactsFromGroup: async (groupId: number, contactIds: number[]): Promise<Group> => {
    const { data } = await api.delete<Group>(`/phonebook/groups/${groupId}/contacts`, {
      data: { contact_ids: contactIds },
    })
    return data
  },
}
