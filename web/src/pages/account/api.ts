import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '@/framework/request/http'

export interface DeletionStatus {
  requested: boolean
  status: string
  requestedAt?: string
}

export interface DeleteResult {
  topicsDeleted: number
  repliesDeleted: number
  notificationsDeleted: number
  preferencesDeleted: boolean
  accountClosurePending: boolean
}

const KEY = ['account'] as const

export function useDeletionStatus() {
  return useQuery({ queryKey: [...KEY, 'deletion'], queryFn: () => api.get<DeletionStatus>('/me/deletion') })
}

export function useDeleteAccount() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (confirm: string) => api.post<DeleteResult>('/me/delete', { confirm }),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}

export async function exportMyData(): Promise<void> {
  const data = await api.get<Record<string, unknown>>('/me/export')
  const blob = new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `nexforum-export-${Date.now()}.json`
  a.click()
  URL.revokeObjectURL(url)
}
