import { useState } from 'react'
import { Trash2 } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { useConfirm } from '@/framework/components/ConfirmDialog'
import { ResponsiveDialog } from '@/framework/components/ResponsiveDialog'
import { PageContainer, PageHeader } from '@/framework/components/PageHeader'
import { Button } from '@/framework/ui/button'
import { Input } from '@/framework/ui/input'
import { Label } from '@/framework/ui/label'
import {
  useCreateEndpoint,
  useDeleteEndpoint,
  useDeliveries,
  useEndpoints,
  type WebhookEndpoint,
} from './api'
import { formatDateTimeLocalized } from '@/lib/timezone'

const eventOptions = ['reply.created', 'report.created'] as const

export default function WebhooksPage() {
  const { t } = useTranslation()
  const confirm = useConfirm()
  const endpoints = useEndpoints()
  const create = useCreateEndpoint()
  const remove = useDeleteEndpoint()
  const [createOpen, setCreateOpen] = useState(false)
  const [name, setName] = useState('')
  const [url, setUrl] = useState('')
  const [secret, setSecret] = useState('')
  const [events, setEvents] = useState<string[]>(['reply.created'])
  const [deliveriesFor, setDeliveriesFor] = useState<WebhookEndpoint | null>(null)
  const deliveries = useDeliveries(deliveriesFor?.id)

  const toggleEvent = (e: string) =>
    setEvents((cur) => (cur.includes(e) ? cur.filter((x) => x !== e) : [...cur, e]))

  const submit = async () => {
    if (!name.trim() || !url.trim() || secret.length < 16 || events.length === 0) {
      toast.error(t('webhooks.validation'))
      return
    }
    try {
      await create.mutateAsync({ name: name.trim(), url: url.trim(), secret, events })
      toast.success(t('webhooks.created'))
      setCreateOpen(false)
      setName('')
      setUrl('')
      setSecret('')
      setEvents(['reply.created'])
    } catch {
      toast.error(t('webhooks.createFailed'))
    }
  }

  const onDelete = async (ep: WebhookEndpoint) => {
    if (!(await confirm({ destructive: true, description: t('webhooks.deleteConfirm', { name: ep.name }) }))) return
    try {
      await remove.mutateAsync(ep.id)
      toast.success(t('webhooks.deleted'))
    } catch {
      toast.error(t('webhooks.deleteFailed'))
    }
  }

  return (
    <PageContainer>
      <PageHeader
        title={t('webhooks.title')}
        description={t('webhooks.description')}
        actions={<Button onClick={() => setCreateOpen(true)}>{t('webhooks.create')}</Button>}
      />

      <div className="mt-4 space-y-2">
        {(endpoints.data ?? []).map((ep) => (
          <div key={ep.id} className="rounded-md border border-border bg-card p-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div className="min-w-0">
                <div className="truncate font-medium">{ep.name}</div>
                <div className="truncate text-xs text-muted-foreground">{ep.url}</div>
                <div className="mt-1 flex flex-wrap gap-1">
                  {ep.events.map((e) => (
                    <span key={e} className="rounded bg-muted px-1.5 py-0.5 text-xs text-muted-foreground">
                      {e}
                    </span>
                  ))}
                  <span className="rounded bg-muted px-1.5 py-0.5 text-xs text-muted-foreground">
                    {ep.enabled ? t('webhooks.enabled') : t('webhooks.disabled')}
                  </span>
                </div>
              </div>
              <div className="flex gap-2">
                <Button variant="outline" size="sm" onClick={() => setDeliveriesFor(ep)}>
                  {t('webhooks.deliveries')}
                </Button>
                <Button variant="outline" size="sm" onClick={() => onDelete(ep)}>
                  <Trash2 className="me-1 h-4 w-4" />
                  {t('webhooks.delete')}
                </Button>
              </div>
            </div>
          </div>
        ))}
        {!endpoints.isLoading && (endpoints.data ?? []).length === 0 && (
          <p className="p-3 text-sm text-muted-foreground">{t('webhooks.empty')}</p>
        )}
      </div>

      <ResponsiveDialog
        open={createOpen}
        onOpenChange={setCreateOpen}
        title={t('webhooks.create')}
        footer={
          <div className="flex justify-end gap-2">
            <Button variant="outline" onClick={() => setCreateOpen(false)}>
              {t('common.cancel')}
            </Button>
            <Button onClick={submit} disabled={create.isPending}>
              {t('common.save')}
            </Button>
          </div>
        }
      >
        <div className="space-y-3">
          <div className="space-y-1">
            <Label htmlFor="hookName">{t('webhooks.name')}</Label>
            <Input id="hookName" value={name} onChange={(e) => setName(e.target.value)} />
          </div>
          <div className="space-y-1">
            <Label htmlFor="hookUrl">{t('webhooks.url')}</Label>
            <Input id="hookUrl" value={url} onChange={(e) => setUrl(e.target.value)} placeholder="https://example.com/hook" />
          </div>
          <div className="space-y-1">
            <Label htmlFor="hookSecret">{t('webhooks.secret')}</Label>
            <Input id="hookSecret" value={secret} onChange={(e) => setSecret(e.target.value)} placeholder=">=16 chars" />
          </div>
          <div className="space-y-2">
            <Label>{t('webhooks.events')}</Label>
            {eventOptions.map((e) => (
              <label key={e} className="flex items-center gap-2 text-sm">
                <input type="checkbox" checked={events.includes(e)} onChange={() => toggleEvent(e)} />
                {e}
              </label>
            ))}
          </div>
        </div>
      </ResponsiveDialog>

      <ResponsiveDialog
        open={!!deliveriesFor}
        onOpenChange={(o) => (!o ? setDeliveriesFor(null) : undefined)}
        title={t('webhooks.deliveriesTitle', { name: deliveriesFor?.name ?? '' })}
      >
        <div className="space-y-2 text-sm">
          {(deliveries.data ?? []).map((d) => (
            <div key={d.id} className="rounded border border-border p-2">
              <div className="flex items-center justify-between gap-2">
                <span className="truncate">{d.event}</span>
                <span className={d.status === 'success' ? 'text-primary' : 'text-destructive'}>{d.status}</span>
              </div>
              <div className="text-xs text-muted-foreground">
                {formatDateTimeLocalized(undefined, d.createdAt, { dateStyle: 'medium', timeStyle: 'short' })} · attempts={d.attempts}
                {d.lastError ? ` · ${d.lastError}` : ''}
              </div>
            </div>
          ))}
          {(deliveries.data ?? []).length === 0 && (
            <p className="text-muted-foreground">{t('webhooks.noDeliveries')}</p>
          )}
        </div>
      </ResponsiveDialog>
    </PageContainer>
  )
}
