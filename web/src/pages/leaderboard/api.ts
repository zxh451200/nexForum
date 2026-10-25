import { useQuery } from '@tanstack/react-query'
import { api } from '@/framework/request/http'

export interface BadgeDef {
  code: string
  name: string
  description: string
  icon: string
  metric: string
  threshold: number
  awardedAt?: string | null
}

export interface LeaderEntry {
  userId: string
  username: string
  nickname: string
  avatar: string
  value: number
  rank: number
}

export function useBadges() {
  return useQuery({ queryKey: ['badges'], queryFn: () => api.get<BadgeDef[]>('/public/badges') })
}

export function useLeaderboard(metric: string, period: string) {
  return useQuery({
    queryKey: ['leaderboard', metric, period],
    queryFn: () => api.get<LeaderEntry[]>('/public/leaderboard', { metric, period, limit: 20 }),
  })
}
