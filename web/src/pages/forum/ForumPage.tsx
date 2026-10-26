import { useState, type FormEvent } from 'react'
import { Link } from 'react-router-dom'
import { Bell, BellRing, CircleAlert, Lock, MessageSquare, Pin, Plus, Search, Star } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { Can } from '@/framework/auth/Can'
import { useAuth } from '@/framework/auth/useAuth'
import { EmptyState } from '@/framework/components/EmptyState'
import { PageContainer, PageHeader } from '@/framework/components/PageHeader'
import { TreeSelect } from '@/framework/components/TreeSelect'
import { TablePagination } from '@/framework/components/table/TablePagination'
import { Badge } from '@/framework/ui/badge'
import { Button } from '@/framework/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/framework/ui/card'
import { Input } from '@/framework/ui/input'
import { Skeleton } from '@/framework/ui/skeleton'
import { errorMessage, errorStatus, useCategoryTree, usePublicTopics, type Topic } from './api'
import { useBlockedIds } from '../blocks/api'
import { useMySubscriptions, useToggleSubscription } from '../subscriptions/api'
import { useFollowToggle, useFollowsMine } from '../follows/api'
import { CategoryTree } from './CategoryTree'
import { TopicCreateDialog } from './TopicCreateDialog'
import { findCategoryName, formatDateTime, plainText } from './format'

function TopicListSkeleton() {
  const { t } = useTranslation()
  return (
    <div className="space-y-3" role="status" aria-busy="true">
      <span className="sr-only">{t('common.loading')}</span>
      {Array.from({ length: 3 }, (_, i) => (
        <div key={i} className="space-y-3 rounded-lg border border-border bg-card p-4">
          <Skeleton className="h-5 w-20" />
          <Skeleton className="h-5 w-3/4" />
          <Skeleton className="h-4 w-full" />
          <Skeleton className="h-3 w-40" />
        </div>
      ))}
    </div>
  )
}

function TopicCard({ topic, categoryName }: { topic: Topic; categoryName?: string }) {
  const { t, i18n } = useTranslation()
  const preview = plainText(topic.content).trim()

  return (
    <li>
      <Link
        to={`/forum/${topic.id}`}
        className="block min-h-11 rounded-lg border border-border bg-card p-4 transition-colors hover:bg-accent/40 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
      >
        <div className="flex flex-wrap items-center gap-1.5">
          {topic.isPinned ? (
            <Badge variant="info" className="gap-1">
              <Pin className="size-3" aria-hidden="true" />
              {t('forum.topic.pinned')}
            </Badge>
          ) : null}
          {topic.isLocked ? (
            <Badge variant="warning" className="gap-1">
              <Lock className="size-3" aria-hidden="true" />
              {t('forum.topic.locked')}
            </Badge>
          ) : null}
          {categoryName ? <Badge variant="secondary">{categoryName}</Badge> : null}
        </div>
        <h2 className="mt-2 line-clamp-2 break-words text-base font-medium text-foreground">
          {topic.title}
        </h2>
        {preview ? (
          <p className="mt-1 line-clamp-2 break-words text-sm text-muted-foreground">{preview}</p>
        ) : null}
        <div className="mt-3 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-muted-foreground">
          {topic.authorId ? <span>{t('forum.topic.author', { id: topic.authorId })}</span> : null}
          <span className="num">{formatDateTime(i18n.language, topic.createdAt)}</span>
          <span className="inline-flex items-center gap-1">
            <MessageSquare className="size-3.5" aria-hidden="true" />
            {t('forum.topic.replies', { count: topic.replyCount ?? 0 })}
          </span>
        </div>
      </Link>
    </li>
  )
}

