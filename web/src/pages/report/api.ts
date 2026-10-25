import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '@/framework/request/http'
import type { Page, PageQuery } from '@/framework/request/types'

export interface Report {
  id: string
  targetType: string
  targetId: number
  reasonCode: string
  reasonText: string
  status: string
  reporterId: string
  resolvedBy: string
  resolution: string
  createdAt: string
  updatedAt: string
}

export interface ReportForm {
  targetType: string
  targetId: number
  reasonCode: string
  reasonText: string
  status: string
  reporterId: string
  resolvedBy: string
  resolution: string
}

/** 列表查询：keyword 与各筛选项（字典 / 引用字段的值）。 */
export type ReportQuery = PageQuery

const KEY = ['report'] as const

export function useReportList(query: ReportQuery) {
  return useQuery({
    queryKey: [...KEY, 'list', query],
    queryFn: () => api.get<Page<Report>>('/reports', query),
    placeholderData: keepPreviousData,
  })
}

export function useSaveReport() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, data }: { id?: string; data: ReportForm }) =>
      id ? api.put<Report>(`/reports/${id}`, data) : api.post<Report>('/reports', data),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}

export function useDeleteReports() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (ids: string[]) =>
      ids.length === 1 ? api.del(`/reports/${ids[0]}`) : api.del('/reports', { ids: ids.join(',') }),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}
