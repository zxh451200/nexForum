import { useMemo, useState } from 'react'
import { zodResolver } from '@hookform/resolvers/zod'
import { useForm } from 'react-hook-form'
import { z } from 'zod'
import { CircleAlert, Plus, Search, ShieldAlert, ShieldBan, TriangleAlert, UserRound, XCircle } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { Can } from '@/framework/auth/Can'
import { useConfirm } from '@/framework/components/ConfirmDialog'
import { DateTimePicker } from '@/framework/components/DateTimePicker'
import { EmptyState } from '@/framework/components/EmptyState'
import { FormGrid, FormGridFull, FormLayout } from '@/framework/components/FormLayout'
import { PageContainer, PageHeader } from '@/framework/components/PageHeader'
import { Alert, AlertDescription, AlertTitle } from '@/framework/ui/alert'
import { Badge } from '@/framework/ui/badge'
import { Button } from '@/framework/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/framework/ui/card'
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/framework/ui/form'
import { Input } from '@/framework/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/framework/ui/select'
import { Skeleton } from '@/framework/ui/skeleton'
import { Textarea } from '@/framework/ui/textarea'
import {
  errorMessage,
  errorStatus,
  useAddSanction,
  useAddWarning,
  useRevokeSanction,
  useUserSanctions,
  useUserWarnings,
  type SanctionKind,
  type UserSanction,
} from './api'
import { activeTimeZone } from '@/lib/timezone'

interface WarningFormValues {
  reason: string
}

interface SanctionFormValues {
  kind: SanctionKind
  reason: string
  expiresAt?: string
}

const emptyWarning: WarningFormValues = { reason: '' }
const emptySanction: SanctionFormValues = { kind: 'suspend', reason: '', expiresAt: '' }

function formatDateTime(locale: string, value?: string | null): string {
  if (!value) return '-'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '-'
  return new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'short', timeZone: activeTimeZone() }).format(date)
}

function ListSkeleton() {
  return (
    <div className="space-y-2" role="status" aria-busy="true">
      {Array.from({ length: 3 }, (_, i) => (
        <Skeleton key={i} className="h-16 w-full" />
      ))}
    </div>
  )
}

function QueryError({ title, onRetry }: { title: string; onRetry: () => void }) {
  const { t } = useTranslation()
  return (
    <EmptyState
      icon={<CircleAlert className="size-6" aria-hidden="true" />}
      title={title}
      description={t('userAdmin.loadFailedDesc')}
      action={
        <Button type="button" variant="outline" className="min-h-11" onClick={onRetry}>
          {t('userAdmin.retry')}
        </Button>
      }
    />
  )
}

function StatusBadge({ sanction }: { sanction: UserSanction }) {
  const { t } = useTranslation()
  if (sanction.revokedAt) return <Badge variant="secondary">{t('userAdmin.sanction.status.revoked')}</Badge>
  if (sanction.expiresAt && new Date(sanction.expiresAt).getTime() <= Date.now()) {
    return <Badge variant="secondary">{t('userAdmin.sanction.status.expired')}</Badge>
  }
  return <Badge variant="success">{t('userAdmin.sanction.status.active')}</Badge>
}

