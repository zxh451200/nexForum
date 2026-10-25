import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ApiError, api, tokenStore } from '@/framework/request/http'
import type { ApiResponse, Page } from '@/framework/request/types'

export interface Topic {
  id: string
  title: string
  categoryId: string
  authorId: string
  content: string
  contentLang?: string
  status: string
  isPinned: boolean
  isLocked: boolean
  replyCount: number
  lastReplyAt?: string | null
  createdAt: string
  updatedAt: string
  /** 最佳答案回复 id；未设置时为空。 */
  acceptedReplyId?: string
  /** 主题的对外友好链接标识。 */
  slug?: string
}

export interface TopicListQuery {
  page: number
  pageSize: number
  keyword?: string
  categoryId?: string
  /** 仅返回该作者的公开主题（公开用户主页使用）。 */
  authorId?: string
}

/** 公开分类树节点（GET /public/category/tree）。 */
export type CategoryNode = {
  id: string
  name: string
  description?: string
  parentId?: string
  isPublic?: boolean
  children?: CategoryNode[]
}

export interface TopicReply {
  id: string
  authorId: string
  content: string
  parentId?: string
  createdAt: string
}

/** GET /public/topic/:id/replies 的返回体：不带分页参数，固定 { list, total }。 */
export interface TopicReplyList {
  list: TopicReply[]
  total: number
}

export interface ReactionSummary {
  count: number
  mine: boolean
}

export interface ReactionResult {
  active: boolean
  count: number
}

export interface BookmarkStatus {
  bookmarked: boolean
}

/** GET /follows/mine 的列表项（与关注页共用缓存键）。 */
export interface FollowRecord {
  targetType: string
  targetId: string
  title?: string
  createdAt?: string
}

export interface PollOption {
  id: string
  text?: string
  label?: string
  count?: number
  votes?: number
  voteCount?: number
}

export interface Poll {
  id: string
  question: string
  multiple: boolean
  closed?: boolean
  closesAt?: string | null
  totalVoters?: number
  voterCount?: number
  participantCount?: number
  total?: number
  options: PollOption[]
  votedOptionIds?: string[]
  myOptionIds?: string[]
  selectedOptionIds?: string[]
}

export interface CreateTopicInput {
  title: string
  categoryId: string
  content: string
  status: 'published'
  contentLang: string
}

export interface CreatePollInput {
  question: string
  multiple: boolean
  options: string[]
  closesAt?: string
}

/** 主题/回复的公开附件（GET /public/topics/:id/attachments）。 */
export interface Attachment {
  id: string
  fileName: string
  mime: string
  size: number
  url: string
}

/** 主题历史版本（GET /topics/:id/revisions，仅作者/超管）。 */
export interface TopicRevision {
  id: string
  title: string
  content: string
  status: string
  editorId: string
  createdAt: string
}

/** 附件上传目标：topicId 与 replyId 二选一。 */
export interface AttachmentTarget {
  topicId?: string
  replyId?: string
}

const API_BASE = import.meta.env.VITE_API_BASE || '/api/v1'

/**
 * 上传单个附件。框架的 axios 实例无法直接发送 FormData（进度/流式由后端契约要求 fetch），
 * 因此这里复用 tokenStore 中的 access token 手动加 Bearer 头，解析统一的 {code,message,data} 响应。
 */
export async function uploadAttachment(file: File, target: AttachmentTarget): Promise<Attachment> {
  const body = new FormData()
  body.append('file', file)
  if (target.topicId) body.append('topicId', target.topicId)
  if (target.replyId) body.append('replyId', target.replyId)

  const headers: Record<string, string> = {}
  const token = tokenStore.access
  if (token) headers.Authorization = `Bearer ${token}`
  // 与框架 axios 拦截器保持一致：让服务端按界面语言返回错误文案
  const lang = localStorage.getItem('nex-lang')
  if (lang) headers['Accept-Language'] = lang

  let response: Response
  try {
    response = await fetch(`${API_BASE}/attachments`, { method: 'POST', headers, body })
  } catch {
    throw new ApiError(-1, '', undefined)
  }

  let payload: ApiResponse<Attachment> | null = null
  try {
    payload = (await response.json()) as ApiResponse<Attachment>
  } catch {
    payload = null
  }

  if (!response.ok || !payload || payload.code !== 0) {
    throw new ApiError(payload?.code ?? response.status, payload?.message ?? '', response.status)
  }
  return payload.data
}

