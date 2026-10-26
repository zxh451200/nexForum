import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ApiError, api } from '@/framework/request/http'
import type { Page } from '@/framework/request/types'

export interface FollowItem {
  targetType: string
  targetId: string
  /** 用户名或主题标题（后端已做回退） */
  title: string
  createdAt?: string
}

export interface FollowFeedItem {
  id: string
  title: string
  authorId?: string
  content?: string
  categoryId?: string
  replyCount?: number
  createdAt?: string
}

export interface FollowFeedQuery {
  page: number
  pageSize: number
}

const FOLLOWS = ['follows'] as const

export const followKeys = {
  mine: [...FOLLOWS, 'mine'] as const,
  feed: (query: FollowFeedQuery) => [...FOLLOWS, 'feed', query] as const,
  all: FOLLOWS,
}

export function errorStatus(error: unknown): number | undefined {
  return error instanceof ApiError ? error.code : undefined
}

export function errorMessage(error: unknown, fallback: string): string {
  return error instanceof ApiError && error.message ? error.message : fallback
}

export function useFollowsMine(enabled = true, targetType?: string) {
  return useQuery({
    queryKey: [...followKeys.mine, targetType ?? 'all'],
    queryFn: () =>
      api.get<FollowItem[]>(
        '/follows/mine',
        targetType ? { targetType } : undefined,
        { silent: true },
      ),
    enabled,
    staleTime: 30_000,
  })
}

export function useFollowFeed(query: FollowFeedQuery, enabled = true) {
  return useQuery({
    queryKey: followKeys.feed(query),
    queryFn: () =>
      api.get<Page<FollowFeedItem>>(
        '/follows/feed',
        { page: query.page, pageSize: query.pageSize },
        { silent: true },
      ),
    enabled,
    placeholderData: keepPreviousData,
    staleTime: 30_000,
  })
}

export function useFollowToggle() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ targetType, targetId, follow }: { targetType: string; targetId: string; follow: boolean }) =>
      follow
        ? api.put<unknown>('/follows', { targetType, targetId }, { silent: true })
        : api.del<unknown>(
            `/follows?targetType=${encodeURIComponent(targetType)}&targetId=${encodeURIComponent(targetId)}`,
            undefined,
            { silent: true },
          ),
    onSuccess: () => qc.invalidateQueries({ queryKey: FOLLOWS }),
  })
}

export function useUnfollow() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (item: Pick<FollowItem, 'targetType' | 'targetId'>) =>
      api.del<unknown>(
        `/follows?targetType=${encodeURIComponent(item.targetType)}&targetId=${encodeURIComponent(item.targetId)}`,
        undefined,
        { silent: true },
      ),
    onSuccess: () => qc.invalidateQueries({ queryKey: FOLLOWS }),
  })
}
