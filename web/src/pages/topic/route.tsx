import { lazy } from 'react'
import type { ModuleRoute } from '@/framework/router/types'

export const routes: ModuleRoute[] = [
  {
    path: 'topic',
    component: lazy(() => import('./TopicPage')),
    perm: 'topic:list',
    menu: { title: 'topic.menu', icon: 'FileText', order: 100, group: 'content' },
  },
]
