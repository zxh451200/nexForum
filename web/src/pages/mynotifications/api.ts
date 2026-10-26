import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '@/framework/request/http'
import type { Page } from '@/framework/request/types'

export interface MyNotification {
  id: string
  title: string
  content: string
  type: string
  isRead: boolean
  createdAt: string
}

const KEY = ['myNotifications'] as const

export function useMyNotifications(page: number, pageSize: number, unreadOnly = false) {
  return useQuery({
    queryKey: [...KEY, page, pageSize, unreadOnly],
    queryFn: () =>
      api.get<Page<MyNotification>>(
        '/notification/mine',
        { page, pageSize, unread: unreadOnly ? 1 : undefined },
        { silent: true },
      ),
    placeholderData: keepPreviousData,
  })
}

export function useUnreadCount() {
  return useQuery({
    queryKey: [...KEY, 'unread'],
    queryFn: () => api.get<{ count: number }>('/notification/unread-count', undefined, { silent: true }),
    refetchInterval: 30_000,
  })
}

export function useMarkRead() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => api.post(`/notification/${encodeURIComponent(id)}/read`, undefined, { silent: true }),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}

export function errorMessage(e: unknown, fallback: string) {
  if (e && typeof e === 'object' && 'message' in e && typeof (e as { message?: unknown }).message === 'string') {
    return (e as { message: string }).message
  }
  return fallback
}


export function useReadAll() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: () => api.post('/notification/read-all', undefined, { silent: true }),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}
