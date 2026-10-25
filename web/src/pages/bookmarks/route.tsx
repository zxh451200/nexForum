import { lazy } from 'react'
import type { ModuleRoute } from '@/framework/router/types'

export const routes: ModuleRoute[] = [
  {
    path: 'bookmarks',
    component: lazy(() => import('./BookmarksPage')),
    menu: { title: 'bookmark.menu', icon: 'Star', order: 110, group: 'mine' },
  },
]
