import { lazy } from 'react'
import type { ModuleRoute } from '@/framework/router/types'

export const routes: ModuleRoute[] = [
  {
    path: 'subscriptions',
    component: lazy(() => import('./SubscriptionsPage')),
    menu: { title: 'subscription.menu', icon: 'BellRing', order: 125, group: 'mine' },
  },
]
