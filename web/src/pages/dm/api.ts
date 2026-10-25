import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '@/framework/request/http'

export interface DMConversation {
  id: string
  kind: 'direct' | 'group'
  title: string
  memberIds: string[]
  unread: number
  lastMessage?: DMMessage
  updatedAt: string
}

export interface DMMessage {
  id: string
  conversationId: string
  senderId: string
  content: string
  createdAt: string
}

const KEY = ['dm'] as const

export function useConversations() {
  return useQuery({
    queryKey: [...KEY, 'conversations'],
    queryFn: () => api.get<DMConversation[]>('/dm/conversations'),
  })
}

export function useMessages(conversationId?: string) {
  return useQuery({
    queryKey: [...KEY, 'messages', conversationId],
    queryFn: () => api.get<DMMessage[]>(`/dm/conversations/${conversationId}/messages`),
    enabled: !!conversationId,
  })
}

export function useSendMessage() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, content }: { id: string; content: string }) =>
      api.post<DMMessage>(`/dm/conversations/${id}/messages`, { content }),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}

export function useMarkRead() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => api.post<void>(`/dm/conversations/${id}/read`, {}),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}
