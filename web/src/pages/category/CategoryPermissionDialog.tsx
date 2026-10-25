import { useEffect, useMemo, useState } from 'react'
import { CircleAlert, ShieldCheck } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { EmptyState } from '@/framework/components/EmptyState'
import { ResponsiveDialog } from '@/framework/components/ResponsiveDialog'
import { ApiError } from '@/framework/request/http'
import { Alert, AlertDescription } from '@/framework/ui/alert'
import { Button } from '@/framework/ui/button'
import { Checkbox } from '@/framework/ui/checkbox'
import { Skeleton } from '@/framework/ui/skeleton'
import {
  useCategoryPermissions,
  useCategoryRoles,
  useSaveCategoryPermissions,
  type Category,
  type CategoryPermission,
} from './api'

const FLAGS = ['canRead', 'canPost', 'canReply', 'canModerate'] as const
type Flag = (typeof FLAGS)[number]
type Flags = Record<Flag, boolean>

const EMPTY: Flags = { canRead: false, canPost: false, canReply: false, canModerate: false }

const FLAG_LABEL: Record<Flag, string> = {
  canRead: 'category.permission.canRead',
  canPost: 'category.permission.canPost',
  canReply: 'category.permission.canReply',
  canModerate: 'category.permission.canModerate',
}

interface RoleRow {
  roleId: string
  name: string
  code: string
}

interface Props {
  open: boolean
  onOpenChange: (open: boolean) => void
  category: Category | null
}

