import { Link, useParams } from 'react-router-dom'
import {
  ArrowLeft,
  CalendarDays,
  CircleAlert,
  FileQuestionMark,
  Globe,
  MapPin,
  MessageSquare,
  ShieldAlert,
} from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { EmptyState } from '@/framework/components/EmptyState'
import { PageContainer } from '@/framework/components/PageHeader'
import { Avatar, AvatarFallback, AvatarImage } from '@/framework/ui/avatar'
import { Button } from '@/framework/ui/button'
import { Card, CardContent } from '@/framework/ui/card'
import { Skeleton } from '@/framework/ui/skeleton'
import { errorStatus, usePublicTopics } from '../forum/api'
import { formatDateTime } from '../forum/format'
import { safeHttpUrl, usePublicUser, useUserBadges } from './api'

const TOPIC_PAGE_SIZE = 10

function ProfileSkeleton() {
  const { t } = useTranslation()
  return (
    <div className="space-y-3" role="status" aria-busy="true">
      <span className="sr-only">{t('common.loading')}</span>
      <div className="space-y-4 rounded-lg border border-border bg-card p-4 md:p-6">
        <div className="flex items-center gap-4">
          <Skeleton className="size-16 rounded-full md:size-20" />
          <div className="flex-1 space-y-2">
            <Skeleton className="h-6 w-40" />
            <Skeleton className="h-3 w-24" />
          </div>
        </div>
        <Skeleton className="h-4 w-full" />
        <Skeleton className="h-4 w-2/3" />
        <Skeleton className="h-20 w-full" />
      </div>
    </div>
  )
}

function TopicsSkeleton() {
  const { t } = useTranslation()
  return (
    <div className="space-y-2" role="status" aria-busy="true">
      <span className="sr-only">{t('common.loading')}</span>
      {Array.from({ length: 2 }, (_, i) => (
        <div key={i} className="space-y-2 rounded-lg border border-border bg-card p-4">
          <Skeleton className="h-4 w-3/4" />
          <Skeleton className="h-3 w-32" />
        </div>
      ))}
    </div>
  )
}

