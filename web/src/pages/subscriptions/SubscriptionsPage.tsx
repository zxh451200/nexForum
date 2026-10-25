import { useState } from 'react'
import { Link } from 'react-router-dom'
import { BellRing, CircleAlert, ExternalLink, Trash2 } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { EmptyState } from '@/framework/components/EmptyState'
import { PageContainer, PageHeader } from '@/framework/components/PageHeader'
import { Badge } from '@/framework/ui/badge'
import { Button } from '@/framework/ui/button'
import { Card, CardContent } from '@/framework/ui/card'
import { Skeleton } from '@/framework/ui/skeleton'
import {
  errorMessage,
  errorStatus,
  useMySubscriptions,
  useToggleSubscription,
  type SubscriptionItem,
  type SubscriptionTargetType,
} from './api'
import { activeTimeZone } from '@/lib/timezone'

type Filter = 'all' | SubscriptionTargetType

function formatDateTime(locale: string, value: string): string {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '—'
  return new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'short', timeZone: activeTimeZone() }).format(date)
}

function ListSkeleton() {
  const { t } = useTranslation()
  return (
    <div className="space-y-3" role="status" aria-busy="true">
      <span className="sr-only">{t('common.loading')}</span>
      {Array.from({ length: 3 }, (_, i) => (
        <div key={i} className="space-y-3 rounded-lg border border-border bg-card p-4">
          <Skeleton className="h-5 w-20" />
          <Skeleton className="h-5 w-2/3" />
          <Skeleton className="h-3 w-36" />
        </div>
      ))}
    </div>
  )
}

export default function SubscriptionsPage() {
  const { t, i18n } = useTranslation()
  const [filter, setFilter] = useState<Filter>('all')
  const targetType = filter === 'all' ? undefined : filter
  const subscriptions = useMySubscriptions(targetType)
  const toggle = useToggleSubscription()
  const list = subscriptions.data ?? []
  const forbidden = errorStatus(subscriptions.error) === 403

  const filters: { key: Filter; label: string }[] = [
    { key: 'all', label: t('subscription.filter.all') },
    { key: 'topic', label: t('subscription.filter.topic') },
    { key: 'category', label: t('subscription.filter.category') },
  ]

  const typeLabel = (item: SubscriptionItem) => {
    if (item.targetType === 'topic') return t('subscription.type.topic')
    if (item.targetType === 'category') return t('subscription.type.category')
    return item.targetType
  }

  const unsubscribe = async (item: SubscriptionItem) => {
    if (item.targetType !== 'topic' && item.targetType !== 'category') return
    try {
      await toggle.mutateAsync({
        targetType: item.targetType,
        targetId: item.targetId,
        subscribed: false,
      })
      toast.success(t('subscription.unsubscribed'))
    } catch (error) {
      toast.error(errorMessage(error, t('subscription.unsubscribeFailed')))
    }
  }

  return (
    <PageContainer className="max-w-4xl">
      <PageHeader title={t('subscription.title')} description={t('subscription.description')} />

      <div
        role="group"
        aria-label={t('subscription.filterLabel')}
        className="flex flex-wrap items-center gap-2"
      >
        {filters.map((item) => (
          <Button
            key={item.key}
            type="button"
            variant={filter === item.key ? 'secondary' : 'outline'}
            className="min-h-11"
            aria-pressed={filter === item.key}
            onClick={() => setFilter(item.key)}
          >
            {item.label}
          </Button>
        ))}
      </div>

      {subscriptions.isLoading ? <ListSkeleton /> : null}

      {!subscriptions.isLoading && subscriptions.isError ? (
        <EmptyState
          icon={<CircleAlert className="size-6" aria-hidden="true" />}
          title={forbidden ? t('subscription.forbidden') : t('subscription.loadFailed')}
          description={
            forbidden ? t('subscription.forbiddenDesc') : t('subscription.loadFailedDesc')
          }
          action={
            <Button
              type="button"
              variant="outline"
              className="min-h-11"
              onClick={() => void subscriptions.refetch()}
            >
              {t('common.refresh')}
            </Button>
          }
        />
      ) : null}

      {!subscriptions.isLoading && !subscriptions.isError && list.length === 0 ? (
        <EmptyState
          icon={<BellRing className="size-6" aria-hidden="true" />}
          title={t('subscription.empty')}
          description={t('subscription.emptyDesc')}
          action={
            <Button asChild variant="outline" className="min-h-11">
              <Link to="/forum">{t('subscription.browse')}</Link>
            </Button>
          }
        />
      ) : null}

      {!subscriptions.isError && list.length > 0 ? (
        <ul className="space-y-3" aria-busy={subscriptions.isFetching}>
          {list.map((item) => {
            const isTopic = item.targetType === 'topic'
            return (
              <li key={`${item.targetType}:${item.targetId}`}>
                <Card>
                  <CardContent className="flex flex-col gap-3 p-4 md:flex-row md:items-start md:justify-between">
                    <div className="min-w-0 flex-1 space-y-2">
                      <div className="flex flex-wrap items-center gap-2">
                        <Badge variant={isTopic ? 'info' : 'secondary'}>{typeLabel(item)}</Badge>
                        <span className="num text-xs text-muted-foreground">
                          {t('subscription.subscribedAt', {
                            time: formatDateTime(i18n.language, item.createdAt),
                          })}
                        </span>
                      </div>
                      <h2 className="break-words text-base font-medium text-foreground" dir="auto">
                        {item.title || t('subscription.untitled')}
                      </h2>
                    </div>
                    <div className="flex shrink-0 flex-wrap gap-2">
                      {isTopic ? (
                        <Button asChild variant="outline" className="min-h-11">
                          <Link to={`/forum/${item.targetId}`}>
                            <ExternalLink aria-hidden="true" />
                            {t('subscription.open')}
                          </Link>
                        </Button>
                      ) : null}
                      <Button
                        type="button"
                        variant="outline"
                        className="min-h-11 text-destructive"
                        disabled={toggle.isPending}
                        onClick={() => void unsubscribe(item)}
                      >
                        <Trash2 aria-hidden="true" />
                        {t('subscription.unsubscribe')}
                      </Button>
                    </div>
                  </CardContent>
                </Card>
              </li>
            )
          })}
        </ul>
      ) : null}
    </PageContainer>
  )
}