const FORUM = ['forum'] as const

export const forumKeys = {
  topics: (query: TopicListQuery) => [...FORUM, 'topics', query] as const,
  topicsRoot: [...FORUM, 'topics'] as const,
  categories: [...FORUM, 'categories'] as const,
  topic: (id?: string) => [...FORUM, 'topic', id] as const,
  replies: (id?: string) => [...FORUM, 'replies', id] as const,
  reaction: (id?: string) => [...FORUM, 'reaction', id] as const,
  // 与收藏页共用前缀：收藏页删除后会一并刷新主题页的收藏态
  bookmark: (id?: string) => ['bookmarks', 'status', 'topic', id] as const,
  poll: (id?: string) => [...FORUM, 'poll', id] as const,
  attachments: (id?: string) => [...FORUM, 'attachments', id] as const,
  // 历史版本仅作者/超管可见：缓存键带上查看者，避免同一浏览器切换账号后串数据
  revisions: (id?: string, viewerId?: string) => [...FORUM, 'revisions', id, viewerId] as const,
  followsMine: ['follows', 'mine'] as const,
}

/** 从 ApiError 读取业务码（后端与 HTTP 状态一致，404/403 据此区分）。 */
export function errorStatus(error: unknown): number | undefined {
  return error instanceof ApiError ? error.code : undefined
}

/** 优先展示服务端已本地化的错误文案。 */
export function errorMessage(error: unknown, fallback: string): string {
  return error instanceof ApiError && error.message ? error.message : fallback
}

export function usePublicTopics(query: TopicListQuery, enabled = true) {
  return useQuery({
    queryKey: forumKeys.topics(query),
    queryFn: () =>
      api.get<Page<Topic>>(
        '/public/topics',
        {
          page: query.page,
          pageSize: query.pageSize,
          keyword: query.keyword || undefined,
          categoryId: query.categoryId || undefined,
          authorId: query.authorId || undefined,
        },
        { silent: true },
      ),
    placeholderData: keepPreviousData,
    staleTime: 30_000,
    enabled,
  })
}

export function useCategoryTree() {
  return useQuery({
    queryKey: forumKeys.categories,
    queryFn: () => api.get<CategoryNode[]>('/public/category/tree', undefined, { silent: true }),
    staleTime: 5 * 60_000,
  })
}

export function useTopic(id?: string) {
  return useQuery({
    queryKey: forumKeys.topic(id),
    queryFn: () => api.get<Topic>(`/public/topics/${encodeURIComponent(id as string)}`, undefined, { silent: true }),
    enabled: !!id,
    retry: false,
    staleTime: 30_000,
  })
}

export function useReplies(topicId?: string) {
  return useQuery({
    queryKey: forumKeys.replies(topicId),
    queryFn: () =>
      api.get<TopicReplyList>(`/public/topic/${encodeURIComponent(topicId as string)}/replies`, undefined, {
        silent: true,
      }),
    enabled: !!topicId,
    retry: false,
    staleTime: 15_000,
  })
}

/** 设为最佳答案（POST /topics/:id/accept），仅主题作者或超管可调用。 */
export async function acceptAnswer(topicId: string, replyId: string): Promise<void> {
  await api.post<unknown>(
    `/topics/${encodeURIComponent(topicId)}/accept`,
    { replyId },
    { silent: true },
  )
}

/** 取消最佳答案（DELETE /topics/:id/accept），仅主题作者或超管可调用。 */
export async function unacceptAnswer(topicId: string): Promise<void> {
  await api.del<unknown>(
    `/topics/${encodeURIComponent(topicId)}/accept`,
    undefined,
    { silent: true },
  )
}

