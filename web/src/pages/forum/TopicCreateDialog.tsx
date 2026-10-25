import { useEffect, useMemo, useRef, useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { History, Sparkles } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { FormGrid, FormGridFull, FormLayout } from '@/framework/components/FormLayout'
import { ResponsiveDialog } from '@/framework/components/ResponsiveDialog'
import { TreeSelect } from '@/framework/components/TreeSelect'
import { Button } from '@/framework/ui/button'
import { Form, FormControl, FormField, FormItem, FormLabel, FormMessage } from '@/framework/ui/form'
import { Input } from '@/framework/ui/input'
import { Label } from '@/framework/ui/label'
import { Textarea } from '@/framework/ui/textarea'
import { AttachmentPicker } from './AttachmentPicker'
import {
  errorMessage,
  uploadAttachment,
  useCreateTopic,
  useWriteSuggestion,
  type CategoryNode,
} from './api'

interface TopicCreateDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  categories: CategoryNode[]
  onCreated?: () => void
}

interface FormValues {
  title: string
  categoryId: string
  content: string
}

const empty: FormValues = { title: '', categoryId: '', content: '' }

/** 草稿只存当前账号可恢复的文本字段；附件是 File 对象，无法持久化。 */
const DRAFT_KEY = 'nexforum.forum.topicDraft'
const DRAFT_DEBOUNCE_MS = 500

function readDraft(): FormValues | null {
  try {
    const raw = localStorage.getItem(DRAFT_KEY)
    if (!raw) return null
    const parsed = JSON.parse(raw) as Partial<FormValues> | null
    if (!parsed || typeof parsed !== 'object') return null
    const draft: FormValues = {
      title: typeof parsed.title === 'string' ? parsed.title : '',
      categoryId: typeof parsed.categoryId === 'string' ? parsed.categoryId : '',
      content: typeof parsed.content === 'string' ? parsed.content : '',
    }
    if (!draft.title.trim() && !draft.categoryId && !draft.content.trim()) return null
    return draft
  } catch {
    return null
  }
}

function persistDraft(values: FormValues): boolean {
  const meaningful = !!(values.title.trim() || values.categoryId || values.content.trim())
  try {
    if (meaningful) localStorage.setItem(DRAFT_KEY, JSON.stringify(values))
    else localStorage.removeItem(DRAFT_KEY)
  } catch {
    // 隐私模式 / 配额不足时静默降级，不阻塞发布
  }
  return meaningful
}

function removeStoredDraft() {
  try {
    localStorage.removeItem(DRAFT_KEY)
  } catch {
    // 同上：存储不可用时忽略
  }
}

