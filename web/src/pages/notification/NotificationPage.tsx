import { useEffect, useState } from 'react'
import { Pencil, Plus, Trash2 } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { Can } from '@/framework/auth/Can'
import { tokenStore } from '@/framework/request/http'
import { useConfirm } from '@/framework/components/ConfirmDialog'
import { DataTable, type Column } from '@/framework/components/DataTable'
import { FilterBar } from '@/framework/components/FilterBar'
import { PageContainer, PageHeader } from '@/framework/components/PageHeader'
import { RemoteSelect } from '@/framework/components/RemoteSelect'
import { Button } from '@/framework/ui/button'
import { Input } from '@/framework/ui/input'
import { useDeleteNotifications, useNotificationList, type Notification, type NotificationQuery } from './api'
import { isModerationNotice, moderationContentKey } from '@/lib/notificationText'
import { NotificationFormDialog } from './NotificationFormDialog'

export default function NotificationPage() {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const confirm = useConfirm()
  const [draft, setDraft] = useState<NotificationQuery>({})
  const [filters, setFilters] = useState<NotificationQuery>({})
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(10)
  const { data, isLoading } = useNotificationList({ ...filters, page, pageSize })
  const remove = useDeleteNotifications()
  const [selected, setSelected] = useState<string[]>([])
  const [formOpen, setFormOpen] = useState(false)
  const [editing, setEditing] = useState<Notification | null>(null)

  useEffect(() => {
    const token = tokenStore.access
    if (!token) return
    const ctrl = new AbortController()
    const run = async () => {
      const res = await fetch('/api/v1/notification/stream', {
        headers: { Authorization: `Bearer ${token}` },
        signal: ctrl.signal,
      })
      if (!res.ok || !res.body) return
      const reader = res.body.getReader()
      const decoder = new TextDecoder()
      let buffer = ''
      for (;;) {
        const { done, value } = await reader.read()
        if (done) break
        buffer += decoder.decode(value, { stream: true })
        let idx = buffer.indexOf('\n\n')
        while (idx >= 0) {
          const chunk = buffer.slice(0, idx)
          buffer = buffer.slice(idx + 2)
          if (chunk.includes('event: unread')) void qc.invalidateQueries({ queryKey: ['notification'] })
          idx = buffer.indexOf('\n\n')
        }
      }
    }
    run().catch(() => undefined)
    return () => ctrl.abort()
  }, [qc])

  const openForm = (row: Notification | null) => {
    setEditing(row)
    setFormOpen(true)
  }

  const onDelete = async (ids: string[]) => {
    if (!(await confirm({ destructive: true, description: t('common.deleteConfirm') }))) return
    try {
      await remove.mutateAsync(ids)
      setSelected((s) => s.filter((x) => !ids.includes(x)))
      toast.success(t('common.operateSuccess'))
    } catch {
      toast.error(t('common.operateFailed'))
    }
  }

  const columns: Column<Notification>[] = [
    {
      key: 'title',
      title: t('notification.field.title'),
      mobile: 'title',
      render: (r) => (isModerationNotice(r.type) ? t('notification.moderation.title') : r.title),
    },
    {
      key: 'content',
      title: t('notification.field.content'),
      mobile: 'hidden',
      render: (r) => (
        <span className="line-clamp-2 max-w-sm">
          {isModerationNotice(r.type) ? t(moderationContentKey(r.content)) : r.content}
        </span>
      ),
    },
    {
      key: 'type',
      title: t('notification.field.type'),
      mobile: 'sub',
      render: (r) => {
        const key =
          {
            'reply.created': 'reply',
            'mention.user': 'mention',
            'dm.message': 'dm',
            'subscription.reply': 'subscriptionReply',
            'subscription.topic': 'subscriptionTopic',
            'moderation.decision': 'moderation',
          }[r.type] ?? 'other'
        return t(`notification.type.${key}`, { defaultValue: r.type })
      },
    },
    {
      key: 'isRead',
      title: t('notification.field.isRead'),
      render: (r) => (r.isRead ? t('common.yes') : t('common.no')),
    },
    {
      key: 'recipientId',
      title: t('notification.field.recipientId'),
      render: (r) => <span className="num text-muted-foreground">{r.recipientId || '-'}</span>,
    },
  ]

  return (
    <PageContainer>
      <PageHeader
        title={t('notification.menu')}
        description={t('notification.description')}
        actions={
          <Can perm="notification:edit">
            <Button onClick={() => openForm(null)}>
              <Plus aria-hidden="true" />
              {t('notification.action.add')}
            </Button>
          </Can>
        }
      />

      <FilterBar
        onSearch={() => {
          setFilters(draft)
          setPage(1)
          setSelected([])
        }}
        onReset={() => {
          setDraft({})
          setFilters({})
          setPage(1)
          setSelected([])
        }}
      >
        <Input
          className="md:w-56"
          value={draft.keyword ?? ''}
          onChange={(e) => setDraft((d) => ({ ...d, keyword: e.target.value }))}
          placeholder={t('notification.searchPlaceholder')}
          aria-label={t('common.keyword')}
        />
        <RemoteSelect className="md:w-44" url="/users" labelKey="nickname" placeholder={t('notification.field.recipientId')} value={draft.recipientId as string | undefined} onChange={(v) => setDraft((d) => ({ ...d, recipientId: v }))} />
      </FilterBar>

      <DataTable
        columns={columns}
        data={data?.list ?? []}
        rowKey="id"
        loading={isLoading}
        columnSettingsKey="notification-list"
        pagination={{
          page,
          pageSize,
          total: data?.total ?? 0,
          onChange: (p, s) => {
            setPage(p)
            setPageSize(s)
          },
        }}
        selection={{ selected, onChange: setSelected }}
        batchActions={(ids) => (
          <Can perm="notification:delete">
            <Button variant="destructive" size="sm" onClick={() => onDelete(ids)}>
              <Trash2 aria-hidden="true" />
              {t('common.delete')}
            </Button>
          </Can>
        )}
        emptyText={t('notification.empty')}
        rowActions={(r) => (
          <>
            <Can perm="notification:edit">
              <Button variant="ghost" size="icon" aria-label={t('common.edit')} onClick={() => openForm(r)}>
                <Pencil aria-hidden="true" />
              </Button>
            </Can>
            <Can perm="notification:delete">
              <Button variant="ghost" size="icon" className="text-destructive" aria-label={t('common.delete')} onClick={() => onDelete([r.id])}>
                <Trash2 aria-hidden="true" />
              </Button>
            </Can>
          </>
        )}
      />

      <NotificationFormDialog open={formOpen} onOpenChange={setFormOpen} editing={editing} />
    </PageContainer>
  )
}