export default function ForumPage() {
  const { t } = useTranslation()
  const me = useAuth((state) => state.user)
  const [keywordInput, setKeywordInput] = useState('')
  const [keyword, setKeyword] = useState('')
  const [categoryId, setCategoryId] = useState<string>()
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(10)
  const [createOpen, setCreateOpen] = useState(false)

  const categories = useCategoryTree()
  const topics = usePublicTopics({ page, pageSize, keyword: keyword || undefined, categoryId })
  const blockedIds = useBlockedIds()
  const categorySubscriptions = useMySubscriptions('category', !!me?.id)
  const subscription = useToggleSubscription()
  const follows = useFollowsMine(!!me?.id, 'category')
  const followToggle = useFollowToggle()
  const tree = categories.data ?? []
  const subscribedCategoryIds = new Set(
    (categorySubscriptions.data ?? []).map((item) => item.targetId),
  )
  const followedCategoryIds = new Set(
    (follows.data ?? []).filter((item) => item.targetType === 'category').map((item) => item.targetId),
  )

  const toggleCategoryFollow = async (id: string, followed: boolean) => {
    try {
      await followToggle.mutateAsync({ targetType: 'category', targetId: id, follow: !followed })
      toast.success(followed ? t('forum.category.unfollowed') : t('forum.category.followed'))
    } catch (error) {
      toast.error(errorMessage(error, t('forum.category.followFailed')))
    }
  }

  const chooseCategory = (id?: string) => {
    setCategoryId(id)
    setPage(1)
  }

  const toggleCategorySubscribe = async (id: string, subscribed: boolean) => {
    const next = !subscribed
    try {
      await subscription.mutateAsync({ targetType: 'category', targetId: id, subscribed: next })
      toast.success(
        next ? t('forum.category.subscribeSuccess') : t('forum.category.unsubscribeSuccess'),
      )
    } catch (error) {
      toast.error(errorMessage(error, t('forum.category.subscribeFailed')))
    }
  }

  const submitSearch = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    setKeyword(keywordInput.trim())
    setPage(1)
  }

  const list = (topics.data?.list ?? []).filter((topic) => !blockedIds.has(topic.authorId))
  const total = topics.data?.total ?? 0
  const forbidden = errorStatus(topics.error) === 403

  return (
    <PageContainer>
      <PageHeader
        title={t('forum.title')}
        description={t('forum.description')}
        actions={
          <Can perm="topic:edit">
            <Button className="min-h-11" onClick={() => setCreateOpen(true)}>
              <Plus aria-hidden="true" />
              {t('forum.create.action')}
            </Button>
          </Can>
        }
      />

      <div className="grid gap-4 md:grid-cols-[240px_minmax(0,1fr)] md:items-start">
        <aside className="hidden md:block">
          <Card>
            <CardHeader className="p-3">
              <CardTitle className="text-sm">{t('forum.category.title')}</CardTitle>
            </CardHeader>
            <CardContent className="p-2 pt-0">
              {categories.isError ? (
                <div className="space-y-2 p-2">
                  <p className="text-xs text-muted-foreground">{t('forum.category.loadFailed')}</p>
                  <Button
                    type="button"
                    variant="outline"
                    className="min-h-11 w-full"
                    onClick={() => void categories.refetch()}
                  >
                    {t('common.refresh')}
                  </Button>
                </div>
              ) : (
                <CategoryTree
                  nodes={tree}
                  selectedId={categoryId}
                  loading={categories.isLoading}
                  onSelect={chooseCategory}
                  subscribedIds={subscribedCategoryIds}
                  onToggleSubscribe={
                    me?.id
                      ? (id, subscribed) => void toggleCategorySubscribe(id, subscribed)
                      : undefined
                  }
                  followedIds={followedCategoryIds}
                  onToggleFollow={
                    me?.id ? (id, followed) => void toggleCategoryFollow(id, followed) : undefined
                  }
                />
              )}
            </CardContent>
          </Card>
        </aside>

        <div className="min-w-0 space-y-3">
          <div className="md:hidden [&_button]:min-h-11 [&_button]:min-w-11">
            <TreeSelect
              data={tree}
              value={categoryId ?? ''}
              onChange={(value: unknown) => chooseCategory(typeof value === 'string' && value ? value : undefined)}
              placeholder={t('forum.category.pick')}
              allowClear
            />
            {me?.id && categoryId ? (
              <Button
                type="button"
                variant={subscribedCategoryIds.has(categoryId) ? 'secondary' : 'outline'}
                className="mt-2 min-h-11 w-full"
                aria-pressed={subscribedCategoryIds.has(categoryId)}
                disabled={subscription.isPending}
                onClick={() =>
                  void toggleCategorySubscribe(
                    categoryId,
                    subscribedCategoryIds.has(categoryId),
                  )
                }
              >
                {subscribedCategoryIds.has(categoryId) ? (
                  <BellRing className="size-4 text-primary" aria-hidden="true" />
                ) : (
                  <Bell className="size-4" aria-hidden="true" />
                )}
                {subscribedCategoryIds.has(categoryId)
                  ? t('forum.category.unsubscribe')
                  : t('forum.category.subscribe')}
              </Button>
            ) : null}
            {me?.id && categoryId ? (
              <Button
                type="button"
                variant={followedCategoryIds.has(categoryId) ? 'secondary' : 'outline'}
                className="mt-2 min-h-11 w-full"
                aria-pressed={followedCategoryIds.has(categoryId)}
                disabled={followToggle.isPending}
                onClick={() => void toggleCategoryFollow(categoryId, followedCategoryIds.has(categoryId))}
              >
                <Star
                  className={followedCategoryIds.has(categoryId) ? 'size-4 fill-current text-primary' : 'size-4'}
                  aria-hidden="true"
                />
                {followedCategoryIds.has(categoryId)
                  ? t('forum.category.followed')
                  : t('forum.category.follow')}
              </Button>
            ) : null}
          </div>

          <form role="search" className="flex items-center gap-2" onSubmit={submitSearch}>
            <Input
              value={keywordInput}
              onChange={(event) => setKeywordInput(event.target.value)}
              placeholder={t('forum.searchPlaceholder')}
              aria-label={t('forum.searchPlaceholder')}
              className="flex-1"
            />
            <Button
              type="submit"
              variant="outline"
              size="icon"
              className="min-h-11 min-w-11 shrink-0"
              aria-label={t('forum.search')}
            >
              <Search aria-hidden="true" />
            </Button>
          </form>

          {topics.isLoading ? <TopicListSkeleton /> : null}

          {!topics.isLoading && topics.isError ? (
            <EmptyState
              icon={<CircleAlert className="size-6" aria-hidden="true" />}
              title={forbidden ? t('forum.forbidden') : t('forum.loadFailed')}
              description={forbidden ? t('forum.forbiddenDesc') : t('forum.loadFailedDesc')}
              action={
                <Button
                  type="button"
                  variant="outline"
                  className="min-h-11"
                  onClick={() => void topics.refetch()}
                >
                  {t('common.refresh')}
                </Button>
              }
            />
          ) : null}

          {!topics.isLoading && !topics.isError && list.length === 0 ? (
            <EmptyState title={t('forum.empty')} description={t('forum.emptyDesc')} />
          ) : null}

          {!topics.isError && list.length > 0 ? (
            <ul className="space-y-3" aria-busy={topics.isFetching}>
              {list.map((topic) => (
                <TopicCard
                  key={topic.id}
                  topic={topic}
                  categoryName={findCategoryName(tree, topic.categoryId)}
                />
              ))}
            </ul>
          ) : null}

          {!topics.isError && total > 0 ? (
            <div className="[&_button]:min-h-11 [&_button]:min-w-11">
              <TablePagination
                page={page}
                pageSize={pageSize}
                total={total}
                onChange={(nextPage, nextPageSize) => {
                  setPage(nextPage)
                  setPageSize(nextPageSize)
                }}
              />
            </div>
          ) : null}
        </div>
      </div>

      <TopicCreateDialog
        open={createOpen}
        onOpenChange={setCreateOpen}
        categories={tree}
        onCreated={() => setPage(1)}
      />
    </PageContainer>
  )
}
