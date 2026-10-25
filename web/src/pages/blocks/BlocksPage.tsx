import { Link } from 'react-router-dom'
import { Ban, CircleAlert } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { useConfirm } from '@/framework/components/ConfirmDialog'
import { EmptyState } from '@/framework/components/EmptyState'
import { PageContainer, PageHeader } from '@/framework/components/PageHeader'
import { Button } from '@/framework/ui/button'
import { Card, CardContent } from '@/framework/ui/card'
import { Skeleton } from '@/framework/ui/skeleton'
import { errorMessage, useBlockedUsers, useSetBlock, type BlockedUser } from './api'
import { activeTimeZone } from '@/lib/timezone'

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
          <Skeleton className="h-5 w-28" />
          <Skeleton className="h-3 w-36" />
        </div>
      ))}
    </div>
  )
}

export default function BlocksPage() {
  const { t, i18n } = useTranslation()
  const confirm = useConfirm()
  const blocks = useBlockedUsers()
  const setBlock = useSetBlock()

  const list = blocks.data ?? []

  const unblock = async (item: BlockedUser) => {
    if (
      !(await confirm({
        destructive: true,
        description: t('block.unblockConfirm', { id: item.userId }),
        confirmText: t('block.unblock'),
      }))
    ) {
      return
    }
    try {
      await setBlock.mutateAsync({ userId: item.userId, blocked: false })
      toast.success(t('block.unblocked'))
    } catch (error) {
      toast.error(errorMessage(error, t('block.unblockFailed')))
    }
  }

  return (
    <PageContainer className="max-w-4xl">
      <PageHeader title={t('block.title')} description={t('block.description')} />

      {blocks.isLoading ? <ListSkeleton /> : null}

      {!blocks.isLoading && blocks.isError ? (
        <EmptyState
          icon={<CircleAlert className="size-6" aria-hidden="true" />}
          title={t('block.loadFailed')}
          description={t('block.loadFailedDesc')}
          action={
            <Button
              type="button"
              variant="outline"
              className="min-h-11"
              onClick={() => void blocks.refetch()}
            >
              {t('common.refresh')}
            </Button>
          }
        />
      ) : null}

      {!blocks.isLoading && !blocks.isError && list.length === 0 ? (
        <EmptyState
          icon={<Ban className="size-6" aria-hidden="true" />}
          title={t('block.empty')}
          description={t('block.emptyDesc')}
          action={
            <Button asChild variant="outline" className="min-h-11">
              <Link to="/forum">{t('block.browse')}</Link>
            </Button>
          }
        />
      ) : null}

      {!blocks.isError && list.length > 0 ? (
        <ul className="space-y-3" aria-busy={blocks.isFetching} aria-label={t('block.listLabel')}>
          {list.map((item) => (
            <li key={item.userId}>
              <Card>
                <CardContent className="flex flex-wrap items-center justify-between gap-3 p-4">
                  <div className="min-w-0 flex-1 space-y-1.5">
                    <p className="break-words text-sm font-medium text-foreground" dir="auto">
                      {t('block.userId', { id: item.userId })}
                    </p>
                    <p className="num text-xs text-muted-foreground">
                      {t('block.since', { time: formatDateTime(i18n.language, item.createdAt) })}
                    </p>
                  </div>
                  <Button
                    type="button"
                    variant="outline"
                    className="min-h-11 shrink-0"
                    disabled={setBlock.isPending}
                    onClick={() => void unblock(item)}
                  >
                    <Ban aria-hidden="true" />
                    {t('block.unblock')}
                  </Button>
                </CardContent>
              </Card>
            </li>
          ))}
        </ul>
      ) : null}
    </PageContainer>
  )
}
