import { lazy } from 'react'
import type { ModuleRoute } from '@/framework/router/types'

export const routes: ModuleRoute[] = [
  {
    path: 'forum',
    component: lazy(() => import('./ForumPage')),
    menu: { title: 'forum.menu', icon: 'MessagesSquare', order: 90, group: 'content' },
  },
  {
    path: 'forum/:id',
    component: lazy(() => import('./TopicDetailPage')),
    hidden: true,
  },
]
