import { lazy } from 'react'
import type { ModuleRoute } from '@/framework/router/types'

export const routes: ModuleRoute[] = [
  {
    path: 'webhooks',
    component: lazy(() => import('./WebhooksPage')),
    perm: 'webhook:manage',
    menu: { title: 'webhooks.menu', icon: 'Webhook', order: 230, group: 'system' },
  },
]
