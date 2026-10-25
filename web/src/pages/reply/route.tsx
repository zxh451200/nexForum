import { lazy } from 'react'
import type { ModuleRoute } from '@/framework/router/types'

export const routes: ModuleRoute[] = [
  {
    path: 'reply',
    component: lazy(() => import('./ReplyPage')),
    perm: 'reply:list',
    menu: { title: 'reply.menu', icon: 'FileText', order: 100, group: 'content' },
  },
]
