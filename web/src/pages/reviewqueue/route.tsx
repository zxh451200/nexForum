import { lazy } from 'react'
import type { ModuleRoute } from '@/framework/router/types'

export const routes: ModuleRoute[] = [
  {
    path: 'review-queue',
    component: lazy(() => import('./ReviewQueuePage')),
    menu: { title: 'reviewQueue.menu', icon: 'ShieldCheck', order: 160, group: 'system' },
  },
]
