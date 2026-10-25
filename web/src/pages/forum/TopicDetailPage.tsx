import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import {
  ArrowLeft,
  Ban,
  BellOff,
  BellRing,
  CircleAlert,
  FileQuestionMark,
  History,
  Languages,
  Lock,
  MessageSquare,
  Paperclip,
  Pin,
  ShieldAlert,
  Star,
  ThumbsUp,
  UserCheck,
  UserPlus,
  Vote,
} from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { useAuth } from '@/framework/auth/useAuth'
import { EmptyState } from '@/framework/components/EmptyState'
import { PageContainer } from '@/framework/components/PageHeader'
import { Badge } from '@/framework/ui/badge'
import { Button } from '@/framework/ui/button'
import { Card, CardContent, CardHeader } from '@/framework/ui/card'
import { Skeleton } from '@/framework/ui/skeleton'
import { cn } from '@/lib/utils'
import {
  errorMessage,
  errorStatus,
  useBookmarkStatus,
  useCategoryTree,
  useFollowingAuthor,
  usePoll,
  useReactionSummary,
  useToggleBookmark,
  useToggleFollow,
  useToggleReaction,
  useTopic,
  useTopicAttachments,
  useTopicRevisions,
  type TopicTranslationResult,
} from './api'
import { findCategoryName, formatDateTime, formatFileSize } from './format'
import { useBlockStatus, useSetBlock } from '../blocks/api'
import { useSubscriptionStatus, useToggleSubscription } from '../subscriptions/api'
import { PollCard } from './PollCard'
import { PollCreateDialog } from './PollCreateDialog'
import { ReplySection } from './ReplySection'
import { RevisionHistoryDialog } from './RevisionHistoryDialog'
import { TopicTranslateDialog } from './TopicTranslateDialog'

const REACTIONS = [
  { kind: 'like', emoji: '👍' },
  { kind: 'wow', emoji: '😮' },
  { kind: 'celebrate', emoji: '🎉' },
  { kind: 'idea', emoji: '💡' },
  { kind: 'love', emoji: '❤️' },
] as const

function DetailSkeleton() {
  const { t } = useTranslation()
  return (
    <PageContainer className="max-w-4xl">
      <div className="space-y-3" role="status" aria-busy="true">
        <span className="sr-only">{t('common.loading')}</span>
        <Skeleton className="h-5 w-24" />
        <div className="space-y-3 rounded-lg border border-border bg-card p-4 md:p-6">
          <Skeleton className="h-7 w-3/4" />
          <Skeleton className="h-4 w-48" />
          <Skeleton className="h-32 w-full" />
        </div>
      </div>
    </PageContainer>
  )
}

