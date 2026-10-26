import { useState } from 'react'
import { Link } from 'react-router-dom'
import { CircleAlert, ExternalLink, Pencil, Star, Trash2 } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { useConfirm } from '@/framework/components/ConfirmDialog'
import { EmptyState } from '@/framework/components/EmptyState'
import { PageContainer, PageHeader } from '@/framework/components/PageHeader'
import { TablePagination } from '@/framework/components/table/TablePagination'
import { Badge } from '@/framework/ui/badge'
import { Button } from '@/framework/ui/button'
import { Card, CardContent } from '@/framework/ui/card'
import { Input } from '@/framework/ui/input'
import { Skeleton } from '@/framework/ui/skeleton'
import { errorMessage, errorStatus, useMyBookmarks, useRemoveBookmark, useUpdateBookmarkNote, type BookmarkItem } from './api'
import { activeTimeZone } from '@/lib/timezone'

function formatDateTime(locale: string, value: string): string {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '—'
  return new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'short', timeZone: activeTimeZone() }).format(date)
}

function ListSkeleton() {
  const { t } = useTranslation()
  return (
    <div className="space-y-3" role="status" aria-busy="true">
      <span className="sr-only">{t('common.loading')}</span>
      {Array.from({ length: 3 }, (_, i) => (
        <div key={i} className="space-y-3 rounded-lg border border-border bg-card p-4">
          <Skeleton className="h-5 w-24" />
          <Skeleton className="h-5 w-2/3" />
          <Skeleton className="h-3 w-36" />
        </div>
      ))}
    </div>
  )
}

