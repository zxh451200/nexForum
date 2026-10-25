import { useMemo } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ApiError, api } from '@/framework/request/http'

/** GET /blocks/mine 的列表项。 */
export interface BlockedUser {
  userId: string
  createdAt: string
}

export interface BlockStatus {
  blocked: boolean
}

const BLOCKS = ['blocks'] as const

export const blockKeys = {
  mine: [...BLOCKS, 'mine'] as const,
  status: (userId?: string) => [...BLOCKS, 'status', userId] as const,
}

/** 优先展示服务端已本地化的错误文案。 */
export function errorMessage(error: unknown, fallback: string): string {
  return error instanceof ApiError && error.message ? error.message : fallback
}

/** 我的屏蔽列表；失败时静默，调用方按“无屏蔽”处理。 */
export function useBlockedUsers(enabled = true) {
  return useQuery({
    queryKey: blockKeys.mine,
    queryFn: () => api.get<BlockedUser[]>('/blocks/mine', undefined, { silent: true }),
    enabled,
    staleTime: 30_000,
  })
}

/** 我的屏蔽用户 ID 集合，供论坛/关注动态做纯客户端过滤。 */
export function useBlockedIds(enabled = true) {
  const query = useBlockedUsers(enabled)
  return useMemo(
    () => new Set((query.data ?? []).map((item) => item.userId)),
    [query.data],
  )
}

/** 我对某个用户的屏蔽状态；未登录或查看自己时不请求。 */
export function useBlockStatus(userId?: string, enabled = true) {
  return useQuery({
    queryKey: blockKeys.status(userId),
    queryFn: () =>
      api.get<BlockStatus>(
        `/blocks/status/${encodeURIComponent(userId as string)}`,
        undefined,
        { silent: true },
      ),
    enabled: enabled && !!userId,
    retry: false,
    staleTime: 30_000,
  })
}

/** 屏蔽/取消屏蔽同一个用户；成功后同步状态并刷新屏蔽列表。 */
export function useSetBlock() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ userId, blocked }: { userId: string; blocked: boolean }) =>
      blocked
        ? api.put<BlockStatus>(`/blocks/${encodeURIComponent(userId)}`, undefined, { silent: true })
        : api.del<BlockStatus>(`/blocks/${encodeURIComponent(userId)}`, undefined, { silent: true }),
    onSuccess: (data, { userId }) => {
      qc.setQueryData(blockKeys.status(userId), data)
      void qc.invalidateQueries({ queryKey: blockKeys.mine })
    },
  })
}
