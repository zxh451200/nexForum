import { useState } from 'react'
import { CheckCircle2, CircleAlert, Scale, ShieldAlert, XCircle } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { Can } from '@/framework/auth/Can'
import { DataTable, type Column } from '@/framework/components/DataTable'
import { EmptyState } from '@/framework/components/EmptyState'
import { FormLayout } from '@/framework/components/FormLayout'
import { PageContainer, PageHeader } from '@/framework/components/PageHeader'
import { ResponsiveDialog } from '@/framework/components/ResponsiveDialog'
import { Alert, AlertDescription } from '@/framework/ui/alert'
import { Badge } from '@/framework/ui/badge'
import { Button } from '@/framework/ui/button'
import { Card, CardContent } from '@/framework/ui/card'
import { Label } from '@/framework/ui/label'
import { Skeleton } from '@/framework/ui/skeleton'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/framework/ui/tabs'
import { Textarea } from '@/framework/ui/textarea'
import {
  errorMessage,
  errorStatus,
  useAdminAppeals,
  useAppealCandidates,
  useDecideAppeal,
  useMyAppeals,
  useSubmitAppeal,
  type AdminAppeal,
  type AppealCandidate,
  type AppealDecision,
  type AppealStatus,
  type MyAppeal,
} from './api'
import { activeTimeZone } from '@/lib/timezone'

type TabValue = 'mine' | 'manage'

function formatDateTime(locale: string, value?: string): string {
  if (!value) return '-'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '-'
  return new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'short', timeZone: activeTimeZone() }).format(date)
}

function statusVariant(status: AppealStatus): 'warning' | 'success' | 'destructive' {
  if (status === 'accepted') return 'success'
  if (status === 'rejected') return 'destructive'
  return 'warning'
}

function StatusBadge({ status }: { status: AppealStatus }) {
  const { t } = useTranslation()
  return <Badge variant={statusVariant(status)}>{t(`appeal.status.${status}`)}</Badge>
}

function useTargetLabel() {
  const { t } = useTranslation()
  return (type: string) => {
    if (type === 'topic') return t('appeal.targetType.topic')
    if (type === 'reply') return t('appeal.targetType.reply')
    return type || '-'
  }
}

function useActionLabel() {
  const { t } = useTranslation()
  return (action: string) => {
    if (action === 'hide') return t('appeal.action.hide')
    if (action === 'delete') return t('appeal.action.delete')
    if (action === 'none') return t('appeal.action.none')
    return action || '-'
  }
}

function CandidateSkeleton() {
  const { t } = useTranslation()
  return (
    <div className="space-y-3" role="status" aria-busy="true">
      <span className="sr-only">{t('common.loading')}</span>
      {Array.from({ length: 3 }, (_, i) => (
        <div key={i} className="space-y-3 rounded-xl border border-border bg-card p-4">
          <Skeleton className="h-5 w-2/3" />
          <Skeleton className="h-4 w-1/2" />
          <Skeleton className="h-3 w-36" />
        </div>
      ))}
    </div>
  )
}

function RetryState({
  title,
  description,
  onRetry,
}: {
  title: string
  description: string
  onRetry: () => void
}) {
  const { t } = useTranslation()
  return (
    <EmptyState
      icon={<CircleAlert className="size-6" aria-hidden="true" />}
      title={title}
      description={description}
      action={
        <Button type="button" variant="outline" className="min-h-11" onClick={onRetry}>
          {t('common.refresh')}
        </Button>
      }
    />
  )
}