export default function BookmarksPage() {
  const { t, i18n } = useTranslation()
  const confirm = useConfirm()
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(10)
  const bookmarks = useMyBookmarks({ page, pageSize })
  const remove = useRemoveBookmark()
  const updateNote = useUpdateBookmarkNote()
  const [editingId, setEditingId] = useState<string | null>(null)
  const [noteDraft, setNoteDraft] = useState('')

  const startEditNote = (item: BookmarkItem) => {
    setEditingId(item.id)
    setNoteDraft(item.note ?? '')
  }

  const saveNote = async (item: BookmarkItem) => {
    try {
      await updateNote.mutateAsync({ targetType: item.targetType, targetId: item.targetId, note: noteDraft })
      setEditingId(null)
      toast.success(t('bookmark.noteSaved'))
    } catch (error) {
      toast.error(errorMessage(error, t('bookmark.noteFailed')))
    }
  }

  const list = bookmarks.data?.list ?? []
  const total = bookmarks.data?.total ?? 0
  const forbidden = errorStatus(bookmarks.error) === 403

  const typeLabel = (item: BookmarkItem) => {
    if (item.targetType === 'topic') return t('bookmark.type.topic')
    if (item.targetType === 'reply') return t('bookmark.type.reply')
    return t('bookmark.type.other', { type: item.targetType })
  }

  const removeOne = async (item: BookmarkItem) => {
    if (
      !(await confirm({
        destructive: true,
        description: t('bookmark.removeConfirm'),
        confirmText: t('bookmark.remove'),
      }))
    ) {
      return
    }
    try {
      await remove.mutateAsync({ targetType: item.targetType, targetId: item.targetId })
      toast.success(t('bookmark.removed'))
      if (list.length === 1 && page > 1) setPage((prev) => prev - 1)
    } catch (error) {
      toast.error(errorMessage(error, t('bookmark.removeFailed')))
    }
  }

  return (
    <PageContainer className="max-w-4xl">
      <PageHeader title={t('bookmark.title')} description={t('bookmark.description')} />

      {bookmarks.isLoading ? <ListSkeleton /> : null}

      {!bookmarks.isLoading && bookmarks.isError ? (
        <EmptyState
          icon={<CircleAlert className="size-6" aria-hidden="true" />}
          title={forbidden ? t('bookmark.forbidden') : t('bookmark.loadFailed')}
          description={forbidden ? t('bookmark.forbiddenDesc') : t('bookmark.loadFailedDesc')}
          action={
            <Button
              type="button"
              variant="outline"
              className="min-h-11"
              onClick={() => void bookmarks.refetch()}
            >
              {t('common.refresh')}
            </Button>
          }
        />
      ) : null}

      {!bookmarks.isLoading && !bookmarks.isError && list.length === 0 ? (
        <EmptyState
          icon={<Star className="size-6" aria-hidden="true" />}
          title={t('bookmark.empty')}
          description={t('bookmark.emptyDesc')}
          action={
            <Button asChild variant="outline" className="min-h-11">
              <Link to="/forum">{t('bookmark.browse')}</Link>
            </Button>
          }
        />
      ) : null}

      {!bookmarks.isError && list.length > 0 ? (
        <ul className="space-y-3" aria-busy={bookmarks.isFetching}>
          {list.map((item) => {
            const openTopicId = item.targetType === 'topic' ? item.targetId : item.topicId
            const isTopic = item.targetType === 'topic'
            return (
              <li key={item.id}>
                <Card>
                  <CardContent className="flex flex-col gap-3 p-4 md:flex-row md:items-start md:justify-between">
                    <div className="min-w-0 flex-1 space-y-2">
                      <div className="flex flex-wrap items-center gap-2">
                        <Badge variant={isTopic ? 'info' : 'secondary'}>{typeLabel(item)}</Badge>
                        <span className="num text-xs text-muted-foreground">
                          {t('bookmark.savedAt', {
                            time: formatDateTime(i18n.language, item.createdAt),
                          })}
                        </span>
                      </div>
                      {isTopic ? (
                        <h2 className="break-words text-base font-medium text-foreground" dir="auto">
                          {item.title}
                        </h2>
                      ) : (
                        <p className="whitespace-pre-wrap break-words text-sm leading-relaxed text-foreground" dir="auto">
                          {item.title}
                        </p>
                      )}
                      {editingId === item.id ? (
                        <div className="flex flex-wrap items-center gap-2">
                          <Input
                            value={noteDraft}
                            onChange={(event) => setNoteDraft(event.target.value)}
                            placeholder={t('bookmark.notePlaceholder')}
                            maxLength={500}
                            className="h-11 min-w-0 flex-1"
                            aria-label={t('bookmark.note')}
                          />
                          <Button type="button" className="min-h-11" disabled={updateNote.isPending} onClick={() => void saveNote(item)}>
                            {t('bookmark.saveNote')}
                          </Button>
                          <Button type="button" variant="outline" className="min-h-11" onClick={() => setEditingId(null)}>
                            {t('common.cancel')}
                          </Button>
                        </div>
                      ) : item.note ? (
                        <p className="rounded-md bg-muted/40 p-2 text-xs text-muted-foreground" dir="auto">
                          {t('bookmark.note')}: {item.note}
                        </p>
                      ) : null}
                      {!openTopicId ? (
                        <p className="text-xs text-muted-foreground">{t('bookmark.noTopicHint')}</p>
                      ) : null}
                    </div>
                    <div className="flex shrink-0 flex-wrap gap-2">
                      {openTopicId ? (
                        <Button asChild variant="outline" className="min-h-11">
                          <Link to={`/forum/${openTopicId}`}>
                            <ExternalLink aria-hidden="true" />
                            {t('bookmark.open')}
                          </Link>
                        </Button>
                      ) : (
                        <Button type="button" variant="outline" className="min-h-11" disabled>
                          <ExternalLink aria-hidden="true" />
                          {t('bookmark.open')}
                        </Button>
                      )}
                      <Button
                        type="button"
                        variant="outline"
                        className="min-h-11"
                        onClick={() => startEditNote(item)}
                      >
                        <Pencil aria-hidden="true" />
                        {t('bookmark.editNote')}
                      </Button>
                      <Button
                        type="button"
                        variant="outline"
                        className="min-h-11 text-destructive"
                        disabled={remove.isPending}
                        onClick={() => void removeOne(item)}
                      >
                        <Trash2 aria-hidden="true" />
                        {t('bookmark.remove')}
                      </Button>
                    </div>
                  </CardContent>
                </Card>
              </li>
            )
          })}
        </ul>
      ) : null}

      {!bookmarks.isError && total > 0 ? (
        <div className="[&_button]:min-h-11 [&_button]:min-w-11">
          <TablePagination
            page={page}
            pageSize={pageSize}
            total={total}
            onChange={(nextPage, nextPageSize) => {
              setPage(nextPage)
              setPageSize(nextPageSize)
            }}
          />
        </div>
      ) : null}
    </PageContainer>
  )
}
