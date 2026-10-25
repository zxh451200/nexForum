import { lazy } from 'react'
import type { ModuleRoute } from '@/framework/router/types'

export const routes: ModuleRoute[] = [
  {
    path: 'orgs',
    component: lazy(() => import('./OrgPage')),
    menu: { title: 'org.menu', icon: 'Building2', order: 130, group: 'content' },
  },
]
