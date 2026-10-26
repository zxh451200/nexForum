import { useState } from 'react'
import { Bell, BellRing, ChevronRight, Star } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Skeleton } from '@/framework/ui/skeleton'
import { cn } from '@/lib/utils'
import type { CategoryNode } from './api'

export interface CategoryTreeProps {
  nodes: CategoryNode[]
  selectedId?: string
  loading?: boolean
  onSelect: (id?: string) => void
  subscribedIds?: ReadonlySet<string>
  onToggleSubscribe?: (id: string, subscribed: boolean) => void
  followedIds?: ReadonlySet<string>
  onToggleFollow?: (id: string, followed: boolean) => void
}

interface BranchProps {
  nodes: CategoryNode[]
  depth: number
  selectedId?: string
  expanded: Set<string>
  onToggle: (id: string) => void
  onSelect: (id?: string) => void
  subscribedIds?: ReadonlySet<string>
  onToggleSubscribe?: (id: string, subscribed: boolean) => void
  followedIds?: ReadonlySet<string>
  onToggleFollow?: (id: string, followed: boolean) => void
}

function Branch({
  nodes,
  depth,
  selectedId,
  expanded,
  onToggle,
  onSelect,
  subscribedIds,
  onToggleSubscribe,
  followedIds,
  onToggleFollow,
}: BranchProps) {
  const { t } = useTranslation()
  return (
    <ul className="space-y-0.5" role="group">
      {nodes.map((node) => {
        const children = node.children ?? []
        const open = expanded.has(node.id)
        const selected = selectedId === node.id
        const subscribed = subscribedIds?.has(node.id) ?? false
        const followed = followedIds?.has(node.id) ?? false
        return (
          <li key={node.id}>
            <div className="flex items-center" style={{ paddingInlineStart: depth * 12 }}>
              {children.length > 0 ? (
                <button
                  type="button"
                  className="inline-flex size-11 shrink-0 items-center justify-center rounded-md text-muted-foreground hover:bg-accent hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                  aria-label={open ? t('forum.category.collapse') : t('forum.category.expand')}
                  aria-expanded={open}
                  onClick={() => onToggle(node.id)}
                >
                  <ChevronRight
                    className={cn(
                      'size-4 transition-transform motion-reduce:transition-none rtl:rotate-180',
                      open && 'rotate-90 rtl:rotate-90',
                    )}
                    aria-hidden="true"
                  />
                </button>
              ) : (
                <span className="size-11 shrink-0" aria-hidden="true" />
              )}
              <button
                type="button"
                aria-pressed={selected}
                onClick={() => onSelect(node.id)}
                className={cn(
                  'min-h-11 min-w-0 flex-1 truncate rounded-md px-2 text-start text-sm transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring',
                  selected
                    ? 'bg-accent font-medium text-accent-foreground'
                    : 'text-foreground hover:bg-accent/60',
                )}
              >
                {node.name || t('forum.category.unknown')}
              </button>
              {onToggleFollow ? (
                <button
                  type="button"
                  className="inline-flex size-11 shrink-0 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-accent hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                  aria-label={
                    followed
                      ? t('forum.category.unfollowNamed', { name: node.name || t('forum.category.unknown') })
                      : t('forum.category.followNamed', { name: node.name || t('forum.category.unknown') })
                  }
                  aria-pressed={followed}
                  onClick={() => onToggleFollow(node.id, followed)}
                >
                  <Star className={cn('size-4', followed && 'fill-current text-primary')} aria-hidden="true" />
                </button>
              ) : null}
              {onToggleSubscribe ? (
                <button
                  type="button"
                  className="inline-flex size-11 shrink-0 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-accent hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                  aria-label={
                    subscribed
                      ? t('forum.category.unsubscribeNamed', {
                          name: node.name || t('forum.category.unknown'),
                        })
                      : t('forum.category.subscribeNamed', {
                          name: node.name || t('forum.category.unknown'),
                        })
                  }
                  aria-pressed={subscribed}
                  onClick={() => onToggleSubscribe(node.id, subscribed)}
                >
                  {subscribed ? (
                    <BellRing className="size-4 text-primary" aria-hidden="true" />
                  ) : (
                    <Bell className="size-4" aria-hidden="true" />
                  )}
                </button>
              ) : null}
            </div>
            {children.length > 0 && open ? (
              <Branch
                nodes={children}
                depth={depth + 1}
                selectedId={selectedId}
                expanded={expanded}
                onToggle={onToggle}
                onSelect={onSelect}
                subscribedIds={subscribedIds}
                onToggleSubscribe={onToggleSubscribe}
              />
            ) : null}
          </li>
        )
      })}
    </ul>
  )
}

/** 公开分类树：桌面端侧栏使用；手机端改用 TreeSelect 节省纵向空间。 */
export function CategoryTree({
  nodes,
  selectedId,
  loading,
  onSelect,
  subscribedIds,
  onToggleSubscribe,
  followedIds,
  onToggleFollow,
}: CategoryTreeProps) {
  const { t } = useTranslation()
  const [expanded, setExpanded] = useState<Set<string>>(new Set())

  const toggle = (id: string) =>
    setExpanded((prev) => {
      const next = new Set(prev)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })

  if (loading) {
    return (
      <div className="space-y-2 p-2" role="status" aria-busy="true">
        <span className="sr-only">{t('common.loading')}</span>
        {Array.from({ length: 4 }, (_, i) => (
          <Skeleton key={i} className="h-8 w-full" />
        ))}
      </div>
    )
  }

  return (
    <nav aria-label={t('forum.category.title')}>
      <ul className="space-y-0.5">
        <li>
          <button
            type="button"
            aria-pressed={!selectedId}
            onClick={() => onSelect(undefined)}
            className={cn(
              'min-h-11 w-full truncate rounded-md px-2 text-start text-sm transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring',
              !selectedId
                ? 'bg-accent font-medium text-accent-foreground'
                : 'text-foreground hover:bg-accent/60',
            )}
          >
            {t('forum.category.all')}
          </button>
        </li>
      </ul>
      {nodes.length > 0 ? (
        <Branch
          nodes={nodes}
          depth={0}
          selectedId={selectedId}
          expanded={expanded}
          onToggle={toggle}
          onSelect={onSelect}
          subscribedIds={subscribedIds}
          onToggleSubscribe={onToggleSubscribe}
          followedIds={followedIds}
          onToggleFollow={onToggleFollow}
        />
      ) : (
        <p className="px-2 py-3 text-xs text-muted-foreground">{t('forum.category.empty')}</p>
      )}
    </nav>
  )
}
