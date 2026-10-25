import { useState, type FormEvent } from 'react'
import {
  Award,
  CheckCircle2,
  CircleAlert,
  Lock,
  MessageSquare,
  Quote,
  RotateCcw,
  Send,
  X,
  XCircle,
} from 'lucide-react'
import { useQueryClient } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { EmptyState } from '@/framework/components/EmptyState'
import { Badge } from '@/framework/ui/badge'
import { Button } from '@/framework/ui/button'
import { Card, CardContent } from '@/framework/ui/card'
import { Label } from '@/framework/ui/label'
import { Skeleton } from '@/framework/ui/skeleton'
import { Textarea } from '@/framework/ui/textarea'
import { AttachmentPicker } from './AttachmentPicker'
import { useBlockedIds } from '../blocks/api'
import {
  acceptAnswer,
  errorMessage,
  errorStatus,
  forumKeys,
  unacceptAnswer,
  uploadAttachment,
  useCreateReply,
  useReplies,
} from './api'
import { formatDateTime } from './format'

export interface ReplySectionProps {
  topicId: string
  locked: boolean
  /** 主题作者 id：父页面据此计算 canAccept（作者本人或超管可设最佳答案）。 */
  topicAuthorId?: string
  /** 当前最佳答案的回复 id。 */
  acceptedReplyId?: string
  /** 外部计算：当前用户是主题作者或超管。 */
  canAccept?: boolean
}

interface PendingRetry {
  replyId: string
  files: File[]
}

function RepliesSkeleton() {
  const { t } = useTranslation()
  return (
    <div className="space-y-2" role="status" aria-busy="true">
      <span className="sr-only">{t('common.loading')}</span>
      {Array.from({ length: 2 }, (_, i) => (
        <div key={i} className="space-y-2 rounded-md border border-border bg-card p-4">
          <Skeleton className="h-3 w-32" />
          <Skeleton className="h-4 w-full" />
          <Skeleton className="h-4 w-2/3" />
        </div>
      ))}
    </div>
  )
}

