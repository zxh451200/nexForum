import { useState } from 'react'
import { Pencil, Plus, Trash2 } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { Can } from '@/framework/auth/Can'
import { useConfirm } from '@/framework/components/ConfirmDialog'
import { DataTable, type Column } from '@/framework/components/DataTable'
import { FilterBar } from '@/framework/components/FilterBar'
import { PageContainer, PageHeader } from '@/framework/components/PageHeader'
import { RemoteSelect } from '@/framework/components/RemoteSelect'
import { Button } from '@/framework/ui/button'
import { Input } from '@/framework/ui/input'
import { useDeleteReplys, useReplyList, type Reply, type ReplyQuery } from './api'
import { ReplyFormDialog } from './ReplyFormDialog'

export default function ReplyPage() {
  const { t } = useTranslation()
  const confirm = useConfirm()
  const [draft, setDraft] = useState<ReplyQuery>({})
  const [filters, setFilters] = useState<ReplyQuery>({})
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(10)
  const { data, isLoading } = useReplyList({ ...filters, page, pageSize })
  const remove = useDeleteReplys()
  const [selected, setSelected] = useState<string[]>([])
  const [formOpen, setFormOpen] = useState(false)
  const [editing, setEditing] = useState<Reply | null>(null)

  const openForm = (row: Reply | null) => {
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

  const columns: Column<Reply>[] = [
    {
      key: 'topicId',
      title: t('reply.field.topicId'),
      render: (r) => <span className="num text-muted-foreground">{r.topicId || '-'}</span>,
    },
    {
      key: 'authorId',
      title: t('reply.field.authorId'),
      render: (r) => <span className="num text-muted-foreground">{r.authorId || '-'}</span>,
    },
    {
      key: 'content',
      title: t('reply.field.content'),
      mobile: 'hidden',
      render: (r) => <span className="line-clamp-2 max-w-sm">{r.content}</span>,
    },
    {
      key: 'parentId',
      title: t('reply.field.parentId'),
      render: (r) => <span className="num text-muted-foreground">{r.parentId || '-'}</span>,
    },
    {
      key: 'status',
      title: t('reply.field.status'),
      mobile: 'title',
    },
  ]

  return (
    <PageContainer>
      <PageHeader
        title={t('reply.menu')}
        description={t('reply.description')}
        actions={
          <Can perm="reply:edit">
            <Button onClick={() => openForm(null)}>
              <Plus aria-hidden="true" />
              {t('reply.action.add')}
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
          placeholder={t('reply.searchPlaceholder')}
          aria-label={t('common.keyword')}
        />
        <RemoteSelect className="md:w-44" url="/topics" labelKey="name" placeholder={t('reply.field.topicId')} value={draft.topicId as string | undefined} onChange={(v) => setDraft((d) => ({ ...d, topicId: v }))} />
        <RemoteSelect className="md:w-44" url="/users" labelKey="nickname" placeholder={t('reply.field.authorId')} value={draft.authorId as string | undefined} onChange={(v) => setDraft((d) => ({ ...d, authorId: v }))} />
        <RemoteSelect className="md:w-44" url="/replies" labelKey="name" placeholder={t('reply.field.parentId')} value={draft.parentId as string | undefined} onChange={(v) => setDraft((d) => ({ ...d, parentId: v }))} />
      </FilterBar>

      <DataTable
        columns={columns}
        data={data?.list ?? []}
        rowKey="id"
        loading={isLoading}
        columnSettingsKey="reply-list"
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
          <Can perm="reply:delete">
            <Button variant="destructive" size="sm" onClick={() => onDelete(ids)}>
              <Trash2 aria-hidden="true" />
              {t('common.delete')}
            </Button>
          </Can>
        )}
        emptyText={t('reply.empty')}
        rowActions={(r) => (
          <>
            <Can perm="reply:edit">
              <Button variant="ghost" size="icon" aria-label={t('common.edit')} onClick={() => openForm(r)}>
                <Pencil aria-hidden="true" />
              </Button>
            </Can>
            <Can perm="reply:delete">
              <Button variant="ghost" size="icon" className="text-destructive" aria-label={t('common.delete')} onClick={() => onDelete([r.id])}>
                <Trash2 aria-hidden="true" />
              </Button>
            </Can>
          </>
        )}
      />

      <ReplyFormDialog open={formOpen} onOpenChange={setFormOpen} editing={editing} />
    </PageContainer>
  )
}
