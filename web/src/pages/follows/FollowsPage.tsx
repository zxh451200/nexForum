import { useState } from 'react'
import { Link } from 'react-router-dom'
import { ArrowRight, CircleAlert, FileText, MessageSquare, UserPlus, Users } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { useConfirm } from '@/framework/components/ConfirmDialog'
import { EmptyState } from '@/framework/components/EmptyState'
import { PageContainer, PageHeader } from '@/framework/components/PageHeader'
import { TablePagination } from '@/framework/components/table/TablePagination'
import { Badge } from '@/framework/ui/badge'
import { Button } from '@/framework/ui/button'
import { Card, CardContent } from '@/framework/ui/card'
import { Skeleton } from '@/framework/ui/skeleton'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/framework/ui/tabs'
import {
  errorMessage,
  errorStatus,
  useFollowFeed,
  useFollowsMine,
  useUnfollow,
  type FollowFeedItem,
  type FollowItem,
} from './api'
import { useBlockedIds } from '../blocks/api'
import { activeTimeZone } from '@/lib/timezone'

type TabValue = 'mine' | 'feed'

function formatDateTime(locale: string, value?: string): string | null {
  if (!value) return null
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return null
  return new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'short', timeZone: activeTimeZone() }).format(date)
}

function ListSkeleton() {
  const { t } = useTranslation()
  return (
    <div className="space-y-3" role="status" aria-busy="true">
      <span className="sr-only">{t('common.loading')}</span>
      {Array.from({ length: 3 }, (_, i) => (
        <div key={i} className="space-y-3 rounded-lg border border-border bg-card p-4">
          <Skeleton className="h-5 w-28" />
          <Skeleton className="h-4 w-1/2" />
          <Skeleton className="h-3 w-36" />
        </div>
      ))}
    </div>
  )
}

function FeedCard({ item }: { item: FollowFeedItem }) {
  const { t, i18n } = useTranslation()
  const time = formatDateTime(i18n.language, item.createdAt)

  return (
    <li>
      <Link
        to={`/forum/${item.id}`}
        className="flex min-h-11 items-start justify-between gap-3 rounded-lg border border-border bg-card p-4 transition-colors hover:bg-accent/40 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
      >
        <div className="min-w-0 flex-1">
          <h2 className="line-clamp-2 break-words text-base font-medium text-foreground" dir="auto">
            {item.title}
          </h2>
          <div className="mt-2 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-muted-foreground">
            {item.authorId ? <span>{t('forum.topic.author', { id: item.authorId })}</span> : null}
            {time ? <span className="num">{time}</span> : null}
            {typeof item.replyCount === 'number' ? (
              <span className="inline-flex items-center gap-1">
                <MessageSquare className="size-3.5" aria-hidden="true" />
                {t('forum.topic.replies', { count: item.replyCount })}
              </span>
            ) : null}
          </div>
        </div>
        <ArrowRight className="mt-1 size-4 shrink-0 text-muted-foreground rtl:rotate-180" aria-hidden="true" />
      </Link>
    </li>
  )
}

