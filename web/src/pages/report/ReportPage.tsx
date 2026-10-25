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
import { useDeleteReports, useReportList, type Report, type ReportQuery } from './api'
import { ReportFormDialog } from './ReportFormDialog'

export default function ReportPage() {
  const { t } = useTranslation()
  const confirm = useConfirm()
  const [draft, setDraft] = useState<ReportQuery>({})
  const [filters, setFilters] = useState<ReportQuery>({})
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(10)
  const { data, isLoading } = useReportList({ ...filters, page, pageSize })
  const remove = useDeleteReports()
  const [selected, setSelected] = useState<string[]>([])
  const [formOpen, setFormOpen] = useState(false)
  const [editing, setEditing] = useState<Report | null>(null)

  const openForm = (row: Report | null) => {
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

  const columns: Column<Report>[] = [
    {
      key: 'targetType',
      title: t('report.field.targetType'),
      mobile: 'title',
    },
    {
      key: 'targetId',
      title: t('report.field.targetId'),
    },
    {
      key: 'reasonCode',
      title: t('report.field.reasonCode'),
      mobile: 'sub',
    },
    {
      key: 'reasonText',
      title: t('report.field.reasonText'),
      mobile: 'hidden',
      render: (r) => <span className="line-clamp-2 max-w-sm">{r.reasonText}</span>,
    },
    {
      key: 'status',
      title: t('report.field.status'),
    },
    {
      key: 'reporterId',
      title: t('report.field.reporterId'),
      render: (r) => <span className="num text-muted-foreground">{r.reporterId || '-'}</span>,
    },
    {
      key: 'resolvedBy',
      title: t('report.field.resolvedBy'),
      render: (r) => <span className="num text-muted-foreground">{r.resolvedBy || '-'}</span>,
    },
    {
      key: 'resolution',
      title: t('report.field.resolution'),
      mobile: 'hidden',
      render: (r) => <span className="line-clamp-2 max-w-sm">{r.resolution}</span>,
    },
  ]

  return (
    <PageContainer>
      <PageHeader
        title={t('report.menu')}
        description={t('report.description')}
        actions={
          <Can perm="report:edit">
            <Button onClick={() => openForm(null)}>
              <Plus aria-hidden="true" />
              {t('report.action.add')}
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
          placeholder={t('report.searchPlaceholder')}
          aria-label={t('common.keyword')}
        />
        <RemoteSelect className="md:w-44" url="/users" labelKey="nickname" placeholder={t('report.field.reporterId')} value={draft.reporterId as string | undefined} onChange={(v) => setDraft((d) => ({ ...d, reporterId: v }))} />
        <RemoteSelect className="md:w-44" url="/users" labelKey="nickname" placeholder={t('report.field.resolvedBy')} value={draft.resolvedBy as string | undefined} onChange={(v) => setDraft((d) => ({ ...d, resolvedBy: v }))} />
      </FilterBar>

      <DataTable
        columns={columns}
        data={data?.list ?? []}
        rowKey="id"
        loading={isLoading}
        columnSettingsKey="report-list"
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
          <Can perm="report:delete">
            <Button variant="destructive" size="sm" onClick={() => onDelete(ids)}>
              <Trash2 aria-hidden="true" />
              {t('common.delete')}
            </Button>
          </Can>
        )}
        emptyText={t('report.empty')}
        rowActions={(r) => (
          <>
            <Can perm="report:edit">
              <Button variant="ghost" size="icon" aria-label={t('common.edit')} onClick={() => openForm(r)}>
                <Pencil aria-hidden="true" />
              </Button>
            </Can>
            <Can perm="report:delete">
              <Button variant="ghost" size="icon" className="text-destructive" aria-label={t('common.delete')} onClick={() => onDelete([r.id])}>
                <Trash2 aria-hidden="true" />
              </Button>
            </Can>
          </>
        )}
      />

      <ReportFormDialog open={formOpen} onOpenChange={setFormOpen} editing={editing} />
    </PageContainer>
  )
}
