import { lazy } from 'react'
import type { ModuleRoute } from '@/framework/router/types'

export const routes: ModuleRoute[] = [
  {
    path: 'notification',
    component: lazy(() => import('./NotificationPage')),
    perm: 'notification:list',
    menu: { title: 'notification.menu', icon: 'FileText', order: 100, group: 'content' },
  },
]
