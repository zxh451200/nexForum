import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '@/framework/request/http'

export interface AssistantStatus {
  enabled: boolean
  model: string
}

export interface ChatAnswer {
  usageId: string
  content: string
  model: string
  totalTokens: number
}

export interface RAGCitation {
  index: number
  type: string
  topicId: string
  title: string
  slug?: string
}

export interface RAGAnswer {
  usageId: string
  answer: string
  noAnswer: boolean
  citations: RAGCitation[]
  model: string
  totalTokens: number
}

export interface AssistantQuota {
  date: string
  limit: number
  used: number
  remaining: number
  tokensToday: number
  enabled: boolean
  resetAt: string
}

export function useAssistantQuota(enabled = true) {
  return useQuery({
    queryKey: ['assistant', 'quota'],
    queryFn: () => api.get<AssistantQuota>('/assistant/quota', undefined, { silent: true }),
    enabled,
    staleTime: 30_000,
  })
}

export function useAssistantStatus() {
  return useQuery({
    queryKey: ['assistant', 'status'],
    queryFn: () => api.get<AssistantStatus>('/assistant/status'),
  })
}

export function useChat() {
  return useMutation({
    mutationFn: (prompt: string) => api.post<ChatAnswer>('/assistant/chat', { prompt }),
  })
}

export function useSummarize() {
  return useMutation({
    mutationFn: (text: string) => api.post<ChatAnswer>('/assistant/summarize', { text }),
  })
}

export function useAsk() {
  return useMutation({
    mutationFn: (question: string) => api.post<RAGAnswer>('/assistant/ask', { question }),
  })
}


export interface AIHistoryItem {
  id: string
  kind: string
  model: string
  totalTokens: number
  latencyMs: number
  success: boolean
  errorCode?: string
  createdAt: string
  rating?: string
}

export interface AIHistory {
  list: AIHistoryItem[]
  total: number
  page: number
  pageSize: number
}

export function useAIHistory(enabled = true, page = 1, pageSize = 8) {
  return useQuery({
    queryKey: ['assistant', 'history', page, pageSize],
    queryFn: () => api.get<AIHistory>('/assistant/history', { page, pageSize }, { silent: true }),
    enabled,
  })
}

export function useAIFeedback() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ usageId, rating, comment }: { usageId: string; rating: 'up' | 'down'; comment?: string }) =>
      api.post('/assistant/feedback', { usageId, rating, comment }, { silent: true }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['assistant', 'history'] }),
  })
}

export function errorMessage(e: unknown, fallback: string) {
  if (e && typeof e === 'object' && 'message' in e && typeof (e as { message?: unknown }).message === 'string') {
    return (e as { message: string }).message
  }
  return fallback
}
