import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '@/framework/request/http'
import type { Page, PageQuery } from '@/framework/request/types'

export interface Reply {
  id: string
  topicId: string
  authorId: string
  content: string
  parentId: string
  status: string
  createdAt: string
  updatedAt: string
}

export interface ReplyForm {
  topicId: string
  authorId: string
  content: string
  parentId: string
  status: string
}

/** 列表查询：keyword 与各筛选项（字典 / 引用字段的值）。 */
export type ReplyQuery = PageQuery

const KEY = ['reply'] as const

export function useReplyList(query: ReplyQuery) {
  return useQuery({
    queryKey: [...KEY, 'list', query],
    queryFn: () => api.get<Page<Reply>>('/replies', query),
    placeholderData: keepPreviousData,
  })
}

export function useSaveReply() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, data }: { id?: string; data: ReplyForm }) =>
      id ? api.put<Reply>(`/replies/${id}`, data) : api.post<Reply>('/replies', data),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}

export function useDeleteReplys() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (ids: string[]) =>
      ids.length === 1 ? api.del(`/replies/${ids[0]}`) : api.del('/replies', { ids: ids.join(',') }),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}
