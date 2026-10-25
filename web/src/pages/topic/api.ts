import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '@/framework/request/http'
import type { Page, PageQuery } from '@/framework/request/types'

export interface Topic {
  id: string
  title: string
  categoryId: string
  authorId: string
  content: string
  status: string
  isPinned: boolean
  isLocked: boolean
  createdAt: string
  updatedAt: string
}

export interface TopicForm {
  title: string
  categoryId: string
  authorId: string
  content: string
  status: string
  isPinned: boolean
  isLocked: boolean
}

/** 列表查询：keyword 与各筛选项（字典 / 引用字段的值）。 */
export type TopicQuery = PageQuery

const KEY = ['topic'] as const

export function useTopicList(query: TopicQuery) {
  return useQuery({
    queryKey: [...KEY, 'list', query],
    queryFn: () => api.get<Page<Topic>>('/topics', query),
    placeholderData: keepPreviousData,
  })
}

export function useSaveTopic() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, data }: { id?: string; data: TopicForm }) =>
      id ? api.put<Topic>(`/topics/${id}`, data) : api.post<Topic>('/topics', data),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}

export function useDeleteTopics() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (ids: string[]) =>
      ids.length === 1 ? api.del(`/topics/${ids[0]}`) : api.del('/topics', { ids: ids.join(',') }),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}
