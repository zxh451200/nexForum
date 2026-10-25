import { useEffect, useState } from 'react'
import { Trash2, UserPlus } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { useConfirm } from '@/framework/components/ConfirmDialog'
import { ResponsiveDialog } from '@/framework/components/ResponsiveDialog'
import { PageContainer, PageHeader } from '@/framework/components/PageHeader'
import { Button } from '@/framework/ui/button'
import { Input } from '@/framework/ui/input'
import { Label } from '@/framework/ui/label'
import { cn } from '@/lib/utils'
import {
  useAddMember,
  useCreateOrg,
  useDeleteOrg,
  useMembers,
  useOrgs,
  useRemoveMember,
  type Org,
} from './api'

const roleOptions = ['member', 'admin', 'owner'] as const

export default function OrgPage() {
  const { t } = useTranslation()
  const confirm = useConfirm()
  const orgs = useOrgs()
  const createOrg = useCreateOrg()
  const deleteOrg = useDeleteOrg()
  const addMember = useAddMember()
  const removeMember = useRemoveMember()
  const [active, setActive] = useState<string>()
  const members = useMembers(active)

  const [createOpen, setCreateOpen] = useState(false)
  const [name, setName] = useState('')
  const [slug, setSlug] = useState('')
  const [desc, setDesc] = useState('')

  const [memberId, setMemberId] = useState('')
  const [memberRole, setMemberRole] = useState<(typeof roleOptions)[number]>('member')

  useEffect(() => {
    if (!active && orgs.data?.length) setActive(orgs.data[0].id)
  }, [active, orgs.data])

  const current: Org | undefined = orgs.data?.find((o) => o.id === active)
  const canManage = current?.myRole === 'owner' || current?.myRole === 'admin'

  const submitCreate = async () => {
    if (!name.trim()) return
    try {
      await createOrg.mutateAsync({ name: name.trim(), slug: slug.trim(), description: desc.trim() })
      toast.success(t('org.created'))
      setCreateOpen(false)
      setName('')
      setSlug('')
      setDesc('')
    } catch {
      toast.error(t('org.createFailed'))
    }
  }

  const onDelete = async () => {
    if (!current) return
    if (!(await confirm({ destructive: true, description: t('org.deleteConfirm') }))) return
    try {
      await deleteOrg.mutateAsync(current.id)
      setActive(undefined)
      toast.success(t('org.deleted'))
    } catch {
      toast.error(t('org.deleteFailed'))
    }
  }

  const submitMember = async () => {
    if (!current || !memberId.trim()) return
    try {
      await addMember.mutateAsync({ id: current.id, userId: memberId.trim(), role: memberRole })
      setMemberId('')
      toast.success(t('org.memberAdded'))
    } catch {
      toast.error(t('org.memberFailed'))
    }
  }

  const onRemove = async (userId: string) => {
    if (!current) return
    try {
      await removeMember.mutateAsync({ id: current.id, userId })
      toast.success(t('org.memberRemoved'))
    } catch {
      toast.error(t('org.memberFailed'))
    }
  }

  return (
    <PageContainer>
      <PageHeader
        title={t('org.title')}
        description={t('org.description')}
        actions={<Button onClick={() => setCreateOpen(true)}>{t('org.create')}</Button>}
      />
      <div className="mt-4 grid gap-4 md:grid-cols-[300px_1fr]">
        <div className="space-y-2">
          {(orgs.data ?? []).map((o) => (
            <button
              key={o.id}
              type="button"
              onClick={() => setActive(o.id)}
              className={cn(
                'w-full rounded-md border border-border bg-card p-3 text-start',
                active === o.id && 'ring-2 ring-primary',
              )}
            >
              <div className="flex items-center justify-between gap-2">
                <span className="truncate font-medium">{o.name}</span>
                <span className="rounded bg-muted px-2 py-0.5 text-xs text-muted-foreground">
                  {o.myRole || t('org.nonMember')}
                </span>
              </div>
              <div className="mt-1 text-xs text-muted-foreground">
                {o.slug} · {o.memberCount} {t('org.membersCount')}
              </div>
            </button>
          ))}
          {!orgs.isLoading && (orgs.data ?? []).length === 0 && (
            <p className="p-3 text-sm text-muted-foreground">{t('org.empty')}</p>
          )}
        </div>

        <div className="rounded-md border border-border bg-card p-4">
          {!current ? (
            <p className="text-sm text-muted-foreground">{t('org.pick')}</p>
          ) : (
            <div className="space-y-4">
              <div className="flex flex-wrap items-start justify-between gap-2">
                <div className="min-w-0">
                  <h2 className="truncate text-lg font-semibold">{current.name}</h2>
                  <p className="text-xs text-muted-foreground">
                    {current.slug} · {t('org.owner')}: {current.ownerId}
                  </p>
                  {current.description ? (
                    <p className="mt-1 text-sm text-muted-foreground">{current.description}</p>
                  ) : null}
                </div>
                {current.myRole === 'owner' && (
                  <Button variant="outline" onClick={onDelete}>
                    <Trash2 className="me-1 h-4 w-4" />
                    {t('org.delete')}
                  </Button>
                )}
              </div>

              <div>
                <h3 className="mb-2 text-sm font-medium">{t('org.members')}</h3>
                <div className="space-y-2">
                  {(members.data ?? []).map((m) => (
                    <div key={m.userId} className="flex items-center justify-between gap-2 rounded border border-border p-2">
                      <div className="min-w-0 text-sm">
                        <span className="num truncate">{m.userId}</span>
                        <span className="ms-2 rounded bg-muted px-1.5 py-0.5 text-xs text-muted-foreground">{m.role}</span>
                      </div>
                      {canManage && m.role !== 'owner' && (
                        <Button variant="outline" size="sm" onClick={() => onRemove(m.userId)}>
                          {t('org.remove')}
                        </Button>
                      )}
                    </div>
                  ))}
                </div>
              </div>

              {canManage && (
                <div className="space-y-2 rounded border border-border p-3">
                  <h3 className="text-sm font-medium">{t('org.addMember')}</h3>
                  <div className="flex flex-wrap items-end gap-2">
                    <div className="min-w-0 flex-1 space-y-1">
                      <Label htmlFor="memberId">{t('org.userId')}</Label>
                      <Input
                        id="memberId"
                        value={memberId}
                        onChange={(e) => setMemberId(e.target.value)}
                        placeholder={t('org.userIdHint')}
                      />
                    </div>
                    <div className="space-y-1">
                      <Label htmlFor="memberRole">{t('org.role')}</Label>
                      <select
                        id="memberRole"
                        value={memberRole}
                        onChange={(e) => setMemberRole(e.target.value as (typeof roleOptions)[number])}
                        className="h-10 rounded-md border border-input bg-background px-3 text-sm"
                      >
                        {roleOptions.map((r) => (
                          <option key={r} value={r}>
                            {r}
                          </option>
                        ))}
                      </select>
                    </div>
                    <Button onClick={submitMember} disabled={addMember.isPending || !memberId.trim()}>
                      <UserPlus className="me-1 h-4 w-4" />
                      {t('org.add')}
                    </Button>
                  </div>
                </div>
              )}
            </div>
          )}
        </div>
      </div>

      <ResponsiveDialog
        open={createOpen}
        onOpenChange={setCreateOpen}
        title={t('org.create')}
        footer={
          <div className="flex justify-end gap-2">
            <Button variant="outline" onClick={() => setCreateOpen(false)}>
              {t('common.cancel')}
            </Button>
            <Button onClick={submitCreate} disabled={createOrg.isPending || !name.trim()}>
              {t('common.save')}
            </Button>
          </div>
        }
      >
        <div className="space-y-3">
          <div className="space-y-1">
            <Label htmlFor="orgName">{t('org.name')}</Label>
            <Input id="orgName" value={name} onChange={(e) => setName(e.target.value)} />
          </div>
          <div className="space-y-1">
            <Label htmlFor="orgSlug">{t('org.slug')}</Label>
            <Input id="orgSlug" value={slug} onChange={(e) => setSlug(e.target.value)} placeholder="nexforum-labs" />
            <p className="text-xs text-muted-foreground">{t('org.slugHint')}</p>
          </div>
          <div className="space-y-1">
            <Label htmlFor="orgDesc">{t('org.descriptionLabel')}</Label>
            <Input id="orgDesc" value={desc} onChange={(e) => setDesc(e.target.value)} />
          </div>
        </div>
      </ResponsiveDialog>
    </PageContainer>
  )
}