/** 公开主题的附件列表；空/失败时页面不展示附件区块。 */
export function useTopicAttachments(topicId?: string) {
  return useQuery({
    queryKey: forumKeys.attachments(topicId),
    queryFn: () =>
      api.get<Attachment[]>(
        `/public/topics/${encodeURIComponent(topicId as string)}/attachments`,
        undefined,
        { silent: true },
      ),
    enabled: !!topicId,
    retry: false,
    staleTime: 30_000,
  })
}

/** 仅作者/超管可读；403/404 时调用方静默隐藏入口。缓存按查看者隔离。 */
export function useTopicRevisions(topicId?: string, viewerId?: string) {
  return useQuery({
    queryKey: forumKeys.revisions(topicId, viewerId),
    queryFn: () =>
      api.get<TopicRevision[]>(
        `/topics/${encodeURIComponent(topicId as string)}/revisions`,
        undefined,
        { silent: true },
      ),
    enabled: !!topicId && !!viewerId,
    retry: false,
    staleTime: 60_000,
  })
}

export function useReactionSummary(topicId?: string) {
  return useQuery({
    queryKey: forumKeys.reaction(topicId),
    queryFn: () =>
      api.get<ReactionSummary>(
        '/reactions/summary',
        { targetType: 'topic', targetId: topicId },
        { silent: true },
      ),
    enabled: !!topicId,
    retry: false,
    staleTime: 30_000,
  })
}

export function useBookmarkStatus(topicId?: string) {
  return useQuery({
    queryKey: forumKeys.bookmark(topicId),
    queryFn: () =>
      api.get<BookmarkStatus>(
        '/bookmarks/status',
        { targetType: 'topic', targetId: topicId },
        { silent: true },
      ),
    enabled: !!topicId,
    retry: false,
    staleTime: 30_000,
  })
}

/** 关注状态没有独立查询接口，用“我的关注”列表推导；与关注页共享缓存。 */
export function useFollowingAuthor(authorId?: string) {
  return useQuery({
    queryKey: forumKeys.followsMine,
    queryFn: () => api.get<FollowRecord[]>('/follows/mine', undefined, { silent: true }),
    enabled: !!authorId,
    staleTime: 30_000,
  })
}

/** 投票 404 表示“没有投票”，静默返回 null；其他错误照常抛出。 */
export function usePoll(topicId?: string) {
  return useQuery({
    queryKey: forumKeys.poll(topicId),
    queryFn: async (): Promise<Poll | null> => {
      try {
        return await api.get<Poll>(`/topics/${encodeURIComponent(topicId as string)}/poll`, undefined, {
          silent: true,
        })
      } catch (error) {
        if (errorStatus(error) === 404) return null
        throw error
      }
    },
    enabled: !!topicId,
    retry: false,
    staleTime: 15_000,
  })
}

export function useCreateTopic() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (input: CreateTopicInput) =>
      api.post<Topic>('/topics', input, { silent: true }),
    onSuccess: () => qc.invalidateQueries({ queryKey: forumKeys.topicsRoot }),
  })
}

export function useToggleReaction() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ topicId, active }: { topicId: string; active: boolean }) =>
      active
        ? api.put<ReactionResult>(
            '/reactions',
            { targetType: 'topic', targetId: topicId, kind: 'like' },
            { silent: true },
          )
        : api.del<ReactionResult>(
            `/reactions?targetType=topic&targetId=${encodeURIComponent(topicId)}&kind=like`,
            undefined,
            { silent: true },
          ),
    onMutate: async ({ topicId, active }) => {
      const key = forumKeys.reaction(topicId)
      await qc.cancelQueries({ queryKey: key })
      const previous = qc.getQueryData<ReactionSummary>(key)
      const base = previous ?? { count: 0, mine: false }
      const delta = base.mine === active ? 0 : active ? 1 : -1
      qc.setQueryData<ReactionSummary>(key, {
        count: Math.max(0, base.count + delta),
        mine: active,
      })
      return { previous }
    },
    onError: (_error, { topicId }, context) => {
      if (context?.previous) qc.setQueryData(forumKeys.reaction(topicId), context.previous)
    },
    onSettled: (_data, _error, { topicId }) =>
      qc.invalidateQueries({ queryKey: forumKeys.reaction(topicId) }),
  })
}

