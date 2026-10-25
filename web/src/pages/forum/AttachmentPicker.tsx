import { useId, useRef, type ChangeEvent } from 'react'
import { Paperclip, X } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { Button } from '@/framework/ui/button'
import { formatFileSize } from './format'

export const MAX_ATTACHMENT_FILES = 5
export const MAX_ATTACHMENT_BYTES = 10 * 1024 * 1024

const ACCEPT = [
  'image/png',
  'image/jpeg',
  'image/gif',
  'image/webp',
  'application/pdf',
  'text/plain',
  'application/zip',
  '.png',
  '.jpg',
  '.jpeg',
  '.gif',
  '.webp',
  '.pdf',
  '.txt',
  '.zip',
].join(',')

const ALLOWED_MIME = new Set([
  'image/png',
  'image/jpeg',
  'image/gif',
  'image/webp',
  'application/pdf',
  'text/plain',
  'application/zip',
  'application/x-zip-compressed',
])

const ALLOWED_EXT = new Set(['png', 'jpg', 'jpeg', 'gif', 'webp', 'pdf', 'txt', 'zip'])

function isAllowed(file: File): boolean {
  if (ALLOWED_MIME.has(file.type.toLowerCase())) return true
  const ext = file.name.split('.').pop()?.toLowerCase() ?? ''
  return ALLOWED_EXT.has(ext)
}

export interface AttachmentPickerProps {
  files: File[]
  onChange: (files: File[]) => void
  disabled?: boolean
  /** 表单里用于关联标签的 id */
  id?: string
}

/** 主题/回复共用的附件选择器：最多 5 个、单个 10MB、类型白名单，触控尺寸 >=44px。 */
export function AttachmentPicker({ files, onChange, disabled, id }: AttachmentPickerProps) {
  const { t, i18n } = useTranslation()
  const inputRef = useRef<HTMLInputElement>(null)
  const generatedId = useId()
  const inputId = id ?? `forum-attachments-${generatedId.replace(/:/g, '')}`
  const limitLabel = formatFileSize(MAX_ATTACHMENT_BYTES, i18n.language)
  const full = files.length >= MAX_ATTACHMENT_FILES

  const pick = (event: ChangeEvent<HTMLInputElement>) => {
    const picked = Array.from(event.target.files ?? [])
    event.target.value = ''
    if (!picked.length) return

    const room = MAX_ATTACHMENT_FILES - files.length
    if (room <= 0) {
      toast.error(t('forum.attachment.maxCount', { count: MAX_ATTACHMENT_FILES }))
      return
    }

    const accepted: File[] = []
    for (const file of picked) {
      if (accepted.length >= room) {
        toast.error(t('forum.attachment.maxCount', { count: MAX_ATTACHMENT_FILES }))
        break
      }
      if (file.size > MAX_ATTACHMENT_BYTES) {
        toast.error(t('forum.attachment.tooLarge', { name: file.name, limit: limitLabel }))
        continue
      }
      if (!isAllowed(file)) {
        toast.error(t('forum.attachment.unsupported', { name: file.name }))
        continue
      }
      const duplicate = [...files, ...accepted].some(
        (item) =>
          item.name === file.name &&
          item.size === file.size &&
          item.lastModified === file.lastModified,
      )
      if (!duplicate) accepted.push(file)
    }

    if (accepted.length) onChange([...files, ...accepted])
  }

  const remove = (index: number) => {
    onChange(files.filter((_, i) => i !== index))
  }

  return (
    <div className="space-y-2">
      <div className="flex flex-wrap items-center gap-2">
        <input
          ref={inputRef}
          id={inputId}
          type="file"
          multiple
          accept={ACCEPT}
          className="sr-only"
          tabIndex={-1}
          disabled={disabled || full}
          aria-label={t('forum.attachment.pick')}
          onChange={pick}
        />
        <Button
          type="button"
          variant="outline"
          className="min-h-11"
          disabled={disabled || full}
          onClick={() => inputRef.current?.click()}
        >
          <Paperclip aria-hidden="true" />
          {t('forum.attachment.pick')}
        </Button>
        <span className="num text-xs text-muted-foreground">
          {t('forum.attachment.counter', {
            count: files.length,
            max: MAX_ATTACHMENT_FILES,
          })}
        </span>
      </div>
      <p className="text-xs text-muted-foreground">
        {t('forum.attachment.hint', { limit: limitLabel })}
      </p>

      {files.length ? (
        <ul className="space-y-1.5" aria-label={t('forum.attachment.sectionTitle')}>
          {files.map((file, index) => (
            <li
              key={`${file.name}-${file.size}-${file.lastModified}-${index}`}
              className="flex min-h-11 items-center justify-between gap-2 rounded-md border border-border bg-muted/30 py-1 ps-3 pe-1"
            >
              <span className="min-w-0 flex-1 break-words text-sm text-foreground" dir="auto">
                {file.name}
              </span>
              <span className="num shrink-0 text-xs text-muted-foreground">
                {formatFileSize(file.size, i18n.language)}
              </span>
              <Button
                type="button"
                variant="ghost"
                size="icon"
                className="min-h-11 min-w-11 shrink-0"
                disabled={disabled}
                aria-label={t('forum.attachment.remove', { name: file.name })}
                onClick={() => remove(index)}
              >
                <X aria-hidden="true" />
              </Button>
            </li>
          ))}
        </ul>
      ) : null}
    </div>
  )
}
