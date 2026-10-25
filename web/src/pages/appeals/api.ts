import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ApiError, api } from '@/framework/request/http'
import type { Page } from '@/framework/request/types'

export type AppealStatus = 'pending' | 'accepted' | 'rejected'

/** 可申诉的举报（我的内容被 hide/delete）。appealStatus 为空表示尚未申诉。 */
export interface AppealCandidate {
  reportId: string
  targetType: string
  targetId: string
  title: string
  actionTaken: string
  resolution: string
  decidedAt: string
  appealStatus: AppealStatus | ''
}

/** 提交/决定接口返回的申诉对象。 */
export interface AppealView {
  id: string
  reportId: string
  userId: string
  reason: string
  status: AppealStatus
  resolvedBy: string
  resolution: string
  createdAt: string
  updatedAt: string
}

/** 我的申诉列表项。 */
export interface MyAppeal {
  id: string
  reportId: string
  reason: string
  status: AppealStatus
  resolution: string
  resolvedBy: string
  targetType: string
  targetId: string
  targetTitle: string
  createdAt: string
  updatedAt: string
}

/** 管理员申诉列表项。 */
export interface AdminAppeal {
  id: string
  reportId: string
  userId: string
  reason: string
  status: AppealStatus
  resolution: string
  resolvedBy: string
  targetType: string
  targetId: string
  targetTitle: string
  targetAuthorId: string
  reporterId: string
  actionTaken: string
  createdAt: string
  updatedAt: string
}

export interface AppealPageQuery {
  page: number
  pageSize: number
  status?: AppealStatus
}

export type AppealDecision = 'accept' | 'reject'

const KEY = ['appeals'] as const

export const appealKeys = {
  all: KEY,
  candidates: [...KEY, 'candidates'] as const,
  mine: (query: Pick<AppealPageQuery, 'page' | 'pageSize'>) => [...KEY, 'mine', query] as const,
  admin: (query: AppealPageQuery) => [...KEY, 'admin', query] as const,
}

export function errorStatus(error: unknown): number | undefined {
  return error instanceof ApiError ? error.code : undefined
}

export function errorMessage(error: unknown, fallback: string): string {
  return error instanceof ApiError && error.message ? error.message : fallback
}

export function useAppealCandidates(enabled = true) {
  return useQuery({
    queryKey: appealKeys.candidates,
    queryFn: () => api.get<AppealCandidate[]>('/report-appeals/candidates', undefined, { silent: true }),
    enabled,
    staleTime: 15_000,
  })
}

export function useMyAppeals(query: Pick<AppealPageQuery, 'page' | 'pageSize'>, enabled = true) {
  return useQuery({
    queryKey: appealKeys.mine(query),
    queryFn: () =>
      api.get<Page<MyAppeal>>(
        '/report-appeals/mine',
        { page: query.page, pageSize: query.pageSize },
        { silent: true },
      ),
    enabled,
    placeholderData: keepPreviousData,
    staleTime: 15_000,
  })
}

export function useAdminAppeals(query: AppealPageQuery, enabled = true) {
  return useQuery({
    queryKey: appealKeys.admin(query),
    queryFn: () =>
      api.get<Page<AdminAppeal>>(
        '/report-appeals',
        { status: query.status, page: query.page, pageSize: query.pageSize },
        { silent: true },
      ),
    enabled,
    placeholderData: keepPreviousData,
    staleTime: 15_000,
  })
}

export function useSubmitAppeal() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ reportId, reason }: { reportId: string; reason: string }) =>
      api.post<AppealView>(`/reports/${reportId}/appeal`, { reason }, { silent: true }),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}

export function useDecideAppeal() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({
      id,
      decision,
      resolution,
    }: {
      id: string
      decision: AppealDecision
      resolution: string
    }) => api.post<AppealView>(`/report-appeals/${id}/decide`, { decision, resolution }, { silent: true }),
    onSuccess: () => qc.invalidateQueries({ queryKey: KEY }),
  })
}
