import { useEffect, useState } from 'react'
import { Languages, Loader2 } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { FormGrid, FormLayout } from '@/framework/components/FormLayout'
import { ResponsiveDialog } from '@/framework/components/ResponsiveDialog'
import { Button } from '@/framework/ui/button'
import { Label } from '@/framework/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/framework/ui/select'
import { errorMessage, useTranslateTopic, type TopicTranslationResult } from './api'

const LANGS = ['zh-CN', 'en-US', 'ja-JP', 'ar-SA'] as const

export interface TopicTranslateDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  topic: { id: string; contentLang?: string }
  onTranslated: (result: TopicTranslationResult) => void
}

export function TopicTranslateDialog({ open, onOpenChange, topic, onTranslated }: TopicTranslateDialogProps) {
  const { t, i18n } = useTranslation()
  const translate = useTranslateTopic()
  const [lang, setLang] = useState<string>('en-US')
  const [result, setResult] = useState<TopicTranslationResult | null>(null)

  useEffect(() => {
    if (!open) return
    setResult(null)
    const ui = LANGS.includes(i18n.language as (typeof LANGS)[number]) ? i18n.language : 'en-US'
    setLang(ui === topic.contentLang ? (ui === 'en-US' ? 'zh-CN' : 'en-US') : ui)
  }, [open, i18n.language, topic.contentLang])

  const submit = async () => {
    try {
      const res = await translate.mutateAsync({ topicId: topic.id, targetLang: lang })
      setResult(res)
      onTranslated(res)
      toast.success(t('forum.translate.success'))
    } catch (e) {
      toast.error(errorMessage(e, t('forum.translate.failed')))
    }
  }

  return (
    <ResponsiveDialog
      open={open}
      onOpenChange={onOpenChange}
      title={t('forum.translate.title')}
      description={t('forum.translate.desc')}
      footer={
        <>
          <Button type="button" variant="outline" className="min-h-11" onClick={() => onOpenChange(false)}>
            {t('common.close')}
          </Button>
          <Button type="button" className="min-h-11" onClick={() => void submit()} disabled={translate.isPending}>
            {translate.isPending ? (
              <Loader2 className="size-4 animate-spin motion-reduce:animate-none" aria-hidden="true" />
            ) : (
              <Languages aria-hidden="true" />
            )}
            {translate.isPending ? t('forum.translate.submitting') : t('forum.translate.submit')}
          </Button>
        </>
      }
    >
      <FormLayout showRequiredHint={false}>
        <FormGrid cols={1}>
          <div className="space-y-2">
            <Label htmlFor="forum-translate-lang">{t('forum.translate.target')}</Label>
            <Select value={lang} onValueChange={setLang}>
              <SelectTrigger id="forum-translate-lang" className="h-11 md:h-9">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {LANGS.map((code) => (
                  <SelectItem key={code} value={code}>
                    {t(`forum.translate.lang.${code}`)}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
          {result ? (
            <div className="space-y-2 rounded-md border border-border bg-muted/40 p-3">
              <p className="text-sm font-medium break-words" dir="auto">
                {result.title}
              </p>
              <p className="whitespace-pre-wrap break-words text-sm text-muted-foreground" dir="auto">
                {result.content}
              </p>
              <p className="text-xs text-muted-foreground">
                {t('forum.translate.provider', { provider: result.provider === 'ai' ? t('forum.translate.providerAi') : result.provider })}
              </p>
            </div>
          ) : null}
        </FormGrid>
      </FormLayout>
    </ResponsiveDialog>
  )
}