export function CategoryPermissionDialog({ open, onOpenChange, category }: Props) {
  const { t } = useTranslation()
  const rolesQ = useCategoryRoles(open)
  const permsQ = useCategoryPermissions(category?.id, open)
  const save = useSaveCategoryPermissions()
  const [draft, setDraft] = useState<Record<string, Flags>>({})
  const [initializedId, setInitializedId] = useState<string | null>(null)

  // 关闭后清空草稿，下次打开重新按服务端数据初始化
  useEffect(() => {
    if (!open) {
      setDraft({})
      setInitializedId(null)
    }
  }, [open])

  useEffect(() => {
    if (!open || !category || initializedId === category.id) return
    if (!rolesQ.isSuccess || !permsQ.isSuccess) return
    const next: Record<string, Flags> = {}
    for (const item of permsQ.data ?? []) {
      next[item.roleId] = {
        canRead: item.canRead,
        canPost: item.canPost,
        canReply: item.canReply,
        canModerate: item.canModerate,
      }
    }
    setDraft(next)
    setInitializedId(category.id)
  }, [open, category, initializedId, rolesQ.isSuccess, permsQ.isSuccess, permsQ.data])

  const rows = useMemo<RoleRow[]>(() => {
    const roles = rolesQ.data?.list ?? []
    const known = new Set(roles.map((r) => r.id))
    const list: RoleRow[] = roles.map((r) => ({ roleId: r.id, name: r.name, code: r.code }))
    // 权限表里存在、但角色列表未覆盖的 roleId 也展示出来，避免保存时被静默丢弃
    for (const item of permsQ.data ?? []) {
      if (!known.has(item.roleId)) list.push({ roleId: item.roleId, name: item.roleId, code: '' })
    }
    return list
  }, [rolesQ.data, permsQ.data])

  const loading = rolesQ.isLoading || permsQ.isLoading
  const failed = rolesQ.isError || permsQ.isError
  const currentCategoryId = category?.id

  const toggle = (roleId: string, flag: Flag, checked: boolean) => {
    setDraft((prev) => {
      const flags = prev[roleId] ?? EMPTY
      return { ...prev, [roleId]: { ...flags, [flag]: checked } }
    })
  }

  const onSave = async () => {
    if (!currentCategoryId) return
    const items: CategoryPermission[] = rows.map((row) => ({
      roleId: row.roleId,
      ...(draft[row.roleId] ?? EMPTY),
    }))
    try {
      await save.mutateAsync({ id: currentCategoryId, items })
      toast.success(t('category.permission.saveSuccess'))
      onOpenChange(false)
    } catch (error) {
      const message = error instanceof ApiError && error.message ? error.message : t('category.permission.saveFailed')
      toast.error(message)
    }
  }

  return (
    <ResponsiveDialog
      open={open}
      onOpenChange={(next) => {
        if (!save.isPending) onOpenChange(next)
      }}
      title={t('category.permission.title')}
      description={category?.name}
      size="lg"
      footer={
        <>
          <Button
            type="button"
            variant="outline"
            className="min-h-11"
            disabled={save.isPending}
            onClick={() => onOpenChange(false)}
          >
            {t('common.cancel')}
          </Button>
          <Button
            type="button"
            className="min-h-11"
            disabled={save.isPending || loading || failed || rows.length === 0}
            onClick={() => void onSave()}
          >
            {save.isPending ? t('common.loading') : t('category.permission.save')}
          </Button>
        </>
      }
    >
      <div className="space-y-3">
        <p className="text-sm text-muted-foreground">{t('category.permission.description')}</p>

        {loading ? (
          <div className="space-y-2" role="status" aria-busy="true">
            <span className="sr-only">{t('common.loading')}</span>
            {Array.from({ length: 4 }, (_, i) => (
              <Skeleton key={i} className="h-12 w-full" />
            ))}
          </div>
        ) : failed ? (
          <Alert variant="destructive">
            <CircleAlert aria-hidden="true" />
            <AlertDescription className="space-y-2">
              <p>{t('category.permission.loadFailed')}</p>
              <Button
                type="button"
                variant="outline"
                size="sm"
                className="min-h-11"
                onClick={() => {
                  void rolesQ.refetch()
                  void permsQ.refetch()
                }}
              >
                {t('category.permission.retry')}
              </Button>
            </AlertDescription>
          </Alert>
        ) : rows.length === 0 ? (
          <EmptyState
            icon={<ShieldCheck className="size-6" aria-hidden="true" />}
            title={t('category.permission.empty')}
          />
        ) : (
          <div className="rounded-lg border border-border">
            <div className="hidden border-b border-border bg-muted/40 px-3 py-2 text-xs font-medium text-muted-foreground md:grid md:grid-cols-[minmax(0,1fr)_repeat(4,6rem)] md:items-center md:gap-2">
              <span>{t('category.permission.role')}</span>
              {FLAGS.map((flag) => (
                <span key={flag} className="text-center">
                  {t(FLAG_LABEL[flag])}
                </span>
              ))}
            </div>
            <ul className="divide-y divide-border">
              {rows.map((row) => {
                const flags = draft[row.roleId] ?? EMPTY
                return (
                  <li
                    key={row.roleId}
                    className="px-3 py-3 md:grid md:grid-cols-[minmax(0,1fr)_repeat(4,6rem)] md:items-center md:gap-2"
                  >
                    <div className="min-w-0">
                      <div className="truncate text-sm font-medium text-foreground">{row.name}</div>
                      {row.code ? (
                        <div className="num truncate text-xs text-muted-foreground">{row.code}</div>
                      ) : null}
                    </div>
                    <div className="mt-2 grid grid-cols-2 gap-2 md:contents">
                      {FLAGS.map((flag) => {
                        const id = `category-perm-${currentCategoryId ?? 'x'}-${row.roleId}-${flag}`
                        return (
                          <label
                            key={flag}
                            htmlFor={id}
                            className="flex min-h-11 cursor-pointer items-center gap-2 rounded-md border border-border px-3 text-sm text-foreground select-none md:min-h-0 md:justify-center md:border-0 md:px-0"
                          >
                            <Checkbox
                              id={id}
                              checked={flags[flag]}
                              onCheckedChange={(checked) => toggle(row.roleId, flag, checked === true)}
                              aria-label={`${row.name} ${t(FLAG_LABEL[flag])}`}
                            />
                            <span className="md:sr-only">{t(FLAG_LABEL[flag])}</span>
                          </label>
                        )
                      })}
                    </div>
                  </li>
                )
              })}
            </ul>
          </div>
        )}
      </div>
    </ResponsiveDialog>
  )
}
