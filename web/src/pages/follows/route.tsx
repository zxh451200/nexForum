import { lazy } from 'react'
import type { ModuleRoute } from '@/framework/router/types'

export const routes: ModuleRoute[] = [
  {
    path: 'follows',
    component: lazy(() => import('./FollowsPage')),
    menu: { title: 'follow.menu', icon: 'UserPlus', order: 120, group: 'mine' },
  },
]
