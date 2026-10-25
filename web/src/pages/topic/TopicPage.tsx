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
import { useDeleteTopics, useTopicList, type Topic, type TopicQuery } from './api'
import { TopicFormDialog } from './TopicFormDialog'

export default function TopicPage() {
  const { t } = useTranslation()
  const confirm = useConfirm()
  const [draft, setDraft] = useState<TopicQuery>({})
  const [filters, setFilters] = useState<TopicQuery>({})
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(10)
  const { data, isLoading } = useTopicList({ ...filters, page, pageSize })
  const remove = useDeleteTopics()
  const [selected, setSelected] = useState<string[]>([])
  const [formOpen, setFormOpen] = useState(false)
  const [editing, setEditing] = useState<Topic | null>(null)

  const openForm = (row: Topic | null) => {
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

  const columns: Column<Topic>[] = [
    {
      key: 'title',
      title: t('topic.field.title'),
      mobile: 'title',
    },
    {
      key: 'categoryId',
      title: t('topic.field.categoryId'),
      render: (r) => <span className="num text-muted-foreground">{r.categoryId || '-'}</span>,
    },
    {
      key: 'authorId',
      title: t('topic.field.authorId'),
      render: (r) => <span className="num text-muted-foreground">{r.authorId || '-'}</span>,
    },
    {
      key: 'content',
      title: t('topic.field.content'),
      mobile: 'hidden',
      render: (r) => <span className="line-clamp-2 max-w-sm">{r.content}</span>,
    },
    {
      key: 'status',
      title: t('topic.field.status'),
      mobile: 'sub',
    },
    {
      key: 'isPinned',
      title: t('topic.field.isPinned'),
      render: (r) => (r.isPinned ? t('common.yes') : t('common.no')),
    },
    {
      key: 'isLocked',
      title: t('topic.field.isLocked'),
      render: (r) => (r.isLocked ? t('common.yes') : t('common.no')),
    },
  ]

  return (
    <PageContainer>
      <PageHeader
        title={t('topic.menu')}
        description={t('topic.description')}
        actions={
          <Can perm="topic:edit">
            <Button onClick={() => openForm(null)}>
              <Plus aria-hidden="true" />
              {t('topic.action.add')}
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
          placeholder={t('topic.searchPlaceholder')}
          aria-label={t('common.keyword')}
        />
        <RemoteSelect className="md:w-44" url="/categories" labelKey="name" placeholder={t('topic.field.categoryId')} value={draft.categoryId as string | undefined} onChange={(v) => setDraft((d) => ({ ...d, categoryId: v }))} />
        <RemoteSelect className="md:w-44" url="/users" labelKey="nickname" placeholder={t('topic.field.authorId')} value={draft.authorId as string | undefined} onChange={(v) => setDraft((d) => ({ ...d, authorId: v }))} />
      </FilterBar>

      <DataTable
        columns={columns}
        data={data?.list ?? []}
        rowKey="id"
        loading={isLoading}
        columnSettingsKey="topic-list"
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
          <Can perm="topic:delete">
            <Button variant="destructive" size="sm" onClick={() => onDelete(ids)}>
              <Trash2 aria-hidden="true" />
              {t('common.delete')}
            </Button>
          </Can>
        )}
        emptyText={t('topic.empty')}
        rowActions={(r) => (
          <>
            <Can perm="topic:edit">
              <Button variant="ghost" size="icon" aria-label={t('common.edit')} onClick={() => openForm(r)}>
                <Pencil aria-hidden="true" />
              </Button>
            </Can>
            <Can perm="topic:delete">
              <Button variant="ghost" size="icon" className="text-destructive" aria-label={t('common.delete')} onClick={() => onDelete([r.id])}>
                <Trash2 aria-hidden="true" />
              </Button>
            </Can>
          </>
        )}
      />

      <TopicFormDialog open={formOpen} onOpenChange={setFormOpen} editing={editing} />
    </PageContainer>
  )
}
