import { lazy } from 'react'
import type { ModuleRoute } from '@/framework/router/types'

export const routes: ModuleRoute[] = [
  {
    path: 'moderation',
    component: lazy(() => import('./ModerationPage')),
    menu: { title: 'merge.menu', icon: 'Combine', order: 140, group: 'system' },
  },
]
