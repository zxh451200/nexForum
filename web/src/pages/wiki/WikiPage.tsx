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
import { useDeleteWikis, useWikiList, type Wiki, type WikiQuery } from './api'
import { WikiFormDialog } from './WikiFormDialog'

export default function WikiPage() {
  const { t } = useTranslation()
  const confirm = useConfirm()
  const [draft, setDraft] = useState<WikiQuery>({})
  const [filters, setFilters] = useState<WikiQuery>({})
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(10)
  const { data, isLoading } = useWikiList({ ...filters, page, pageSize })
  const remove = useDeleteWikis()
  const [selected, setSelected] = useState<string[]>([])
  const [formOpen, setFormOpen] = useState(false)
  const [editing, setEditing] = useState<Wiki | null>(null)

  const openForm = (row: Wiki | null) => {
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

  const columns: Column<Wiki>[] = [
    {
      key: 'title',
      title: t('wiki.field.title'),
      mobile: 'title',
    },
    {
      key: 'slug',
      title: t('wiki.field.slug'),
      mobile: 'sub',
    },
    {
      key: 'categoryId',
      title: t('wiki.field.categoryId'),
      render: (r) => <span className="num text-muted-foreground">{r.categoryId || '-'}</span>,
    },
    {
      key: 'content',
      title: t('wiki.field.content'),
      mobile: 'hidden',
      render: (r) => <span className="line-clamp-2 max-w-sm">{r.content}</span>,
    },
    {
      key: 'status',
      title: t('wiki.field.status'),
    },
    {
      key: 'version',
      title: t('wiki.field.version'),
    },
  ]

  return (
    <PageContainer>
      <PageHeader
        title={t('wiki.menu')}
        description={t('wiki.description')}
        actions={
          <Can perm="wiki:edit">
            <Button onClick={() => openForm(null)}>
              <Plus aria-hidden="true" />
              {t('wiki.action.add')}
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
          placeholder={t('wiki.searchPlaceholder')}
          aria-label={t('common.keyword')}
        />
        <RemoteSelect className="md:w-44" url="/categories" labelKey="name" placeholder={t('wiki.field.categoryId')} value={draft.categoryId as string | undefined} onChange={(v) => setDraft((d) => ({ ...d, categoryId: v }))} />
      </FilterBar>

      <DataTable
        columns={columns}
        data={data?.list ?? []}
        rowKey="id"
        loading={isLoading}
        columnSettingsKey="wiki-list"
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
          <Can perm="wiki:delete">
            <Button variant="destructive" size="sm" onClick={() => onDelete(ids)}>
              <Trash2 aria-hidden="true" />
              {t('common.delete')}
            </Button>
          </Can>
        )}
        emptyText={t('wiki.empty')}
        rowActions={(r) => (
          <>
            <Can perm="wiki:edit">
              <Button variant="ghost" size="icon" aria-label={t('common.edit')} onClick={() => openForm(r)}>
                <Pencil aria-hidden="true" />
              </Button>
            </Can>
            <Can perm="wiki:delete">
              <Button variant="ghost" size="icon" className="text-destructive" aria-label={t('common.delete')} onClick={() => onDelete([r.id])}>
                <Trash2 aria-hidden="true" />
              </Button>
            </Can>
          </>
        )}
      />

      <WikiFormDialog open={formOpen} onOpenChange={setFormOpen} editing={editing} />
    </PageContainer>
  )
}