function CandidateCard({ item, onAppeal }: { item: AppealCandidate; onAppeal: (item: AppealCandidate) => void }) {
  const { t, i18n } = useTranslation()
  const targetLabel = useTargetLabel()
  const actionLabel = useActionLabel()
  const decidedAt = formatDateTime(i18n.language, item.decidedAt)

  return (
    <Card>
      <CardContent className="flex flex-col gap-3 p-4">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div className="min-w-0 flex-1 space-y-2">
            <div className="flex flex-wrap items-center gap-2">
              <Badge variant="secondary">{targetLabel(item.targetType)}</Badge>
              <Badge variant="destructive">{actionLabel(item.actionTaken)}</Badge>
              {item.appealStatus ? <StatusBadge status={item.appealStatus} /> : null}
            </div>
            <h3 className="line-clamp-2 break-words text-base font-medium text-foreground" dir="auto">
              {item.title || item.targetId}
            </h3>
            {item.resolution ? (
              <p className="text-sm text-muted-foreground" dir="auto">
                {t('appeal.candidate.resolution')}: {item.resolution}
              </p>
            ) : null}
            <p className="num text-xs text-muted-foreground">
              {t('appeal.candidate.decidedAt', { time: decidedAt })}
            </p>
          </div>
          {item.appealStatus ? (
            <span className="shrink-0 text-xs text-muted-foreground">{t('appeal.candidate.submitted')}</span>
          ) : (
            <Button type="button" className="min-h-11 shrink-0" onClick={() => onAppeal(item)}>
              {t('appeal.candidate.appeal')}
            </Button>
          )}
        </div>
      </CardContent>
    </Card>
  )
}

