import { useMemo, useState } from 'react'
import { ChevronDown, ChevronUp } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { ResponsiveDialog } from '@/framework/components/ResponsiveDialog'
import { Badge } from '@/framework/ui/badge'
import { Button } from '@/framework/ui/button'
import type { TopicRevision } from './api'
import { formatDateTime, plainText } from './format'

const PREVIEW_LENGTH = 200
const MAX_VERSIONS = 100

function RevisionItem({ revision }: { revision: TopicRevision }) {
  const { t, i18n } = useTranslation()
  const [expanded, setExpanded] = useState(false)

  const text = useMemo(() => plainText(revision.content ?? '').trim(), [revision.content])
  const chars = useMemo(() => Array.from(text), [text])
  const truncated = chars.length > PREVIEW_LENGTH
  const preview = useMemo(
    () =>
      truncated && !expanded
        ? `${chars.slice(0, PREVIEW_LENGTH).join('').trimEnd()}…`
        : text,
    [chars, expanded, text, truncated],
  )

  const statusKey = `forum.revision.status.${revision.status}`
  const statusLabel = revision.status
    ? i18n.exists(statusKey)
      ? t(statusKey)
      : revision.status
    : ''

  return (
    <li className="rounded-md border border-border bg-card p-3">
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground">
        <span className="num">{formatDateTime(i18n.language, revision.createdAt)}</span>
        {statusLabel ? <Badge variant="secondary">{statusLabel}</Badge> : null}
        {revision.editorId ? (
          <span>{t('forum.revision.editor', { id: revision.editorId })}</span>
        ) : null}
      </div>
      <h3 className="mt-1.5 break-words text-sm font-medium text-foreground" dir="auto">
        {revision.title || t('forum.revision.untitled')}
      </h3>
      {text ? (
        <>
          <p
            className="mt-1 whitespace-pre-wrap break-words text-sm leading-relaxed text-muted-foreground"
            dir="auto"
          >
            {preview}
          </p>
          {truncated ? (
            <Button
              type="button"
              variant="link"
              className="mt-1 min-h-11 justify-start px-0"
              aria-expanded={expanded}
              onClick={() => setExpanded((value) => !value)}
            >
              {expanded ? <ChevronUp aria-hidden="true" /> : <ChevronDown aria-hidden="true" />}
              {expanded ? t('forum.revision.collapse') : t('forum.revision.expand')}
            </Button>
          ) : null}
        </>
      ) : (
        <p className="mt-1 text-sm text-muted-foreground">{t('forum.revision.noContent')}</p>
      )}
    </li>
  )
}

export interface RevisionHistoryDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  revisions: TopicRevision[]
}

/** 编辑历史：按服务端 id DESC 顺序展示，最多 100 条；正文前 200 字可展开。 */
export function RevisionHistoryDialog({ open, onOpenChange, revisions }: RevisionHistoryDialogProps) {
  const { t } = useTranslation()
  const list = revisions.slice(0, MAX_VERSIONS)

  return (
    <ResponsiveDialog
      open={open}
      onOpenChange={onOpenChange}
      title={t('forum.revision.title')}
      description={t('forum.revision.description')}
      size="lg"
    >
      {list.length ? (
        <ol className="space-y-2">
          {list.map((revision) => (
            <RevisionItem key={revision.id} revision={revision} />
          ))}
        </ol>
      ) : (
        <p className="py-6 text-center text-sm text-muted-foreground">{t('forum.revision.empty')}</p>
      )}
      {revisions.length > MAX_VERSIONS ? (
        <p className="mt-3 text-xs text-muted-foreground">{t('forum.revision.limitHint')}</p>
      ) : null}
    </ResponsiveDialog>
  )
}
