import { lazy } from 'react'
import type { ModuleRoute } from '@/framework/router/types'

export const routes: ModuleRoute[] = [
  {
    path: 'security',
    component: lazy(() => import('./SecurityPage')),
    menu: { title: 'security.menu', icon: 'ShieldCheck', order: 135, group: 'mine' },
  },
]
