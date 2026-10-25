import { lazy } from 'react'
import type { ModuleRoute } from '@/framework/router/types'

export const routes: ModuleRoute[] = [
  {
    path: 'dm',
    component: lazy(() => import('./DMPage')),
    menu: { title: 'dm.menu', icon: 'MessageCircle', order: 120, group: 'content' },
  },
]
