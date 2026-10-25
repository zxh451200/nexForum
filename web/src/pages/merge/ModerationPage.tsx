import { useMemo, useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { useTranslation } from 'react-i18next'
import type { UseQueryResult } from '@tanstack/react-query'
import { CheckCircle2, Combine, ShieldAlert } from 'lucide-react'
import { toast } from 'sonner'
import { useAuth } from '@/framework/auth/useAuth'
import { useConfirm } from '@/framework/components/ConfirmDialog'
import { FormGrid, FormLayout } from '@/framework/components/FormLayout'
import { PageContainer, PageHeader } from '@/framework/components/PageHeader'
import { RemoteSelect } from '@/framework/components/RemoteSelect'
import { Alert, AlertDescription, AlertTitle } from '@/framework/ui/alert'
import { Badge } from '@/framework/ui/badge'
import { Button } from '@/framework/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/framework/ui/card'
import { Form, FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/framework/ui/form'
import { errorStatus, fetchTopic, useMergeTopics, useTopicSummary, type MergeResult, type TopicSummary } from './api'

interface FormValues {
  sourceId: string
  targetId: string
}

const empty: FormValues = { sourceId: '', targetId: '' }

function statusVariant(status: string): 'success' | 'destructive' | 'warning' | 'secondary' {
  if (status === 'published') return 'success'
  if (status === 'deleted') return 'destructive'
  if (status === 'merged') return 'warning'
  return 'secondary'
}

/** 读取主题；404 换成“源/目标不存在”的页面文案，其他错误原样抛出。 */
async function loadTopic(id: string, missingMessage: string): Promise<TopicSummary> {
  try {
    return await fetchTopic(id)
  } catch (e) {
    if (errorStatus(e) === 404) throw new Error(missingMessage)
    throw e
  }
}

function TopicHint({ query, missingText }: { query: UseQueryResult<TopicSummary>; missingText: string }) {
  const { t } = useTranslation()
  if (query.isLoading) {
    return <p className="mt-1.5 text-xs text-muted-foreground">{t('common.loading')}</p>
  }
  if (query.isError) {
    const missing = errorStatus(query.error) === 404
    return <p className="mt-1.5 text-xs text-destructive">{missing ? missingText : t('merge.preview.failed')}</p>
  }
  if (!query.data) return null
  return (
    <div className="mt-1.5 flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
      <Badge variant={statusVariant(query.data.status)}>{query.data.status || '-'}</Badge>
      {typeof query.data.replyCount === 'number' ? (
        <span className="num">{t('merge.preview.replies', { count: query.data.replyCount })}</span>
      ) : null}
    </div>
  )
}

export default function ModerationPage() {
  const { t } = useTranslation()
  const confirm = useConfirm()
  // 框架 auth store 只暴露 perms；超管的权限码固定为 "*"（见 core/auth）。
  const isSuper = useAuth((s) => s.perms.includes('*'))
  const merge = useMergeTopics()
  const [result, setResult] = useState<MergeResult | null>(null)

  const schema = useMemo(
    () =>
      z
        .object({
          sourceId: z.string().min(1, t('merge.validation.required')),
          targetId: z.string().min(1, t('merge.validation.required')),
        })
        .refine((v) => v.sourceId !== v.targetId, {
          message: t('merge.validation.self'),
          path: ['targetId'],
        }),
    [t],
  )

  const form = useForm<FormValues>({ resolver: zodResolver(schema) as never, defaultValues: empty })
  const sourceId = form.watch('sourceId')
  const targetId = form.watch('targetId')
  const source = useTopicSummary(isSuper ? sourceId || undefined : undefined)
  const target = useTopicSummary(isSuper ? targetId || undefined : undefined)

  const onSubmit = form.handleSubmit(async (values) => {
    setResult(null)
    try {
      // 提交前再读一次最新状态，避免使用列表缓存里的过期状态。
      const src = await loadTopic(values.sourceId, t('merge.validation.sourceMissing'))
      const dst = await loadTopic(values.targetId, t('merge.validation.targetMissing'))
      if (src.status === 'deleted') throw new Error(t('merge.validation.sourceDeleted'))
      if (dst.status === 'deleted') throw new Error(t('merge.validation.targetDeleted'))
      if (dst.status === 'merged') throw new Error(t('merge.validation.targetMerged'))

      const ok = await confirm({
        title: t('merge.confirm.title'),
        description: t('merge.confirm.description', {
          sourceId: values.sourceId,
          targetId: values.targetId,
        }),
        confirmText: t('merge.action.submit'),
        destructive: true,
      })
      if (!ok) return

      const res = await merge.mutateAsync({ sourceId: values.sourceId, targetId: values.targetId })
      setResult(res)
      toast.success(t('merge.result.success'))
      form.reset(empty)
    } catch (e) {
      toast.error(e instanceof Error ? e.message : t('merge.action.failed'))
    }
  })

  const formId = 'topic-merge-form'

  return (
    <PageContainer>
      <PageHeader title={t('merge.title')} description={t('merge.description')} />

      {!isSuper ? (
        <Alert variant="warning">
          <ShieldAlert aria-hidden="true" />
          <AlertTitle>{t('merge.superOnly.title')}</AlertTitle>
          <AlertDescription>{t('merge.superOnly.description')}</AlertDescription>
        </Alert>
      ) : (
        <>
          {result ? (
            <Alert variant="success">
              <CheckCircle2 aria-hidden="true" />
              <AlertTitle>{t('merge.result.title')}</AlertTitle>
              <AlertDescription>
                <p className="num">
                  {t('merge.result.summary', {
                    sourceId: result.sourceId,
                    targetId: result.targetId,
                    movedReplies: result.movedReplies,
                  })}
                </p>
              </AlertDescription>
            </Alert>
          ) : null}

          <div className="grid gap-3 lg:grid-cols-3">
            <Card className="lg:col-span-2">
              <CardHeader>
                <CardTitle>{t('merge.form.title')}</CardTitle>
              </CardHeader>
              <CardContent>
                <Form {...form}>
                  <FormLayout id={formId} onSubmit={onSubmit}>
                    <FormGrid cols={2}>
                      <FormField
                        control={form.control}
                        name="sourceId"
                        render={({ field }) => (
                          <FormItem>
                            <FormLabel>{t('merge.field.sourceId')}</FormLabel>
                            <FormControl>
                              <RemoteSelect
                                url="/topics"
                                labelKey="title"
                                placeholder={t('merge.placeholder.source')}
                                value={field.value as string}
                                onChange={field.onChange}
                              />
                            </FormControl>
                            <TopicHint query={source} missingText={t('merge.validation.sourceMissing')} />
                            <FormMessage />
                          </FormItem>
                        )}
                      />
                      <FormField
                        control={form.control}
                        name="targetId"
                        render={({ field }) => (
                          <FormItem>
                            <FormLabel>{t('merge.field.targetId')}</FormLabel>
                            <FormControl>
                              <RemoteSelect
                                url="/topics"
                                labelKey="title"
                                placeholder={t('merge.placeholder.target')}
                                value={field.value as string}
                                onChange={field.onChange}
                              />
                            </FormControl>
                            <TopicHint query={target} missingText={t('merge.validation.targetMissing')} />
                            <FormMessage />
                          </FormItem>
                        )}
                      />
                    </FormGrid>
                    <div className="flex flex-col gap-2 md:flex-row md:justify-end">
                      <Button type="button" variant="outline" onClick={() => form.reset(empty)}>
                        {t('common.reset')}
                      </Button>
                      <Button type="submit" variant="destructive" disabled={merge.isPending}>
                        <Combine aria-hidden="true" />
                        {merge.isPending ? t('merge.action.pending') : t('merge.action.submit')}
                      </Button>
                    </div>
                  </FormLayout>
                </Form>
              </CardContent>
            </Card>

            <Card>
              <CardHeader>
                <CardTitle>{t('merge.conditions.title')}</CardTitle>
              </CardHeader>
              <CardContent>
                <ul className="list-disc space-y-2 ps-5 text-sm text-muted-foreground">
                  <li>{t('merge.conditions.exists')}</li>
                  <li>{t('merge.conditions.self')}</li>
                  <li>{t('merge.conditions.poll')}</li>
                  <li>{t('merge.conditions.targetMerged')}</li>
                  <li>{t('merge.conditions.super')}</li>
                </ul>
              </CardContent>
            </Card>
          </div>
        </>
      )}
    </PageContainer>
  )
}
