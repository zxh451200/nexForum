import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ApiError, api } from '@/framework/request/http'

export type SubscriptionTargetType = 'topic' | 'category'

export interface SubscriptionItem {
  targetType: string
  targetId: string
  /** 主题标题或分类名称；目标已删除时可能为空 */
  title: string
  createdAt: string
}

export interface SubscriptionStatus {
  subscribed: boolean
}

const SUBSCRIPTIONS = ['subscriptions'] as const

export const subscriptionKeys = {
  all: SUBSCRIPTIONS,
  mine: (targetType?: SubscriptionTargetType) =>
    [...SUBSCRIPTIONS, 'mine', targetType ?? 'all'] as const,
  status: (targetType: SubscriptionTargetType, targetId?: string) =>
    [...SUBSCRIPTIONS, 'status', targetType, targetId] as const,
}

export function errorStatus(error: unknown): number | undefined {
  return error instanceof ApiError ? error.code : undefined
}

export function errorMessage(error: unknown, fallback: string): string {
  return error instanceof ApiError && error.message ? error.message : fallback
}

/** 我的订阅：后端按订阅 id 倒序返回，最多 200 条。 */
export function useMySubscriptions(targetType?: SubscriptionTargetType, enabled = true) {
  return useQuery({
    queryKey: subscriptionKeys.mine(targetType),
    queryFn: () =>
      api.get<SubscriptionItem[]>(
        '/subscriptions/mine',
        targetType ? { targetType } : undefined,
        { silent: true },
      ),
    enabled,
    staleTime: 30_000,
  })
}

export function useSubscriptionStatus(
  targetType: SubscriptionTargetType,
  targetId?: string,
  enabled = true,
) {
  return useQuery({
    queryKey: subscriptionKeys.status(targetType, targetId),
    queryFn: () =>
      api.get<SubscriptionStatus>(
        '/subscriptions/status',
        { targetType, targetId },
        { silent: true },
      ),
    enabled: !!targetId && enabled,
    retry: false,
    staleTime: 30_000,
  })
}

export interface ToggleSubscriptionInput {
  targetType: SubscriptionTargetType
  targetId: string
  subscribed: boolean
}

/** 订阅/取消订阅，带回写状态缓存；成功后刷新“我的订阅”列表。 */
export function useToggleSubscription() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ targetType, targetId, subscribed }: ToggleSubscriptionInput) =>
      subscribed
        ? api.put<SubscriptionStatus>(
            '/subscriptions',
            { targetType, targetId },
            { silent: true },
          )
        : api.del<SubscriptionStatus>(
            `/subscriptions?targetType=${encodeURIComponent(targetType)}&targetId=${encodeURIComponent(targetId)}`,
            undefined,
            { silent: true },
          ),
    onMutate: async ({ targetType, targetId, subscribed }) => {
      const key = subscriptionKeys.status(targetType, targetId)
      await qc.cancelQueries({ queryKey: key })
      const previous = qc.getQueryData<SubscriptionStatus>(key)
      qc.setQueryData<SubscriptionStatus>(key, { subscribed })
      return { key, previous }
    },
    onError: (_error, _input, context) => {
      if (context?.previous) qc.setQueryData(context.key, context.previous)
    },
    onSuccess: (data, { targetType, targetId }) => {
      qc.setQueryData(subscriptionKeys.status(targetType, targetId), data)
    },
    onSettled: () => qc.invalidateQueries({ queryKey: SUBSCRIPTIONS }),
  })
}
