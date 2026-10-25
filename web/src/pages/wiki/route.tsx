import { lazy } from 'react'
import type { ModuleRoute } from '@/framework/router/types'

export const routes: ModuleRoute[] = [
  {
    path: 'wiki',
    component: lazy(() => import('./WikiPage')),
    perm: 'wiki:list',
    menu: { title: 'wiki.menu', icon: 'FileText', order: 100, group: 'content' },
  },
]
