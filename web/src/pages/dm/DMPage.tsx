import { useEffect, useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { PageContainer, PageHeader } from '@/framework/components/PageHeader'
import { Button } from '@/framework/ui/button'
import { Textarea } from '@/framework/ui/textarea'
import { cn } from '@/lib/utils'
import { useConversations, useMarkRead, useMessages, useSendMessage } from './api'
import { formatDateTimeLocalized } from '@/lib/timezone'

export default function DMPage() {
  const { t } = useTranslation()
  const conversations = useConversations()
  const [active, setActive] = useState<string>()
  const messages = useMessages(active)
  const send = useSendMessage()
  const markRead = useMarkRead()
  const [text, setText] = useState('')

  useEffect(() => {
    if (active) markRead.mutate(active)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [active])

  const asc = useMemo(() => [...(messages.data ?? [])].reverse(), [messages.data])

  const submit = async () => {
    if (!active || !text.trim()) return
    try {
      await send.mutateAsync({ id: active, content: text.trim() })
      setText('')
    } catch {
      toast.error(t('dm.sendFailed'))
    }
  }

  return (
    <PageContainer>
      <PageHeader title={t('dm.title')} description={t('dm.description')} />
      <div className="mt-4 grid gap-4 md:grid-cols-[300px_1fr]">
        <div className="space-y-2">
          {(conversations.data ?? []).map((c) => (
            <button
              key={c.id}
              type="button"
              onClick={() => setActive(c.id)}
              className={cn(
                'flex w-full items-center justify-between gap-2 rounded-md border border-border bg-card p-3 text-start',
                active === c.id && 'ring-2 ring-primary',
              )}
            >
              <span className="min-w-0">
                <span className="block truncate font-medium">
                  {c.title || (c.kind === 'group' ? t('dm.group') : t('dm.direct'))}
                </span>
                <span className="block truncate text-xs text-muted-foreground">
                  {c.lastMessage?.content ?? t('dm.noMessage')}
                </span>
              </span>
              {c.unread > 0 && (
                <span className="rounded-full bg-primary px-2 py-0.5 text-xs text-primary-foreground">
                  {c.unread}
                </span>
              )}
            </button>
          ))}
          {!conversations.isLoading && (conversations.data ?? []).length === 0 && (
            <p className="p-3 text-sm text-muted-foreground">{t('dm.empty')}</p>
          )}
        </div>

        <div className="flex min-h-[50vh] flex-col rounded-md border border-border bg-card">
          {!active ? (
            <p className="m-auto p-6 text-sm text-muted-foreground">{t('dm.pickConversation')}</p>
          ) : (
            <>
              <div className="flex-1 space-y-3 overflow-y-auto p-4">
                {asc.map((m) => (
                  <div key={m.id} className="rounded-md bg-muted p-3">
                    <div className="mb-1 text-xs text-muted-foreground">
                      {m.senderId} · {formatDateTimeLocalized(undefined, m.createdAt, { dateStyle: 'medium', timeStyle: 'short' })}
                    </div>
                    <p className="whitespace-pre-wrap break-words text-sm">{m.content}</p>
                  </div>
                ))}
                {asc.length === 0 && (
                  <p className="text-center text-sm text-muted-foreground">{t('dm.noMessage')}</p>
                )}
              </div>
              <div className="border-t border-border p-3">
                <Textarea
                  value={text}
                  onChange={(e) => setText(e.target.value)}
                  placeholder={t('dm.placeholder')}
                  className="min-h-[72px]"
                />
                <div className="mt-2 flex justify-end">
                  <Button onClick={submit} disabled={send.isPending || !text.trim()}>
                    {t('dm.send')}
                  </Button>
                </div>
              </div>
            </>
          )}
        </div>
      </div>
    </PageContainer>
  )
}
