import { lazy } from 'react'
import type { ModuleRoute } from '@/framework/router/types'

export const routes: ModuleRoute[] = [
  {
    path: 'analytics',
    component: lazy(() => import('./AnalyticsPage')),
    perm: 'analytics:view',
    menu: { title: 'analytics.menu', icon: 'ChartColumn', order: 210, group: 'system' },
  },
]