export function useToggleBookmark() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ topicId, bookmarked }: { topicId: string; bookmarked: boolean }) =>
      bookmarked
        ? api.put<unknown>('/bookmarks', { targetType: 'topic', targetId: topicId }, { silent: true })
        : api.del<unknown>(
            `/bookmarks?targetType=topic&targetId=${encodeURIComponent(topicId)}`,
            undefined,
            { silent: true },
          ),
    onMutate: async ({ topicId, bookmarked }) => {
      const key = forumKeys.bookmark(topicId)
      await qc.cancelQueries({ queryKey: key })
      const previous = qc.getQueryData<BookmarkStatus>(key)
      qc.setQueryData<BookmarkStatus>(key, { bookmarked })
      return { previous }
    },
    onError: (_error, { topicId }, context) => {
      if (context?.previous) qc.setQueryData(forumKeys.bookmark(topicId), context.previous)
    },
    onSettled: () => qc.invalidateQueries({ queryKey: ['bookmarks'] }),
  })
}

export function useToggleFollow() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ authorId, follow }: { authorId: string; follow: boolean }) =>
      follow
        ? api.put<unknown>('/follows', { targetType: 'user', targetId: authorId }, { silent: true })
        : api.del<unknown>(
            `/follows?targetType=user&targetId=${encodeURIComponent(authorId)}`,
            undefined,
            { silent: true },
          ),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['follows'] }),
  })
}

export function useCreateReply() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ topicId, content, parentId }: { topicId: string; content: string; parentId?: string }) =>
      api.post<TopicReply>(
        '/replies',
        { topicId, content, parentId: parentId || undefined, status: 'published' },
        { silent: true },
      ),
    onSuccess: (_data, { topicId }) => {
      void qc.invalidateQueries({ queryKey: forumKeys.replies(topicId) })
      void qc.invalidateQueries({ queryKey: forumKeys.topic(topicId) })
      void qc.invalidateQueries({ queryKey: forumKeys.topicsRoot })
    },
  })
}

export function useVotePoll() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ pollId, optionIds }: { topicId: string; pollId: string; optionIds: string[] }) =>
      api.post<unknown>(`/polls/${encodeURIComponent(pollId)}/vote`, { optionIds }, { silent: true }),
    onSuccess: (_data, { topicId }) =>
      qc.invalidateQueries({ queryKey: forumKeys.poll(topicId) }),
  })
}

export function useRevokePollVote() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ pollId }: { topicId: string; pollId: string }) =>
      api.del<unknown>(`/polls/${encodeURIComponent(pollId)}/vote`, undefined, { silent: true }),
    onSuccess: (_data, { topicId }) =>
      qc.invalidateQueries({ queryKey: forumKeys.poll(topicId) }),
  })
}

export function useCreatePoll() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ topicId, input }: { topicId: string; input: CreatePollInput }) =>
      api.post<Poll>(`/topics/${encodeURIComponent(topicId)}/poll`, input, { silent: true }),
    onSuccess: (_data, { topicId }) =>
      qc.invalidateQueries({ queryKey: forumKeys.poll(topicId) }),
  })
}

export interface TopicTranslationResult {
  lang: string
  title: string
  content: string
  provider: string
  status: string
}

export function useTranslateTopic() {
  return useMutation({
    mutationFn: ({ topicId, targetLang }: { topicId: string; targetLang: string }) =>
      api.post<TopicTranslationResult>(
        '/assistant/translate-topic',
        { topicId, targetLang },
        { silent: true },
      ),
  })
}


export interface WriteSuggestion {
  titles: string[]
  body: string
  provider: string
}

export function useWriteSuggestion() {
  return useMutation({
    mutationFn: (input: { title?: string; content?: string; direction?: string; lang?: string }) =>
      api.post<WriteSuggestion>('/assistant/write-suggestion', input, { silent: true }),
  })
}
