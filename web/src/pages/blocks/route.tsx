import { lazy } from 'react'
import type { ModuleRoute } from '@/framework/router/types'

export const routes: ModuleRoute[] = [
  {
    path: 'blocks',
    component: lazy(() => import('./BlocksPage')),
    menu: { title: 'block.menu', icon: 'Ban', order: 130, group: 'mine' },
  },
]