export function ReplySection({
  topicId,
  locked,
  acceptedReplyId,
  canAccept,
}: ReplySectionProps) {
  const { t, i18n } = useTranslation()
  const qc = useQueryClient()
  const replies = useReplies(topicId)
  const blockedIds = useBlockedIds()
  const create = useCreateReply()
  const [content, setContent] = useState('')
  const [quoting, setQuoting] = useState<{ id: string; authorId: string; content: string } | null>(null)
  const [files, setFiles] = useState<File[]>([])
  const [uploading, setUploading] = useState(false)
  const [retry, setRetry] = useState<PendingRetry | null>(null)
  const [acceptingId, setAcceptingId] = useState<string | null>(null)

  const list = (replies.data?.list ?? []).filter((reply) => !blockedIds.has(reply.authorId))
  const total = list.length
  const busy = create.isPending || uploading

  const uploadFiles = async (replyId: string, selected: File[]) => {
    const failed: File[] = []
    for (const file of selected) {
      try {
        await uploadAttachment(file, { replyId })
      } catch (error) {
        failed.push(file)
        toast.error(
          t('forum.attachment.uploadFailed', {
            name: file.name,
            message: errorMessage(error, t('forum.attachment.uploadFailedFallback')),
          }),
        )
      }
    }
    return failed
  }

  const submit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    const value = content.trim()
    if (!value || busy) return
    const selected = files
    try {
      const reply = await create.mutateAsync({ topicId, content: value, parentId: quoting?.id })
      setContent('')
      setQuoting(null)
      setFiles([])
      toast.success(t('forum.reply.success'))

      if (selected.length) {
        setUploading(true)
        const failed = await uploadFiles(reply.id, selected)
        if (failed.length) setRetry({ replyId: reply.id, files: failed })
      }
    } catch (error) {
      if (errorStatus(error) === 403) {
        toast.error(t('forum.reply.forbidden'))
        return
      }
      toast.error(errorMessage(error, t('forum.reply.failed')))
    } finally {
      setUploading(false)
    }
  }

  const retryUpload = async () => {
    if (!retry || busy) return
    setUploading(true)
    try {
      const failed = await uploadFiles(retry.replyId, retry.files)
      if (failed.length) {
        setRetry({ replyId: retry.replyId, files: failed })
      } else {
        setRetry(null)
        toast.success(t('forum.attachment.retrySuccess'))
      }
    } finally {
      setUploading(false)
    }
  }

  const toggleAccepted = async (replyId: string) => {
    if (!canAccept || acceptingId) return
    const isAccepted = replyId === acceptedReplyId
    setAcceptingId(replyId)
    try {
      if (isAccepted) {
        await unacceptAnswer(topicId)
      } else {
        await acceptAnswer(topicId, replyId)
      }
      toast.success(
        isAccepted ? t('forum.answer.unacceptSuccess') : t('forum.answer.acceptSuccess'),
      )
      // 徽章依赖 topic.acceptedReplyId，刷新回复列表与主题详情保持一致
      await Promise.all([
        qc.invalidateQueries({ queryKey: forumKeys.replies(topicId) }),
        qc.invalidateQueries({ queryKey: forumKeys.topic(topicId) }),
      ])
    } catch (error) {
      toast.error(errorMessage(error, t('forum.answer.acceptFailed')))
    } finally {
      setAcceptingId(null)
    }
  }

  return (
    <section className="space-y-3">
      <h2 className="flex items-center gap-2 text-base font-semibold text-foreground">
        <MessageSquare className="size-4" aria-hidden="true" />
        {t('forum.reply.title', { count: total })}
      </h2>

      {replies.isLoading ? <RepliesSkeleton /> : null}

      {!replies.isLoading && replies.isError ? (
        <EmptyState
          icon={<CircleAlert className="size-6" aria-hidden="true" />}
          title={t('forum.reply.loadFailed')}
          action={
            <Button
              type="button"
              variant="outline"
              className="min-h-11"
              onClick={() => void replies.refetch()}
            >
              {t('common.refresh')}
            </Button>
          }
        />
      ) : null}

      {!replies.isLoading && !replies.isError && list.length === 0 ? (
        <EmptyState className="py-8" title={t('forum.reply.empty')} />
      ) : null}

      {!replies.isError && list.length > 0 ? (
        <ul className="space-y-2">
          {list.map((reply) => {
            const isAccepted = reply.id === acceptedReplyId
            return (
              <li key={reply.id}>
                <Card className={isAccepted ? 'border-primary/50' : undefined}>
                  <CardContent className="space-y-1.5 p-4">
                    <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground">
                      {reply.authorId ? (
                        <span>{t('forum.topic.author', { id: reply.authorId })}</span>
                      ) : null}
                      {isAccepted ? (
                        <Badge className="gap-1">
                          <CheckCircle2 className="size-3" aria-hidden="true" />
                          {t('forum.answer.best')}
                        </Badge>
                      ) : null}
                      <span className="num">{formatDateTime(i18n.language, reply.createdAt)}</span>
                      <span className="ms-auto flex flex-wrap items-center gap-1">
                        {canAccept ? (
                          <Button
                            type="button"
                            variant="ghost"
                            size="sm"
                            className="min-h-9"
                            aria-pressed={isAccepted}
                            disabled={acceptingId !== null}
                            onClick={() => void toggleAccepted(reply.id)}
                          >
                            {isAccepted ? (
                              <XCircle className="me-1 size-3.5" aria-hidden="true" />
                            ) : (
                              <Award className="me-1 size-3.5" aria-hidden="true" />
                            )}
                            {isAccepted
                              ? t('forum.answer.unaccept')
                              : t('forum.answer.accept')}
                          </Button>
                        ) : null}
                        <Button
                          type="button"
                          variant="ghost"
                          size="sm"
                          className="min-h-9"
                          onClick={() =>
                            setQuoting({
                              id: reply.id,
                              authorId: reply.authorId,
                              content: reply.content,
                            })
                          }
                        >
                          <Quote className="me-1 size-3.5" aria-hidden="true" />
                          {t('forum.reply.quote')}
                        </Button>
                      </span>
                    </div>
                    <p className="whitespace-pre-wrap break-words text-sm leading-relaxed text-foreground" dir="auto">
                      {reply.content}
                    </p>
                  </CardContent>
                </Card>
              </li>
            )
          })}
        </ul>
      ) : null}

      {retry ? (
        <div className="flex flex-wrap items-center justify-between gap-2 rounded-md border border-border bg-muted/40 p-3">
          <p className="text-sm text-muted-foreground">
            {t('forum.reply.attachmentRetryHint', { count: retry.files.length })}
          </p>
          <Button
            type="button"
            variant="outline"
            className="min-h-11"
            disabled={busy}
            onClick={() => void retryUpload()}
          >
            <RotateCcw aria-hidden="true" />
            {uploading ? t('forum.attachment.retrying') : t('forum.attachment.retry')}
          </Button>
        </div>
      ) : null}

      {locked ? (
        <div className="flex items-center gap-2 rounded-md border border-border bg-muted/40 p-3 text-sm text-muted-foreground">
          <Lock className="size-4 shrink-0" aria-hidden="true" />
          {t('forum.topic.lockedNotice')}
        </div>
      ) : (
        <form onSubmit={(event) => void submit(event)} className="space-y-2">
          {quoting ? (
            <div className="flex items-start justify-between gap-2 rounded-md border-s-2 border-primary bg-muted/40 p-2 text-xs text-muted-foreground">
              <div className="min-w-0">
                <p className="font-medium text-foreground">{t('forum.reply.quoting', { id: quoting.authorId })}</p>
                <p className="line-clamp-2 whitespace-pre-wrap break-words">{quoting.content}</p>
              </div>
              <Button type="button" variant="ghost" size="icon" aria-label={t('forum.reply.cancelQuote')} onClick={() => setQuoting(null)}>
                <X className="size-4" aria-hidden="true" />
              </Button>
            </div>
          ) : null}
          <Textarea
            value={content}
            onChange={(event) => setContent(event.target.value)}
            placeholder={t('forum.reply.placeholder')}
            aria-label={t('forum.reply.placeholder')}
            rows={4}
            dir="auto"
          />
          <div className="space-y-1">
            <Label htmlFor={`forum-reply-attachments-${topicId}`}>
              {t('forum.attachment.sectionTitle')}
            </Label>
            <AttachmentPicker
              id={`forum-reply-attachments-${topicId}`}
              files={files}
              onChange={setFiles}
              disabled={busy}
            />
          </div>
          <div className="flex justify-end">
            <Button type="submit" className="min-h-11" disabled={busy || !content.trim()}>
              <Send aria-hidden="true" />
              {uploading
                ? t('forum.reply.uploadingAttachments')
                : create.isPending
                  ? t('forum.reply.sending')
                  : t('forum.reply.submit')}
            </Button>
          </div>
        </form>
      )}
    </section>
  )
}