export default function FollowsPage() {
  const { t, i18n } = useTranslation()
  const confirm = useConfirm()
  const [tab, setTab] = useState<TabValue>('mine')
  const [feedPage, setFeedPage] = useState(1)
  const [feedPageSize, setFeedPageSize] = useState(10)

  const following = useFollowsMine(tab === 'mine')
  const feed = useFollowFeed({ page: feedPage, pageSize: feedPageSize }, tab === 'feed')
  const blockedIds = useBlockedIds(tab === 'feed')
  const unfollow = useUnfollow()

  const displayName = (item: FollowItem) => item.title || item.targetId

  const typeLabel = (item: FollowItem) => {
    if (item.targetType === 'user') return t('follow.type.user')
    if (item.targetType === 'topic') return t('follow.type.topic')
    if (item.targetType === 'category') return t('follow.type.category')
    return t('follow.type.other', { type: item.targetType })
  }

  const removeFollow = async (item: FollowItem) => {
    const name = displayName(item)
    if (!(await confirm({ destructive: true, description: t('follow.unfollowConfirm', { name }) }))) {
      return
    }
    try {
      await unfollow.mutateAsync({ targetType: item.targetType, targetId: item.targetId })
      toast.success(t('follow.unfollowed'))
    } catch (error) {
      toast.error(errorMessage(error, t('follow.unfollowFailed')))
    }
  }

  const feedList = (feed.data?.list ?? []).filter(
    (item) => !item.authorId || !blockedIds.has(item.authorId),
  )
  const feedTotal = feed.data?.total ?? 0
  const followingForbidden = errorStatus(following.error) === 403
  const feedForbidden = errorStatus(feed.error) === 403

  return (
    <PageContainer className="max-w-4xl">
      <PageHeader title={t('follow.title')} description={t('follow.description')} />

      <Tabs value={tab} onValueChange={(value) => setTab(value === 'feed' ? 'feed' : 'mine')}>
        <TabsList className="grid w-full grid-cols-2 md:w-auto" aria-label={t('follow.title')}>
          <TabsTrigger value="mine" className="min-h-11">
            {t('follow.tabs.mine')}
          </TabsTrigger>
          <TabsTrigger value="feed" className="min-h-11">
            {t('follow.tabs.feed')}
          </TabsTrigger>
        </TabsList>

        <TabsContent value="mine" className="space-y-3">
          {following.isLoading ? <ListSkeleton /> : null}

          {!following.isLoading && following.isError ? (
            <EmptyState
              icon={<CircleAlert className="size-6" aria-hidden="true" />}
              title={followingForbidden ? t('follow.forbidden') : t('follow.loadFailed')}
              description={followingForbidden ? t('follow.forbiddenDesc') : t('follow.loadFailedDesc')}
              action={
                <Button
                  type="button"
                  variant="outline"
                  className="min-h-11"
                  onClick={() => void following.refetch()}
                >
                  {t('common.refresh')}
                </Button>
              }
            />
          ) : null}

          {!following.isLoading && !following.isError && (following.data ?? []).length === 0 ? (
            <EmptyState
              icon={<UserPlus className="size-6" aria-hidden="true" />}
              title={t('follow.empty')}
              description={t('follow.emptyDesc')}
              action={
                <Button asChild variant="outline" className="min-h-11">
                  <Link to="/forum">{t('follow.browse')}</Link>
                </Button>
              }
            />
          ) : null}

          {!following.isError && (following.data ?? []).length > 0 ? (
            <ul className="space-y-3" aria-busy={following.isFetching}>
              {(following.data ?? []).map((item) => {
                const since = formatDateTime(i18n.language, item.createdAt)
                return (
                  <li key={`${item.targetType}:${item.targetId}`}>
                    <Card>
                      <CardContent className="flex flex-wrap items-center justify-between gap-3 p-4">
                        <div className="min-w-0 flex-1 space-y-1.5">
                          <div className="flex flex-wrap items-center gap-2">
                            <Badge variant="secondary" className="gap-1">
                              {item.targetType === 'topic' ? (
                                <FileText className="size-3" aria-hidden="true" />
                              ) : (
                                <Users className="size-3" aria-hidden="true" />
                              )}
                              {typeLabel(item)}
                            </Badge>
                            <span className="break-words text-sm font-medium text-foreground" dir="auto">
                              {displayName(item)}
                            </span>
                          </div>
                          {since ? (
                            <p className="num text-xs text-muted-foreground">
                              {t('follow.since', { time: since })}
                            </p>
                          ) : null}
                        </div>
                        <Button
                          type="button"
                          variant="outline"
                          className="min-h-11 shrink-0"
                          disabled={unfollow.isPending}
                          onClick={() => void removeFollow(item)}
                        >
                          {t('follow.unfollow')}
                        </Button>
                      </CardContent>
                    </Card>
                  </li>
                )
              })}
            </ul>
          ) : null}
        </TabsContent>

        <TabsContent value="feed" className="space-y-3">
          {feed.isLoading ? <ListSkeleton /> : null}

          {!feed.isLoading && feed.isError ? (
            <EmptyState
              icon={<CircleAlert className="size-6" aria-hidden="true" />}
              title={feedForbidden ? t('follow.forbidden') : t('follow.feedLoadFailed')}
              description={feedForbidden ? t('follow.forbiddenDesc') : t('follow.loadFailedDesc')}
              action={
                <Button
                  type="button"
                  variant="outline"
                  className="min-h-11"
                  onClick={() => void feed.refetch()}
                >
                  {t('common.refresh')}
                </Button>
              }
            />
          ) : null}

          {!feed.isLoading && !feed.isError && feedList.length === 0 ? (
            <EmptyState title={t('follow.feedEmpty')} description={t('follow.feedEmptyDesc')} />
          ) : null}

          {!feed.isError && feedList.length > 0 ? (
            <ul className="space-y-3" aria-busy={feed.isFetching}>
              {feedList.map((item) => (
                <FeedCard key={item.id} item={item} />
              ))}
            </ul>
          ) : null}

          {!feed.isError && feedTotal > 0 ? (
            <div className="[&_button]:min-h-11 [&_button]:min-w-11">
              <TablePagination
                page={feedPage}
                pageSize={feedPageSize}
                total={feedTotal}
                onChange={(nextPage, nextPageSize) => {
                  setFeedPage(nextPage)
                  setFeedPageSize(nextPageSize)
                }}
              />
            </div>
          ) : null}
        </TabsContent>
      </Tabs>
    </PageContainer>
  )
}
