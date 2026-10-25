import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { PageContainer, PageHeader } from '@/framework/components/PageHeader'
import { Badge } from '@/framework/ui/badge'
import { Button } from '@/framework/ui/button'
import { Input } from '@/framework/ui/input'
import { Textarea } from '@/framework/ui/textarea'
import { useAsk, useAssistantStatus, useChat, useSummarize, useAssistantQuota } from './api'
import { AssistantHistory, FeedbackButtons } from './AssistantHistory'

export default function AssistantPage() {
  const { t } = useTranslation()
  const status = useAssistantStatus()
  const chat = useChat()
  const summarize = useSummarize()
  const ask = useAsk()

  const [prompt, setPrompt] = useState('')
  const [summaryText, setSummaryText] = useState('')
  const [question, setQuestion] = useState('')

  const enabled = status.data?.enabled ?? false
  const quota = useAssistantQuota(enabled)
  const disabledHint = t('assistant.disabled')

  const runChat = async () => {
    if (!prompt.trim()) return
    try {
      await chat.mutateAsync(prompt.trim())
    } catch {
      toast.error(t('assistant.failed'))
    }
  }

  const runSummarize = async () => {
    if (!summaryText.trim()) return
    try {
      await summarize.mutateAsync(summaryText.trim())
    } catch {
      toast.error(t('assistant.failed'))
    }
  }

  const runAsk = async () => {
    if (!question.trim()) return
    try {
      await ask.mutateAsync(question.trim())
    } catch {
      toast.error(t('assistant.failed'))
    }
  }

  return (
    <PageContainer>
      <PageHeader
        title={t('assistant.title')}
        description={
          enabled
            ? t('assistant.enabledModel', { model: status.data?.model })
            : disabledHint
        }
      />

      {enabled && quota.data ? (
        <div className="flex flex-wrap items-center gap-2">
          <Badge variant={quota.data.limit > 0 && quota.data.remaining === 0 ? 'warning' : 'secondary'}>
            {quota.data.limit > 0
              ? t('assistant.quota', { used: quota.data.used, limit: quota.data.limit })
              : t('assistant.quotaUnlimited')}
          </Badge>
          <span className="text-xs text-muted-foreground">{t('assistant.tokensToday', { count: quota.data.tokensToday })}</span>
        </div>
      ) : null}

      {!enabled && (
        <div className="mt-4 rounded-md border border-border bg-muted p-3 text-sm text-muted-foreground">
          {disabledHint}
        </div>
      )}

      <div className="mt-4 grid gap-4 lg:grid-cols-2">
        <section className="space-y-2 rounded-md border border-border bg-card p-4">
          <h2 className="font-medium">{t('assistant.chat')}</h2>
          <Textarea
            value={prompt}
            onChange={(e) => setPrompt(e.target.value)}
            placeholder={t('assistant.chatPlaceholder')}
            className="min-h-[96px]"
            disabled={!enabled}
          />
          <div className="flex justify-end">
            <Button onClick={runChat} disabled={!enabled || chat.isPending || !prompt.trim()}>
              {t('assistant.send')}
            </Button>
          </div>
          {chat.data && (
            <div className="space-y-2">
              <div className="rounded bg-muted p-3 text-sm whitespace-pre-wrap">{chat.data.content}</div>
              <FeedbackButtons usageId={chat.data.usageId} />
            </div>
          )}
        </section>

        <section className="space-y-2 rounded-md border border-border bg-card p-4">
          <h2 className="font-medium">{t('assistant.summarize')}</h2>
          <Textarea
            value={summaryText}
            onChange={(e) => setSummaryText(e.target.value)}
            placeholder={t('assistant.summarizePlaceholder')}
            className="min-h-[96px]"
            disabled={!enabled}
          />
          <div className="flex justify-end">
            <Button onClick={runSummarize} disabled={!enabled || summarize.isPending || !summaryText.trim()}>
              {t('assistant.run')}
            </Button>
          </div>
          {summarize.data && (
            <div className="space-y-2">
              <div className="rounded bg-muted p-3 text-sm whitespace-pre-wrap">{summarize.data.content}</div>
              <FeedbackButtons usageId={summarize.data.usageId} />
            </div>
          )}
        </section>

        <section className="space-y-2 rounded-md border border-border bg-card p-4 lg:col-span-2">
          <h2 className="font-medium">{t('assistant.ask')}</h2>
          <div className="flex flex-wrap gap-2">
            <Input
              value={question}
              onChange={(e) => setQuestion(e.target.value)}
              placeholder={t('assistant.askPlaceholder')}
              className="min-w-0 flex-1"
              disabled={!enabled}
            />
            <Button onClick={runAsk} disabled={!enabled || ask.isPending || !question.trim()}>
              {t('assistant.askAction')}
            </Button>
          </div>
          {ask.data && (
            <div className="space-y-2">
              <div className="rounded bg-muted p-3 text-sm whitespace-pre-wrap">
                {ask.data.noAnswer ? t('assistant.noAnswer') : ask.data.answer}
              </div>
              <FeedbackButtons usageId={ask.data.usageId} />
              {ask.data.citations.length > 0 && (
                <div className="rounded border border-border p-3 text-sm">
                  <div className="mb-1 text-xs text-muted-foreground">{t('assistant.citations')}</div>
                  <ul className="list-inside list-disc space-y-1">
                    {ask.data.citations.map((c) => (
                      <li key={`${c.index}-${c.topicId}`}>
                        [{c.index}] {c.type === 'wiki' ? `${t('assistant.wiki')}: ${c.slug}` : c.title}
                      </li>
                    ))}
                  </ul>
                </div>
              )}
            </div>
          )}
        </section>
      </div>
      <AssistantHistory enabled={enabled} />
    </PageContainer>
  )
}
