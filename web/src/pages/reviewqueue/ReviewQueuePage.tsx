import { useState } from 'react'
import { Bot, EyeOff, RefreshCw, ShieldCheck, Trash2, XCircle } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { EmptyState } from '@/framework/components/EmptyState'
import { PageContainer, PageHeader } from '@/framework/components/PageHeader'
import { useConfirm } from '@/framework/components/ConfirmDialog'
import { Badge } from '@/framework/ui/badge'
import { Button } from '@/framework/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/framework/ui/card'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/framework/ui/select'
import { Skeleton } from '@/framework/ui/skeleton'
import { formatDateTimeLocalized } from '@/lib/timezone'
import {
  errorMessage,
  useAIReview,
  useDecideReport,
  useReviewQueue,
  type AISuggestion,
  type QueueReport,
} from './api'

const STATUS_TABS = ['pending', 'resolved', 'rejected', ''] as const
const RISK_VARIANT: Record<string, 'success' | 'warning' | 'destructive' | 'secondary'> = {
  low: 'success',
  medium: 'warning',
  high: 'destructive',
  unknown: 'secondary',
}

export default function ReviewQueuePage() {
  const { t, i18n } = useTranslation()
  const confirm = useConfirm()
  const [status, setStatus] = useState<string>('pending')
  const [targetType, setTargetType] = useState<string>('')
  const [page, setPage] = useState(1)
  const [suggestions, setSuggestions] = useState<Record<string, AISuggestion>>({})
  const { data, isLoading, isError, isFetching, refetch } = useReviewQueue(status, targetType, page)
  const decide = useDecideReport()
  const review = useAIReview()

  const act = async (row: QueueReport, decision: 'resolve' | 'reject', action?: 'hide' | 'delete' | 'none') => {
    if (action === 'hide' || action === 'delete') {
      const ok = await confirm({
        destructive: action === 'delete',
        description: t('reviewQueue.confirmAction', { action: t(`reviewQueue.action.${action}`) }),
      })
      if (!ok) return
    }
    try {
      await decide.mutateAsync({ id: row.id, decision, action, resolution: t('reviewQueue.resolutionBy', { action: decision }) })
      toast.success(t('reviewQueue.done'))
    } catch (e) {
      toast.error(errorMessage(e, t('reviewQueue.failed')))
    }
  }

  const onAI = async (row: QueueReport) => {
    try {
      const res = await review.mutateAsync(row.id)
      setSuggestions((prev) => ({ ...prev, [row.id]: res.suggestion }))
    } catch (e) {
      toast.error(errorMessage(e, t('reviewQueue.aiFailed')))
    }
  }

  const counts = data?.counts ?? {}
  const totalPages = data ? Math.max(1, Math.ceil(data.total / data.pageSize)) : 1

  return (
    <PageContainer>
      <PageHeader
        title={t('reviewQueue.title')}
        description={t('reviewQueue.description')}
        actions={
          <Button type="button" variant="outline" className="min-h-11" onClick={() => void refetch()} disabled={isFetching}>
            <RefreshCw className={isFetching ? 'animate-spin motion-reduce:animate-none' : undefined} aria-hidden="true" />
            {t('reviewQueue.refresh')}
          </Button>
        }
      />

      <div className="flex flex-wrap items-center gap-2">
        {STATUS_TABS.map((tab) => (
          <Button
            key={tab || 'all'}
            type="button"
            variant={status === tab ? 'secondary' : 'outline'}
            className="min-h-11"
            aria-pressed={status === tab}
            onClick={() => {
              setStatus(tab)
              setPage(1)
            }}
          >
            {t(`reviewQueue.status.${tab || 'all'}`)}
            {tab ? <span className="num text-xs text-muted-foreground">{counts[tab] ?? 0}</span> : null}
          </Button>
        ))}
        <Select
          value={targetType || 'all'}
          onValueChange={(v) => {
            setTargetType(v === 'all' ? '' : v)
            setPage(1)
          }}
        >
          <SelectTrigger className="h-11 w-36 md:h-9" aria-label={t('reviewQueue.targetType')}>
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">{t('reviewQueue.target.all')}</SelectItem>
            <SelectItem value="topic">{t('reviewQueue.target.topic')}</SelectItem>
            <SelectItem value="reply">{t('reviewQueue.target.reply')}</SelectItem>
          </SelectContent>
        </Select>
      </div>

      {isLoading ? (
        <div className="grid gap-3" role="status" aria-busy="true">
          <Skeleton className="h-36 w-full" />
          <Skeleton className="h-36 w-full" />
        </div>
      ) : isError ? (
        <EmptyState title={t('reviewQueue.loadFailed')} description={t('reviewQueue.loadFailedDesc')} />
      ) : (data?.list ?? []).length === 0 ? (
        <EmptyState icon={<ShieldCheck className="size-6" aria-hidden="true" />} title={t('reviewQueue.empty')} />
      ) : (
        <div className="grid gap-3">
          {data!.list.map((row) => {
            const ai = suggestions[row.id]
            return (
              <Card key={row.id}>
                <CardHeader className="gap-2">
                  <CardTitle className="flex flex-wrap items-center gap-2 text-base">
                    <Badge variant="secondary">{t(`reviewQueue.target.${row.targetType === 'reply' ? 'reply' : 'topic'}`)}</Badge>
                    <span className="font-mono text-xs text-muted-foreground">{row.id}</span>
                    <Badge variant={row.status === 'pending' ? 'warning' : row.status === 'resolved' ? 'success' : 'secondary'}>
                      {t(`reviewQueue.status.${row.status}`)}
                    </Badge>
                    {ai ? (
                      <Badge variant={RISK_VARIANT[ai.risk] ?? 'secondary'}>{t('reviewQueue.aiRisk', { risk: ai.risk })}</Badge>
                    ) : null}
                  </CardTitle>
                  <p className="text-sm text-muted-foreground" dir="auto">
                    {row.reasonText || row.reasonCode || '—'}
                  </p>
                  <p className="text-xs text-muted-foreground">
                    {formatDateTimeLocalized(i18n.language, row.createdAt, { dateStyle: 'medium', timeStyle: 'short' })}
                    {row.reporterId ? ` · ${t('reviewQueue.reporter', { id: row.reporterId })}` : ''}
                  </p>
                </CardHeader>
                <CardContent className="space-y-2">
                  {ai ? <p className="rounded-md bg-muted/40 p-2 text-xs text-muted-foreground">{ai.reason}</p> : null}
                  {row.status === 'pending' ? (
                    <div className="flex flex-wrap gap-2">
                      <Button type="button" variant="outline" className="min-h-11" onClick={() => void onAI(row)} disabled={review.isPending}>
                        <Bot aria-hidden="true" />
                        {t('reviewQueue.ai')}
                      </Button>
                      <Button type="button" variant="secondary" className="min-h-11" onClick={() => void act(row, 'resolve', 'hide')} disabled={decide.isPending}>
                        <EyeOff aria-hidden="true" />
                        {t('reviewQueue.action.hide')}
                      </Button>
                      <Button type="button" variant="destructive" className="min-h-11" onClick={() => void act(row, 'resolve', 'delete')} disabled={decide.isPending}>
                        <Trash2 aria-hidden="true" />
                        {t('reviewQueue.action.delete')}
                      </Button>
                      <Button type="button" variant="ghost" className="min-h-11" onClick={() => void act(row, 'reject', 'none')} disabled={decide.isPending}>
                        <XCircle aria-hidden="true" />
                        {t('reviewQueue.action.reject')}
                      </Button>
                    </div>
                  ) : row.resolution ? (
                    <p className="text-xs text-muted-foreground">{row.resolution}</p>
                  ) : null}
                </CardContent>
              </Card>
            )
          })}
        </div>
      )}

      <div className="flex flex-wrap items-center justify-between gap-2">
        <p className="text-xs text-muted-foreground">{t('reviewQueue.total', { count: data?.total ?? 0 })}</p>
        <div className="flex items-center gap-2">
          <Button type="button" variant="outline" className="min-h-11" disabled={page <= 1} onClick={() => setPage((p) => Math.max(1, p - 1))}>
            {t('reviewQueue.prev')}
          </Button>
          <span className="num text-sm text-muted-foreground">
            {page} / {totalPages}
          </span>
          <Button type="button" variant="outline" className="min-h-11" disabled={page >= totalPages} onClick={() => setPage((p) => p + 1)}>
            {t('reviewQueue.next')}
          </Button>
        </div>
      </div>
    </PageContainer>
  )
}
