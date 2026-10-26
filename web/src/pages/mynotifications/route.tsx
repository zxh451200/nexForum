import { lazy } from 'react'
import type { ModuleRoute } from '@/framework/router/types'

export const routes: ModuleRoute[] = [
  {
    path: 'my-notifications',
    component: lazy(() => import('./MyNotificationsPage')),
    menu: { title: 'myNotifications.menu', icon: 'Bell', order: 125, group: 'mine' },
  },
]
