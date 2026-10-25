import { lazy } from 'react'
import type { ModuleRoute } from '@/framework/router/types'

export const routes: ModuleRoute[] = [
  {
    path: 'user-admin',
    component: lazy(() => import('./UserAdminPage')),
    perm: 'report:edit',
    menu: { title: 'userAdmin.menu', icon: 'ShieldAlert', order: 146, group: 'system' },
  },
]
