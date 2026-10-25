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
import { Switch } from '@/framework/ui/switch'
import { Textarea } from '@/framework/ui/textarea'
import { Form, FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/framework/ui/form'
import { useSaveTopic, type Topic, type TopicForm } from './api'

export interface TopicFormDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  editing?: Topic | null
}

interface FormValues {
  title: string
  categoryId: string
  authorId: string
  content: string
  status: string
  isPinned: boolean
  isLocked: boolean
}

const empty: FormValues = {
  title: '',
  categoryId: '',
  authorId: '',
  content: '',
  status: '',
  isPinned: false,
  isLocked: false,
}

function toValues(r: Topic): FormValues {
  return {
    title: r.title,
    categoryId: r.categoryId,
    authorId: r.authorId,
    content: r.content,
    status: r.status,
    isPinned: r.isPinned,
    isLocked: r.isLocked,
  }
}

function toBody(v: FormValues): TopicForm {
  return {
    title: v.title.trim(),
    categoryId: v.categoryId,
    authorId: v.authorId,
    content: v.content,
    status: v.status.trim(),
    isPinned: v.isPinned,
    isLocked: v.isLocked,
  }
}

export function TopicFormDialog({ open, onOpenChange, editing }: TopicFormDialogProps) {
  const { t } = useTranslation()
  const save = useSaveTopic()

  const schema = useMemo(
    () =>
      z.object({
        title: z.string().trim().max(255).min(1, t('topic.validation.titleRequired')),
        categoryId: z.string(),
        authorId: z.string(),
        content: z.string(),
        status: z.string().trim().max(255),
        isPinned: z.boolean(),
        isLocked: z.boolean(),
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

  const formId = 'topic-form'

  return (
    <ResponsiveDialog
      open={open}
      onOpenChange={onOpenChange}
      title={editing ? t('topic.action.edit') : t('topic.action.add')}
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
              name="title"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('topic.field.title')}</FormLabel>
                  <FormControl>
                    <Input {...field} value={field.value as string} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name="categoryId"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('topic.field.categoryId')}</FormLabel>
                  <FormControl>
                    <RemoteSelect url="/categories" labelKey="name" value={field.value as string} onChange={field.onChange} />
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
                  <FormLabel>{t('topic.field.authorId')}</FormLabel>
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
                  <FormLabel>{t('topic.field.content')}</FormLabel>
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
                  <FormLabel>{t('topic.field.status')}</FormLabel>
                  <FormControl>
                    <Input {...field} value={field.value as string} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name="isPinned"
              render={({ field }) => (
                <FormItem className="flex items-center justify-between gap-3">
                  <FormLabel>{t('topic.field.isPinned')}</FormLabel>
                  <FormControl>
                    <Switch checked={field.value as boolean} onCheckedChange={field.onChange} />
                  </FormControl>
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name="isLocked"
              render={({ field }) => (
                <FormItem className="flex items-center justify-between gap-3">
                  <FormLabel>{t('topic.field.isLocked')}</FormLabel>
                  <FormControl>
                    <Switch checked={field.value as boolean} onCheckedChange={field.onChange} />
                  </FormControl>
                </FormItem>
              )}
            />
          </FormGrid>
        </FormLayout>
      </Form>
    </ResponsiveDialog>
  )
}
