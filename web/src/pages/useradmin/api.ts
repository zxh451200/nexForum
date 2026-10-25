import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ApiError, api } from '@/framework/request/http'
import type { Page } from '@/framework/request/types'

export type SanctionKind = 'suspend' | 'ban'

/** 用户警告（GET/POST /users/:id/warnings）。 */
export interface UserWarning {
  id: string
  userId: string
  reason: string
  createdAt: string
  createdBy?: string
}

/** 用户处罚（GET/POST /users/:id/sanctions）。revokedAt 为空表示仍生效。 */
export interface UserSanction {
  id: string
  userId: string
  kind: SanctionKind
  reason: string
  createdAt: string
  /** 可选截止时间；为空表示永久（suspend 时由后端解释） */
  expiresAt?: string | null
  revokedAt?: string | null
  createdBy?: string
}

export interface SanctionInput {
  kind: SanctionKind
  reason: string
  /** 仅 suspend 使用，ISO UTC */
  expiresAt?: string
}

/** 后端列表接口可能直接返回数组，也可能返回分页对象；两种都兼容。 */
type ListLike<T> = T[] | Page<T>

const KEY = ['user-admin'] as const

export const userAdminKeys = {
  warnings: (userId: string) => [...KEY, 'warnings', userId] as const,
  sanctions: (userId: string) => [...KEY, 'sanctions', userId] as const,
}

export function errorStatus(error: unknown): number | undefined {
  return error instanceof ApiError ? error.code : undefined
}

export function errorMessage(error: unknown, fallback: string): string {
  return error instanceof ApiError && error.message ? error.message : fallback
}

async function fetchList<T>(url: string): Promise<T[]> {
  const data = await api.get<ListLike<T>>(url, undefined, { silent: true })
  return Array.isArray(data) ? data : (data?.list ?? [])
}

export function useUserWarnings(userId: string) {
  return useQuery({
    queryKey: userAdminKeys.warnings(userId),
    queryFn: () => fetchList<UserWarning>(`/users/${userId}/warnings`),
    enabled: !!userId,
    staleTime: 15_000,
  })
}

export function useUserSanctions(userId: string) {
  return useQuery({
    queryKey: userAdminKeys.sanctions(userId),
    queryFn: () => fetchList<UserSanction>(`/users/${userId}/sanctions`),
    enabled: !!userId,
    staleTime: 15_000,
  })
}

export function useAddWarning(userId: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (reason: string) =>
      api.post<UserWarning>(`/users/${userId}/warnings`, { reason }, { silent: true }),
    onSuccess: () => qc.invalidateQueries({ queryKey: userAdminKeys.warnings(userId) }),
  })
}

export function useAddSanction(userId: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (input: SanctionInput) =>
      api.post<UserSanction>(
        `/users/${userId}/sanctions`,
        { kind: input.kind, reason: input.reason, ...(input.expiresAt ? { expiresAt: input.expiresAt } : {}) },
        { silent: true },
      ),
    onSuccess: () => qc.invalidateQueries({ queryKey: userAdminKeys.sanctions(userId) }),
  })
}

export function useRevokeSanction(userId: string) {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (sanctionId: string) =>
      api.del<null>(`/users/${userId}/sanctions/${sanctionId}`, undefined, { silent: true }),
    onSuccess: () => qc.invalidateQueries({ queryKey: userAdminKeys.sanctions(userId) }),
  })
}