export default function TopicDetailPage() {
  const { id } = useParams<{ id: string }>()
  const { t, i18n } = useTranslation()
  const me = useAuth((state) => state.user)
  const isSuper = useAuth((state) => state.perms.includes('*'))

  const topicQuery = useTopic(id)
  const topic = topicQuery.data
  const isSelf = !!me?.id && !!topic?.authorId && me.id === topic.authorId
  const canAccept = isSelf || isSuper
  const categories = useCategoryTree()
  const reaction = useReactionSummary(topic?.id)
  const bookmarkStatus = useBookmarkStatus(topic?.id)
  const pollQuery = usePoll(topic?.id)
  const followSource = useFollowingAuthor(isSelf ? undefined : topic?.authorId)
  const attachments = useTopicAttachments(topic?.id)
  const revisions = useTopicRevisions(topic?.id, me?.id)
  const canBlock = !!me?.id && !!topic?.authorId && !isSelf
  const blockStatus = useBlockStatus(topic?.authorId, canBlock)
  const subscriptionStatus = useSubscriptionStatus('topic', topic?.id, !!me?.id)

  const like = useToggleReaction()
  const bookmark = useToggleBookmark()
  const follow = useToggleFollow()
  const setBlock = useSetBlock()
  const subscription = useToggleSubscription()
  const blocked = blockStatus.data?.blocked ?? false

  const [following, setFollowing] = useState(false)
  const [pollOpen, setPollOpen] = useState(false)
  const [revisionOpen, setRevisionOpen] = useState(false)
  const [translateOpen, setTranslateOpen] = useState(false)
  const [translation, setTranslation] = useState<TopicTranslationResult | null>(null)
  const [showTranslation, setShowTranslation] = useState(false)

  useEffect(() => {
    setFollowing(false)
    setPollOpen(false)
    setRevisionOpen(false)
    setTranslateOpen(false)
    setTranslation(null)
    setShowTranslation(false)
  }, [topic?.id])

  useEffect(() => {
    if (!topic?.authorId || !followSource.data) return
    setFollowing(
      followSource.data.some(
        (record) => record.targetType === 'user' && record.targetId === topic.authorId,
      ),
    )
  }, [followSource.data, topic?.authorId])

  if (!id) {
    return (
      <PageContainer className="max-w-4xl">
        <EmptyState
          icon={<FileQuestionMark className="size-6" aria-hidden="true" />}
          title={t('forum.notFound')}
          description={t('forum.notFoundDesc')}
          action={
            <Button asChild variant="outline" className="min-h-11">
              <Link to="/forum">{t('forum.backToList')}</Link>
            </Button>
          }
        />
      </PageContainer>
    )
  }

  if (topicQuery.isPending) return <DetailSkeleton />

  if (topicQuery.isError || !topic) {
    const status = errorStatus(topicQuery.error)
    if (status === 403) {
      return (
        <PageContainer className="max-w-4xl">
          <EmptyState
            icon={<ShieldAlert className="size-6" aria-hidden="true" />}
            title={t('forum.forbidden')}
            description={t('forum.forbiddenDesc')}
            action={
              <Button asChild variant="outline" className="min-h-11">
                <Link to="/forum">{t('forum.backToList')}</Link>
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
            title={t('forum.notFound')}
            description={t('forum.notFoundDesc')}
            action={
              <Button asChild variant="outline" className="min-h-11">
                <Link to="/forum">{t('forum.backToList')}</Link>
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
          title={t('forum.detailLoadFailed')}
          description={t('forum.loadFailedDesc')}
          action={
            <Button
              type="button"
              variant="outline"
              className="min-h-11"
              onClick={() => void topicQuery.refetch()}
            >
              {t('common.refresh')}
            </Button>
          }
        />
      </PageContainer>
    )
  }

  const categoryName = findCategoryName(categories.data ?? [], topic.categoryId)
  const attachmentList = attachments.data ?? []
  const revisionList = revisions.data ?? []
  const myKinds = reaction.data?.myKinds ?? (reaction.data?.mine ? ['like'] : [])
  const kindCount = (kind: string) => reaction.data?.kinds?.[kind] ?? 0
  const bookmarked = bookmarkStatus.data?.bookmarked ?? false
  const subscribed = subscriptionStatus.data?.subscribed ?? false
  const canFollow = !!topic.authorId && !isSelf
  const canCreatePoll =
    !pollQuery.isPending &&
    !pollQuery.isError &&
    !pollQuery.data &&
    (!me?.id || me.id === topic.authorId)
  const canTranslate = !!me?.id && (isSelf || isSuper) && !!topic.content
  const translated = showTranslation && !!translation
  const displayedTitle = translated && translation ? translation.title : topic.title
  const displayedContent = translated && translation ? translation.content : topic.content

  const toggleReaction = async (kind: string) => {
    try {
      await like.mutateAsync({ topicId: topic.id, kind, active: !myKinds.includes(kind) })
    } catch (error) {
      toast.error(errorMessage(error, t('forum.action.likeFailed')))
    }
  }

  const toggleBookmark = async () => {
    try {
      await bookmark.mutateAsync({ topicId: topic.id, bookmarked: !bookmarked })
    } catch (error) {
      toast.error(errorMessage(error, t('forum.action.bookmarkFailed')))
    }
  }

  const toggleSubscription = async () => {
    const next = !subscribed
    try {
      await subscription.mutateAsync({
        targetType: 'topic',
        targetId: topic.id,
        subscribed: next,
      })
      toast.success(
        next ? t('forum.action.subscribeSuccess') : t('forum.action.unsubscribeSuccess'),
      )
    } catch (error) {
      toast.error(errorMessage(error, t('forum.action.subscribeFailed')))
    }
  }

  const toggleFollow = async () => {
    if (!topic.authorId) return
    const next = !following
    try {
      await follow.mutateAsync({ authorId: topic.authorId, follow: next })
      setFollowing(next)
      toast.success(next ? t('forum.action.followSuccess') : t('forum.action.unfollowSuccess'))
    } catch (error) {
      toast.error(errorMessage(error, t('forum.action.followFailed')))
    }
  }

  const toggleBlock = async () => {
    if (!topic.authorId) return
    const next = !blocked
    try {
      await setBlock.mutateAsync({ userId: topic.authorId, blocked: next })
      toast.success(next ? t('forum.action.blockSuccess') : t('forum.action.unblockSuccess'))
    } catch (error) {
      toast.error(errorMessage(error, t('forum.action.blockFailed')))
    }
  }

  return (
    <PageContainer className="max-w-4xl">
      <div>
        <Link
          to="/forum"
          className="inline-flex min-h-11 items-center gap-1.5 rounded-md text-sm text-muted-foreground transition-colors hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          <ArrowLeft className="size-4 rtl:rotate-180" aria-hidden="true" />
          {t('forum.backToList')}
        </Link>
      </div>

      <Card>
        <CardHeader className="gap-2">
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
            {translated && translation ? (
              <Badge variant="info" className="gap-1">
                <Languages className="size-3" aria-hidden="true" />
                {t('forum.translate.badge', { lang: translation.lang })}
              </Badge>
            ) : null}
          </div>
          <h1 className="break-words text-xl font-semibold leading-snug text-foreground" dir="auto">
            {displayedTitle}
          </h1>
          <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-muted-foreground">
            {topic.authorId ? (
              <Link
                to={`/u/${encodeURIComponent(topic.authorId)}`}
                className="inline-flex min-h-11 items-center rounded-md underline-offset-4 transition-colors hover:text-foreground hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
              >
                {t('forum.topic.author', { id: topic.authorId })}
              </Link>
            ) : null}
            {canBlock ? (
              <Button
                type="button"
                variant={blocked ? 'secondary' : 'ghost'}
                size="sm"
                className="min-h-11"
                aria-pressed={blocked}
                aria-label={
                  blocked ? t('forum.action.unblockAuthor') : t('forum.action.blockAuthor')
                }
                disabled={setBlock.isPending || blockStatus.isPending}
                onClick={() => void toggleBlock()}
              >
                <Ban aria-hidden="true" />
                {blocked ? t('forum.action.blockedAuthor') : t('forum.action.blockAuthor')}
              </Button>
            ) : null}
            <span className="num">{formatDateTime(i18n.language, topic.createdAt)}</span>
            <span className="inline-flex items-center gap-1">
              <MessageSquare className="size-3.5" aria-hidden="true" />
              {t('forum.topic.replies', { count: topic.replyCount ?? 0 })}
            </span>
          </div>
        </CardHeader>
        <CardContent>
          {displayedContent ? (
            <p className="whitespace-pre-wrap break-words text-sm leading-relaxed text-foreground" dir="auto">
              {displayedContent}
            </p>
          ) : (
            <p className="text-sm text-muted-foreground">{t('forum.topic.noContent')}</p>
          )}
        </CardContent>
      </Card>

      {attachmentList.length > 0 ? (
        <section
          className="rounded-lg border border-border bg-card"
          aria-labelledby="forum-topic-attachments"
        >
          <h2
            id="forum-topic-attachments"
            className="flex items-center gap-2 px-4 pt-4 text-base font-semibold text-foreground"
          >
            <Paperclip className="size-4" aria-hidden="true" />
            {t('forum.attachment.sectionTitle')}
          </h2>
          <ul className="space-y-1 p-2">
            {attachmentList.map((attachment) => (
              <li key={attachment.id}>
                <a
                  href={attachment.url}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="flex min-h-11 items-center justify-between gap-3 rounded-md px-2 py-2 text-sm transition-colors hover:bg-accent focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                >
                  <span className="min-w-0 flex-1 break-words text-foreground" dir="auto">
                    {attachment.fileName}
                  </span>
                  <span className="num shrink-0 text-xs text-muted-foreground">
                    {formatFileSize(attachment.size, i18n.language)}
                  </span>
                </a>
              </li>
            ))}
          </ul>
        </section>
      ) : null}

      <div className="flex flex-wrap items-center gap-2">
        <div className="flex flex-wrap items-center gap-1.5" role="group" aria-label={t('forum.reaction.group')}>
          {REACTIONS.map(({ kind, emoji }) => {
            const active = myKinds.includes(kind)
            return (
              <Button
                key={kind}
                type="button"
                variant={active ? 'secondary' : 'outline'}
                className="min-h-11"
                aria-pressed={active}
                aria-label={t(`forum.reaction.${kind}`)}
                title={t(`forum.reaction.${kind}`)}
                disabled={like.isPending || reaction.isPending}
                onClick={() => void toggleReaction(kind)}
              >
                {kind === 'like' ? (
                  <ThumbsUp className={cn('size-4', active && 'text-primary')} aria-hidden="true" />
                ) : (
                  <span aria-hidden="true">{emoji}</span>
                )}
                {kind === 'like' ? (active ? t('forum.action.liked') : t('forum.action.like')) : null}
                <span className="num text-xs text-muted-foreground">{kindCount(kind)}</span>
              </Button>
            )
          })}
        </div>

        <Button
          type="button"
          variant={bookmarked ? 'secondary' : 'outline'}
          className="min-h-11"
          aria-pressed={bookmarked}
          disabled={bookmark.isPending || bookmarkStatus.isPending}
          onClick={() => void toggleBookmark()}
        >
          <Star className={cn('size-4', bookmarked && 'fill-current text-primary')} aria-hidden="true" />
          {bookmarked ? t('forum.action.bookmarked') : t('forum.action.bookmark')}
        </Button>

        <Button
          type="button"
          variant={subscribed ? 'secondary' : 'outline'}
          className="min-h-11"
          aria-pressed={subscribed}
          disabled={subscription.isPending}
          onClick={() => void toggleSubscription()}
        >
          {subscribed ? (
            <BellRing className={cn('size-4', subscribed && 'text-primary')} aria-hidden="true" />
          ) : (
            <BellOff className="size-4" aria-hidden="true" />
          )}
          {subscribed ? t('forum.action.subscribedTopic') : t('forum.action.subscribeTopic')}
        </Button>

        {canFollow ? (
          <Button
            type="button"
            variant={following ? 'secondary' : 'outline'}
            className="min-h-11"
            aria-pressed={following}
            disabled={follow.isPending || followSource.isPending}
            onClick={() => void toggleFollow()}
          >
            {following ? <UserCheck aria-hidden="true" /> : <UserPlus aria-hidden="true" />}
            {following ? t('forum.action.following') : t('forum.action.follow')}
          </Button>
        ) : null}

        {canCreatePoll ? (
          <Button
            type="button"
            variant="outline"
            className="min-h-11"
            onClick={() => setPollOpen(true)}
          >
            <Vote aria-hidden="true" />
            {t('forum.poll.create')}
          </Button>
        ) : null}

        {revisionList.length > 0 ? (
          <Button
            type="button"
            variant="outline"
            className="min-h-11"
            onClick={() => setRevisionOpen(true)}
          >
            <History aria-hidden="true" />
            {t('forum.revision.show')}
          </Button>
        ) : null}

        {translation ? (
          <Button
            type="button"
            variant={showTranslation ? 'secondary' : 'outline'}
            className="min-h-11"
            aria-pressed={showTranslation}
            onClick={() => setShowTranslation((value) => !value)}
          >
            <Languages aria-hidden="true" />
            {showTranslation ? t('forum.translate.original') : t('forum.translate.show')}
          </Button>
        ) : null}

        {canTranslate ? (
          <Button
            type="button"
            variant="outline"
            className="min-h-11"
            onClick={() => setTranslateOpen(true)}
          >
            <Languages aria-hidden="true" />
            {t('forum.translate.action')}
          </Button>
        ) : null}
      </div>

      {pollQuery.data ? <PollCard key={pollQuery.data.id} topicId={topic.id} poll={pollQuery.data} /> : null}

      <ReplySection
        key={topic.id}
        topicId={topic.id}
        locked={topic.isLocked}
        topicAuthorId={topic.authorId}
        acceptedReplyId={topic.acceptedReplyId}
        canAccept={canAccept}
      />

      {canCreatePoll ? (
        <PollCreateDialog open={pollOpen} onOpenChange={setPollOpen} topicId={topic.id} />
      ) : null}

      {canTranslate ? (
        <TopicTranslateDialog
          open={translateOpen}
          onOpenChange={setTranslateOpen}
          topic={{ id: topic.id, contentLang: topic.contentLang }}
          onTranslated={(result) => {
            setTranslation(result)
            setShowTranslation(true)
          }}
        />
      ) : null}

      <RevisionHistoryDialog
        open={revisionOpen}
        onOpenChange={setRevisionOpen}
        revisions={revisionList}
      />
    </PageContainer>
  )
}
