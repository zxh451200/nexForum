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
import { useSaveReply, type Reply, type ReplyForm } from './api'

export interface ReplyFormDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  editing?: Reply | null
}

interface FormValues {
  topicId: string
  authorId: string
  content: string
  parentId: string
  status: string
}

const empty: FormValues = {
  topicId: '',
  authorId: '',
  content: '',
  parentId: '',
  status: '',
}

function toValues(r: Reply): FormValues {
  return {
    topicId: r.topicId,
    authorId: r.authorId,
    content: r.content,
    parentId: r.parentId,
    status: r.status,
  }
}

function toBody(v: FormValues): ReplyForm {
  return {
    topicId: v.topicId,
    authorId: v.authorId,
    content: v.content,
    parentId: v.parentId,
    status: v.status.trim(),
  }
}

export function ReplyFormDialog({ open, onOpenChange, editing }: ReplyFormDialogProps) {
  const { t } = useTranslation()
  const save = useSaveReply()

  const schema = useMemo(
    () =>
      z.object({
        topicId: z.string(),
        authorId: z.string(),
        content: z.string(),
        parentId: z.string(),
        status: z.string().trim().max(255).min(1, t('reply.validation.statusRequired')),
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

  const formId = 'reply-form'

  return (
    <ResponsiveDialog
      open={open}
      onOpenChange={onOpenChange}
      title={editing ? t('reply.action.edit') : t('reply.action.add')}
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
              name="topicId"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('reply.field.topicId')}</FormLabel>
                  <FormControl>
                    <RemoteSelect url="/topics" labelKey="name" value={field.value as string} onChange={field.onChange} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name="authorId"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('reply.field.authorId')}</FormLabel>
                  <FormControl>
                    <RemoteSelect url="/users" labelKey="nickname" value={field.value as string} onChange={field.onChange} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name="content"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('reply.field.content')}</FormLabel>
                  <FormControl>
                    <Textarea rows={3} {...field} value={field.value as string} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name="parentId"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('reply.field.parentId')}</FormLabel>
                  <FormControl>
                    <RemoteSelect url="/replies" labelKey="name" value={field.value as string} onChange={field.onChange} />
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
                  <FormLabel>{t('reply.field.status')}</FormLabel>
                  <FormControl>
                    <Input {...field} value={field.value as string} />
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
