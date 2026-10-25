import { useMutation, useQuery } from '@tanstack/react-query'
import { api } from '@/framework/request/http'

export interface AssistantStatus {
  enabled: boolean
  model: string
}

export interface ChatAnswer {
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
  answer: string
  noAnswer: boolean
  citations: RAGCitation[]
  model: string
  totalTokens: number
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
