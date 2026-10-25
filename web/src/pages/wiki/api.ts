import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '@/framework/request/http'
import type { Page, PageQuery } from '@/framework/request/types'

export interface Wiki {
  id: string
  title: string
  slug: string
  categoryId: string
  content: string
  status: string
  version: number
  createdAt: string
  updatedAt: string
}

export interface WikiForm {
  title: string
  slug: string
  categoryId: string
  content: string
  status: string
  version: number
}

/** 列表查询：keyword 与各筛选项（字典 / 引用字段的值）。 */
export type WikiQuery = PageQuery

const KEY = ['wiki'] as const

export function useWikiList(query: WikiQuery) {
  return useQuery({
    queryKey: [...KEY, 'list', query],
    queryFn: () => api.get<Page<Wiki>>('/wikis', query),
    placeholderData: keepPreviousData,
  })
}

export function useSaveWiki() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, data }: { id?: string; data: WikiForm }) =>
      id ? api.put<Wiki>(`/wikis/${id}`, data) : api.post<Wiki>('/wikis', data),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}

export function useDeleteWikis() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (ids: string[]) =>
      ids.length === 1 ? api.del(`/wikis/${ids[0]}`) : api.del('/wikis', { ids: ids.join(',') }),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}
