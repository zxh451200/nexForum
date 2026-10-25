import { lazy } from 'react'
import type { ModuleRoute } from '@/framework/router/types'

export const routes: ModuleRoute[] = [
  {
    path: 'u/:id',
    component: lazy(() => import('./PublicProfilePage')),
    hidden: true,
  },
]
