import { useState } from 'react'
import { Download, Trash2 } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { PageContainer, PageHeader } from '@/framework/components/PageHeader'
import { Button } from '@/framework/ui/button'
import { Input } from '@/framework/ui/input'
import { Label } from '@/framework/ui/label'
import { exportMyData, useDeleteAccount, useDeletionStatus } from './api'

export default function AccountPage() {
  const { t } = useTranslation()
  const status = useDeletionStatus()
  const remove = useDeleteAccount()
  const [confirm, setConfirm] = useState('')
  const [exporting, setExporting] = useState(false)

  const onExport = async () => {
    setExporting(true)
    try {
      await exportMyData()
      toast.success(t('account.exportStarted'))
    } catch {
      toast.error(t('account.exportFailed'))
    } finally {
      setExporting(false)
    }
  }

  const onDelete = async () => {
    try {
      const res = await remove.mutateAsync(confirm)
      toast.success(t('account.deleted', { topics: res.topicsDeleted, replies: res.repliesDeleted }))
      setConfirm('')
    } catch {
      toast.error(t('account.deleteFailed'))
    }
  }

  return (
    <PageContainer>
      <PageHeader title={t('account.title')} description={t('account.description')} />
      <div className="mt-4 grid max-w-3xl gap-4">
        <section className="space-y-3 rounded-md border border-border bg-card p-4">
          <h2 className="font-medium">{t('account.export')}</h2>
          <p className="text-sm text-muted-foreground">{t('account.exportHint')}</p>
          <Button onClick={onExport} disabled={exporting}>
            <Download className="me-1 h-4 w-4" />
            {exporting ? t('common.loading') : t('account.exportAction')}
          </Button>
        </section>

        <section className="space-y-3 rounded-md border border-destructive/40 bg-card p-4">
          <h2 className="font-medium text-destructive">{t('account.delete')}</h2>
          <p className="text-sm text-muted-foreground">{t('account.deleteHint')}</p>
          {status.data?.requested && (
            <p className="text-sm">
              {t('account.status')}: <span className="font-medium">{status.data.status}</span>
            </p>
          )}
          <div className="space-y-1">
            <Label htmlFor="confirmDelete">{t('account.confirmLabel')}</Label>
            <Input
              id="confirmDelete"
              value={confirm}
              onChange={(e) => setConfirm(e.target.value)}
              placeholder="DELETE"
            />
          </div>
          <Button
            variant="destructive"
            onClick={onDelete}
            disabled={remove.isPending || confirm !== 'DELETE'}
          >
            <Trash2 className="me-1 h-4 w-4" />
            {t('account.deleteAction')}
          </Button>
        </section>
      </div>
    </PageContainer>
  )
}
