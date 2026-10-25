import { useTranslation } from 'react-i18next'
import { PageContainer, PageHeader } from '@/framework/components/PageHeader'
import { useModeration, useOverview, useTop, useTrends } from './api'

function Stat({ label, value }: { label: string; value: number | string }) {
  return (
    <div className="rounded-md border border-border bg-card p-4">
      <div className="text-xs text-muted-foreground">{label}</div>
      <div className="num mt-1 text-2xl font-semibold">{value}</div>
    </div>
  )
}

function TopList({ title, items }: { title: string; items: { name: string; count: number }[] }) {
  const max = Math.max(1, ...items.map((i) => i.count))
  return (
    <div className="rounded-md border border-border bg-card p-4">
      <h3 className="mb-3 text-sm font-medium">{title}</h3>
      <div className="space-y-2">
        {items.length === 0 && <p className="text-sm text-muted-foreground">-</p>}
        {items.map((i) => (
          <div key={i.name + i.count}>
            <div className="flex items-center justify-between gap-2 text-sm">
              <span className="truncate">{i.name || '-'}</span>
              <span className="num text-muted-foreground">{i.count}</span>
            </div>
            <div className="mt-1 h-1.5 rounded bg-muted">
              <div className="h-1.5 rounded bg-primary" style={{ width: `${(i.count / max) * 100}%` }} />
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}

export default function AnalyticsPage() {
  const { t } = useTranslation()
  const overview = useOverview()
  const trends = useTrends(14)
  const topCats = useTop('category')
  const topTags = useTop('tag')
  const moderation = useModeration()

  const o = overview.data

  return (
    <PageContainer>
      <PageHeader title={t('analytics.title')} description={t('analytics.description')} />

      <div className="mt-4 grid grid-cols-2 gap-3 md:grid-cols-5">
        <Stat label={t('analytics.users')} value={o?.users ?? '-'} />
        <Stat label={t('analytics.topics')} value={o?.topics ?? '-'} />
        <Stat label={t('analytics.replies')} value={o?.replies ?? '-'} />
        <Stat label={t('analytics.wikis')} value={o?.wikis ?? '-'} />
        <Stat label={t('analytics.pendingReports')} value={o?.pendingReports ?? '-'} />
      </div>

      <div className="mt-4 grid gap-4 lg:grid-cols-2">
        <div className="rounded-md border border-border bg-card p-4">
          <h3 className="mb-3 text-sm font-medium">{t('analytics.trends')}</h3>
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead>
                <tr className="text-start text-xs text-muted-foreground">
                  <th className="py-1 text-start font-normal">{t('analytics.day')}</th>
                  <th className="py-1 text-end font-normal">{t('analytics.topics')}</th>
                  <th className="py-1 text-end font-normal">{t('analytics.replies')}</th>
                  <th className="py-1 text-end font-normal">{t('analytics.reports')}</th>
                </tr>
              </thead>
              <tbody>
                {(trends.data ?? []).map((d) => (
                  <tr key={d.day} className="border-t border-border">
                    <td className="num py-1.5">{d.day}</td>
                    <td className="num py-1.5 text-end">{d.topics}</td>
                    <td className="num py-1.5 text-end">{d.replies}</td>
                    <td className="num py-1.5 text-end">{d.reports}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>

        <div className="space-y-4">
          <TopList title={t('analytics.topCategories')} items={topCats.data ?? []} />
          <TopList title={t('analytics.topTags')} items={topTags.data ?? []} />
        </div>
      </div>

      <div className="mt-4 grid grid-cols-2 gap-3 md:grid-cols-4">
        <Stat label={t('analytics.modPending')} value={moderation.data?.pending ?? '-'} />
        <Stat label={t('analytics.modResolved')} value={moderation.data?.resolved ?? '-'} />
        <Stat label={t('analytics.modRejected')} value={moderation.data?.rejected ?? '-'} />
        <Stat label={t('analytics.modActions')} value={moderation.data?.actionsTaken ?? '-'} />
      </div>
    </PageContainer>
  )
}
