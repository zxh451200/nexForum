import { useEffect, useMemo } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { RemoteSelect } from '@/framework/components/RemoteSelect'
import { ResponsiveDialog } from '@/framework/components/ResponsiveDialog'
import { FormGrid, FormLayout } from '@/framework/components/FormLayout'
import { Button } from '@/framework/ui/button'
import { Input } from '@/framework/ui/input'
import { Textarea } from '@/framework/ui/textarea'
import { Form, FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/framework/ui/form'
import { useSaveReport, type Report, type ReportForm } from './api'

export interface ReportFormDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  editing?: Report | null
}

interface FormValues {
  targetType: string
  targetId: string
  reasonCode: string
  reasonText: string
  status: string
  reporterId: string
  resolvedBy: string
  resolution: string
}

const empty: FormValues = {
  targetType: '',
  targetId: '',
  reasonCode: '',
  reasonText: '',
  status: '',
  reporterId: '',
  resolvedBy: '',
  resolution: '',
}

function toValues(r: Report): FormValues {
  return {
    targetType: r.targetType,
    targetId: String(r.targetId),
    reasonCode: r.reasonCode,
    reasonText: r.reasonText,
    status: r.status,
    reporterId: r.reporterId,
    resolvedBy: r.resolvedBy,
    resolution: r.resolution,
  }
}

function toBody(v: FormValues): ReportForm {
  return {
    targetType: v.targetType.trim(),
    targetId: Math.trunc(Number(v.targetId) || 0),
    reasonCode: v.reasonCode.trim(),
    reasonText: v.reasonText,
    status: v.status.trim(),
    reporterId: v.reporterId,
    resolvedBy: v.resolvedBy,
    resolution: v.resolution,
  }
}

export function ReportFormDialog({ open, onOpenChange, editing }: ReportFormDialogProps) {
  const { t } = useTranslation()
  const save = useSaveReport()

  const schema = useMemo(
    () =>
      z.object({
        targetType: z.string().trim().max(255).min(1, t('report.validation.targetTypeRequired')),
        targetId: z.string().regex(/^-?\d*$/),
        reasonCode: z.string().trim().max(255),
        reasonText: z.string(),
        status: z.string().trim().max(255),
        reporterId: z.string(),
        resolvedBy: z.string(),
        resolution: z.string(),
      }),
    [t],
  )

  const form = useForm<FormValues>({ resolver: zodResolver(schema) as never, defaultValues: empty })

  useEffect(() => {
    if (open) form.reset(editing ? toValues(editing) : empty)
  }, [open, editing, form])

  const onSubmit = form.handleSubmit(async (v) => {
    try {
      await save.mutateAsync({ id: editing?.id, data: toBody(v) })
      toast.success(t('common.operateSuccess'))
      onOpenChange(false)
    } catch (e) {
      toast.error(e instanceof Error ? e.message : t('common.operateFailed'))
    }
  })

  const formId = 'report-form'

  return (
    <ResponsiveDialog
      open={open}
      onOpenChange={onOpenChange}
      title={editing ? t('report.action.edit') : t('report.action.add')}
      footer={
        <>
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
            {t('common.cancel')}
          </Button>
          <Button type="submit" form={formId} disabled={save.isPending}>
            {t('common.save')}
          </Button>
        </>
      }
    >
      <Form {...form}>
        <FormLayout id={formId} onSubmit={onSubmit} showRequiredHint>
          <FormGrid cols={1}>
            <FormField
              control={form.control}
              name="targetType"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('report.field.targetType')}</FormLabel>
                  <FormControl>
                    <Input {...field} value={field.value as string} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name="targetId"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('report.field.targetId')}</FormLabel>
                  <FormControl>
                    <Input {...field} value={field.value as string} type="number" inputMode="numeric" step={1} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name="reasonCode"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('report.field.reasonCode')}</FormLabel>
                  <FormControl>
                    <Input {...field} value={field.value as string} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name="reasonText"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('report.field.reasonText')}</FormLabel>
                  <FormControl>
                    <Textarea rows={3} {...field} value={field.value as string} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name="status"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('report.field.status')}</FormLabel>
                  <FormControl>
                    <Input {...field} value={field.value as string} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name="reporterId"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('report.field.reporterId')}</FormLabel>
                  <FormControl>
                    <RemoteSelect url="/users" labelKey="nickname" value={field.value as string} onChange={field.onChange} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name="resolvedBy"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('report.field.resolvedBy')}</FormLabel>
                  <FormControl>
                    <RemoteSelect url="/users" labelKey="nickname" value={field.value as string} onChange={field.onChange} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name="resolution"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('report.field.resolution')}</FormLabel>
                  <FormControl>
                    <Textarea rows={3} {...field} value={field.value as string} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
          </FormGrid>
        </FormLayout>
      </Form>
    </ResponsiveDialog>
  )
}
