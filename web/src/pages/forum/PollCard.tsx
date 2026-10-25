import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { Badge } from '@/framework/ui/badge'
import { Button } from '@/framework/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/framework/ui/card'
import { cn } from '@/lib/utils'
import {
  errorMessage,
  useRevokePollVote,
  useVotePoll,
  type Poll,
  type PollOption,
} from './api'
import { formatDateTime } from './format'

export interface PollCardProps {
  topicId: string
  poll: Poll
}

function optionCount(option: PollOption): number {
  return option.count ?? option.votes ?? option.voteCount ?? 0
}

function optionLabel(option: PollOption): string {
  return option.text ?? option.label ?? option.id
}

export function PollCard({ topicId, poll }: PollCardProps) {
  const { t, i18n } = useTranslation()
  const vote = useVotePoll()
  const revoke = useRevokePollVote()

  const initialVoted = poll.votedOptionIds ?? poll.myOptionIds ?? poll.selectedOptionIds ?? []
  const [selected, setSelected] = useState<string[]>(() => initialVoted)
  const [hasVoted, setHasVoted] = useState(() => initialVoted.length > 0)

  const closed =
    poll.closed === true ||
    (!!poll.closesAt && new Date(poll.closesAt).getTime() <= Date.now())
  const totalVoters = poll.totalVoters ?? poll.voterCount ?? poll.participantCount ?? poll.total ?? 0
  const busy = vote.isPending || revoke.isPending

  const pick = (optionId: string) => {
    if (closed || busy) return
    setSelected((prev) => {
      if (poll.multiple) {
        return prev.includes(optionId)
          ? prev.filter((id) => id !== optionId)
          : [...prev, optionId]
      }
      return prev.includes(optionId) ? [] : [optionId]
    })
  }

  const submit = async () => {
    if (selected.length === 0 || busy) return
    try {
      await vote.mutateAsync({ topicId, pollId: poll.id, optionIds: selected })
      setHasVoted(true)
      toast.success(t('forum.poll.voteSuccess'))
    } catch (error) {
      toast.error(errorMessage(error, t('forum.poll.voteFailed')))
    }
  }

  const withdraw = async () => {
    if (busy) return
    try {
      await revoke.mutateAsync({ topicId, pollId: poll.id })
      setSelected([])
      setHasVoted(false)
      toast.success(t('forum.poll.revokeSuccess'))
    } catch (error) {
      toast.error(errorMessage(error, t('forum.poll.revokeFailed')))
    }
  }

  return (
    <Card>
      <CardHeader className="gap-2">
        <div className="flex flex-wrap items-center gap-1.5">
          <Badge variant="secondary">
            {poll.multiple ? t('forum.poll.multi') : t('forum.poll.single')}
          </Badge>
          {closed ? <Badge variant="warning">{t('forum.poll.closed')}</Badge> : null}
        </div>
        <CardTitle className="break-words text-base" dir="auto">
          {poll.question}
        </CardTitle>
        {poll.closesAt ? (
          <p className="text-xs text-muted-foreground">
            {t('forum.poll.closesAtLabel', { time: formatDateTime(i18n.language, poll.closesAt) })}
          </p>
        ) : null}
      </CardHeader>
      <CardContent className="space-y-2">
        {poll.options.length === 0 ? (
          <p className="text-sm text-muted-foreground">{t('forum.poll.noOptions')}</p>
        ) : null}

        {poll.options.map((option) => {
          const count = optionCount(option)
          const percent = totalVoters > 0 ? Math.round((count / totalVoters) * 100) : 0
          const active = selected.includes(option.id)
          return (
            <button
              key={option.id}
              type="button"
              disabled={closed || busy}
              aria-pressed={active}
              onClick={() => pick(option.id)}
              className={cn(
                'relative min-h-11 w-full overflow-hidden rounded-md border bg-background px-3 py-2 text-start transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:cursor-default',
                active ? 'border-primary ring-1 ring-primary' : 'border-border hover:bg-accent/40',
              )}
            >
              <span
                className="absolute inset-y-0 start-0 bg-primary/10"
                style={{ width: `${percent}%` }}
                aria-hidden="true"
              />
              <span className="relative flex items-center justify-between gap-3">
                <span className="min-w-0 break-words text-sm text-foreground" dir="auto">
                  {optionLabel(option)}
                </span>
                <span className="num shrink-0 text-xs text-muted-foreground">
                  {t('forum.poll.voteCount', { count })}
                </span>
              </span>
            </button>
          )
        })}

        <div className="flex flex-wrap items-center justify-between gap-2 pt-1">
          <span className="num text-xs text-muted-foreground">
            {t('forum.poll.totalVoters', { count: totalVoters })}
          </span>
          {!closed ? (
            <div className="flex flex-wrap gap-2">
              {hasVoted ? (
                <Button
                  type="button"
                  variant="outline"
                  className="min-h-11"
                  disabled={busy}
                  onClick={() => void withdraw()}
                >
                  {t('forum.poll.revoke')}
                </Button>
              ) : null}
              <Button
                type="button"
                className="min-h-11"
                disabled={busy || selected.length === 0}
                onClick={() => void submit()}
              >
                {t('forum.poll.vote')}
              </Button>
            </div>
          ) : null}
        </div>
      </CardContent>
    </Card>
  )
}
