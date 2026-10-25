import { lazy } from 'react'
import type { ModuleRoute } from '@/framework/router/types'

export const routes: ModuleRoute[] = [
  {
    path: 'appeals',
    component: lazy(() => import('./AppealsPage')),
    menu: { title: 'appeal.menu', icon: 'Scale', order: 145, group: 'system' },
  },
]
