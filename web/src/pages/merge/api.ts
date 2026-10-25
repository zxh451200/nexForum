import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ApiError, api } from '@/framework/request/http'

/** GET /topics/:id 的子集：合并页只关心标题、状态与回复数。 */
export interface TopicSummary {
  id: string
  title: string
  status: string
  replyCount?: number
}

/** POST /topics/:id/merge 的返回体。 */
export interface MergeResult {
  sourceId: string
  targetId: string
  movedReplies: number
}

const KEY = ['merge'] as const

/** 从 ApiError 读取业务码（后端与 HTTP 状态一致，404 用于区分目标不存在）。 */
export function errorStatus(error: unknown): number | undefined {
  return error instanceof ApiError ? error.code : undefined
}

/** 读取主题详情；404 由调用方转换成页面文案。 */
export function fetchTopic(id: string) {
  return api.get<TopicSummary>(`/topics/${encodeURIComponent(id)}`, undefined, { silent: true })
}

/** 选择框下方的主题预览；非超管传 undefined 时不查询。 */
export function useTopicSummary(id?: string) {
  return useQuery({
    queryKey: [...KEY, 'topic', id],
    queryFn: () => fetchTopic(id as string),
    enabled: !!id,
    retry: false,
    staleTime: 15_000,
  })
}

export function useMergeTopics() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ sourceId, targetId }: { sourceId: string; targetId: string }) =>
      api.post<MergeResult>(`/topics/${encodeURIComponent(sourceId)}/merge`, { targetId }),
    onSuccess: () => {
      // 管理列表、论坛页与合并页预览都可能在展示旧状态。
      void qc.invalidateQueries({ queryKey: ['topic'] })
      void qc.invalidateQueries({ queryKey: ['forum'] })
      void qc.invalidateQueries({ queryKey: KEY })
    },
  })
}
