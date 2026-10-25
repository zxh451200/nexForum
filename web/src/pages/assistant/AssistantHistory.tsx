import { useState } from 'react'
import { ThumbsDown, ThumbsUp } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { Badge } from '@/framework/ui/badge'
import { Button } from '@/framework/ui/button'
import { formatDateTimeLocalized } from '@/lib/timezone'
import { errorMessage, useAIFeedback, useAIHistory, type AIHistoryItem } from './api'

export function FeedbackButtons({ usageId }: { usageId?: string }) {
  const { t } = useTranslation()
  const feedback = useAIFeedback()
  const [rated, setRated] = useState<'up' | 'down' | null>(null)
  if (!usageId) return null
  const send = async (rating: 'up' | 'down') => {
    try {
      await feedback.mutateAsync({ usageId, rating })
      setRated(rating)
      toast.success(t('assistant.rated'))
    } catch (e) {
      toast.error(errorMessage(e, t('assistant.feedbackFailed')))
    }
  }
  return (
    <div className="flex items-center gap-2">
      <span className="text-xs text-muted-foreground">{t('assistant.rateHint')}</span>
      <Button
        type="button"
        size="sm"
        variant={rated === 'up' ? 'secondary' : 'ghost'}
        className="min-h-11"
        aria-pressed={rated === 'up'}
        aria-label={t('assistant.ratingUp')}
        disabled={feedback.isPending}
        onClick={() => void send('up')}
      >
        <ThumbsUp className="size-4" aria-hidden="true" />
      </Button>
      <Button
        type="button"
        size="sm"
        variant={rated === 'down' ? 'secondary' : 'ghost'}
        className="min-h-11"
        aria-pressed={rated === 'down'}
        aria-label={t('assistant.ratingDown')}
        disabled={feedback.isPending}
        onClick={() => void send('down')}
      >
        <ThumbsDown className="size-4" aria-hidden="true" />
      </Button>
    </div>
  )
}

function kindLabel(kind: string): string {
  return kind.replace('_fallback', '')
}

export function AssistantHistory({ enabled }: { enabled: boolean }) {
  const { t, i18n } = useTranslation()
  const history = useAIHistory(enabled)
  const feedback = useAIFeedback()

  const rate = async (row: AIHistoryItem, rating: 'up' | 'down') => {
    try {
      await feedback.mutateAsync({ usageId: row.id, rating })
      toast.success(t('assistant.rated'))
    } catch (e) {
      toast.error(errorMessage(e, t('assistant.feedbackFailed')))
    }
  }

  return (
    <section className="space-y-2 rounded-md border border-border bg-card p-4">
      <h2 className="font-medium">{t('assistant.historyTitle')}</h2>
      {history.isLoading ? (
        <p className="text-sm text-muted-foreground">{t('common.loading')}</p>
      ) : (history.data?.list ?? []).length === 0 ? (
        <p className="text-sm text-muted-foreground">{t('assistant.historyEmpty')}</p>
      ) : (
        <ul className="divide-y divide-border">
          {history.data!.list.map((row) => (
            <li key={row.id} className="flex flex-wrap items-center justify-between gap-2 py-2 text-sm">
              <div className="min-w-0 space-y-0.5">
                <div className="flex flex-wrap items-center gap-2">
                  <Badge variant={row.success ? 'secondary' : 'destructive'}>
                    {t(`assistant.kind.${kindLabel(row.kind)}`, { defaultValue: kindLabel(row.kind) })}
                  </Badge>
                  <span className="text-xs text-muted-foreground">
                    {row.model} · {t('assistant.historyTokens', { count: row.totalTokens })}
                  </span>
                  {row.rating ? <Badge variant="success">{row.rating === 'up' ? t('assistant.ratingUp') : t('assistant.ratingDown')}</Badge> : null}
                </div>
                <p className="text-xs text-muted-foreground">
                  {formatDateTimeLocalized(i18n.language, row.createdAt, { dateStyle: 'medium', timeStyle: 'short' })}
                </p>
              </div>
              <div className="flex items-center gap-1">
                <Button
                  type="button"
                  size="sm"
                  variant={row.rating === 'up' ? 'secondary' : 'ghost'}
                  className="min-h-11"
                  aria-label={t('assistant.ratingUp')}
                  aria-pressed={row.rating === 'up'}
                  disabled={feedback.isPending}
                  onClick={() => void rate(row, 'up')}
                >
                  <ThumbsUp className="size-4" aria-hidden="true" />
                </Button>
                <Button
                  type="button"
                  size="sm"
                  variant={row.rating === 'down' ? 'secondary' : 'ghost'}
                  className="min-h-11"
                  aria-label={t('assistant.ratingDown')}
                  aria-pressed={row.rating === 'down'}
                  disabled={feedback.isPending}
                  onClick={() => void rate(row, 'down')}
                >
                  <ThumbsDown className="size-4" aria-hidden="true" />
                </Button>
              </div>
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}
