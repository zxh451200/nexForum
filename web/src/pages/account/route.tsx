import { lazy } from 'react'
import type { ModuleRoute } from '@/framework/router/types'

export const routes: ModuleRoute[] = [
  {
    path: 'account',
    component: lazy(() => import('./AccountPage')),
    menu: { title: 'account.menu', icon: 'UserRound', order: 220, group: 'system' },
  },
]
