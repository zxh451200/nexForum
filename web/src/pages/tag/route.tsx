import { lazy } from 'react'
import type { ModuleRoute } from '@/framework/router/types'

export const routes: ModuleRoute[] = [
  {
    path: 'tag',
    component: lazy(() => import('./TagPage')),
    perm: 'tag:list',
    menu: { title: 'tag.menu', icon: 'FileText', order: 100, group: 'content' },
  },
]
