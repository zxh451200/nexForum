import { useQuery } from '@tanstack/react-query'
import { api } from '@/framework/request/http'

export interface Overview {
  users: number
  topics: number
  replies: number
  wikis: number
  pendingReports: number
}

export interface DayCount {
  day: string
  topics: number
  replies: number
  reports: number
}

export interface TopItem {
  id: string
  name: string
  count: number
}

export interface ModerationStats {
  pending: number
  resolved: number
  rejected: number
  actionsTaken: number
}

const KEY = ['analytics'] as const

export function useOverview() {
  return useQuery({ queryKey: [...KEY, 'overview'], queryFn: () => api.get<Overview>('/analytics/overview') })
}

export function useTrends(days = 14) {
  return useQuery({
    queryKey: [...KEY, 'trends', days],
    queryFn: () => api.get<DayCount[]>('/analytics/trends', { days }),
  })
}

export function useTop(by: 'category' | 'tag') {
  return useQuery({
    queryKey: [...KEY, 'top', by],
    queryFn: () => api.get<TopItem[]>('/analytics/top', { by }),
  })
}

export function useModeration() {
  return useQuery({
    queryKey: [...KEY, 'moderation'],
    queryFn: () => api.get<ModerationStats>('/analytics/moderation'),
  })
}
