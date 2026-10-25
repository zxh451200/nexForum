import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '@/framework/request/http'
import type { Page, PageQuery } from '@/framework/request/types'

export interface Notification {
  id: string
  title: string
  content: string
  type: string
  isRead: boolean
  recipientId: string
  createdAt: string
  updatedAt: string
}

export interface NotificationForm {
  title: string
  content: string
  type: string
  isRead: boolean
  recipientId: string
}

/** 列表查询：keyword 与各筛选项（字典 / 引用字段的值）。 */
export type NotificationQuery = PageQuery

const KEY = ['notification'] as const

export function useNotificationList(query: NotificationQuery) {
  return useQuery({
    queryKey: [...KEY, 'list', query],
    queryFn: () => api.get<Page<Notification>>('/notifications', query),
    placeholderData: keepPreviousData,
  })
}

export function useSaveNotification() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, data }: { id?: string; data: NotificationForm }) =>
      id ? api.put<Notification>(`/notifications/${id}`, data) : api.post<Notification>('/notifications', data),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}

export function useDeleteNotifications() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (ids: string[]) =>
      ids.length === 1 ? api.del(`/notifications/${ids[0]}`) : api.del('/notifications', { ids: ids.join(',') }),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}
