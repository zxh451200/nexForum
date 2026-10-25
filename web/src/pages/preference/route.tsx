import { lazy } from 'react'
import type { ModuleRoute } from '@/framework/router/types'

export const routes: ModuleRoute[] = [
  {
    path: 'preferences',
    component: lazy(() => import('./PreferencePage')),
    menu: { title: 'preference.menu', icon: 'Settings', order: 200, group: 'system' },
  },
]