export default function AppealsPage() {
  const { t, i18n } = useTranslation()
  const [tab, setTab] = useState<TabValue>('mine')

  const [minePage, setMinePage] = useState(1)
  const [minePageSize, setMinePageSize] = useState(10)
  const candidates = useAppealCandidates()
  const mine = useMyAppeals({ page: minePage, pageSize: minePageSize })
  const submit = useSubmitAppeal()

  const [appealTarget, setAppealTarget] = useState<AppealCandidate | null>(null)
  const [reason, setReason] = useState('')
  const [reasonError, setReasonError] = useState('')
  const reasonCount = Array.from(reason.trim()).length

  const openAppeal = (item: AppealCandidate) => {
    setAppealTarget(item)
    setReason('')
    setReasonError('')
  }

  const resetAppeal = () => {
    setAppealTarget(null)
    setReason('')
    setReasonError('')
  }

  const closeAppeal = () => {
    if (!submit.isPending) resetAppeal()
  }

  const onAppeal = async () => {
    const value = reason.trim()
    const count = Array.from(value).length
    if (count < 10) {
      setReasonError(t('appeal.form.reasonMin'))
      return
    }
    if (count > 2000) {
      setReasonError(t('appeal.form.reasonMax'))
      return
    }
    if (!appealTarget) return
    try {
      await submit.mutateAsync({ reportId: appealTarget.reportId, reason: value })
      toast.success(t('appeal.toast.submitSuccess'))
      resetAppeal()
    } catch (error) {
      toast.error(errorMessage(error, t('appeal.toast.submitFailed')))
    }
  }

  const mineColumns: Column<MyAppeal>[] = [
    {
      key: 'targetTitle',
      title: t('appeal.field.target'),
      mobile: 'title',
      render: (row) => (
        <span className="line-clamp-2 break-words" dir="auto">
          {row.targetTitle || row.targetId || '-'}
        </span>
      ),
    },
    {
      key: 'status',
      title: t('appeal.field.status'),
      mobile: 'sub',
      render: (row) => <StatusBadge status={row.status} />,
    },
    {
      key: 'reason',
      title: t('appeal.field.reason'),
      render: (row) => <span className="line-clamp-2 max-w-sm break-words">{row.reason}</span>,
    },
    {
      key: 'resolution',
      title: t('appeal.field.resolution'),
      render: (row) => <span className="line-clamp-2 max-w-sm break-words">{row.resolution || '-'}</span>,
    },
    {
      key: 'reportId',
      title: t('appeal.field.report'),
      mobile: 'hidden',
      render: (row) => <span className="num text-muted-foreground">{row.reportId}</span>,
    },
    {
      key: 'createdAt',
      title: t('appeal.field.createdAt'),
      align: 'end',
      render: (row) => (
        <span className="num text-muted-foreground">{formatDateTime(i18n.language, row.createdAt)}</span>
      ),
    },
  ]

  const candidatesError = candidates.isError
  const candidatesForbidden = errorStatus(candidates.error) === 403

  return (
    <PageContainer>
      <PageHeader title={t('appeal.menu')} description={t('appeal.description')} />

      <Tabs value={tab} onValueChange={(value) => setTab(value === 'manage' ? 'manage' : 'mine')}>
        <TabsList className="w-full md:w-auto" aria-label={t('appeal.menu')}>
          <TabsTrigger value="mine" className="min-h-11 flex-1 md:flex-none">
            {t('appeal.tabs.mine')}
          </TabsTrigger>
          <Can perm="report:edit">
            <TabsTrigger value="manage" className="min-h-11 flex-1 md:flex-none">
              {t('appeal.tabs.manage')}
            </TabsTrigger>
          </Can>
        </TabsList>

        <TabsContent value="mine" className="space-y-6">
          <section className="space-y-3" aria-labelledby="appeal-candidates-title">
            <div>
              <h2 id="appeal-candidates-title" className="text-base font-semibold text-foreground">
                {t('appeal.candidate.title')}
              </h2>
              <p className="mt-1 text-sm text-muted-foreground">{t('appeal.candidate.description')}</p>
            </div>

            {candidates.isLoading ? <CandidateSkeleton /> : null}

            {!candidates.isLoading && candidatesError ? (
              <RetryState
                title={candidatesForbidden ? t('appeal.forbidden') : t('appeal.loadFailed')}
                description={candidatesForbidden ? t('appeal.forbiddenDesc') : t('appeal.loadFailedDesc')}
                onRetry={() => void candidates.refetch()}
              />
            ) : null}

            {!candidates.isLoading && !candidatesError && (candidates.data ?? []).length === 0 ? (
              <EmptyState
                icon={<Scale className="size-6" aria-hidden="true" />}
                title={t('appeal.candidate.empty')}
                description={t('appeal.candidate.emptyDesc')}
              />
            ) : null}

            {!candidatesError && (candidates.data ?? []).length > 0 ? (
              <div className="space-y-3" aria-busy={candidates.isFetching}>
                {(candidates.data ?? []).map((item) => (
                  <CandidateCard key={item.reportId} item={item} onAppeal={openAppeal} />
                ))}
              </div>
            ) : null}
          </section>

          <section className="space-y-3" aria-labelledby="appeal-mine-title">
            <div>
              <h2 id="appeal-mine-title" className="text-base font-semibold text-foreground">
                {t('appeal.mine.title')}
              </h2>
              <p className="mt-1 text-sm text-muted-foreground">{t('appeal.mine.description')}</p>
            </div>

            {mine.isError ? (
              <RetryState
                title={errorStatus(mine.error) === 403 ? t('appeal.forbidden') : t('appeal.loadFailed')}
                description={
                  errorStatus(mine.error) === 403 ? t('appeal.forbiddenDesc') : t('appeal.loadFailedDesc')
                }
                onRetry={() => void mine.refetch()}
              />
            ) : (
              <DataTable
                columns={mineColumns}
                data={mine.data?.list ?? []}
                rowKey="id"
                loading={mine.isLoading}
                columnSettingsKey="appeal-mine"
                pagination={{
                  page: minePage,
                  pageSize: minePageSize,
                  total: mine.data?.total ?? 0,
                  onChange: (page, pageSize) => {
                    setMinePage(page)
                    setMinePageSize(pageSize)
                  },
                }}
                emptyText={t('appeal.mine.empty')}
              />
            )}
          </section>
        </TabsContent>

        <Can perm="report:edit">
          <TabsContent value="manage">
            <ManagePanel />
          </TabsContent>
        </Can>
      </Tabs>

      <ResponsiveDialog
        open={!!appealTarget}
        onOpenChange={(open) => {
          if (!open) closeAppeal()
        }}
        title={t('appeal.form.appealTitle')}
        description={appealTarget?.title || appealTarget?.targetId}
        footer={
          <>
            <Button type="button" variant="outline" onClick={closeAppeal} disabled={submit.isPending}>
              {t('common.cancel')}
            </Button>
            <Button type="submit" form="appeal-submit-form" disabled={submit.isPending}>
              {submit.isPending ? t('common.loading') : t('appeal.form.submit')}
            </Button>
          </>
        }
      >
        <FormLayout
          id="appeal-submit-form"
          onSubmit={(event) => {
            event.preventDefault()
            void onAppeal()
          }}
        >
          <div className="space-y-2">
            <Label htmlFor="appeal-reason">{t('appeal.form.reason')}</Label>
            <Textarea
              id="appeal-reason"
              value={reason}
              rows={6}
              maxLength={2000}
              placeholder={t('appeal.form.reasonPlaceholder')}
              aria-invalid={!!reasonError}
              aria-describedby="appeal-reason-help"
              onChange={(event) => {
                setReason(event.target.value)
                if (reasonError) setReasonError('')
              }}
            />
            <div id="appeal-reason-help" className="flex flex-wrap justify-between gap-2 text-xs">
              <span className={reasonError ? 'text-destructive' : 'text-muted-foreground'}>
                {reasonError || t('appeal.form.reasonHint')}
              </span>
              <span className="num text-muted-foreground">{reasonCount}/2000</span>
            </div>
          </div>
        </FormLayout>
      </ResponsiveDialog>
    </PageContainer>
  )
}

