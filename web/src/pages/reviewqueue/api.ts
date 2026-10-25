import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '@/framework/request/http'

export interface QueueReport {
  id: string
  targetType: string
  targetId: string
  reasonCode: string
  reasonText: string
  status: string
  reporterId: string
  resolvedBy?: string
  resolution?: string
  createdAt: string
}

export interface QueueData {
  list: QueueReport[]
  total: number
  page: number
  pageSize: number
  counts: Record<string, number>
}

export interface AISuggestion {
  risk: string
  reason: string
  model?: string
  totalTokens?: number
}

const KEY = ['reviewQueue'] as const

export function useReviewQueue(status: string, targetType: string, page: number, pageSize = 20) {
  return useQuery({
    queryKey: [...KEY, status, targetType, page, pageSize],
    queryFn: () =>
      api.get<QueueData>('/reports/queue', {
        status: status || undefined,
        targetType: targetType || undefined,
        page,
        pageSize,
      }),
    placeholderData: keepPreviousData,
  })
}

export function useDecideReport() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (input: { id: string; decision: 'resolve' | 'reject'; action?: 'hide' | 'delete' | 'none'; resolution?: string }) =>
      api.post(`/reports/${encodeURIComponent(input.id)}/decide`, input),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}

export function useAIReview() {
  return useMutation({
    mutationFn: (id: string) =>
      api.post<{ reportId: string; suggestion: AISuggestion }>(
        `/reports/${encodeURIComponent(id)}/ai-review`,
        undefined,
        { silent: true },
      ),
  })
}

export function errorMessage(e: unknown, fallback: string) {
  if (e && typeof e === 'object' && 'message' in e && typeof (e as { message?: unknown }).message === 'string') {
    return (e as { message: string }).message
  }
  return fallback
}