export function TopicCreateDialog({ open, onOpenChange, categories, onCreated }: TopicCreateDialogProps) {
  const { t, i18n } = useTranslation()
  const create = useCreateTopic()
  const [files, setFiles] = useState<File[]>([])
  const [uploading, setUploading] = useState(false)
  const [uploadProgress, setUploadProgress] = useState<{ done: number; total: number } | null>(null)
  const [restored, setRestored] = useState(false)
  const [hasDraft, setHasDraft] = useState(false)
  const [aiOpen, setAiOpen] = useState(false)
  const [aiDirection, setAiDirection] = useState('')
  const ai = useWriteSuggestion()
  const resetAI = ai.reset
  const saveTimer = useRef<number | undefined>(undefined)
  const submitted = useRef(false)

  const schema = useMemo(
    () =>
      z.object({
        title: z.string().trim().min(1, t('forum.create.titleRequired')).max(255, t('forum.create.titleTooLong')),
        categoryId: z.string().min(1, t('forum.create.categoryRequired')),
        content: z.string().trim().min(1, t('forum.create.contentRequired')),
      }),
    [t],
  )

  const form = useForm<FormValues>({
    resolver: zodResolver(schema) as never,
    defaultValues: empty,
  })

  useEffect(() => {
    if (!open) return
    submitted.current = false
    const draft = readDraft()
    form.reset(draft ?? empty)
    setRestored(!!draft)
    setHasDraft(!!draft)
    setAiOpen(false)
    setAiDirection('')
    resetAI()
    setFiles([])
    setUploading(false)
    setUploadProgress(null)

    const subscription = form.watch((values) => {
      window.clearTimeout(saveTimer.current)
      saveTimer.current = window.setTimeout(() => {
        const next: FormValues = {
          title: values.title ?? '',
          categoryId: values.categoryId ?? '',
          content: values.content ?? '',
        }
        setHasDraft(persistDraft(next))
      }, DRAFT_DEBOUNCE_MS)
    })

    return () => {
      subscription.unsubscribe()
      window.clearTimeout(saveTimer.current)
      // 关闭弹窗时把最后 500ms 内的改动也落盘；提交成功则不再恢复草稿
      if (!submitted.current) persistDraft(form.getValues())
    }
  }, [open, form, resetAI])

  const clearDraft = () => {
    window.clearTimeout(saveTimer.current)
    removeStoredDraft()
    setRestored(false)
    setHasDraft(false)
    setFiles([])
    form.reset(empty)
    toast.success(t('forum.create.draftCleared'))
  }

  const onSubmit = form.handleSubmit(async (values) => {
    try {
      const topic = await create.mutateAsync({
        title: values.title.trim(),
        categoryId: values.categoryId,
        content: values.content.trim(),
        status: 'published',
        contentLang: '',
      })
      // 主题已创建：立即清空草稿，附件上传失败不回滚主题
      submitted.current = true
      window.clearTimeout(saveTimer.current)
      removeStoredDraft()
      setRestored(false)
      setHasDraft(false)
      toast.success(t('forum.create.success'))

      const selected = files
      if (selected.length) {
        setUploading(true)
        let done = 0
        for (const file of selected) {
          try {
            await uploadAttachment(file, { topicId: topic.id })
          } catch (error) {
            toast.error(
              t('forum.attachment.uploadFailed', {
                name: file.name,
                message: errorMessage(error, t('forum.attachment.uploadFailedFallback')),
              }),
            )
          }
          done += 1
          setUploadProgress({ done, total: selected.length })
        }
        setFiles([])
      }

      onOpenChange(false)
      onCreated?.()
    } catch (error) {
      toast.error(errorMessage(error, t('forum.create.failed')))
    } finally {
      setUploading(false)
      setUploadProgress(null)
    }
  })

  const formId = 'forum-topic-create-form'
  const busy = uploading || create.isPending
  const attachmentId = `${formId}-attachments`

  return (
    <ResponsiveDialog
      open={open}
      onOpenChange={onOpenChange}
      title={t('forum.create.title')}
      description={t('forum.create.description')}
      footer={
        <>
          {restored || hasDraft ? (
            <Button
              type="button"
              variant="ghost"
              className="min-h-11 md:me-auto"
              disabled={busy}
              onClick={clearDraft}
            >
              {t('forum.create.clearDraft')}
            </Button>
          ) : null}
          <Button
            type="button"
            variant="outline"
            className="min-h-11"
            onClick={() => onOpenChange(false)}
          >
            {t('common.cancel')}
          </Button>
          <Button type="submit" form={formId} className="min-h-11" disabled={busy}>
            {uploading
              ? t('forum.create.uploadingAttachments', {
                  done: uploadProgress?.done ?? 0,
                  total: uploadProgress?.total ?? files.length,
                })
              : create.isPending
                ? t('forum.create.submitting')
                : t('forum.create.submit')}
          </Button>
        </>
      }
    >
      <Form {...form}>
        <FormLayout id={formId} onSubmit={onSubmit} showRequiredHint>
          {restored ? (
            <p
              className="flex items-start gap-2 rounded-md border border-border bg-muted/40 p-2.5 text-xs text-muted-foreground"
              role="status"
            >
              <History className="mt-0.5 size-4 shrink-0" aria-hidden="true" />
              <span>{t('forum.create.draftRestored')}</span>
            </p>
          ) : null}
          <FormGrid cols={1}>
            <FormField
              control={form.control}
              name="title"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('forum.create.field.title')}</FormLabel>
                  <FormControl>
                    <Input
                      {...field}
                      value={field.value}
                      maxLength={255}
                      placeholder={t('forum.create.titlePlaceholder')}
                    />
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
                  <FormLabel>{t('forum.create.field.category')}</FormLabel>
                  <FormControl>
                    <TreeSelect
                      data={categories}
                      value={field.value}
                      onChange={(v: unknown) => field.onChange(typeof v === 'string' ? v : '')}
                      placeholder={t('forum.create.categoryPlaceholder')}
                      className="[&_button]:min-h-11 [&_button]:min-w-11"
                    />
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
                  <FormLabel>{t('forum.create.field.content')}</FormLabel>
                  <FormControl>
                    <Textarea
                      {...field}
                      value={field.value}
                      rows={6}
                      placeholder={t('forum.create.contentPlaceholder')}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormGridFull>
              <div className="space-y-2 rounded-md border border-dashed border-border p-3">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <p className="text-sm text-muted-foreground">{t('forum.create.aiHint')}</p>
                  <Button
                    type="button"
                    variant="outline"
                    className="min-h-11"
                    aria-expanded={aiOpen}
                    onClick={() => setAiOpen((value) => !value)}
                  >
                    <Sparkles aria-hidden="true" />
                    {t('forum.create.aiTitle')}
                  </Button>
                </div>
                {aiOpen ? (
                  <div className="space-y-2">
                    <Label htmlFor="topic-ai-direction">{t('forum.create.aiDirection')}</Label>
                    <Input
                      id="topic-ai-direction"
                      value={aiDirection}
                      onChange={(event) => setAiDirection(event.target.value)}
                      placeholder={t('forum.create.aiDirectionPlaceholder')}
                      maxLength={500}
                    />
                    <Button
                      type="button"
                      className="min-h-11"
                      disabled={ai.isPending}
                      onClick={() => {
                        const values = form.getValues()
                        ai.mutate(
                          {
                            title: values.title,
                            content: values.content,
                            direction: aiDirection,
                            lang: i18n.language,
                          },
                          {
                            onError: (error) => toast.error(errorMessage(error, t('forum.create.aiFailed'))),
                          },
                        )
                      }}
                    >
                      {ai.isPending ? t('forum.create.aiGenerating') : t('forum.create.aiGenerate')}
                    </Button>
                    {ai.data ? (
                      <div className="space-y-2">
                        <Label>{t('forum.create.aiTitles')}</Label>
                        <div className="flex flex-wrap gap-2">
                          {ai.data.titles.map((title) => (
                            <Button
                              key={title}
                              type="button"
                              variant="secondary"
                              className="min-h-11 max-w-full whitespace-normal text-start"
                              onClick={() => {
                                form.setValue('title', title, { shouldValidate: true, shouldDirty: true })
                                toast.success(t('forum.create.aiApplied'))
                              }}
                            >
                              {title}
                            </Button>
                          ))}
                        </div>
                        <Label>{t('forum.create.aiBody')}</Label>
                        <pre className="max-h-48 overflow-auto whitespace-pre-wrap rounded-md bg-background p-2 text-xs">
                          {ai.data.body}
                        </pre>
                        <Button
                          type="button"
                          variant="outline"
                          className="min-h-11"
                          onClick={() => {
                            if (!ai.data) return
                            form.setValue('content', ai.data.body, { shouldValidate: true, shouldDirty: true })
                            toast.success(t('forum.create.aiApplied'))
                          }}
                        >
                          {t('forum.create.aiApplyBody')}
                        </Button>
                      </div>
                    ) : null}
                  </div>
                ) : null}
              </div>
            </FormGridFull>
            <FormGridFull>
              <div className="space-y-2">
                <Label htmlFor={attachmentId}>{t('forum.create.attachmentsLabel')}</Label>
                <AttachmentPicker
                  id={attachmentId}
                  files={files}
                  onChange={setFiles}
                  disabled={busy}
                />
                {uploading ? (
                  <p className="text-xs text-muted-foreground" role="status">
                    {t('forum.create.uploadingAttachments', {
                      done: uploadProgress?.done ?? 0,
                      total: uploadProgress?.total ?? files.length,
                    })}
                  </p>
                ) : null}
              </div>
            </FormGridFull>
          </FormGrid>
        </FormLayout>
      </Form>
    </ResponsiveDialog>
  )
}
