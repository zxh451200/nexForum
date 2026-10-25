import { useQuery } from '@tanstack/react-query'
import { api } from '@/framework/request/http'

/** 公开用户主页（GET /public/users/:id）。 */
export interface PublicUser {
  id: string
  username: string
  nickname?: string | null
  avatar?: string | null
  bio?: string | null
  website?: string | null
  location?: string | null
  joinedAt?: string | null
  topicsCount?: number
  repliesCount?: number
  trustLevel?: number
}

export interface UserBadge {
  code: string
  name: string
  description: string
  icon: string
  awardedAt?: string | null
}

export const publicProfileKeys = {
  user: (id?: string) => ['public-profile', 'user', id] as const,
  badges: (id?: string) => ['public-profile', 'badges', id] as const,
}

export function useUserBadges(id?: string) {
  return useQuery({
    queryKey: publicProfileKeys.badges(id),
    queryFn: () => api.get<UserBadge[]>(`/public/users/${encodeURIComponent(id as string)}/badges`, undefined, { silent: true }),
    enabled: !!id,
    retry: false,
  })
}

export function usePublicUser(id?: string) {
  return useQuery({
    queryKey: publicProfileKeys.user(id),
    queryFn: () =>
      api.get<PublicUser>(
        `/public/users/${encodeURIComponent(id as string)}`,
        undefined,
        { silent: true },
      ),
    enabled: !!id,
    retry: false,
    staleTime: 30_000,
  })
}

/** 只允许 http(s) 链接，避免把不可信数据渲染成 javascript: 等危险地址。 */
export function safeHttpUrl(value?: string | null): string | undefined {
  if (!value) return undefined
  try {
    const url = new URL(value)
    return url.protocol === 'http:' || url.protocol === 'https:' ? url.toString() : undefined
  } catch {
    return undefined
  }
}