function UserAdminPanel() {
  const { t, i18n } = useTranslation()
  const confirm = useConfirm()
  const [draftId, setDraftId] = useState('')
  const [userId, setUserId] = useState('')
  const [lookupError, setLookupError] = useState('')

  const warnings = useUserWarnings(userId)
  const sanctions = useUserSanctions(userId)
  const addWarning = useAddWarning(userId)
  const addSanction = useAddSanction(userId)
  const revoke = useRevokeSanction(userId)

  const warningSchema = useMemo(
    () =>
      z.object({
        reason: z
          .string()
          .trim()
          .min(5, t('userAdmin.warning.validation.min'))
          .max(500, t('userAdmin.warning.validation.max')),
      }),
    [t],
  )
  const sanctionSchema = useMemo(
    () =>
      z
        .object({
          kind: z.enum(['suspend', 'ban']),
          reason: z
            .string()
            .trim()
            .min(5, t('userAdmin.sanction.validation.min'))
            .max(500, t('userAdmin.sanction.validation.max')),
          expiresAt: z.string().optional(),
        })
        .superRefine((values, ctx) => {
          if (values.kind !== 'suspend' || !values.expiresAt) return
          const time = new Date(values.expiresAt).getTime()
          if (Number.isNaN(time) || time <= Date.now()) {
            ctx.addIssue({
              code: z.ZodIssueCode.custom,
              path: ['expiresAt'],
              message: t('userAdmin.sanction.validation.expiresFuture'),
            })
          }
        }),
    [t],
  )

  const warningForm = useForm<WarningFormValues>({
    resolver: zodResolver(warningSchema) as never,
    defaultValues: emptyWarning,
  })
  const sanctionForm = useForm<SanctionFormValues>({
    resolver: zodResolver(sanctionSchema) as never,
    defaultValues: emptySanction,
  })

  const kind = sanctionForm.watch('kind')
  const warningReason = warningForm.watch('reason') ?? ''
  const sanctionReason = sanctionForm.watch('reason') ?? ''

  const load = () => {
    const value = draftId.trim()
    if (!value) {
      setLookupError(t('userAdmin.lookup.required'))
      return
    }
    if (!/^\d{1,20}$/.test(value)) {
      setLookupError(t('userAdmin.lookup.invalid'))
      return
    }
    setLookupError('')
    if (value === userId) {
      void warnings.refetch()
      void sanctions.refetch()
    } else {
      setUserId(value)
      warningForm.reset(emptyWarning)
      sanctionForm.reset(emptySanction)
    }
  }

  const onAddWarning = warningForm.handleSubmit(async (values) => {
    try {
      await addWarning.mutateAsync(values.reason)
      toast.success(t('userAdmin.warning.added'))
      warningForm.reset(emptyWarning)
    } catch (error) {
      toast.error(errorMessage(error, t('userAdmin.warning.addFailed')))
    }
  })

  const onAddSanction = sanctionForm.handleSubmit(async (values) => {
    try {
      await addSanction.mutateAsync({
        kind: values.kind,
        reason: values.reason,
        expiresAt: values.kind === 'suspend' && values.expiresAt ? values.expiresAt : undefined,
      })
      toast.success(t('userAdmin.sanction.added'))
      sanctionForm.reset(emptySanction)
    } catch (error) {
      toast.error(errorMessage(error, t('userAdmin.sanction.addFailed')))
    }
  })

  const onRevoke = async (item: UserSanction) => {
    if (
      !(await confirm({
        destructive: true,
        title: t('userAdmin.sanction.revokeTitle'),
        description: t('userAdmin.sanction.revokeConfirm'),
        confirmText: t('userAdmin.sanction.revoke'),
      }))
    ) {
      return
    }
    try {
      await revoke.mutateAsync(item.id)
      toast.success(t('userAdmin.sanction.revoked'))
    } catch (error) {
      toast.error(errorMessage(error, t('userAdmin.sanction.revokeFailed')))
    }
  }

  const warningsNotFound = errorStatus(warnings.error) === 404
  const sanctionsNotFound = errorStatus(sanctions.error) === 404

  return (
    <>
      <Card>
        <CardContent className="pt-4 md:pt-6">
          <FormLayout
            id="user-admin-lookup"
            className="gap-3"
            onSubmit={(event) => {
              event.preventDefault()
              load()
            }}
          >
            <div className="flex flex-col gap-3 md:flex-row md:items-end">
              <div className="min-w-0 flex-1 space-y-2">
                <label htmlFor="user-admin-id" className="text-sm font-medium text-foreground">
                  {t('userAdmin.lookup.label')}
                </label>
                <Input
                  id="user-admin-id"
                  className="num h-11 md:h-9"
                  inputMode="numeric"
                  autoComplete="off"
                  value={draftId}
                  placeholder={t('userAdmin.lookup.placeholder')}
                  aria-invalid={!!lookupError}
                  aria-describedby="user-admin-id-help"
                  onChange={(event) => {
                    setDraftId(event.target.value)
                    if (lookupError) setLookupError('')
                  }}
                />
                <p
                  id="user-admin-id-help"
                  className={lookupError ? 'text-xs text-destructive' : 'text-xs text-muted-foreground'}
                >
                  {lookupError || t('userAdmin.lookup.hint')}
                </p>
              </div>
              <Button type="submit" className="min-h-11">
                <Search aria-hidden="true" />
                {t('userAdmin.lookup.load')}
              </Button>
            </div>
          </FormLayout>
          {userId ? (
            <div className="mt-3 flex flex-wrap items-center gap-2 text-sm">
              <span className="text-muted-foreground">{t('userAdmin.lookup.current')}</span>
              <span className="num rounded-md bg-muted px-2 py-1 font-medium text-foreground">{userId}</span>
            </div>
          ) : null}
        </CardContent>
      </Card>

      {!userId ? (
        <EmptyState
          icon={<UserRound className="size-6" aria-hidden="true" />}
          title={t('userAdmin.lookup.promptTitle')}
          description={t('userAdmin.lookup.promptDesc')}
        />
      ) : (
        <div className="grid gap-3 lg:grid-cols-2">
          <Card>
            <CardHeader className="pb-3">
              <CardTitle className="flex items-center gap-2 text-base">
                <TriangleAlert className="size-4 text-warning" aria-hidden="true" />
                {t('userAdmin.warning.title')}
              </CardTitle>
              <CardDescription>{t('userAdmin.warning.description')}</CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <Form {...warningForm}>
                <FormLayout id="user-warning-form" className="gap-3" onSubmit={onAddWarning}>
                  <FormField
                    control={warningForm.control}
                    name="reason"
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>{t('userAdmin.warning.reason')}</FormLabel>
                        <FormControl>
                          <Textarea
                            {...field}
                            rows={3}
                            maxLength={500}
                            placeholder={t('userAdmin.warning.reasonPlaceholder')}
                          />
                        </FormControl>
                        <div className="flex flex-wrap justify-between gap-2 text-xs text-muted-foreground">
                          <span>{t('userAdmin.warning.reasonHint')}</span>
                          <span className="num">{Array.from(warningReason).length}/500</span>
                        </div>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                  <div className="flex justify-end">
                    <Button type="submit" className="min-h-11" disabled={addWarning.isPending}>
                      <Plus aria-hidden="true" />
                      {addWarning.isPending ? t('common.loading') : t('userAdmin.warning.add')}
                    </Button>
                  </div>
                </FormLayout>
              </Form>

              <div className="border-t border-border pt-3">
                <h3 className="mb-2 text-sm font-semibold text-foreground">{t('userAdmin.warning.records')}</h3>
                {warnings.isLoading ? (
                  <ListSkeleton />
                ) : warnings.isError ? (
                  <QueryError
                    title={
                      warningsNotFound ? t('userAdmin.userNotFound') : t('userAdmin.warning.loadFailed')
                    }
                    onRetry={() => void warnings.refetch()}
                  />
                ) : (warnings.data ?? []).length === 0 ? (
                  <EmptyState
                    icon={<TriangleAlert className="size-6" aria-hidden="true" />}
                    title={t('userAdmin.warning.empty')}
                  />
                ) : (
                  <ul className="space-y-2" aria-busy={warnings.isFetching}>
                    {(warnings.data ?? []).map((item) => (
                      <li key={item.id} className="rounded-md border border-border bg-background p-3">
                        <p className="break-words text-sm text-foreground" dir="auto">
                          {item.reason}
                        </p>
                        <p className="num mt-1 text-xs text-muted-foreground">
                          {formatDateTime(i18n.language, item.createdAt)}
                        </p>
                      </li>
                    ))}
                  </ul>
                )}
              </div>
            </CardContent>
          </Card>

          <Card>
            <CardHeader className="pb-3">
              <CardTitle className="flex items-center gap-2 text-base">
                <ShieldBan className="size-4 text-destructive" aria-hidden="true" />
                {t('userAdmin.sanction.title')}
              </CardTitle>
              <CardDescription>{t('userAdmin.sanction.description')}</CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <Form {...sanctionForm}>
                <FormLayout id="user-sanction-form" className="gap-3" onSubmit={onAddSanction}>
                  <FormGrid cols={2} className="gap-3">
                    <FormField
                      control={sanctionForm.control}
                      name="kind"
                      render={({ field }) => (
                        <FormItem>
                          <FormLabel>{t('userAdmin.sanction.kind.label')}</FormLabel>
                          <Select value={field.value} onValueChange={field.onChange}>
                            <FormControl>
                              <SelectTrigger className="h-11 md:h-9">
                                <SelectValue />
                              </SelectTrigger>
                            </FormControl>
                            <SelectContent>
                              <SelectItem value="suspend">{t('userAdmin.sanction.kind.suspend')}</SelectItem>
                              <SelectItem value="ban">{t('userAdmin.sanction.kind.ban')}</SelectItem>
                            </SelectContent>
                          </Select>
                          <FormMessage />
                        </FormItem>
                      )}
                    />
                    {kind === 'suspend' ? (
                      <FormField
                        control={sanctionForm.control}
                        name="expiresAt"
                        render={({ field }) => (
                          <FormItem>
                            <FormLabel>{t('userAdmin.sanction.expiresAt')}</FormLabel>
                            <FormControl>
                              <DateTimePicker
                                value={field.value}
                                onChange={field.onChange}
                                placeholder={t('userAdmin.sanction.expiresPlaceholder')}
                              />
                            </FormControl>
                            <FormDescription>{t('userAdmin.sanction.expiresHint')}</FormDescription>
                            <FormMessage />
                          </FormItem>
                        )}
                      />
                    ) : null}
                    <FormGridFull>
                      <FormField
                        control={sanctionForm.control}
                        name="reason"
                        render={({ field }) => (
                          <FormItem>
                            <FormLabel>{t('userAdmin.sanction.reason')}</FormLabel>
                            <FormControl>
                              <Textarea
                                {...field}
                                rows={3}
                                maxLength={500}
                                placeholder={t('userAdmin.sanction.reasonPlaceholder')}
                              />
                            </FormControl>
                            <div className="flex flex-wrap justify-between gap-2 text-xs text-muted-foreground">
                              <span>{t('userAdmin.sanction.reasonHint')}</span>
                              <span className="num">{Array.from(sanctionReason).length}/500</span>
                            </div>
                            <FormMessage />
                          </FormItem>
                        )}
                      />
                    </FormGridFull>
                  </FormGrid>
                  <div className="flex justify-end">
                    <Button type="submit" className="min-h-11" disabled={addSanction.isPending}>
                      <Plus aria-hidden="true" />
                      {addSanction.isPending ? t('common.loading') : t('userAdmin.sanction.add')}
                    </Button>
                  </div>
                </FormLayout>
              </Form>

              <div className="border-t border-border pt-3">
                <h3 className="mb-2 text-sm font-semibold text-foreground">{t('userAdmin.sanction.records')}</h3>
                {sanctions.isLoading ? (
                  <ListSkeleton />
                ) : sanctions.isError ? (
                  <QueryError
                    title={
                      sanctionsNotFound ? t('userAdmin.userNotFound') : t('userAdmin.sanction.loadFailed')
                    }
                    onRetry={() => void sanctions.refetch()}
                  />
                ) : (sanctions.data ?? []).length === 0 ? (
                  <EmptyState
                    icon={<ShieldBan className="size-6" aria-hidden="true" />}
                    title={t('userAdmin.sanction.empty')}
                  />
                ) : (
                  <ul className="space-y-2" aria-busy={sanctions.isFetching}>
                    {(sanctions.data ?? []).map((item) => (
                      <li key={item.id} className="rounded-md border border-border bg-background p-3">
                        <div className="flex flex-wrap items-start justify-between gap-2">
                          <div className="min-w-0 flex-1 space-y-1">
                            <div className="flex flex-wrap items-center gap-2">
                              <Badge variant={item.kind === 'ban' ? 'destructive' : 'warning'}>
                                {t(`userAdmin.sanction.kind.${item.kind}`)}
                              </Badge>
                              <StatusBadge sanction={item} />
                            </div>
                            <p className="break-words text-sm text-foreground" dir="auto">
                              {item.reason}
                            </p>
                            <p className="num text-xs text-muted-foreground">
                              {formatDateTime(i18n.language, item.createdAt)}
                            </p>
                            {item.expiresAt ? (
                              <p className="num text-xs text-muted-foreground">
                                {t('userAdmin.sanction.expires', {
                                  time: formatDateTime(i18n.language, item.expiresAt),
                                })}
                              </p>
                            ) : null}
                          </div>
                          {!item.revokedAt ? (
                            <Button
                              type="button"
                              variant="outline"
                              size="sm"
                              className="min-h-11 shrink-0"
                              aria-label={`${t('userAdmin.sanction.revoke')} ${item.id}`}
                              disabled={revoke.isPending && revoke.variables === item.id}
                              onClick={() => void onRevoke(item)}
                            >
                              <XCircle aria-hidden="true" />
                              {t('userAdmin.sanction.revoke')}
                            </Button>
                          ) : null}
                        </div>
                      </li>
                    ))}
                  </ul>
                )}
              </div>
            </CardContent>
          </Card>
        </div>
      )}
    </>
  )
}

function ForbiddenView() {
  const { t } = useTranslation()
  return (
    <PageContainer>
      <PageHeader title={t('userAdmin.menu')} description={t('userAdmin.description')} />
      <EmptyState
        icon={<ShieldAlert className="size-6" aria-hidden="true" />}
        title={t('userAdmin.forbidden')}
        description={t('userAdmin.forbiddenDesc')}
      />
    </PageContainer>
  )
}

export default function UserAdminPage() {
  const { t } = useTranslation()
  return (
    <Can perm="report:edit" fallback={<ForbiddenView />}>
      <PageContainer>
        <PageHeader title={t('userAdmin.menu')} description={t('userAdmin.description')} />
        <Alert variant="warning">
          <ShieldAlert aria-hidden="true" />
          <AlertTitle>{t('userAdmin.notice.title')}</AlertTitle>
          <AlertDescription>{t('userAdmin.notice.description')}</AlertDescription>
        </Alert>
        <UserAdminPanel />
      </PageContainer>
    </Can>
  )
}
