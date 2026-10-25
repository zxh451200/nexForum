import { useState } from 'react'
import { Link } from 'react-router-dom'
import { Award, Trophy } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { EmptyState } from '@/framework/components/EmptyState'
import { PageContainer, PageHeader } from '@/framework/components/PageHeader'
import { Button } from '@/framework/ui/button'
import { Card, CardContent } from '@/framework/ui/card'
import { useBadges, useLeaderboard } from './api'

const metrics = ['replies', 'topics', 'likes'] as const
const periods = ['all', '30d', '7d'] as const

export default function LeaderboardPage() {
  const { t } = useTranslation()
  const [metric, setMetric] = useState<(typeof metrics)[number]>('replies')
  const [period, setPeriod] = useState<(typeof periods)[number]>('all')
  const list = useLeaderboard(metric, period)
  const badges = useBadges()

  return (
    <PageContainer>
      <PageHeader title={t('leaderboard.title')} description={t('leaderboard.description')} />

      <div className="mt-4 flex flex-wrap gap-2">
        {metrics.map((m) => (
          <Button
            key={m}
            type="button"
            variant={metric === m ? 'secondary' : 'outline'}
            className="min-h-11"
            onClick={() => setMetric(m)}
          >
            {t(`leaderboard.metric.${m}`)}
          </Button>
        ))}
        <span className="mx-1 hidden h-6 w-px bg-border md:block" />
        {periods.map((p) => (
          <Button
            key={p}
            type="button"
            variant={period === p ? 'secondary' : 'outline'}
            className="min-h-11"
            onClick={() => setPeriod(p)}
          >
            {t(`leaderboard.period.${p}`)}
          </Button>
        ))}
      </div>

      <section className="mt-4 space-y-2" aria-live="polite">
        <h2 className="flex items-center gap-2 text-base font-semibold">
          <Trophy className="size-4" aria-hidden="true" />
          {t('leaderboard.ranking')}
        </h2>
        {list.isLoading ? (
          <p className="text-sm text-muted-foreground">{t('common.loading')}</p>
        ) : list.isError ? (
          <EmptyState title={t('leaderboard.loadFailed')} />
        ) : (list.data ?? []).length === 0 ? (
          <EmptyState title={t('leaderboard.empty')} />
        ) : (
          <ol className="space-y-2">
            {(list.data ?? []).map((row) => (
              <li key={row.userId}>
                <Link
                  to={`/u/${row.userId}`}
                  className="flex min-h-12 items-center gap-3 rounded-md border border-border bg-card p-3 hover:bg-muted/50"
                >
                  <span className={`num w-8 text-center text-sm font-semibold ${row.rank <= 3 ? 'text-primary' : 'text-muted-foreground'}`}>
                    {row.rank}
                  </span>
                  <span className="min-w-0 flex-1 truncate">
                    {row.nickname || row.username || row.userId}
                  </span>
                  <span className="num text-sm text-muted-foreground">{row.value}</span>
                </Link>
              </li>
            ))}
          </ol>
        )}
      </section>

      <section className="mt-6 space-y-2">
        <h2 className="flex items-center gap-2 text-base font-semibold">
          <Award className="size-4" aria-hidden="true" />
          {t('leaderboard.badges')}
        </h2>
        <div className="grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
          {(badges.data ?? []).map((badge) => (
            <Card key={badge.code}>
              <CardContent className="p-4">
                <div className="flex items-center gap-2 font-medium">
                  <Award className="size-4 text-primary" aria-hidden="true" />
                  {badge.name}
                </div>
                <p className="mt-1 text-sm text-muted-foreground">{badge.description}</p>
              </CardContent>
            </Card>
          ))}
        </div>
      </section>
    </PageContainer>
  )
}