function ManagePanel() {
  const { t, i18n } = useTranslation()
  const targetLabel = useTargetLabel()
  const actionLabel = useActionLabel()
  const [status, setStatus] = useState<AppealStatus>('pending')
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(10)
  const list = useAdminAppeals({ status, page, pageSize })
  const decide = useDecideAppeal()

  const [decisionTarget, setDecisionTarget] = useState<{ appeal: AdminAppeal; decision: AppealDecision } | null>(
    null,
  )
  const [resolution, setResolution] = useState('')
  const [resolutionError, setResolutionError] = useState('')
  const resolutionCount = Array.from(resolution.trim()).length

  const openDecision = (appeal: AdminAppeal, decision: AppealDecision) => {
    setDecisionTarget({ appeal, decision })
    setResolution('')
    setResolutionError('')
  }

  const resetDecision = () => {
    setDecisionTarget(null)
    setResolution('')
    setResolutionError('')
  }

  const closeDecision = () => {
    if (!decide.isPending) resetDecision()
  }

  const onDecide = async () => {
    if (!decisionTarget) return
    const value = resolution.trim()
    if (Array.from(value).length > 2000) {
      setResolutionError(t('appeal.form.resolutionMax'))
      return
    }
    try {
      await decide.mutateAsync({
        id: decisionTarget.appeal.id,
        decision: decisionTarget.decision,
        resolution: value,
      })
      toast.success(t('appeal.toast.decideSuccess'))
      resetDecision()
    } catch (error) {
      toast.error(errorMessage(error, t('appeal.toast.decideFailed')))
    }
  }

  const statuses: AppealStatus[] = ['pending', 'accepted', 'rejected']

  const columns: Column<AdminAppeal>[] = [
    {
      key: 'targetTitle',
      title: t('appeal.field.target'),
      mobile: 'title',
      render: (row) => (
        <div className="space-y-1">
          <div className="line-clamp-2 break-words font-medium" dir="auto">
            {row.targetTitle || row.targetId || '-'}
          </div>
          <div className="text-xs text-muted-foreground">
            {targetLabel(row.targetType)} · {actionLabel(row.actionTaken)}
          </div>
        </div>
      ),
    },
    {
      key: 'reason',
      title: t('appeal.field.reason'),
      mobile: 'sub',
      render: (row) => <span className="line-clamp-2 max-w-sm break-words">{row.reason}</span>,
    },
    {
      key: 'status',
      title: t('appeal.field.status'),
      render: (row) => <StatusBadge status={row.status} />,
    },
    {
      key: 'reporterId',
      title: t('appeal.field.reporter'),
      render: (row) => <span className="num text-muted-foreground">{row.reporterId || '-'}</span>,
    },
    {
      key: 'targetAuthorId',
      title: t('appeal.field.targetAuthor'),
      render: (row) => <span className="num text-muted-foreground">{row.targetAuthorId || '-'}</span>,
    },
    {
      key: 'createdAt',
      title: t('appeal.field.createdAt'),
      align: 'end',
      render: (row) => (
        <span className="num text-muted-foreground">{formatDateTime(i18n.language, row.createdAt)}</span>
      ),
    },
  ]

  const current = decisionTarget?.appeal
  const isAccept = decisionTarget?.decision === 'accept'

  return (
    <div className="space-y-3">
      <div className="flex flex-wrap items-center gap-2" role="group" aria-label={t('appeal.manage.filterLabel')}>
        {statuses.map((value) => (
          <Button
            key={value}
            type="button"
            size="sm"
            variant={status === value ? 'default' : 'outline'}
            className="min-h-11"
            aria-pressed={status === value}
            onClick={() => {
              setStatus(value)
              setPage(1)
            }}
          >
            {t(`appeal.status.${value}`)}
          </Button>
        ))}
      </div>

      {list.isError ? (
        <RetryState
          title={errorStatus(list.error) === 403 ? t('appeal.forbidden') : t('appeal.loadFailed')}
          description={errorStatus(list.error) === 403 ? t('appeal.forbiddenDesc') : t('appeal.loadFailedDesc')}
          onRetry={() => void list.refetch()}
        />
      ) : (
        <DataTable
          columns={columns}
          data={list.data?.list ?? []}
          rowKey="id"
          loading={list.isLoading}
          columnSettingsKey="appeal-admin"
          pagination={{
            page,
            pageSize,
            total: list.data?.total ?? 0,
            onChange: (nextPage, nextPageSize) => {
              setPage(nextPage)
              setPageSize(nextPageSize)
            },
          }}
          emptyText={t('appeal.manage.empty')}
          rowActions={(row) =>
            row.status === 'pending' ? (
              <div className="flex flex-wrap items-center justify-end gap-1">
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  className="min-h-11"
                  onClick={() => openDecision(row, 'accept')}
                >
                  <CheckCircle2 aria-hidden="true" />
                  {t('appeal.manage.accept')}
                </Button>
                <Button
                  type="button"
                  size="sm"
                  variant="destructive"
                  className="min-h-11"
                  onClick={() => openDecision(row, 'reject')}
                >
                  <XCircle aria-hidden="true" />
                  {t('appeal.manage.reject')}
                </Button>
              </div>
            ) : (
              <span className="line-clamp-2 max-w-48 text-xs text-muted-foreground">
                {row.resolution || '-'}
              </span>
            )
          }
        />
      )}

      <ResponsiveDialog
        open={!!decisionTarget}
        onOpenChange={(open) => {
          if (!open) closeDecision()
        }}
        title={isAccept ? t('appeal.form.acceptTitle') : t('appeal.form.rejectTitle')}
        description={current?.targetTitle || current?.targetId}
        footer={
          <>
            <Button type="button" variant="outline" onClick={closeDecision} disabled={decide.isPending}>
              {t('common.cancel')}
            </Button>
            <Button
              type="submit"
              form="appeal-decide-form"
              variant={isAccept ? 'default' : 'destructive'}
              disabled={decide.isPending}
            >
              {decide.isPending ? t('common.loading') : t('appeal.form.decideSubmit')}
            </Button>
          </>
        }
      >
        <FormLayout
          id="appeal-decide-form"
          onSubmit={(event) => {
            event.preventDefault()
            void onDecide()
          }}
        >
          <Alert variant={isAccept ? 'success' : 'warning'}>
            <ShieldAlert aria-hidden="true" />
            <AlertDescription>
              {isAccept ? t('appeal.form.acceptDesc') : t('appeal.form.rejectDesc')}
            </AlertDescription>
          </Alert>
          <div className="space-y-2">
            <Label htmlFor="appeal-resolution">{t('appeal.form.resolution')}</Label>
            <Textarea
              id="appeal-resolution"
              value={resolution}
              rows={5}
              maxLength={2000}
              placeholder={t('appeal.form.resolutionPlaceholder')}
              aria-invalid={!!resolutionError}
              aria-describedby="appeal-resolution-help"
              onChange={(event) => {
                setResolution(event.target.value)
                if (resolutionError) setResolutionError('')
              }}
            />
            <div id="appeal-resolution-help" className="flex flex-wrap justify-between gap-2 text-xs">
              <span className={resolutionError ? 'text-destructive' : 'text-muted-foreground'}>
                {resolutionError || t('appeal.form.resolutionHint')}
              </span>
              <span className="num text-muted-foreground">{resolutionCount}/2000</span>
            </div>
          </div>
        </FormLayout>
      </ResponsiveDialog>
    </div>
  )
}
