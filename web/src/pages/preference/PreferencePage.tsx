import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { PageContainer, PageHeader } from '@/framework/components/PageHeader'
import { Button } from '@/framework/ui/button'
import { Input } from '@/framework/ui/input'
import { Label } from '@/framework/ui/label'
import { Switch } from '@/framework/ui/switch'
import { usePreference, useSavePreference, type Preference } from './api'
import { TZ_KEY } from '@/lib/timezone'


export default function PreferencePage() {
  const { t } = useTranslation()
  const query = usePreference()
  const save = useSavePreference()
  const [form, setForm] = useState<Preference | null>(null)

  useEffect(() => {
    if (!query.data) return
    setForm(query.data)
    if (query.data.timezone) localStorage.setItem(TZ_KEY, query.data.timezone)
  }, [query.data])

  if (!form) return <PageContainer><p className="p-6 text-sm text-muted-foreground">{t('common.loading')}</p></PageContainer>

  const set = <K extends keyof Preference>(key: K, value: Preference[K]) =>
    setForm({ ...form, [key]: value })

  const submit = async () => {
    try {
      await save.mutateAsync(form)
      if (form.timezone) localStorage.setItem(TZ_KEY, form.timezone)
      toast.success(t('preference.saved'))
    } catch {
      toast.error(t('preference.saveFailed'))
    }
  }

  const toggle = (key: keyof Preference, label: string) => (
    <div className="flex items-center justify-between gap-3 py-2">
      <Label>{label}</Label>
      <Switch checked={Boolean(form[key])} onCheckedChange={(v) => set(key, v as never)} />
    </div>
  )

  return (
    <PageContainer>
      <PageHeader title={t('preference.title')} description={t('preference.description')} />
      <div className="mt-4 max-w-xl space-y-6">
        <section className="space-y-3 rounded-md border border-border bg-card p-4">
          <h2 className="font-medium">{t('preference.display')}</h2>
          <div className="space-y-1">
            <Label htmlFor="locale">{t('preference.locale')}</Label>
            <Input id="locale" value={form.locale} onChange={(e) => set('locale', e.target.value)} placeholder="en / zh-Hans / ja" />
            <p className="text-xs text-muted-foreground">{t('preference.localeHint')}</p>
          </div>
          <div className="space-y-1">
            <Label htmlFor="timezone">{t('preference.timezone')}</Label>
            <Input id="timezone" value={form.timezone} onChange={(e) => set('timezone', e.target.value)} placeholder="Asia/Shanghai" />
            <p className="text-xs text-muted-foreground">{t('preference.timezoneHint')}</p>
          </div>
          {toggle('translationEnable', t('preference.translation'))}
        </section>

        <section className="space-y-1 rounded-md border border-border bg-card p-4">
          <h2 className="mb-2 font-medium">{t('preference.notifications')}</h2>
          {toggle('notifyReplyInApp', t('preference.replyInApp'))}
          {toggle('notifyReplyEmail', t('preference.replyEmail'))}
          {toggle('notifyMentionInApp', t('preference.mentionInApp'))}
          {toggle('notifyMentionEmail', t('preference.mentionEmail'))}
          {toggle('notifyDmInApp', t('preference.dmInApp'))}
          {toggle('notifySubscriptionInApp', t('preference.subscriptionInApp'))}
          {toggle('notifySubscriptionEmail', t('preference.subscriptionEmail'))}
          {toggle('notifyDigestEmail', t('preference.digestEmail'))}
        </section>

        <Button onClick={submit} disabled={save.isPending}>
          {t('preference.save')}
        </Button>
      </div>
    </PageContainer>
  )
}
