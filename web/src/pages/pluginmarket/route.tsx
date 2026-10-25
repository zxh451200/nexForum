import { lazy } from 'react'
import type { ModuleRoute } from '@/framework/router/types'

export const routes: ModuleRoute[] = [
  {
    path: 'plugin-market',
    component: lazy(() => import('./PluginMarketPage')),
    menu: { title: 'pluginMarket.menu', icon: 'Store', order: 230, group: 'system' },
  },
]
