import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ApiError, api } from '@/framework/request/http'
import type { Page } from '@/framework/request/types'

export interface BookmarkItem {
  id: string
  targetType: string
  targetId: string
  /** 主题标题或回复正文摘要 */
  title: string
  /** 用户备注（最多 500 字） */
  note?: string
  createdAt: string
  /** 回复收藏若后端返回所属主题，可直接跳转；未返回则不可跳转 */
  topicId?: string
}

export interface BookmarkQuery {
  page: number
  pageSize: number
}

const BOOKMARKS = ['bookmarks'] as const

export const bookmarkKeys = {
  mine: (query: BookmarkQuery) => [...BOOKMARKS, 'mine', query] as const,
  all: BOOKMARKS,
}

export function errorStatus(error: unknown): number | undefined {
  return error instanceof ApiError ? error.code : undefined
}

export function errorMessage(error: unknown, fallback: string): string {
  return error instanceof ApiError && error.message ? error.message : fallback
}

export function useMyBookmarks(query: BookmarkQuery) {
  return useQuery({
    queryKey: bookmarkKeys.mine(query),
    queryFn: () =>
      api.get<Page<BookmarkItem>>(
        '/bookmarks/mine',
        { page: query.page, pageSize: query.pageSize },
        { silent: true },
      ),
    placeholderData: keepPreviousData,
    staleTime: 30_000,
  })
}

export function useRemoveBookmark() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (item: Pick<BookmarkItem, 'targetType' | 'targetId'>) =>
      api.del<unknown>(
        `/bookmarks?targetType=${encodeURIComponent(item.targetType)}&targetId=${encodeURIComponent(item.targetId)}`,
        undefined,
        { silent: true },
      ),
    onSuccess: () => qc.invalidateQueries({ queryKey: BOOKMARKS }),
  })
}


export function useUpdateBookmarkNote() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (input: { targetType: string; targetId: string; note: string }) =>
      api.put('/bookmarks/note', input, { silent: true }),
    onSuccess: () => qc.invalidateQueries({ queryKey: BOOKMARKS }),
  })
}
