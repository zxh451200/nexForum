import { useEffect, useState } from 'react'
import { Bell, Check, MailOpen } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { useQueryClient } from '@tanstack/react-query'
import { tokenStore } from '@/framework/request/http'
import { EmptyState } from '@/framework/components/EmptyState'
import { PageContainer, PageHeader } from '@/framework/components/PageHeader'
import { TablePagination } from '@/framework/components/table/TablePagination'
import { Badge } from '@/framework/ui/badge'
import { Button } from '@/framework/ui/button'
import { Card, CardContent } from '@/framework/ui/card'
import { Skeleton } from '@/framework/ui/skeleton'
import { isModerationNotice, moderationContentKey } from '@/lib/notificationText'
import { formatDateTimeLocalized } from '@/lib/timezone'
import { errorMessage, useMarkRead, useMyNotifications, useReadAll, useUnreadCount, type MyNotification } from './api'

const TYPE_KEYS: Record<string, string> = {
  'reply.created': 'reply',
  'mention.user': 'mention',
  'dm.message': 'dm',
  'subscription.reply': 'subscriptionReply',
  'subscription.topic': 'subscriptionTopic',
  'moderation.decision': 'moderation',
}

export default function MyNotificationsPage() {
  const { t, i18n } = useTranslation()
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(10)
  const list = useMyNotifications(page, pageSize)
  const unread = useUnreadCount()
  const markRead = useMarkRead()
  const readAll = useReadAll()
  const qc = useQueryClient()

  useEffect(() => {
    const token = tokenStore.access
    if (!token) return
    const ctrl = new AbortController()
    const run = async () => {
      const res = await fetch('/api/v1/notification/stream', {
        headers: { Authorization: `Bearer ${token}` },
        signal: ctrl.signal,
      })
      if (!res.ok || !res.body) return
      const reader = res.body.getReader()
      const decoder = new TextDecoder()
      let buffer = ''
      for (;;) {
        const { done, value } = await reader.read()
        if (done) break
        buffer += decoder.decode(value, { stream: true })
        let idx = buffer.indexOf('\n\n')
        while (idx >= 0) {
          const chunk = buffer.slice(0, idx)
          buffer = buffer.slice(idx + 2)
          if (chunk.includes('event: unread')) void qc.invalidateQueries({ queryKey: ['myNotifications'] })
          idx = buffer.indexOf('\n\n')
        }
      }
    }
    run().catch(() => undefined)
    return () => ctrl.abort()
  }, [qc])

  const markAll = async () => {
    try {
      await readAll.mutateAsync()
      toast.success(t('myNotifications.allRead'))
    } catch (e) {
      toast.error(errorMessage(e, t('myNotifications.markFailed')))
    }
  }

  const title = (n: MyNotification) =>
    isModerationNotice(n.type) ? t('notification.moderation.title') : n.title
  const content = (n: MyNotification) =>
    isModerationNotice(n.type) ? t(moderationContentKey(n.content)) : n.content
  const typeLabel = (type: string) =>
    t(`notification.type.${TYPE_KEYS[type] ?? 'other'}`, { defaultValue: type })

  const onRead = async (n: MyNotification) => {
    if (n.isRead) return
    try {
      await markRead.mutateAsync(n.id)
    } catch (e) {
      toast.error(errorMessage(e, t('myNotifications.markFailed')))
    }
  }

  const total = list.data?.total ?? 0
  const rows = list.data?.list ?? []

  return (
    <PageContainer className="max-w-3xl">
      <PageHeader
        title={t('myNotifications.title')}
        description={t('myNotifications.description', { count: unread.data?.count ?? 0 })}
        actions={
          <>
            <Badge variant={(unread.data?.count ?? 0) > 0 ? 'warning' : 'secondary'}>
              {t('myNotifications.unreadCount', { count: unread.data?.count ?? 0 })}
            </Badge>
            <Button
              type="button"
              variant="outline"
              className="min-h-11"
              disabled={readAll.isPending || (unread.data?.count ?? 0) === 0}
              onClick={() => void markAll()}
            >
              <Check aria-hidden="true" />
              {t('myNotifications.markAllRead')}
            </Button>
          </>
        }
      />

      {list.isLoading ? (
        <div className="space-y-2" role="status" aria-busy="true">
          <Skeleton className="h-20 w-full" />
          <Skeleton className="h-20 w-full" />
        </div>
      ) : list.isError ? (
        <EmptyState icon={<Bell className="size-6" aria-hidden="true" />} title={t('myNotifications.loadFailed')} description={t('myNotifications.loadFailedDesc')} />
      ) : rows.length === 0 ? (
        <EmptyState icon={<MailOpen className="size-6" aria-hidden="true" />} title={t('myNotifications.empty')} description={t('myNotifications.emptyDesc')} />
      ) : (
        <ul className="space-y-2">
          {rows.map((n) => (
            <li key={n.id}>
              <Card className={n.isRead ? 'opacity-80' : undefined}>
                <CardContent className="flex flex-col gap-2 p-3 md:flex-row md:items-center md:justify-between">
                  <div className="min-w-0 space-y-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <Badge variant="secondary">{typeLabel(n.type)}</Badge>
                      {!n.isRead ? <Badge variant="warning">{t('myNotifications.unread')}</Badge> : null}
                      <span className="text-xs text-muted-foreground">
                        {formatDateTimeLocalized(i18n.language, n.createdAt, { dateStyle: 'medium', timeStyle: 'short' })}
                      </span>
                    </div>
                    <p className="break-words text-sm font-medium" dir="auto">{title(n)}</p>
                    <p className="whitespace-pre-wrap break-words text-sm text-muted-foreground" dir="auto">{content(n)}</p>
                  </div>
                  <Button
                    type="button"
                    variant="outline"
                    className="min-h-11 shrink-0"
                    disabled={n.isRead || markRead.isPending}
                    onClick={() => void onRead(n)}
                  >
                    <Check aria-hidden="true" />
                    {n.isRead ? t('myNotifications.read') : t('myNotifications.markRead')}
                  </Button>
                </CardContent>
              </Card>
            </li>
          ))}
        </ul>
      )}

      <TablePagination
        page={page}
        pageSize={pageSize}
        total={total}
        onChange={(nextPage, nextPageSize) => {
          setPage(nextPage)
          setPageSize(nextPageSize)
        }}
      />
    </PageContainer>
  )
}
