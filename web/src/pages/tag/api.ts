import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '@/framework/request/http'
import type { Page, PageQuery } from '@/framework/request/types'

export interface Tag {
  id: string
  name: string
  description: string
  color: string
  createdAt: string
  updatedAt: string
}

export interface TagForm {
  name: string
  description: string
  color: string
}

/** 列表查询：keyword 与各筛选项（字典 / 引用字段的值）。 */
export type TagQuery = PageQuery

const KEY = ['tag'] as const

export function useTagList(query: TagQuery) {
  return useQuery({
    queryKey: [...KEY, 'list', query],
    queryFn: () => api.get<Page<Tag>>('/tags', query),
    placeholderData: keepPreviousData,
  })
}

export function useSaveTag() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, data }: { id?: string; data: TagForm }) =>
      id ? api.put<Tag>(`/tags/${id}`, data) : api.post<Tag>('/tags', data),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}

export function useDeleteTags() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (ids: string[]) =>
      ids.length === 1 ? api.del(`/tags/${ids[0]}`) : api.del('/tags', { ids: ids.join(',') }),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}