export default function PublicProfilePage() {
  const { id } = useParams<{ id: string }>()
  const { t, i18n } = useTranslation()
  const userQuery = usePublicUser(id)
  const user = userQuery.data
  const badges = useUserBadges(id)
  const topicsQuery = usePublicTopics(
    { page: 1, pageSize: TOPIC_PAGE_SIZE, authorId: id },
    !!id,
  )

  if (!id) {
    return (
      <PageContainer className="max-w-4xl">
        <EmptyState
          icon={<FileQuestionMark className="size-6" aria-hidden="true" />}
          title={t('publicProfile.notFound')}
          description={t('publicProfile.notFoundDesc')}
          action={
            <Button asChild variant="outline" className="min-h-11">
              <Link to="/forum">{t('publicProfile.backToForum')}</Link>
            </Button>
          }
        />
      </PageContainer>
    )
  }

  if (userQuery.isPending) {
    return (
      <PageContainer className="max-w-4xl">
        <ProfileSkeleton />
      </PageContainer>
    )
  }

  if (userQuery.isError || !user) {
    const status = errorStatus(userQuery.error)
    if (status === 403) {
      return (
        <PageContainer className="max-w-4xl">
          <EmptyState
            icon={<ShieldAlert className="size-6" aria-hidden="true" />}
            title={t('publicProfile.forbidden')}
            description={t('publicProfile.forbiddenDesc')}
            action={
              <Button asChild variant="outline" className="min-h-11">
                <Link to="/forum">{t('publicProfile.backToForum')}</Link>
              </Button>
            }
          />
        </PageContainer>
      )
    }
    if (status === 404 || status === 400) {
      return (
        <PageContainer className="max-w-4xl">
          <EmptyState
            icon={<FileQuestionMark className="size-6" aria-hidden="true" />}
            title={t('publicProfile.notFound')}
            description={t('publicProfile.notFoundDesc')}
            action={
              <Button asChild variant="outline" className="min-h-11">
                <Link to="/forum">{t('publicProfile.backToForum')}</Link>
              </Button>
            }
          />
        </PageContainer>
      )
    }
    return (
      <PageContainer className="max-w-4xl">
        <EmptyState
          icon={<CircleAlert className="size-6" aria-hidden="true" />}
          title={t('publicProfile.loadFailed')}
          description={t('publicProfile.loadFailedDesc')}
          action={
            <Button
              type="button"
              variant="outline"
              className="min-h-11"
              onClick={() => void userQuery.refetch()}
            >
              {t('common.refresh')}
            </Button>
          }
        />
      </PageContainer>
    )
  }

  const displayName = user.nickname?.trim() || user.username || t('publicProfile.anonymous')
  const initial = Array.from(displayName.trim())[0]?.toUpperCase() ?? '?'
  const website = safeHttpUrl(user.website)
  const joinedAt = user.joinedAt
    ? formatDateTime(i18n.language, user.joinedAt)
    : undefined
  const topics = topicsQuery.data?.list ?? []

  return (
    <PageContainer className="max-w-4xl">
      <div>
        <Link
          to="/forum"
          className="inline-flex min-h-11 items-center gap-1.5 rounded-md text-sm text-muted-foreground transition-colors hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          <ArrowLeft className="size-4 rtl:rotate-180" aria-hidden="true" />
          {t('publicProfile.backToForum')}
        </Link>
      </div>

      <Card>
        <CardContent className="space-y-4 p-4 md:p-6">
          <div className="flex flex-wrap items-start gap-4">
            <Avatar className="size-16 md:size-20">
              {user.avatar ? (
                <AvatarImage src={user.avatar} alt={displayName} />
              ) : null}
              <AvatarFallback className="text-lg font-semibold text-muted-foreground md:text-xl">
                {initial}
              </AvatarFallback>
            </Avatar>
            <div className="min-w-0 flex-1 space-y-1">
              <h1
                className="break-words text-xl font-semibold leading-snug text-foreground"
                dir="auto"
              >
                {displayName}
              </h1>
              {user.username ? (
                <p className="break-all text-sm text-muted-foreground" dir="ltr">
                  @{user.username}
                </p>
              ) : null}
              {user.bio ? (
                <p
                  className="whitespace-pre-wrap break-words text-sm leading-relaxed text-foreground"
                  dir="auto"
                >
                  {user.bio}
                </p>
              ) : null}
            </div>
          </div>

          {website || user.location || joinedAt ? (
            <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-sm text-muted-foreground">
              {website ? (
                <a
                  href={website}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="inline-flex min-h-11 items-center gap-1.5 rounded-md underline-offset-4 transition-colors hover:text-foreground hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                >
                  <Globe className="size-4 shrink-0" aria-hidden="true" />
                  <span className="sr-only">{t('publicProfile.website')}: </span>
                  <span className="break-all" dir="ltr">
                    {user.website}
                  </span>
                </a>
              ) : null}
              {user.location ? (
                <span className="inline-flex min-h-11 items-center gap-1.5">
                  <MapPin className="size-4 shrink-0" aria-hidden="true" />
                  <span dir="auto">{user.location}</span>
                </span>
              ) : null}
              {joinedAt ? (
                <span className="inline-flex min-h-11 items-center gap-1.5">
                  <CalendarDays className="size-4 shrink-0" aria-hidden="true" />
                  <span>{t('publicProfile.joinedAt', { time: joinedAt })}</span>
                </span>
              ) : null}
            </div>
          ) : null}

          <dl className="grid grid-cols-3 gap-2">
            <div className="rounded-md bg-muted/60 p-3 text-center">
              <dt className="text-xs text-muted-foreground">{t('publicProfile.topicsCount')}</dt>
              <dd className="num mt-1 text-lg font-semibold text-foreground">
                {user.topicsCount ?? 0}
              </dd>
            </div>
            <div className="rounded-md bg-muted/60 p-3 text-center">
              <dt className="text-xs text-muted-foreground">{t('publicProfile.repliesCount')}</dt>
              <dd className="num mt-1 text-lg font-semibold text-foreground">
                {user.repliesCount ?? 0}
              </dd>
            </div>
            <div className="rounded-md bg-muted/60 p-3 text-center">
              <dt className="text-xs text-muted-foreground">{t('publicProfile.trustLevel')}</dt>
              <dd className="num mt-1 text-lg font-semibold text-foreground">
                {user.trustLevel ?? '—'}
              </dd>
            </div>
          </dl>
          {(badges.data ?? []).length > 0 ? (
            <div className="space-y-2">
              <h2 className="text-sm font-semibold text-foreground">{t('publicProfile.badges')}</h2>
              <ul className="flex flex-wrap gap-2">
                {(badges.data ?? []).map((badge) => (
                  <li key={badge.code} className="rounded-full border border-border bg-muted px-3 py-1 text-xs text-foreground">
                    {badge.name}
                  </li>
                ))}
              </ul>
            </div>
          ) : null}
        </CardContent>
      </Card>

      <section className="space-y-2" aria-labelledby="public-profile-recent-topics">
        <h2
          id="public-profile-recent-topics"
          className="flex items-center gap-2 text-base font-semibold text-foreground"
        >
          <MessageSquare className="size-4" aria-hidden="true" />
          {t('publicProfile.recentTopics')}
        </h2>

        {topicsQuery.isLoading ? <TopicsSkeleton /> : null}

        {!topicsQuery.isLoading && topicsQuery.isError ? (
          <EmptyState
            icon={<CircleAlert className="size-6" aria-hidden="true" />}
            title={t('publicProfile.topicsLoadFailed')}
            action={
              <Button
                type="button"
                variant="outline"
                className="min-h-11"
                onClick={() => void topicsQuery.refetch()}
              >
                {t('common.refresh')}
              </Button>
            }
          />
        ) : null}

        {!topicsQuery.isLoading && !topicsQuery.isError && topics.length === 0 ? (
          <EmptyState
            title={t('publicProfile.noTopics')}
            description={t('publicProfile.noTopicsDesc')}
          />
        ) : null}

        {!topicsQuery.isError && topics.length > 0 ? (
          <ul className="space-y-2">
            {topics.map((topic) => (
              <li key={topic.id}>
                <Link
                  to={`/forum/${encodeURIComponent(topic.id)}`}
                  className="flex min-h-11 flex-col gap-1.5 rounded-lg border border-border bg-card p-4 transition-colors hover:bg-accent/40 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                >
                  <span
                    className="line-clamp-2 break-words text-sm font-medium text-foreground"
                    dir="auto"
                  >
                    {topic.title}
                  </span>
                  <span className="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-muted-foreground">
                    <span className="num">
                      {formatDateTime(i18n.language, topic.createdAt)}
                    </span>
                    <span className="inline-flex items-center gap-1">
                      <MessageSquare className="size-3.5" aria-hidden="true" />
                      {t('publicProfile.topicReplies', { count: topic.replyCount ?? 0 })}
                    </span>
                  </span>
                </Link>
              </li>
            ))}
          </ul>
        ) : null}
      </section>
    </PageContainer>
  )
}
